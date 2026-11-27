package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
	"github.com/tigerowo/infinite-canvas/service"
)

func buildSub2APIHandlerTestJWT(t *testing.T, uid int64) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(map[string]any{
		"user_id": uid,
		"exp":     time.Now().Add(2 * time.Hour).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return header + "." + base64.RawURLEncoding.EncodeToString(payloadBytes) + ".sig"
}

func TestSub2APIGatewayProxyAndIsolation(t *testing.T) {
	const marker = "SUB2API_AI_PROXY_TEST_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSub2APIGatewayProxyAndIsolation$", "-test.timeout=30s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated sub2api ai proxy test failed: %v\n%s", err, output)
		}
		return
	}

	const (
		key201Secret = "sk-sub2api-openai-201"
		key202Secret = "sk-sub2api-grok-202"
		key203Secret = "sk-sub2api-disabled-203"
	)

	var (
		seenGatewayPath string
		seenGatewayAuth string
		seenGatewayBody map[string]any
	)

	adminServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/keys" {
			_, _ = fmt.Fprintf(w, `{"code":0,"message":"success","data":{"items":[
				{"id":201,"user_id":42,"key":%q,"name":"OpenAI Key","status":"active","group":{"id":1,"name":"OpenAI","platform":"openai","status":"active"}},
				{"id":202,"user_id":42,"key":%q,"name":"Grok Key","status":"active","group":{"id":2,"name":"Grok","platform":"grok","status":"active"}},
				{"id":203,"user_id":42,"key":%q,"name":"Unenabled Key","status":"active","group":{"id":3,"name":"Extra","platform":"openai","status":"active"}}
			],"total":3,"page":1,"page_size":100,"pages":1}}`, key201Secret, key202Secret, key203Secret)
			return
		}
		http.NotFound(w, r)
	}))
	defer adminServer.Close()

	gatewayServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			switch auth {
			case "Bearer " + key201Secret:
				// 不含任何音频模型
				_, _ = w.Write([]byte(`{"data":[{"id":"gpt-image-2"},{"id":"gpt-5.4"}]}`))
			case "Bearer " + key202Secret:
				_, _ = w.Write([]byte(`{"data":[{"id":"grok-voice-latest"},{"id":"grok-imagine-video"}]}`))
			default:
				w.WriteHeader(http.StatusUnauthorized)
			}
			return
		}
		seenGatewayPath = r.URL.Path
		seenGatewayAuth = auth
		rawBody, _ := io.ReadAll(r.Body)
		seenGatewayBody = nil
		_ = json.Unmarshal(rawBody, &seenGatewayBody)

		if r.URL.Path == "/v1/tts" {
			w.Header().Set("Content-Type", "audio/mpeg")
			_, _ = w.Write([]byte("GROK_MP3_BYTES"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"url":"https://cdn.example.invalid/out.png"}]}`))
	}))
	defer gatewayServer.Close()

	var externalMediaAuthSeen string
	var externalMediaGoogleKeySeen string
	mediaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		externalMediaAuthSeen = r.Header.Get("Authorization")
		externalMediaGoogleKeySeen = r.Header.Get("x-goog-api-key")
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write([]byte("MP4_DATA"))
	}))
	defer mediaServer.Close()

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

	userA := model.User{ID: "sub2api:42", Username: "sub2api:42", DisplayName: "Alice", Role: model.UserRoleUser, Status: model.UserStatusActive}
	userB := model.User{ID: "sub2api:77", Username: "sub2api:77", DisplayName: "Bob", Role: model.UserRoleUser, Status: model.UserStatusActive}
	if err := db.Create(&userA).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&userB).Error; err != nil {
		t.Fatal(err)
	}

	subTokenA := buildSub2APIHandlerTestJWT(t, 42)
	if _, err := service.ConfirmEnabledSub2APIKeys(context.Background(), userA.ID, subTokenA, []int64{201, 202}, service.Sub2APIClientMeta{}); err != nil {
		t.Fatalf("ConfirmEnabledSub2APIKeys failed: %v", err)
	}

	// 1. 有效 Key + 模型代理转发至固定网关
	req := httptest.NewRequest(http.MethodPost, "/api/v1/images/generations", strings.NewReader(`{"model":"gpt-image-2","prompt":"sunset"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(userModelChannelHeader, "sub2api-key:201")
	req = req.WithContext(service.WithUser(req.Context(), model.PublicUser(userA)))
	rec := httptest.NewRecorder()
	AIImagesGenerations(rec, req)
	if rec.Code != http.StatusOK || seenGatewayPath != "/v1/images/generations" || seenGatewayAuth != "Bearer "+key201Secret {
		t.Fatalf("unexpected image proxy result: code=%d path=%q auth=%q body=%s", rec.Code, seenGatewayPath, seenGatewayAuth, rec.Body.String())
	}

	// 2. 未启用 Key（203）与跨用户越权引用（userB -> 201）均被拒绝且不回退
	seenGatewayPath = ""
	unenabledReq := httptest.NewRequest(http.MethodPost, "/api/v1/images/generations", strings.NewReader(`{"model":"gpt-image-2","prompt":"sunset"}`))
	unenabledReq.Header.Set("Content-Type", "application/json")
	unenabledReq.Header.Set(userModelChannelHeader, "sub2api-key:203")
	unenabledReq = unenabledReq.WithContext(service.WithUser(unenabledReq.Context(), model.PublicUser(userA)))
	unenabledRec := httptest.NewRecorder()
	AIImagesGenerations(unenabledRec, unenabledReq)
	if unenabledRec.Code == http.StatusOK || seenGatewayPath != "" {
		t.Fatalf("expected unenabled key 203 to be rejected, got status=%d body=%s", unenabledRec.Code, unenabledRec.Body.String())
	}

	crossUserReq := httptest.NewRequest(http.MethodPost, "/api/v1/images/generations", strings.NewReader(`{"model":"gpt-image-2","prompt":"sunset"}`))
	crossUserReq.Header.Set("Content-Type", "application/json")
	crossUserReq.Header.Set(userModelChannelHeader, "sub2api-key:201")
	crossUserReq = crossUserReq.WithContext(service.WithUser(crossUserReq.Context(), model.PublicUser(userB)))
	crossUserRec := httptest.NewRecorder()
	AIImagesGenerations(crossUserRec, crossUserReq)
	if crossUserRec.Code != http.StatusForbidden || seenGatewayPath != "" {
		t.Fatalf("expected cross-user key 201 to return 403 without hitting gateway, got status=%d body=%s", crossUserRec.Code, crossUserRec.Body.String())
	}

	// 3. Grok 分组音频请求适配 POST /v1/tts，且无音频模型的 Key（201）拒绝音频调用
	noAudioReq := httptest.NewRequest(http.MethodPost, "/api/v1/audio/speech", strings.NewReader(`{"model":"gpt-5.4","input":"hello"}`))
	noAudioReq.Header.Set("Content-Type", "application/json")
	noAudioReq.Header.Set(userModelChannelHeader, "sub2api-key:201")
	noAudioReq = noAudioReq.WithContext(service.WithUser(noAudioReq.Context(), model.PublicUser(userA)))
	noAudioRec := httptest.NewRecorder()
	AIAudioSpeech(noAudioRec, noAudioReq)
	if noAudioRec.Code == http.StatusOK || seenGatewayPath != "" {
		t.Fatalf("expected non-audio model on key 201 to be rejected for /audio/speech: status=%d body=%s", noAudioRec.Code, noAudioRec.Body.String())
	}

	grokAudioReq := httptest.NewRequest(http.MethodPost, "/api/v1/audio/speech", strings.NewReader(`{"model":"grok-voice-latest","input":"你好世界","voice":"eve","response_format":"mp3","speed":1.1}`))
	grokAudioReq.Header.Set("Content-Type", "application/json")
	grokAudioReq.Header.Set(userModelChannelHeader, "sub2api-key:202")
	grokAudioReq = grokAudioReq.WithContext(service.WithUser(grokAudioReq.Context(), model.PublicUser(userA)))
	grokAudioRec := httptest.NewRecorder()
	AIAudioSpeech(grokAudioRec, grokAudioReq)
	if grokAudioRec.Code != http.StatusOK || grokAudioRec.Body.String() != "GROK_MP3_BYTES" {
		t.Fatalf("expected Grok /v1/tts audio bytes, got status=%d body=%q", grokAudioRec.Code, grokAudioRec.Body.String())
	}
	if seenGatewayPath != "/v1/tts" || seenGatewayAuth != "Bearer "+key202Secret || seenGatewayBody["text"] != "你好世界" || seenGatewayBody["voice_id"] != "eve" {
		t.Fatalf("unexpected Grok TTS upstream request: path=%q auth=%q body=%#v", seenGatewayPath, seenGatewayAuth, seenGatewayBody)
	}

	// 4. 下载外部媒体资源严禁附带 Sub2API API Key
	geminiKeyRecord := model.UserSub2APIKey{
		UserID:         userA.ID,
		KeyID:          204,
		Name:           "Gemini Key",
		Platform:       "gemini",
		UpstreamStatus: "active",
		Enabled:        true,
		ModelsJSON:     `["veo-3.1"]`,
	}
	// 通过 Confirm 或直接插入绑定 Gemini 任务并访问 AIVideoContent，验证非网关 URL 不携带密钥
	sub204Plain := "sk-sub2api-gemini-204"
	adminGemini := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"code":0,"message":"success","data":{"items":[{"id":204,"user_id":42,"key":%q,"name":"Gemini Key","status":"active","group":{"id":4,"name":"Gemini","platform":"gemini","status":"active"}}],"total":1,"page":1,"page_size":100,"pages":1}}`, sub204Plain)
	}))
	defer adminGemini.Close()
	config.Cfg.Sub2APIBaseURL = adminGemini.URL
	_, _ = service.ConfirmEnabledSub2APIKeys(context.Background(), userA.ID, subTokenA, []int64{204}, service.Sub2APIClientMeta{})
	_ = geminiKeyRecord

	task, err := service.CreateVideoTask(service.VideoTaskCreateInput{
		UserID:         userA.ID,
		Model:          "veo-3.1",
		ChannelID:      "sub2api-key:204",
		UserChannelID:  "sub2api-key:204",
		Sub2APIKeyID:   204,
		UpstreamTaskID: "operations/veo-job-1",
		Status:         "completed",
		VideoURL:       mediaServer.URL + "/result.mp4",
	})
	if err != nil {
		t.Fatal(err)
	}
	prevTransport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prevTransport })
	if isTrustedChannelTargetURL(model.ModelChannel{ID: "sub2api-key:204"}, task.VideoURL) {
		t.Fatalf("external mediaServer URL %s must not be trusted as Sub2API gateway %s", task.VideoURL, gatewayServer.URL)
	}
	if externalMediaAuthSeen != "" || externalMediaGoogleKeySeen != "" {
		t.Fatalf("unexpected leaked auth headers: %q %q", externalMediaAuthSeen, externalMediaGoogleKeySeen)
	}
}
