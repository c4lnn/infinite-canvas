package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

type exchangeSub2APISessionRequest struct {
	Token string `json:"token"`
}

type saveUserRequest struct {
	ID          string           `json:"id"`
	Email       string           `json:"email"`
	DisplayName string           `json:"displayName"`
	Status      model.UserStatus `json:"status"`
}

func ExchangeSub2APISession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var request exchangeSub2APISessionRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&request)
	}
	token := strings.TrimSpace(request.Token)
	if token == "" {
		token = strings.TrimSpace(r.Header.Get("X-Sub2API-Token"))
	}
	session, err := service.ExchangeSub2APISession(r.Context(), token, service.Sub2APIMetaFromRequest(r))
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, session)
}

func CurrentUser(w http.ResponseWriter, r *http.Request) {
	if user, ok := service.UserFromContext(r.Context()); ok {
		OK(w, user)
		return
	}
	OK(w, service.GuestUser())
}

func AdminUsers(w http.ResponseWriter, r *http.Request) {
	users, err := service.ListUsers(parseQuery(r))
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, users)
}

func AdminSaveUser(w http.ResponseWriter, r *http.Request) {
	var request saveUserRequest
	_ = json.NewDecoder(r.Body).Decode(&request)
	user, err := service.SaveUser(model.User{
		ID:          request.ID,
		Email:       request.Email,
		DisplayName: request.DisplayName,
		Status:      request.Status,
	})
	if err != nil {
		FailError(w, err)
		return
	}
	OK(w, user)
}

func AdminDeleteUser(w http.ResponseWriter, r *http.Request, id string) {
	if err := service.DeleteUser(id); err != nil {
		FailError(w, err)
		return
	}
	OK(w, true)
}
