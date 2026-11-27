package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
	"github.com/tigerowo/infinite-canvas/service"
)

func TestSub2APIVideoTaskOriginalKeyPolling(t *testing.T) {
	const marker = "SUB2API_VIDEO_POLL_TEST_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSub2APIVideoTaskOriginalKeyPolling$", "-test.timeout=30s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated sub2api video task poll test failed: %v\n%s", err, output)
		}
		return
	}

	const (
		key301Secret = "sk-video-orig-301"
		key302Secret = "sk-video-newdefault-302"
	)

	var (
		mu              sync.Mutex
		pollStatusCode  = http.StatusOK
		pollVideoState  = "processing"
		pollVideoURL    = ""
		seenPollAuth    string
		seenPollPath    string
		createJobNumber int
	)

	adminServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"code":0,"message":"success","data":{"items":[
			{"id":301,"user_id":42,"key":%q,"name":"Video Key A","status":"active","group":{"id":1,"name":"OpenAI Video","platform":"openai","status":"active"}},
			{"id":302,"user_id":42,"key":%q,"name":"Video Key B","status":"active","group":{"id":2,"name":"Backup Video","platform":"openai","status":"active"}}
		],"total":2,"page":1,"page_size":100,"pages":1}}`, key301Secret, key302Secret)
	}))
	defer adminServer.Close()

	gatewayServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[{"id":"sora-2"}]}`))
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/v1/videos" {
			mu.Lock()
			createJobNumber++
			jobID := fmt.Sprintf("vid_job_%d", createJobNumber)
			mu.Unlock()
			_, _ = fmt.Fprintf(w, `{"id":%q,"status":"processing","progress":10}`, jobID)
			return
		}
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/videos/") {
			mu.Lock()
			seenPollAuth = r.Header.Get("Authorization")
			seenPollPath = r.URL.Path
			code := pollStatusCode
			state := pollVideoState
			vurl := pollVideoURL
			mu.Unlock()
			w.WriteHeader(code)
			if code >= 400 {
				_, _ = w.Write([]byte(`{"error":{"message":"invalid_api_key"}}`))
				return
			}
			_, _ = fmt.Fprintf(w, `{"id":"vid_job_1","status":%q,"video_url":%q}`, state, vurl)
			return
		}
		http.NotFound(w, r)
	}))
	defer gatewayServer.Close()

	prevCfg := config.Cfg
	cfg := config.Config{
		Port:                  "8080",
		BasePath:              "/studio",
		Sub2APIBaseURL:        adminServer.URL,
		Sub2APIGatewayBaseURL: gatewayServer.URL,
		Sub2APICredentialKey:  "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		JWTSecret:             "test-secret",
		JWTExpireHours:        24,
		StorageDriver:         "sqlite",
		DatabaseDSN:           ":memory:",
		AILogDir:              t.TempDir(),
	}
	if err := config.Validate(&cfg); err != nil {
		t.Fatal(err)
	}
	config.Cfg = cfg
	t.Cleanup(func() { config.Cfg = prevCfg })

	db, err := repository.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	user := model.User{ID: "sub2api:42", Username: "sub2api:42", DisplayName: "Alice", Role: model.UserRoleUser, Status: model.UserStatusActive}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	subToken := buildSub2APIHandlerTestJWT(t, 42)
	if _, err := service.ConfirmEnabledSub2APIKeys(context.Background(), user.ID, subToken, []int64{301, 302}, service.Sub2APIClientMeta{}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveSub2APIDefaults(user.ID, model.Sub2APIDefaults{
		Video: model.Sub2APIDefaultItem{KeyID: 301, Model: "sora-2"},
	}); err != nil {
		t.Fatal(err)
	}

	// 1. 使用 Key 301 创建视频任务，验证持久化了 Sub2APIKeyID=301 与 UpstreamTaskID="vid_job_1"
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/videos", strings.NewReader(`{"model":"sora-2","prompt":"ocean waves"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set(userModelChannelHeader, "sub2api-key:301")
	createReq.Header.Set("X-Client-Video-Task-ID", "client_video_task_test1")
	createReq = createReq.WithContext(service.WithUser(createReq.Context(), model.PublicUser(user)))
	createRec := httptest.NewRecorder()
	AIVideos(createRec, createReq)
	if createRec.Code != http.StatusOK {
		t.Fatalf("AIVideos failed: status=%d body=%s", createRec.Code, createRec.Body.String())
	}

	// 模拟进程重启后后台轮询器直接从数据库读取未完成任务（无浏览器在线、无 Sub2API 登录令牌），且用户已将默认视频 Key 改为 302
	if _, err := service.SaveSub2APIDefaults(user.ID, model.Sub2APIDefaults{
		Video: model.Sub2APIDefaultItem{KeyID: 302, Model: "sora-2"},
	}); err != nil {
		t.Fatal(err)
	}
	dueTasks, err := repository.ListDueVideoTasks(10)
	if err != nil || len(dueTasks) != 1 {
		t.Fatalf("expected 1 due video task from DB, got %d (err=%v)", len(dueTasks), err)
	}
	persistedTask := dueTasks[0]
	if persistedTask.Sub2APIKeyID != 301 || persistedTask.UpstreamTaskID != "vid_job_1" {
		t.Fatalf("expected Sub2APIKeyID=301 and UpstreamTaskID=vid_job_1, got %+v", persistedTask)
	}

	// 2. 修改默认视频 Key 为 302 后，存量任务仍继续使用原 Key 301 轮询直至完成
	mu.Lock()
	pollVideoState = "completed"
	pollVideoURL = "https://cdn.example.invalid/sora.mp4"
	mu.Unlock()
	update, err := pollVideoTaskFromUpstream(context.Background(), persistedTask)
	if err != nil {
		t.Fatalf("pollVideoTaskFromUpstream failed: %v", err)
	}
	if seenPollAuth != "Bearer "+key301Secret || seenPollPath != "/v1/videos/vid_job_1" {
		t.Fatalf("expected poll to use original key 301 and /v1/videos/vid_job_1, got auth=%q path=%q", seenPollAuth, seenPollPath)
	}
	if update.Status != "completed" || update.VideoURL != "https://cdn.example.invalid/sora.mp4" {
		t.Fatalf("unexpected completed poll update: %+v", update)
	}
	if err := service.UpdateVideoTaskFromPoll(persistedTask, update); err != nil {
		t.Fatal(err)
	}

	// 3. 创建第二个任务（绑定 Key 301），测试上游 401 与画布停用原 Key 时均标记为凭据不可用且不切换至 Key 302
	mu.Lock()
	pollVideoState = "processing"
	pollVideoURL = ""
	seenPollAuth = ""
	mu.Unlock()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/videos", strings.NewReader(`{"model":"sora-2","prompt":"clouds"}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(userModelChannelHeader, "sub2api-key:301")
	req2.Header.Set("X-Client-Video-Task-ID", "client_video_task_test2")
	req2 = req2.WithContext(service.WithUser(req2.Context(), model.PublicUser(user)))
	rec2 := httptest.NewRecorder()
	AIVideos(rec2, req2)
	task2, found, err := repository.GetVideoTask("client_video_task_test2")
	if err != nil || !found {
		t.Fatalf("task2 not found: %v", err)
	}

	// 3a. 上游网关返回 401 拒绝该 Key
	mu.Lock()
	pollStatusCode = http.StatusUnauthorized
	mu.Unlock()
	update401, err := pollVideoTaskFromUpstream(context.Background(), task2)
	if err != nil || update401.Status != "failed" || !strings.Contains(update401.Error, "凭据不可用") {
		t.Fatalf("expected 401 to fail with 凭据不可用, got update=%+v err=%v", update401, err)
	}
	mu.Lock()
	pollStatusCode = http.StatusOK
	seenPollAuth = ""
	mu.Unlock()

	// 3b. 用户在画布取消启用原 Key 301（仅保留 Key 302 启用）：后台轮询直接标记凭据不可用，不自动切换至 Key 302
	if _, err := service.ConfirmEnabledSub2APIKeys(context.Background(), user.ID, subToken, []int64{302}, service.Sub2APIClientMeta{}); err != nil {
		t.Fatal(err)
	}
	updateDisabled, err := pollVideoTaskFromUpstream(context.Background(), task2)
	if err != nil || updateDisabled.Status != "failed" || !strings.Contains(updateDisabled.Error, "凭据不可用") || seenPollAuth != "" {
		t.Fatalf("expected disabled original key to fail immediately without calling gateway or switching to key 302: update=%+v seenAuth=%q err=%v", updateDisabled, seenPollAuth, err)
	}
}
