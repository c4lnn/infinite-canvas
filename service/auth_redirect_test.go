package service

import (
	"testing"

	"github.com/tigerowo/infinite-canvas/model"
)

func TestSafeRedirectPath(t *testing.T) {
	cases := map[string]string{
		"/":                   "/",
		"/canvas/abc":         "/canvas/abc",
		"/studio/canvas":      "/studio/canvas",
		"":                    "/",
		"//evil.com":          "/",
		"/\\evil.com":         "/",
		"https://evil.com":    "/",
		"http://evil.com":     "/",
		"javascript:alert(1)": "/",
		"evil.com":            "/",
		"/\t/evil.com":        "/",
		"/normal\tpath":       "/normalpath",
	}
	for in, want := range cases {
		if got := safeRedirectPath(in); got != want {
			t.Errorf("safeRedirectPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSaveUserRejectsLocalUserCreation(t *testing.T) {
	_, err := SaveUser(model.User{Username: "local", Role: model.UserRoleAdmin})
	if err == nil || err.Error() != "不支持本地新增用户" {
		t.Fatalf("SaveUser without ID error = %v, want 不支持本地新增用户", err)
	}
}
