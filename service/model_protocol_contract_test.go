package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tigerowo/infinite-canvas/model"
)

func TestModelProtocolAuthContract(t *testing.T) {
	for _, protocol := range []string{"", "openai", " GEMINI ", "grok2api", "minimax", "apimart", "kie", "mimo", " AUTODL ", "ark", "unknown"} {
		request := httptest.NewRequest(http.MethodPost, "https://upstream.invalid", nil)
		request.Header.Set("Authorization", "existing authorization")
		request.Header.Set("x-goog-api-key", "existing google key")
		channel := model.ModelChannel{Protocol: protocol, APIKey: "test-key", BaseURL: "https://api.kie.ai"}
		SetModelChannelAuthHeader(request, channel)
		wantAuthorization, wantGoogle := "Bearer test-key", "existing google key"
		if protocol == " GEMINI " {
			wantAuthorization, wantGoogle = "existing authorization", "test-key"
		}
		if protocol == " AUTODL " {
			wantAuthorization = "test-key"
		}
		if request.Header.Get("Authorization") != wantAuthorization || request.Header.Get("x-goog-api-key") != wantGoogle {
			t.Errorf("%q auth changed: %v", protocol, request.Header)
		}
	}
}
