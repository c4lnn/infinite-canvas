package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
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
)

func buildTestSub2APIJWT(t *testing.T, expUnix int64) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(map[string]any{
		"user_id": 42,
		"exp":     expUnix,
	})
	if err != nil {
		t.Fatal(err)
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	return header + "." + payload + ".test-sig"
}

func TestExchangeSub2APISessionFlow(t *testing.T) {
	const marker = "SUB2API_AUTH_FLOW_TEST_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestExchangeSub2APISessionFlow$", "-test.timeout=25s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated sub2api auth flow failed: %v\n%s", err, output)
		}
		return
	}

	var (
		upstreamStatus = http.StatusOK
		upstreamRole   = "user"
		seenAuth       string
		seenUA         string
		seenXFF        string
		seenRealIP     string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/user/profile" {
			http.NotFound(w, r)
			return
		}
		seenAuth = r.Header.Get("Authorization")
		seenUA = r.Header.Get("User-Agent")
		seenXFF = r.Header.Get("X-Forwarded-For")
		seenRealIP = r.Header.Get("X-Real-IP")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(upstreamStatus)
		if upstreamStatus != http.StatusOK {
			_, _ = w.Write([]byte(`{"code":401,"message":"unauthorized"}`))
			return
		}
		_, _ = fmt.Fprintf(w, `{"code":0,"message":"success","data":{"id":42,"email":"alice@example.com","username":"alice","role":%q,"status":"active","avatar_url":"https://example.com/a.png"}}`, upstreamRole)
	}))
	defer server.Close()

	prevCfg := config.Cfg
	config.Cfg = config.Config{
		StorageDriver:  "sqlite",
		DatabaseDSN:    ":memory:",
		JWTSecret:      "unit-test-jwt-secret",
		JWTExpireHours: 168,
		Sub2APIBaseURL: server.URL,
	}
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

	req := httptest.NewRequest(http.MethodPost, "/api/auth/sub2api", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 Sub2API-Test")
	req.Header.Set("X-Forwarded-For", "203.0.113.8, 10.0.0.2")
	meta := Sub2APIMetaFromRequest(req)

	upstreamExp := time.Now().Add(2 * time.Hour).Unix()
	subToken := buildTestSub2APIJWT(t, upstreamExp)

	// 1. 首次进入创建 sub2api:42 普通用户并透传指纹头、受上游 exp 约束
	session, err := ExchangeSub2APISession(context.Background(), subToken, meta)
	if err != nil {
		t.Fatalf("first exchange failed: %v", err)
	}
	if seenAuth != "Bearer "+subToken || seenUA != "Mozilla/5.0 Sub2API-Test" || seenXFF != "203.0.113.8, 10.0.0.2" || seenRealIP != "203.0.113.8" {
		t.Fatalf("unexpected forwarded headers: auth=%q ua=%q xff=%q realIP=%q", seenAuth, seenUA, seenXFF, seenRealIP)
	}
	if session.User.ID != "sub2api:42" || session.User.Username != "sub2api:42" || session.User.DisplayName != "alice" || session.User.Role != model.UserRoleUser {
		t.Fatalf("unexpected session user: %+v", session.User)
	}
	claims, err := ParseToken(session.Token)
	if err != nil {
		t.Fatalf("ParseToken failed: %v", err)
	}
	if claims.ExpiresAt == nil || claims.ExpiresAt.Time.Unix() != upstreamExp {
		t.Fatalf("canvas token exp = %v, want %d", claims.ExpiresAt, upstreamExp)
	}

	// 2. 上游升为 admin 时实时同步管理员权限
	upstreamRole = "admin"
	adminSession, err := ExchangeSub2APISession(context.Background(), subToken, meta)
	if err != nil {
		t.Fatalf("admin promotion exchange failed: %v", err)
	}
	if adminSession.User.Role != model.UserRoleAdmin {
		t.Fatalf("expected admin role, got %s", adminSession.User.Role)
	}

	// 3. 上游降为非 admin 角色时立即移除管理员权限
	upstreamRole = "operator"
	demotedSession, err := ExchangeSub2APISession(context.Background(), subToken, meta)
	if err != nil {
		t.Fatalf("role demotion exchange failed: %v", err)
	}
	if demotedSession.User.Role != model.UserRoleUser {
		t.Fatalf("expected demoted user role, got %s", demotedSession.User.Role)
	}
	if current, ok := CurrentAuthUser(adminSession.Token); !ok || current.Role != model.UserRoleUser {
		t.Fatalf("expected DB role demotion to take effect immediately, got ok=%v role=%s", ok, current.Role)
	}

	// 4. 上游返回 401 拒绝签发会话
	upstreamStatus = http.StatusUnauthorized
	if _, err := ExchangeSub2APISession(context.Background(), subToken, meta); err == nil {
		t.Fatal("expected upstream 401 to fail")
	} else if st, ok := err.(interface{ HTTPStatus() int }); !ok || st.HTTPStatus() != http.StatusUnauthorized {
		t.Fatalf("expected 401 status error, got %v", err)
	}
	upstreamStatus = http.StatusOK

	// 5. 本地封禁账号拒绝进入画布
	if _, err := SaveUser(model.User{ID: "sub2api:42", DisplayName: "alice", Email: "alice@example.com", Status: model.UserStatusBan}); err != nil {
		t.Fatalf("SaveUser ban failed: %v", err)
	}
	if _, err := ExchangeSub2APISession(context.Background(), subToken, meta); err == nil || !strings.Contains(err.Error(), "禁用") {
		t.Fatalf("expected banned user error, got %v", err)
	}
}
