package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

func TestSub2APIKeysAndDefaultsFlow(t *testing.T) {
	const marker = "SUB2API_KEYS_FLOW_TEST_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSub2APIKeysAndDefaultsFlow$", "-test.timeout=30s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated sub2api keys flow failed: %v\n%s", err, output)
		}
		return
	}

	const (
		secretKey101 = "sk-secret-openai-101"
		secretKey102 = "sk-secret-grok-102"
		secretKey103 = "sk-secret-never-103"
	)

	var (
		mu             sync.Mutex
		zeroMode       bool
		revokeKey101   bool
		failKey102Sync bool
		dropImageModel bool
		seenKeysUA     string
		seenKeysXFF    string
		blockSlowSync  chan struct{}
		slowSyncHit    chan struct{}
		blockSlowList  chan struct{}
		slowListHit    chan struct{}
	)

	adminServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/keys" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		seenKeysUA = r.Header.Get("User-Agent")
		seenKeysXFF = r.Header.Get("X-Forwarded-For")
		isZero := zeroMode
		revoked101 := revokeKey101
		blockListCh := blockSlowList
		hitListCh := slowListHit
		mu.Unlock()

		if blockListCh != nil {
			if hitListCh != nil {
				select {
				case hitListCh <- struct{}{}:
				default:
				}
			}
			<-blockListCh
		}

		w.Header().Set("Content-Type", "application/json")
		if isZero {
			_, _ = w.Write([]byte(`{"code":0,"message":"success","data":{"items":[],"total":0,"page":1,"page_size":100,"pages":0}}`))
			return
		}
		page := r.URL.Query().Get("page")
		if page == "1" {
			items := []string{}
			if !revoked101 {
				items = append(items, fmt.Sprintf(`{"id":101,"user_id":42,"key":%q,"name":"主用 OpenAI","status":"active","group":{"id":1,"name":"OpenAI Pro","platform":"openai","status":"active"}}`, secretKey101))
			}
			items = append(items, fmt.Sprintf(`{"id":102,"user_id":42,"key":%q,"name":"Grok 多模态","status":"active","group":{"id":2,"name":"Grok Group","platform":"grok","status":"active"}}`, secretKey102))
			_, _ = fmt.Fprintf(w, `{"code":0,"message":"success","data":{"items":[%s],"total":3,"page":1,"page_size":2,"pages":2}}`, strings.Join(items, ","))
			return
		}
		_, _ = fmt.Fprintf(w, `{"code":0,"message":"success","data":{"items":[{"id":103,"user_id":42,"key":%q,"name":"备用 Key","status":"active","group":{"id":3,"name":"Backup","platform":"openai","status":"active"}}],"total":3,"page":2,"page_size":2,"pages":2}}`, secretKey103)
	}))
	defer adminServer.Close()

	gatewayServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		mu.Lock()
		blockCh := blockSlowSync
		hitCh := slowSyncHit
		fail102 := failKey102Sync
		dropImg := dropImageModel
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch auth {
		case "Bearer " + secretKey101:
			if blockCh != nil {
				if hitCh != nil {
					select {
					case hitCh <- struct{}{}:
					default:
					}
				}
				<-blockCh
			}
			if dropImg {
				_, _ = w.Write([]byte(`{"data":[{"id":"gpt-5.4"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-image-2"},{"id":"gpt-5.4"},{"id":"gpt-4o-mini-tts"}]}`))
		case "Bearer " + secretKey102:
			if fail102 {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte(`{"error":{"message":"upstream busy"}}`))
				return
			}
			// 与 101 含同名模型 gpt-image-2，且包含 Grok TTS 模型
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-image-2"},{"id":"grok-imagine-video"},{"id":"grok-voice-latest"}]}`))
		case "Bearer " + secretKey103:
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"message":"never synced"}}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer gatewayServer.Close()

	credKey := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	prevCfg := config.Cfg
	cfg := config.Config{
		Port:                  "8080",
		BasePath:              "/studio",
		Sub2APIBaseURL:        adminServer.URL,
		Sub2APIGatewayBaseURL: gatewayServer.URL,
		Sub2APICredentialKey:  credKey,
		JWTSecret:             "test-secret",
		JWTExpireHours:        24,
		StorageDriver:         "sqlite",
		DatabaseDSN:           ":memory:",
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

	const userA = "sub2api:42"
	const userB = "sub2api:99"
	subTokenA := buildTestSub2APIJWT(t, time.Now().Add(time.Hour).Unix())
	meta := Sub2APIClientMeta{UserAgent: "CanvasTest/1.0", ForwardedFor: "198.51.100.7", RealIP: "198.51.100.7"}

	// 1. 零 Key 场景
	mu.Lock()
	zeroMode = true
	mu.Unlock()
	zeroPayload, err := SyncSub2APIKeys(context.Background(), userA, subTokenA, meta)
	if err != nil {
		t.Fatalf("zero keys sync failed: %v", err)
	}
	if len(zeroPayload.Keys) != 0 || zeroPayload.UpstreamTotal != 0 {
		t.Fatalf("expected 0 keys, got %+v", zeroPayload)
	}
	if seenKeysUA != "CanvasTest/1.0" || seenKeysXFF != "198.51.100.7" {
		t.Fatalf("headers not forwarded to /api/v1/keys: ua=%q xff=%q", seenKeysUA, seenKeysXFF)
	}

	// 2. 多页拉取 & 响应不含任何 Key 明文
	mu.Lock()
	zeroMode = false
	mu.Unlock()
	listPayload, err := SyncSub2APIKeys(context.Background(), userA, subTokenA, meta)
	if err != nil {
		t.Fatalf("paginated sync failed: %v", err)
	}
	if len(listPayload.Keys) != 3 {
		t.Fatalf("expected 3 paginated keys, got %d", len(listPayload.Keys))
	}
	serialized, _ := json.Marshal(listPayload)
	for _, secret := range []string{secretKey101, secretKey102, secretKey103} {
		if strings.Contains(string(serialized), secret) {
			t.Fatalf("plaintext secret %q leaked in payload: %s", secret, serialized)
		}
	}

	// 3. 确认启用 101、102、103（其中 103 首次拉取失败，不提供模型；101/102 成功且同名模型跨 Key 独立）
	enabledPayload, err := ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{101, 102, 103}, meta)
	if err != nil {
		t.Fatalf("ConfirmEnabledSub2APIKeys failed: %v", err)
	}
	byID := map[int64]model.Sub2APIKeyView{}
	for _, k := range enabledPayload.Keys {
		byID[k.ID] = k
	}
	if !slices.Contains(byID[101].Models, "gpt-image-2") || !slices.Contains(byID[102].Models, "gpt-image-2") {
		t.Fatalf("expected both keys 101 and 102 to retain independent same-name model gpt-image-2")
	}
	if !slices.Equal(byID[101].ImageModels, []string{"gpt-image-2"}) || !slices.Equal(byID[102].ImageModels, []string{"gpt-image-2"}) {
		t.Fatalf("expected only image models in image choices: %+v", byID)
	}
	if len(byID[103].Models) != 0 || byID[103].SyncError == "" || byID[103].SyncStale {
		t.Fatalf("expected never-synced failing key 103 to expose 0 models and SyncStale=false: %+v", byID[103])
	}
	// 验证 AAD 绑定 userID:keyID，跨用户无法解密密文
	rec101, found, err := repository.GetUserSub2APIKey(userA, 101)
	if err != nil || !found || strings.Contains(rec101.Ciphertext, secretKey101) {
		t.Fatalf("ciphertext invalid or contains plaintext: %+v", rec101)
	}
	if _, err := decryptSub2APIKey(userB, 101, rec101.Ciphertext); err == nil {
		t.Fatal("expected cross-user AAD decryption to fail")
	}

	// 4. 旧默认仍在数据库中，但只读取与保存生图默认；不使用旧设置回退。
	const oldVideo = `{"keyId":102,"model":"grok-imagine-video"}`
	const oldText = `{"keyId":101,"model":"gpt-5.4"}`
	const oldAudio = `{"keyId":101,"model":"gpt-4o-mini-tts"}`
	if err := db.Model(&model.UserSub2APIState{}).Where("user_id = ?", userA).Update("defaults_json", `{"video":`+oldVideo+`,"text":`+oldText+`,"audio":`+oldAudio+`}`).Error; err != nil {
		t.Fatal(err)
	}
	readDefaults, err := GetSub2APIConfigState(userA)
	if err != nil || readDefaults.Defaults.Image != (model.Sub2APIDefaultItem{}) {
		t.Fatalf("expected legacy defaults to leave image unset: %+v, err=%v", readDefaults.Defaults, err)
	}
	defaultJSON, err := json.Marshal(readDefaults.Defaults)
	if err != nil || string(defaultJSON) != `{"image":{"keyId":0,"model":""}}` {
		t.Fatalf("expected an image-only default response, got %s, err=%v", defaultJSON, err)
	}
	savedDefaults, err := SaveSub2APIDefaults(userA, model.Sub2APIDefaults{
		Image: model.Sub2APIDefaultItem{KeyID: 101, Model: "gpt-image-2"},
	})
	if err != nil {
		t.Fatalf("SaveSub2APIDefaults failed: %v", err)
	}
	if savedDefaults.Defaults.Image != (model.Sub2APIDefaultItem{KeyID: 101, Model: "gpt-image-2"}) {
		t.Fatalf("unexpected saved defaults: %+v", savedDefaults.Defaults)
	}
	// 跨用户 userB 尝试引用 userA 的 keyId=101 必须被拒绝
	if _, err := SaveSub2APIDefaults(userB, model.Sub2APIDefaults{
		Image: model.Sub2APIDefaultItem{KeyID: 101, Model: "gpt-image-2"},
	}); err == nil {
		t.Fatal("expected cross-user keyId default save to fail")
	}
	for _, item := range []model.Sub2APIDefaultItem{
		{KeyID: 102},
		{KeyID: 102, Model: "grok-imagine-video"},
		{KeyID: 101, Model: "gpt-5.4"},
		{KeyID: 101, Model: "gpt-4o-mini-tts"},
		{KeyID: 101, Model: "gpt-image-unknown"},
	} {
		if _, err := SaveSub2APIDefaults(userA, model.Sub2APIDefaults{Image: item}); err == nil {
			t.Fatalf("expected invalid image default to be rejected: %+v", item)
		}
	}
	switchedImage := model.Sub2APIDefaultItem{KeyID: 102, Model: "gpt-image-2"}
	switchedDefaults, err := SaveSub2APIDefaults(userA, model.Sub2APIDefaults{Image: switchedImage})
	if err != nil || switchedDefaults.Defaults.Image != switchedImage {
		t.Fatalf("expected switching Key to save the same model on the selected Key: %+v, err=%v", switchedDefaults.Defaults, err)
	}
	// 5. 单把已成功过的 Key（102）刷新临时失败：保留上次成功模型并标记 SyncStale=true，且不清空依赖它的默认模型
	mu.Lock()
	failKey102Sync = true
	mu.Unlock()
	refreshed, err := RefreshEnabledSub2APIKeyModels(context.Background(), userA, subTokenA, meta)
	if err != nil {
		t.Fatalf("RefreshEnabledSub2APIKeyModels failed: %v", err)
	}
	for _, k := range refreshed.Keys {
		if k.ID == 102 {
			if !k.SyncStale || !slices.Contains(k.Models, "grok-imagine-video") {
				t.Fatalf("expected key 102 to keep historical models with SyncStale=true, got %+v", k)
			}
		}
	}
	if refreshed.Defaults.Image != switchedImage {
		t.Fatalf("transient sync failure should not invalidate default image model: %+v", refreshed.Defaults.Image)
	}
	mu.Lock()
	failKey102Sync = false
	mu.Unlock()

	// 6. 并发乱序返回防护：旧同步卡在网关请求期间，新确认仅启用 [102] 先完成，旧同步随后返回不得覆盖新结果
	blockCh := make(chan struct{})
	hitCh := make(chan struct{}, 1)
	mu.Lock()
	blockSlowSync = blockCh
	slowSyncHit = hitCh
	mu.Unlock()

	slowDone := make(chan model.Sub2APIKeysPayload, 1)
	go func() {
		res, _ := ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{101, 102}, meta)
		slowDone <- res
	}()
	<-hitCh

	mu.Lock()
	blockSlowSync = nil
	slowSyncHit = nil
	mu.Unlock()

	newerPayload, err := ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{102}, meta)
	if err != nil {
		t.Fatalf("newer confirm failed: %v", err)
	}
	close(blockCh)
	staleResult := <-slowDone
	if !staleResult.StaleIgnored {
		t.Fatalf("expected slow concurrent sync to be marked StaleIgnored, got %+v", staleResult)
	}
	latestState, err := GetSub2APIConfigState(userA)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range latestState.Keys {
		if k.ID == 101 && k.Enabled {
			t.Fatalf("stale sync overwrote newer confirmation: key 101 became enabled again (rev=%d vs newer=%d)", latestState.SyncRevision, newerPayload.SyncRevision)
		}
	}

	// 6b. 列表阶段并发乱序防护：旧 Confirm 卡在 /api/v1/keys 期间，新 Confirm 仅启用 [102] 先完成，旧请求恢复后不得递增并覆盖新结果
	blockListCh := make(chan struct{})
	hitListCh := make(chan struct{}, 1)
	mu.Lock()
	blockSlowList = blockListCh
	slowListHit = hitListCh
	mu.Unlock()

	slowListConfirmDone := make(chan model.Sub2APIKeysPayload, 1)
	go func() {
		res, _ := ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{101, 102}, meta)
		slowListConfirmDone <- res
	}()
	<-hitListCh

	mu.Lock()
	blockSlowList = nil
	slowListHit = nil
	mu.Unlock()

	newerListConfirm, err := ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{102}, meta)
	if err != nil {
		t.Fatalf("newer confirm while list blocked failed: %v", err)
	}
	close(blockListCh)
	staleListConfirm := <-slowListConfirmDone
	if !staleListConfirm.StaleIgnored {
		t.Fatalf("expected Confirm stalled at /api/v1/keys to be marked StaleIgnored, got %+v", staleListConfirm)
	}
	stateAfterListRace, err := GetSub2APIConfigState(userA)
	if err != nil {
		t.Fatal(err)
	}
	if stateAfterListRace.SyncRevision != newerListConfirm.SyncRevision {
		t.Fatalf("expected stale list Confirm not to advance SyncRevision: got %d want %d", stateAfterListRace.SyncRevision, newerListConfirm.SyncRevision)
	}
	for _, k := range stateAfterListRace.Keys {
		if k.ID == 101 && k.Enabled {
			t.Fatalf("stale Confirm stalled at /api/v1/keys overwrote newer selection")
		}
	}

	// 6c. SyncSub2APIKeys 卡在 /api/v1/keys 时拿到旧快照（如 101 尚未恢复前记录被撤销），新 Sync/Confirm 先完成后旧 Sync 恢复不得删掉 101
	blockSyncListCh := make(chan struct{})
	hitSyncListCh := make(chan struct{}, 1)
	mu.Lock()
	revokeKey101 = true
	blockSlowList = blockSyncListCh
	slowListHit = hitSyncListCh
	mu.Unlock()

	slowSyncDone := make(chan model.Sub2APIKeysPayload, 1)
	go func() {
		res, _ := SyncSub2APIKeys(context.Background(), userA, subTokenA, meta)
		slowSyncDone <- res
	}()
	<-hitSyncListCh

	mu.Lock()
	revokeKey101 = false
	blockSlowList = nil
	slowListHit = nil
	mu.Unlock()

	if _, err := ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{101, 102}, meta); err != nil {
		t.Fatalf("confirm while old SyncSub2APIKeys stalled failed: %v", err)
	}
	close(blockSyncListCh)
	staleSyncRes := <-slowSyncDone
	if !staleSyncRes.StaleIgnored {
		t.Fatalf("expected old SyncSub2APIKeys stalled at /api/v1/keys to be marked StaleIgnored, got %+v", staleSyncRes)
	}
	if _, found, _ := repository.GetUserSub2APIKey(userA, 101); !found {
		t.Fatal("stale SyncSub2APIKeys deleted key 101 from newer snapshot")
	}

	// 7. 刷新成功但原默认模型已下线 + 上游撤销/删除 Key 自动清理密文并置为待重选
	_, err = ConfirmEnabledSub2APIKeys(context.Background(), userA, subTokenA, []int64{101, 102}, meta)
	if err != nil {
		t.Fatal(err)
	}
	_, err = SaveSub2APIDefaults(userA, model.Sub2APIDefaults{
		Image: model.Sub2APIDefaultItem{KeyID: 101, Model: "gpt-image-2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	dropImageModel = true
	mu.Unlock()
	afterModelDrop, err := RefreshEnabledSub2APIKeyModels(context.Background(), userA, subTokenA, meta)
	if err != nil {
		t.Fatal(err)
	}
	if afterModelDrop.Defaults.Image.Model != "" || !afterModelDrop.Defaults.Image.ReselectRequired {
		t.Fatalf("expected removed default model to trigger ReselectRequired, got %+v", afterModelDrop.Defaults.Image)
	}
	// 恢复生图默认值，单独检查撤销 Key 的重选状态。
	mu.Lock()
	dropImageModel = false
	mu.Unlock()
	if _, err := RefreshEnabledSub2APIKeyModels(context.Background(), userA, subTokenA, meta); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveSub2APIDefaults(userA, savedDefaults.Defaults); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	revokeKey101 = true
	mu.Unlock()
	afterRevoke, err := SyncSub2APIKeys(context.Background(), userA, subTokenA, meta)
	if err != nil {
		t.Fatal(err)
	}
	if _, found, _ := repository.GetUserSub2APIKey(userA, 101); found {
		t.Fatal("expected upstream-deleted key 101 record and ciphertext to be purged")
	}
	if afterRevoke.Defaults.Image.KeyID != 0 || afterRevoke.Defaults.Image.Model != "" || !afterRevoke.Defaults.Image.ReselectRequired {
		t.Fatalf("expected revoked key default to be cleared and marked ReselectRequired: %+v", afterRevoke.Defaults.Image)
	}
	var persisted model.UserSub2APIState
	if err := db.Where("user_id = ?", userA).First(&persisted).Error; err != nil {
		t.Fatal(err)
	}
	var storedDefaults map[string]json.RawMessage
	if err := json.Unmarshal([]byte(persisted.DefaultsJSON), &storedDefaults); err != nil {
		t.Fatal(err)
	}
	if string(storedDefaults["video"]) != oldVideo || string(storedDefaults["text"]) != oldText {
		t.Fatalf("image preference operations modified historical video or text defaults: %s", persisted.DefaultsJSON)
	}
}

func TestIsSub2APIImageModel(t *testing.T) {
	for _, tc := range []struct {
		model    string
		protocol string
		want     bool
	}{
		{"gpt-image-2", ModelChannelProtocolOpenAI, true},
		{"gemini-2.5-flash-image", ModelChannelProtocolGemini, true},
		{"gemini-3-pro-image-preview", ModelChannelProtocolOpenAI, true},
		{"grok-imagine-image-2-0/text-to-image", ModelChannelProtocolGrok2API, true},
		{"gemini-3-pro-preview", ModelChannelProtocolOpenAI, false},
		{"gemini-2.5-flash", ModelChannelProtocolGemini, false},
		{"grok-imagine/image-to-video", ModelChannelProtocolGrok2API, false},
		{"grok-imagine/grok-imagine-1.5-preview", ModelChannelProtocolGrok2API, false},
		{"gpt-4o-mini-tts", ModelChannelProtocolOpenAI, false},
	} {
		if got := IsSub2APIImageModel(tc.model, tc.protocol); got != tc.want {
			t.Errorf("IsSub2APIImageModel(%q, %q) = %t, want %t", tc.model, tc.protocol, got, tc.want)
		}
	}
}
