package router

import (
	"context"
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

	"github.com/golang-jwt/jwt/v5"
	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
	"github.com/tigerowo/infinite-canvas/service"
)

func TestAdminVersionCheck(t *testing.T) {
	const child = "CANVAS_VERSION_CHECK_TEST_CHILD"
	if os.Getenv(child) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestAdminVersionCheck$")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated version check: %v\n%s", err, out)
		}
		return
	}

	config.Cfg = config.Config{StorageDriver: "sqlite", DatabaseDSN: ":memory:", JWTSecret: "version-check-test"}
	tokens := map[model.UserRole]string{}
	for _, role := range []model.UserRole{model.UserRoleUser, model.UserRoleAdmin} {
		id := string(role)
		if _, err := repository.SaveUser(model.User{ID: id, Username: id, Role: role, Status: model.UserStatusActive}); err != nil {
			t.Fatal(err)
		}
		// Claims intentionally grant admin to both sessions. AdminAuth must use the stored role.
		claims := service.TokenClaims{UserID: id, Role: model.UserRoleAdmin}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(config.Cfg.JWTSecret))
		if err != nil {
			t.Fatal(err)
		}
		tokens[role] = token
	}

	const source = "https://raw.githubusercontent.com/c4lnn/infinite-canvas/main/"
	const changelog = "# CHANGELOG\n\n## v1.2.3 - 2026-01-01\n\n+ [修复] 修复问题"
	engine := New()
	for _, tc := range []struct {
		name      string
		token     string
		changelog string
		redirect  bool
		offline   bool
		status    int
		requests  int
	}{
		{name: "anonymous", status: 401},
		{name: "ordinary user", token: tokens[model.UserRoleUser], status: 401},
		{name: "admin", token: tokens[model.UserRoleAdmin], changelog: changelog, status: 200, requests: 2},
		{name: "incomplete changelog", token: tokens[model.UserRoleAdmin], changelog: "## v1.2.2\n+ [修复] 旧版本", status: 502, requests: 2},
		{name: "redirect refused", token: tokens[model.UserRoleAdmin], redirect: true, status: 502, requests: 1},
		{name: "offline", token: tokens[model.UserRoleAdmin], offline: true, status: 502, requests: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			previous := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = previous })
			http.DefaultTransport = versionCheckTransport(func(req *http.Request) (*http.Response, error) {
				requests++
				wantURL := source + "VERSION"
				if requests == 2 {
					wantURL = source + "CHANGELOG.md"
				}
				if req.Method != http.MethodGet || req.URL.String() != wantURL || req.Header.Get("Authorization") != "" {
					t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL)
				}
				if _, ok := req.Context().Deadline(); !ok {
					t.Error("upstream request has no deadline")
				}
				if tc.offline {
					return nil, fmt.Errorf("upstream unavailable")
				}
				response := &http.Response{StatusCode: 200, Header: make(http.Header)}
				body := " v1.2.3\n"
				if requests == 2 {
					body = tc.changelog
				}
				if tc.redirect {
					response.StatusCode = 302
					response.Header.Set("Location", "https://redirect.invalid/")
				}
				response.Body = io.NopCloser(strings.NewReader(body))
				return response, nil
			})
			req := httptest.NewRequest(http.MethodGet, "/api/admin/version-check?url=https://ignored.invalid/", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			result := httptest.NewRecorder()
			engine.ServeHTTP(result, req)
			if result.Code != tc.status || requests != tc.requests {
				t.Fatalf("HTTP %d, requests %d, body %s; want HTTP %d and %d requests", result.Code, requests, result.Body, tc.status, tc.requests)
			}
			if tc.status == 200 {
				var payload struct {
					Code int
					Data service.AppRelease
				}
				if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil || payload.Code != 0 || payload.Data.Version != "v1.2.3" || payload.Data.Changelog != changelog {
					t.Fatalf("unexpected release: %s (%v)", result.Body, err)
				}
			}
		})
	}
}

type versionCheckTransport func(*http.Request) (*http.Response, error)

func (transport versionCheckTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return transport(r)
}
