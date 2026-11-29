package handler

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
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

func TestModelProtocolChannelFlow(t *testing.T) {
	// The repository singleton is private: a child isolates its sync.Once and DB.
	const marker = "MODEL_PROTOCOL_CHANNEL_FLOW_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestModelProtocolChannelFlow$", "-test.timeout=40s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated channel flow: %v\n%s", err, output)
		}
		t.Log(string(output))
		return
	}
	previousConfig := config.Cfg
	cfg := config.Config{StorageDriver: "sqlite", DatabaseDSN: ":memory:", AILogDir: t.TempDir(), Sub2APIBaseURL: "https://sub2api.invalid", Port: "8080", BasePath: "/studio", Sub2APIGatewayBaseURL: "https://upstream.invalid", Sub2APICredentialKey: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", JWTSecret: "test-secret", JWTExpireHours: 24}
	if err := config.Validate(&cfg); err != nil {
		t.Fatal(err)
	}
	config.Cfg = cfg
	blockProtocolNetwork(t)
	t.Cleanup(func() { config.Cfg = previousConfig })
	db, err := repository.DB()
	if err != nil {
		t.Fatal(err)
	}
	connection, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	connection.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = connection.Close() })

	user := model.User{ID: "channel-flow-user", Username: "channel-flow-user", Role: model.UserRoleAdmin, Status: model.UserStatusActive}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	// Representative channel contracts; model variants and precedence have separate fixtures.
	tests := []struct {
		name, protocol, modelName, endpoint, body, path, wantBody, payload, pollPath, pollPayload, wantResponse, message string
	}{
		{name: "Gemini image nonstream", protocol: "gemini", modelName: "gemini-2.5-flash-image", endpoint: "/chat/completions", body: `{"model":"gemini-2.5-flash-image","stream":false,"contents":[],"generationConfig":{"responseModalities":["TEXT","IMAGE"]}}`, path: "/v1beta/models/gemini-2.5-flash-image:generateContent", wantBody: `{"contents":[],"generationConfig":{"responseModalities":["TEXT","IMAGE"]}}`, payload: `{"candidates":[]}`},
		{name: "Gemini image stream", protocol: "gemini", modelName: "gemini-2.5-flash-image", endpoint: "/chat/completions", body: `{"model":"gemini-2.5-flash-image","stream":true,"contents":[]}`, path: "/v1beta/models/gemini-2.5-flash-image:streamGenerateContent?alt=sse", wantBody: `{"contents":[]}`, payload: `{"candidates":[]}`},
		{name: "Grok video create", protocol: "grok2api", modelName: "grok-imagine-video", endpoint: "/videos", body: `{"model":"grok-imagine-video","prompt":"scene"}`, path: "/v1/videos/generations", payload: `{"id":"upstream-job","status":"processing"}`},
		{name: "CogVideoX3 create", modelName: "cogvideox-3", endpoint: "/videos", body: `{"model":"cogvideox-3","prompt":"scene"}`, path: "/v1/videos/generations", payload: `{"id":"upstream-job","status":"processing"}`},
		{name: "Gemini video error response", protocol: "gemini", modelName: "veo", endpoint: "/videos", body: `{"model":"veo","contents":[]}`, path: "/v1beta/models/veo:predictLongRunning", wantBody: `{"contents":[]}`, payload: `{"name":"operations/job"}`, message: `{"message":""}`},
		{name: "OpenAI chat image modalities", protocol: "openai", modelName: "future-model", endpoint: "/chat/completions", body: `{"model":"future-model","messages":[],"modalities":["image","text"]}`, path: "/v1/chat/completions", payload: `{"choices":[]}`},
		{name: "OpenAI responses image tool", protocol: "openai", modelName: "future-model", endpoint: "/responses", body: `{"model":"future-model","input":[],"tools":[{"type":"image_generation","action":"edit"}],"tool_choice":"required"}`, path: "/v1/responses", payload: `{"output":[]}`},
		{name: "OpenAI responses image model", protocol: "openai", modelName: "gpt-image-2", endpoint: "/responses", body: `{"model":"gpt-image-2","input":"scene"}`, path: "/v1/responses", payload: `{"output":[]}`},
		{name: "OpenAI dedicated image generation", protocol: "openai", modelName: "future-model", endpoint: "/images/generations", body: `{"model":"future-model","prompt":"scene"}`, path: "/v1/images/generations", payload: `{"data":[]}`},
		{name: "OpenAI dedicated image editing", protocol: "openai", modelName: "future-model", endpoint: "/images/edits", body: `{"model":"future-model","prompt":"edit"}`, path: "/v1/images/edits", payload: `{"data":[]}`},
		{name: "Gemini dedicated image editing", protocol: "gemini", modelName: "custom-gemini-alias", endpoint: "/images/edits", body: `{"model":"custom-gemini-alias","contents":[],"generationConfig":{"responseModalities":["TEXT","IMAGE"]}}`, path: "/v1beta/models/custom-gemini-alias:generateContent", wantBody: `{"contents":[],"generationConfig":{"responseModalities":["TEXT","IMAGE"]}}`, payload: `{"candidates":[]}`},
		{name: "OpenAI video", protocol: "openai", endpoint: "/videos", body: `{"model":"future-model","prompt":"scene"}`, path: "/v1/videos", payload: `{"id":"upstream-job","status":"processing"}`},
	}
	platforms := map[string]string{"openai": "openai", "gemini": "gemini", "grok2api": "grok"}
	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.protocol = firstNonEmpty(test.protocol, "openai")
			test.modelName = firstNonEmpty(test.modelName, "future-model")
			test.body = firstNonEmpty(test.body, `{"model":"future-model"}`)
			test.wantBody = firstNonEmpty(test.wantBody, test.body)
			keyID := int64(index + 1)
			channel := model.ModelChannel{ID: service.FormatSub2APIKeyChannelID(keyID), BaseURL: "https://upstream.invalid"}
			key, localID := "remote-key", channel.ID
			record := model.UserSub2APIKey{UserID: user.ID, KeyID: keyID, Name: "fixture", Platform: platforms[test.protocol], UpstreamStatus: "active", Enabled: true, ModelsJSON: `["` + test.modelName + `"]`, Ciphertext: sealFixtureKey(t, user.ID, keyID, key)}
			if err := db.Save(&record).Error; err != nil {
				t.Fatal(err)
			}
			calls, closed, wantCalls := 0, 0, 1
			if test.pollPath != "" {
				wantCalls = 2
			}
			protocolMockHTTP(t, func(request *http.Request) (*http.Response, error) {
				calls++
				path, method, payload := test.path, http.MethodPost, test.payload
				if calls == 2 {
					path, method, payload = test.pollPath, http.MethodGet, test.pollPayload
				}
				auth, google := "Bearer "+key, ""
				if test.protocol == "gemini" {
					auth, google = "", key
				}
				if calls > wantCalls || request.Method != method || request.URL.String() != channel.BaseURL+path || request.Header.Get("Authorization") != auth || request.Header.Get("x-goog-api-key") != google {
					t.Fatalf("unexpected request %d: %s %s %v", calls, request.Method, request.URL, request.Header)
				}
				if method == http.MethodPost {
					body, err := io.ReadAll(request.Body)
					if err != nil || request.Header.Get("Content-Type") != "application/json" {
						t.Fatalf("request body: %s, %v", body, err)
					}
					assertProtocolJSONValue(t, json.RawMessage(body), test.wantBody)
				}
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: &protocolResponseBody{Reader: strings.NewReader(payload), closed: &closed}}, nil
			})
			taskID := "client_video_task_" + test.name
			request := httptest.NewRequest(http.MethodPost, test.endpoint, strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set(sub2APIKeyIDHeader, channel.ID)
			request.Header.Set("X-Client-Video-Task-ID", taskID)
			request = request.WithContext(service.WithUser(request.Context(), model.PublicUser(user)))
			writer := httptest.NewRecorder()
			switch test.endpoint {
			case "/chat/completions":
				AIChatCompletions(writer, request)
			case "/responses":
				AIResponses(writer, request)
			case "/images/generations":
				AIImagesGenerations(writer, request)
			case "/images/edits":
				AIImagesEdits(writer, request)
			case "/videos":
				proxyAIVideoTaskRequest(writer, request)
			default:
				t.Fatalf("unhandled fixture endpoint: %s", test.endpoint)
			}
			if writer.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", writer.Code, writer.Body)
			}
			switch {
			case test.message != "":
				var result response
				if json.Unmarshal(writer.Body.Bytes(), &result) != nil || result.Code != 1 || result.Msg != test.message {
					t.Fatalf("error response: %s", writer.Body)
				}
			case test.endpoint == "/videos":
				envelope := protocolRecord(t, protocolJSON(t, writer.Body.String()))
				data := protocolRecord(t, envelope["data"])
				if envelope["code"] != float64(0) || data["id"] != taskID || data["task_id"] != "upstream-job" || data["model"] != test.modelName || data["channelId"] != channel.ID || data["userChannelId"] != localID || data["status"] != "processing" {
					t.Fatalf("video response: %s", writer.Body)
				}
				if test.pollPath != "" {
					task, found, err := repository.GetVideoTask(taskID)
					if err != nil || !found {
						t.Fatalf("task unavailable for poll: %v", err)
					}
					update, err := pollVideoTaskFromUpstream(context.Background(), task)
					if err != nil || update.Status != "completed" || update.VideoURL != "https://media.invalid/video" {
						t.Fatalf("poll response: %#v, %v", update, err)
					}
				}
			default:
				body := protocolJSON(t, writer.Body.String())
				if strings.HasPrefix(test.endpoint, "/images/") {
					delete(protocolRecord(t, body), "created")
				}
				assertProtocolJSONValue(t, body, firstNonEmpty(test.wantResponse, test.payload))
			}
			if calls != wantCalls || closed != calls {
				t.Fatalf("requests/closed=%d/%d, want=%d", calls, closed, wantCalls)
			}
		})
	}

	t.Run("standalone text is not forwarded or persisted", func(t *testing.T) {
		const keyID = 50
		record := model.UserSub2APIKey{UserID: user.ID, KeyID: keyID, Name: "fixture", Platform: "openai", UpstreamStatus: "active", Enabled: true, ModelsJSON: `["future-model","gpt-image-2","gemini-2.5-flash"]`, Ciphertext: sealFixtureKey(t, user.ID, keyID, "remote-key")}
		if err := db.Save(&record).Error; err != nil {
			t.Fatal(err)
		}
		geminiKey := record
		geminiKey.KeyID++
		geminiKey.Platform = "gemini"
		geminiKey.Ciphertext = sealFixtureKey(t, user.ID, geminiKey.KeyID, "remote-key")
		if err := db.Create(&geminiKey).Error; err != nil {
			t.Fatal(err)
		}
		blockProtocolNetwork(t)
		for _, test := range []struct {
			name, endpoint, body string
			handle               http.HandlerFunc
			keyID                int64
		}{
			{"chat with input image", "/chat/completions", `{"model":"future-model","messages":[{"role":"user","content":[{"type":"image_url","image_url":{"url":"https://media.invalid/input.png"}}]}]}`, AIChatCompletions, keyID},
			{"Gemini text", "/chat/completions", `{"model":"gemini-2.5-flash","contents":[],"generationConfig":{"responseModalities":["TEXT"]}}`, AIChatCompletions, geminiKey.KeyID},
			{"Gemini text via image path", "/images/generations", `{"model":"gemini-2.5-flash","contents":[],"generationConfig":{"responseModalities":["TEXT"]}}`, AIImagesGenerations, geminiKey.KeyID},
			{"image model requesting only text", "/chat/completions", `{"model":"gpt-image-2","messages":[],"modalities":["text"]}`, AIChatCompletions, keyID},
			{"wrong image modality dialect", "/chat/completions", `{"model":"future-model","messages":[],"generationConfig":{"responseModalities":["IMAGE"]}}`, AIChatCompletions, keyID},
			{"Responses text", "/responses", `{"model":"future-model","input":"Write a caption"}`, AIResponses, keyID},
			{"Responses disables image tool", "/responses", `{"model":"future-model","input":"Write a caption","tools":[{"type":"image_generation"}],"tool_choice":"none"}`, AIResponses, keyID},
		} {
			t.Run(test.name, func(t *testing.T) {
				assertForbidden := func(handle http.HandlerFunc, endpoint, body string) {
					t.Helper()
					req := httptest.NewRequest(http.MethodPost, "/api/v1"+endpoint, strings.NewReader(body))
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set(sub2APIKeyIDHeader, service.FormatSub2APIKeyChannelID(test.keyID))
					req = req.WithContext(service.WithUser(req.Context(), model.PublicUser(user)))
					rec := httptest.NewRecorder()
					handle(rec, req)
					if rec.Code != http.StatusForbidden {
						t.Fatalf("POST %s returned %d: %s", endpoint, rec.Code, rec.Body)
					}
					assertProtocolJSONValue(t, protocolJSON(t, rec.Body.String()), `{"code":1,"data":null,"msg":"独立 AI 文本生成已暂停"}`)
				}
				assertForbidden(test.handle, test.endpoint, test.body)
				assertForbidden(CreateCanvasImageTask, "/canvas/image-tasks", fmt.Sprintf(`{"endpoint":%q,"request":%s}`, test.endpoint, test.body))
			})
		}
		var count int64
		if err := db.Model(&model.CanvasImageTask{}).Where("user_id = ?", user.ID).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("standalone text created %d canvas image tasks: %v", count, err)
		}
	})
}

func sealFixtureKey(t *testing.T, userID string, keyID int64, plaintext string) string {
	t.Helper()
	block, err := aes.NewCipher(config.Cfg.CredentialKeyBytes)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		t.Fatal(err)
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), []byte(fmt.Sprintf("%s:%d", userID, keyID)))
	return base64.RawStdEncoding.EncodeToString(sealed)
}
