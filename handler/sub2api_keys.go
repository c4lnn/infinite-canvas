package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

type enableSub2APIKeysRequest struct {
	Token  string  `json:"token"`
	KeyIDs []int64 `json:"keyIds"`
}

type refreshSub2APIKeysRequest struct {
	Token string `json:"token"`
}

func Sub2APIState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := service.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		FailWithStatus(w, http.StatusUnauthorized, "未登录或权限不足")
		return
	}
	payload, err := service.GetSub2APIConfigState(user.ID)
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, payload)
}

func Sub2APIKeys(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := service.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		FailWithStatus(w, http.StatusUnauthorized, "未登录或权限不足")
		return
	}
	subToken := strings.TrimSpace(r.Header.Get(service.Sub2APITokenHeader))
	payload, err := service.SyncSub2APIKeys(r.Context(), user.ID, subToken, service.Sub2APIMetaFromRequest(r))
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, payload)
}

func EnableSub2APIKeys(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := service.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		FailWithStatus(w, http.StatusUnauthorized, "未登录或权限不足")
		return
	}
	var req enableSub2APIKeysRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	subToken := firstNonEmpty(strings.TrimSpace(req.Token), strings.TrimSpace(r.Header.Get(service.Sub2APITokenHeader)))
	payload, err := service.ConfirmEnabledSub2APIKeys(r.Context(), user.ID, subToken, req.KeyIDs, service.Sub2APIMetaFromRequest(r))
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, payload)
}

func RefreshSub2APIKeyModels(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := service.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		FailWithStatus(w, http.StatusUnauthorized, "未登录或权限不足")
		return
	}
	var req refreshSub2APIKeysRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	subToken := firstNonEmpty(strings.TrimSpace(req.Token), strings.TrimSpace(r.Header.Get(service.Sub2APITokenHeader)))
	payload, err := service.RefreshEnabledSub2APIKeyModels(r.Context(), user.ID, subToken, service.Sub2APIMetaFromRequest(r))
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, payload)
}

func SaveSub2APIDefaults(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	user, ok := service.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		FailWithStatus(w, http.StatusUnauthorized, "未登录或权限不足")
		return
	}
	var request struct {
		Image *model.Sub2APIDefaultItem `json:"image"`
	}
	if r.Body == nil || json.NewDecoder(r.Body).Decode(&request) != nil || request.Image == nil {
		FailWithStatus(w, http.StatusBadRequest, "请提供生图默认配置")
		return
	}
	payload, err := service.SaveSub2APIDefaults(user.ID, model.Sub2APIDefaults{Image: *request.Image})
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, payload)
}
