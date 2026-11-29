package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

func TestSaveSub2APIDefaultsRequiresImage(t *testing.T) {
	for _, body := range []string{
		`{"video":{"keyId":42,"model":"sora-2"},"text":{"keyId":42,"model":"gpt-5.4"}}`,
		`{"image":null}`,
		`{"image":{"keyId":"invalid"}}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sub2api/defaults", strings.NewReader(body))
		req = req.WithContext(service.WithUser(req.Context(), model.PublicUser(model.User{ID: "sub2api:42"})))
		rec := httptest.NewRecorder()
		SaveSub2APIDefaults(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %s: expected status %d, got %d (%s)", body, http.StatusBadRequest, rec.Code, rec.Body.String())
		}
	}
}
