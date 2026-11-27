package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRemovedLocalAuthRoutesReturn404(t *testing.T) {
	engine := New()
	for _, path := range []string{"/api/auth/login", "/api/auth/register", "/api/admin/login"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"username":"admin","password":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("POST %s returned %d, want 404", path, rec.Code)
		}
	}
}

func TestRemovedCreditRoutesReturn404(t *testing.T) {
	engine := New()
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/admin/users/sub2api:1/credits"},
		{http.MethodGet, "/api/admin/credit-logs"},
		{http.MethodPost, "/api/admin/credit-logs"},
		{http.MethodDelete, "/api/admin/credit-logs/credit-1"},
		{http.MethodPost, "/api/admin/settings/channel-models"},
		{http.MethodPost, "/api/admin/settings/channel-test"},
	}
	for _, tc := range cases {
		var body *strings.Reader
		if tc.method == http.MethodPost {
			body = strings.NewReader(`{}`)
		} else {
			body = strings.NewReader("")
		}
		req := httptest.NewRequest(tc.method, tc.path, body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s returned %d, want 404", tc.method, tc.path, rec.Code)
		}
	}
}

func TestRemovedWorkflowRoutesReturn404AndAutoDLRemainsRegistered(t *testing.T) {
	engine := New()
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/workflows"},
		{http.MethodPost, "/api/v1/workflows"},
		{http.MethodPost, "/api/v1/workflows/agent-draft"},
		{http.MethodDelete, "/api/v1/workflows/wf-1"},
		{http.MethodPost, "/api/v1/workflow-providers/runninghub/inspect"},
		{http.MethodPost, "/api/v1/workflow-tasks"},
		{http.MethodGet, "/api/v1/workflow-tasks/task-1"},
		{http.MethodGet, "/api/v1/comfy-bridges"},
		{http.MethodPost, "/api/v1/comfy-bridges"},
		{http.MethodPost, "/api/v1/comfy-bridges/inspect"},
		{http.MethodDelete, "/api/v1/comfy-bridges/bridge-1"},
		{http.MethodPost, "/api/admin/workflow-providers/runninghub/inspect"},
		{http.MethodGet, "/api/admin/comfy-bridges"},
		{http.MethodPost, "/api/admin/comfy-bridges"},
		{http.MethodPost, "/api/admin/comfy-bridges/inspect"},
		{http.MethodDelete, "/api/admin/comfy-bridges/bridge-1"},
		{http.MethodPost, "/api/bridge/comfy/heartbeat"},
		{http.MethodGet, "/api/bridge/comfy/poll"},
		{http.MethodPost, "/api/bridge/comfy/lease"},
		{http.MethodPost, "/api/bridge/comfy/result"},
	}
	for _, tc := range cases {
		var body *strings.Reader
		if tc.method == http.MethodPost {
			body = strings.NewReader(`{}`)
		} else {
			body = strings.NewReader("")
		}
		req := httptest.NewRequest(tc.method, tc.path, body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s returned %d, want 404", tc.method, tc.path, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/ai/autodl/workflows", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code == http.StatusNotFound {
		t.Fatal("POST /api/ai/autodl/workflows should remain registered")
	}
}
