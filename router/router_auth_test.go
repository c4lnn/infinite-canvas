package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tigerowo/infinite-canvas/service"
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

func TestRemovedAudioGenerationRoutesReturn404(t *testing.T) {
	engine := New()
	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/v1/audio/speech"},
		{http.MethodGet, "/api/v1/tts/voices"},
		{http.MethodPost, "/api/v1/canvas/audio-tasks"},
		{http.MethodGet, "/api/v1/canvas/audio-tasks/example"},
	} {
		req := httptest.NewRequest(route.method, route.path, nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s returned %d, want 404", route.method, route.path, rec.Code)
		}
	}
}

func TestRemovedWorkflowRoutesReturn404(t *testing.T) {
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
}

func TestRemovedGenerationRoutesReturn404WithoutUpstreamRequests(t *testing.T) {
	client := service.SafeProxyHTTPClient()
	transport := client.Transport
	client.Transport = retiredGenerationTransport{t: t}
	t.Cleanup(func() { client.Transport = transport })

	engine := New()
	for _, tc := range []struct {
		path string
		body string
	}{
		{"/api/ai/direct-request", `{"channel":{"protocol":"autodl","baseUrl":"https://upstream.invalid"},"model":"minimax_h3_b99_002","endpoint":"/videos","body":{"prompt":"scene"}}`},
		{"/api/ai/autodl/workflows", `{"baseUrl":"https://upstream.invalid"}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("POST %s returned %d, want 404", tc.path, rec.Code)
			}
		})
	}
}

type retiredGenerationTransport struct{ t *testing.T }

func (transport retiredGenerationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	transport.t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL)
	return nil, http.ErrNotSupported
}
