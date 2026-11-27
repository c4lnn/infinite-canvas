package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

const Sub2APITokenHeader = "X-Sub2API-Token"

var sub2apiHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type statusError struct {
	status  int
	message string
}

func (err statusError) Error() string       { return err.message }
func (err statusError) SafeMessage() string { return err.message }
func (err statusError) HTTPStatus() int     { return err.status }

type Sub2APIClientMeta struct {
	UserAgent    string
	ForwardedFor string
	RealIP       string
}

func Sub2APIMetaFromRequest(r *http.Request) Sub2APIClientMeta {
	if r == nil {
		return Sub2APIClientMeta{}
	}
	xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	realIP := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if xff == "" {
		if host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil && host != "" {
			xff = host
		} else if addr := strings.TrimSpace(r.RemoteAddr); addr != "" {
			xff = addr
		}
	}
	if realIP == "" && xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		realIP = strings.TrimSpace(first)
	}
	return Sub2APIClientMeta{
		UserAgent:    strings.TrimSpace(r.Header.Get("User-Agent")),
		ForwardedFor: xff,
		RealIP:       realIP,
	}
}

func applySub2APIClientHeaders(req *http.Request, token string, meta Sub2APIClientMeta) {
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	req.Header.Set("Accept", "application/json")
	if meta.UserAgent != "" {
		req.Header.Set("User-Agent", meta.UserAgent)
	}
	if meta.ForwardedFor != "" {
		req.Header.Set("X-Forwarded-For", meta.ForwardedFor)
	}
	if meta.RealIP != "" {
		req.Header.Set("X-Real-IP", meta.RealIP)
	}
}

type sub2APIEnvelope[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
	Data    T      `json:"data"`
}

type sub2APIProfile struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	AvatarURL string `json:"avatar_url"`
}

func fetchSub2APIProfile(ctx context.Context, sub2apiToken string, meta Sub2APIClientMeta) (sub2APIProfile, error) {
	trimmed := strings.TrimSpace(sub2apiToken)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return sub2APIProfile{}, statusError{status: http.StatusUnauthorized, message: "请先在 Sub2API 登录后打开无限画布"}
	}
	baseURL := strings.TrimRight(strings.TrimSpace(config.Cfg.Sub2APIBaseURL), "/")
	if baseURL == "" {
		return sub2APIProfile{}, statusError{status: http.StatusInternalServerError, message: "Sub2API 服务地址未配置"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/user/profile", nil)
	if err != nil {
		return sub2APIProfile{}, statusError{status: http.StatusInternalServerError, message: "创建身份校验请求失败"}
	}
	applySub2APIClientHeaders(req, trimmed, meta)
	resp, err := sub2apiHTTPClient.Do(req)
	if err != nil {
		return sub2APIProfile{}, statusError{status: http.StatusBadGateway, message: "无法连接 Sub2API 验证登录状态，请稍后重试"}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return sub2APIProfile{}, statusError{status: http.StatusBadGateway, message: "读取 Sub2API 用户资料失败"}
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return sub2APIProfile{}, statusError{status: http.StatusUnauthorized, message: "Sub2API 登录状态已失效，请先在 Sub2API 登录"}
	}
	var envelope sub2APIEnvelope[sub2APIProfile]
	if err := json.Unmarshal(body, &envelope); err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return sub2APIProfile{}, statusError{status: http.StatusBadGateway, message: "Sub2API 身份验证响应异常"}
	}
	if envelope.Code != 0 {
		if envelope.Code == http.StatusUnauthorized || envelope.Code == http.StatusForbidden {
			return sub2APIProfile{}, statusError{status: http.StatusUnauthorized, message: "Sub2API 登录状态已失效，请先在 Sub2API 登录"}
		}
		return sub2APIProfile{}, statusError{status: http.StatusBadGateway, message: firstNonEmpty(envelope.Message, "Sub2API 身份验证失败")}
	}
	if envelope.Data.ID <= 0 {
		return sub2APIProfile{}, statusError{status: http.StatusUnauthorized, message: "Sub2API 用户资料无效"}
	}
	if status := strings.TrimSpace(envelope.Data.Status); status != "" && !strings.EqualFold(status, "active") {
		return sub2APIProfile{}, statusError{status: http.StatusForbidden, message: "Sub2API 账号当前不可用"}
	}
	return envelope.Data, nil
}

func parseUnverifiedJWTExpiry(tokenText string) (*time.Time, error) {
	parts := strings.Split(strings.TrimSpace(tokenText), ".")
	if len(parts) != 3 {
		return nil, nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, nil
	}
	var claims struct {
		Exp *int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp == nil || *claims.Exp <= 0 {
		return nil, nil
	}
	expTime := time.Unix(*claims.Exp, 0)
	if !expTime.After(time.Now()) {
		return nil, statusError{status: http.StatusUnauthorized, message: "Sub2API 登录状态已过期，请先在 Sub2API 重新登录"}
	}
	return &expTime, nil
}

// ExchangeSub2APISession 校验同源 Sub2API JWT，按 sub2api:<id> 建立/更新本地用户并签发画布会话。
func ExchangeSub2APISession(ctx context.Context, sub2apiToken string, meta Sub2APIClientMeta) (model.AuthSession, error) {
	profile, err := fetchSub2APIProfile(ctx, sub2apiToken, meta)
	if err != nil {
		return model.AuthSession{}, err
	}
	maxExpiresAt, err := parseUnverifiedJWTExpiry(sub2apiToken)
	if err != nil {
		return model.AuthSession{}, err
	}
	userID := fmt.Sprintf("sub2api:%d", profile.ID)
	saved, found, err := repository.GetUserByID(userID)
	if err != nil {
		return model.AuthSession{}, err
	}
	if found && saved.Status == model.UserStatusBan {
		return model.AuthSession{}, statusError{status: http.StatusForbidden, message: "账号已被禁用"}
	}
	role := model.UserRoleUser
	if strings.TrimSpace(profile.Role) == "admin" {
		role = model.UserRoleAdmin
	}
	timestamp := now()
	user := model.User{
		ID:          userID,
		Username:    userID,
		Email:       strings.TrimSpace(profile.Email),
		DisplayName: strings.TrimSpace(firstNonEmpty(profile.Username, profile.Email, fmt.Sprintf("User %d", profile.ID))),
		AvatarURL:   strings.TrimSpace(profile.AvatarURL),
		Role:        role,
		Status:      model.UserStatusActive,
		LastLoginAt: timestamp,
		CreatedAt:   timestamp,
		UpdatedAt:   timestamp,
	}
	if found {
		user.Extra = saved.Extra
		user.CreatedAt = firstNonEmpty(saved.CreatedAt, timestamp)
	}
	user, err = repository.SaveUser(user)
	if err != nil {
		return model.AuthSession{}, err
	}
	return newSession(user, maxExpiresAt)
}

type TokenClaims struct {
	UserID   string         `json:"userId"`
	Username string         `json:"username"`
	Role     model.UserRole `json:"role"`
	jwt.RegisteredClaims
}

func ParseToken(tokenText string) (TokenClaims, error) {
	claims := TokenClaims{}
	token, err := jwt.ParseWithClaims(tokenText, &claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("登录状态无效")
		}
		return []byte(config.Cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return TokenClaims{}, errors.New("登录状态无效")
	}
	return claims, nil
}

func CurrentAuthUser(tokenText string) (model.AuthUser, bool) {
	claims, err := ParseToken(tokenText)
	if err != nil {
		return model.AuthUser{}, false
	}
	user, ok, err := repository.GetUserByID(claims.UserID)
	if err != nil || !ok {
		return model.AuthUser{}, false
	}
	if user.Status == model.UserStatusBan {
		return model.AuthUser{}, false
	}
	return model.PublicUser(user), true
}

func ListUsers(q model.Query) (model.UserList, error) {
	users, total, err := repository.ListUsers(q)
	if err != nil {
		return model.UserList{}, err
	}
	for i := range users {
		normalizeUserDefaults(&users[i])
	}
	return model.UserList{Items: users, Total: int(total)}, nil
}

// SaveUser 仅允许更新已同步 Sub2API 用户的展示信息与启禁状态，禁止本地新增用户或改写用户名与角色。
func SaveUser(user model.User) (model.User, error) {
	id := strings.TrimSpace(user.ID)
	if id == "" {
		return user, safeMessageError{message: "不支持本地新增用户"}
	}
	saved, ok, err := repository.GetUserByID(id)
	if err != nil {
		return user, err
	}
	if !ok {
		return user, safeMessageError{message: "用户不存在"}
	}
	if user.Status == model.UserStatusBan {
		saved.Status = model.UserStatusBan
	} else {
		saved.Status = model.UserStatusActive
	}
	saved.DisplayName = strings.TrimSpace(user.DisplayName)
	saved.Email = strings.TrimSpace(user.Email)
	saved.UpdatedAt = now()
	return repository.SaveUser(saved)
}

func DeleteUser(id string) error {
	return repository.DeleteUser(id)
}

func GuestUser() model.AuthUser {
	return model.AuthUser{ID: "", Username: "guest", Role: model.UserRoleGuest}
}

func newSession(user model.User, maxExpiresAt *time.Time) (model.AuthSession, error) {
	token, err := newToken(user, maxExpiresAt)
	if err != nil {
		return model.AuthSession{}, err
	}
	return model.AuthSession{Token: token, User: model.PublicUser(user)}, nil
}

func newToken(user model.User, maxExpiresAt *time.Time) (string, error) {
	expireHours := config.Cfg.JWTExpireHours
	if expireHours <= 0 {
		expireHours = 168
	}
	expiresAt := time.Now().Add(time.Duration(expireHours) * time.Hour)
	if maxExpiresAt != nil && !maxExpiresAt.IsZero() && maxExpiresAt.Before(expiresAt) {
		expiresAt = *maxExpiresAt
	}
	claims := TokenClaims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID,
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(config.Cfg.JWTSecret))
}

func now() string {
	return time.Now().Format(time.RFC3339)
}

func newID(prefix string) string {
	return prefix + "-" + uuid.NewString()
}

func normalizeUserDefaults(user *model.User) {
	if user.Status == "" {
		user.Status = model.UserStatusActive
	}
}

// safeRedirectPath 仅放行站内相对路径，拦截开放重定向。
func safeRedirectPath(redirect string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, redirect)
	if !strings.HasPrefix(cleaned, "/") || strings.HasPrefix(cleaned, "//") || strings.HasPrefix(cleaned, "/\\") {
		return "/"
	}
	return cleaned
}

func RequestOrigin(r *http.Request) string {
	host := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	if host == "" {
		host = r.Host
	}
	proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto"))
	if proto == "" {
		proto = "http"
	}
	return proto + "://" + host
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
