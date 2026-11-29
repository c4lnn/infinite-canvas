package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
	"gorm.io/gorm"
)

const (
	sub2APIChannelPrefix = "sub2api-key:"
	sub2APIKeysPageSize  = 100
	sub2APIMaxPages      = 50
)

var sub2APIGatewayModelsClient = &http.Client{
	Timeout: 20 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type sub2APIUpstreamGroup struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Status   string `json:"status"`
}

type sub2APIUpstreamKey struct {
	ID        int64                 `json:"id"`
	UserID    int64                 `json:"user_id"`
	Key       string                `json:"key"`
	Name      string                `json:"name"`
	GroupID   *int64                `json:"group_id"`
	Status    string                `json:"status"`
	ExpiresAt *string               `json:"expires_at"`
	Quota     float64               `json:"quota"`
	QuotaUsed float64               `json:"quota_used"`
	Group     *sub2APIUpstreamGroup `json:"group"`
}

type sub2APIPaginatedKeys struct {
	Items    []sub2APIUpstreamKey `json:"items"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
	Pages    int                  `json:"pages"`
}

func FormatSub2APIKeyChannelID(keyID int64) string {
	return fmt.Sprintf("%s%d", sub2APIChannelPrefix, keyID)
}

func ParseSub2APIKeyChannelID(raw string) (int64, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	if strings.HasPrefix(trimmed, sub2APIChannelPrefix) {
		trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, sub2APIChannelPrefix))
	}
	id, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func Sub2APIProtocolForPlatform(platform string) string {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "grok":
		return ModelChannelProtocolGrok2API
	case "gemini":
		return ModelChannelProtocolGemini
	default:
		return ModelChannelProtocolOpenAI
	}
}

func encryptSub2APIKey(userID string, keyID int64, plaintext string) (string, error) {
	secret := strings.TrimSpace(plaintext)
	if secret == "" {
		return "", errors.New("API Key 明文为空")
	}
	keyBytes := config.Cfg.CredentialKeyBytes
	if len(keyBytes) != 32 {
		return "", errors.New("SUB2API_CREDENTIAL_KEY 未正确加载")
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	aad := []byte(fmt.Sprintf("%s:%d", strings.TrimSpace(userID), keyID))
	sealed := gcm.Seal(nonce, nonce, []byte(secret), aad)
	return base64.RawStdEncoding.EncodeToString(sealed), nil
}

func decryptSub2APIKey(userID string, keyID int64, encoded string) (string, error) {
	trimmed := strings.TrimSpace(encoded)
	if trimmed == "" {
		return "", errors.New("API Key 凭据为空")
	}
	keyBytes := config.Cfg.CredentialKeyBytes
	if len(keyBytes) != 32 {
		return "", errors.New("SUB2API_CREDENTIAL_KEY 未正确加载")
	}
	raw, err := base64.RawStdEncoding.DecodeString(trimmed)
	if err != nil {
		return "", errors.New("API Key 凭据格式无效")
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) <= gcm.NonceSize() {
		return "", errors.New("API Key 凭据长度无效")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	aad := []byte(fmt.Sprintf("%s:%d", strings.TrimSpace(userID), keyID))
	plain, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return "", errors.New("API Key 凭据解密校验失败")
	}
	return string(plain), nil
}

func parseSub2APILocalUserID(userID string) (int64, bool) {
	const prefix = "sub2api:"
	if !strings.HasPrefix(userID, prefix) {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(userID, prefix), 10, 64)
	return id, err == nil && id > 0
}

func parseUnverifiedSub2APIUserID(tokenText string) int64 {
	parts := strings.Split(strings.TrimSpace(tokenText), ".")
	if len(parts) != 3 {
		return 0
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0
	}
	var claims struct {
		UserID int64 `json:"user_id"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return 0
	}
	return claims.UserID
}

func verifySub2APITokenMatchesUser(userID string, sub2apiToken string) error {
	trimmed := strings.TrimSpace(sub2apiToken)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\r\n") {
		return statusError{status: http.StatusUnauthorized, message: "缺少有效的 Sub2API 登录令牌"}
	}
	if _, err := parseUnverifiedJWTExpiry(trimmed); err != nil {
		return err
	}
	expectedID, ok := parseSub2APILocalUserID(userID)
	if !ok {
		return statusError{status: http.StatusForbidden, message: "当前账号不是有效的 Sub2API 用户"}
	}
	if tokenUID := parseUnverifiedSub2APIUserID(trimmed); tokenUID > 0 && tokenUID != expectedID {
		return statusError{status: http.StatusUnauthorized, message: "Sub2API 登录账号已变更，请刷新页面重新同步会话"}
	}
	return nil
}

func fetchAllSub2APIUpstreamKeys(ctx context.Context, userID string, sub2apiToken string, meta Sub2APIClientMeta) ([]sub2APIUpstreamKey, int, error) {
	if err := verifySub2APITokenMatchesUser(userID, sub2apiToken); err != nil {
		return nil, 0, err
	}
	expectedUID, _ := parseSub2APILocalUserID(userID)
	baseURL := strings.TrimRight(strings.TrimSpace(config.Cfg.Sub2APIBaseURL), "/")
	if baseURL == "" {
		return nil, 0, statusError{status: http.StatusInternalServerError, message: "Sub2API 服务地址未配置"}
	}

	var all []sub2APIUpstreamKey
	seen := make(map[int64]bool)
	total := 0
	for page := 1; page <= sub2APIMaxPages; page++ {
		endpoint := fmt.Sprintf("%s/api/v1/keys?page=%d&page_size=%d", baseURL, page, sub2APIKeysPageSize)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, 0, statusError{status: http.StatusInternalServerError, message: "创建 Key 列表请求失败"}
		}
		applySub2APIClientHeaders(req, sub2apiToken, meta)
		resp, err := sub2apiHTTPClient.Do(req)
		if err != nil {
			return nil, 0, statusError{status: http.StatusBadGateway, message: "拉取 Sub2API API Key 列表失败"}
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, 0, statusError{status: http.StatusBadGateway, message: "读取 Sub2API API Key 列表失败"}
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			return nil, 0, statusError{status: http.StatusUnauthorized, message: "Sub2API 登录状态已失效，请先在 Sub2API 重新登录"}
		}
		var env sub2APIEnvelope[sub2APIPaginatedKeys]
		if err := json.Unmarshal(body, &env); err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, 0, statusError{status: http.StatusBadGateway, message: "Sub2API API Key 列表响应异常"}
		}
		if env.Code != 0 {
			if env.Code == http.StatusUnauthorized || env.Code == http.StatusForbidden {
				return nil, 0, statusError{status: http.StatusUnauthorized, message: "Sub2API 登录状态已失效，请先在 Sub2API 重新登录"}
			}
			return nil, 0, statusError{status: http.StatusBadGateway, message: firstNonEmpty(env.Message, "Sub2API API Key 列表同步失败")}
		}
		if page == 1 {
			total = int(env.Data.Total)
		}
		for _, item := range env.Data.Items {
			if item.ID <= 0 || seen[item.ID] {
				continue
			}
			if item.UserID > 0 && expectedUID > 0 && item.UserID != expectedUID {
				return nil, 0, statusError{status: http.StatusUnauthorized, message: "Sub2API 账号归属校验不通过"}
			}
			seen[item.ID] = true
			all = append(all, item)
		}
		if len(env.Data.Items) == 0 {
			break
		}
		if env.Data.Pages > 0 && page >= env.Data.Pages {
			break
		}
		if total > 0 && len(all) >= total {
			break
		}
		if total == 0 && len(env.Data.Items) < sub2APIKeysPageSize {
			break
		}
	}
	if total < len(all) {
		total = len(all)
	}
	return all, total, nil
}

func resolveUpstreamKeyStatus(item sub2APIUpstreamKey) (string, bool) {
	status := strings.ToLower(strings.TrimSpace(item.Status))
	if status == "" {
		status = "active"
	}
	if status != "active" {
		return status, false
	}
	if item.ExpiresAt != nil && strings.TrimSpace(*item.ExpiresAt) != "" {
		if exp, err := time.Parse(time.RFC3339, strings.TrimSpace(*item.ExpiresAt)); err == nil && !exp.After(time.Now()) {
			return "expired", false
		}
	}
	if item.Quota > 0 && item.QuotaUsed >= item.Quota {
		return "quota_exhausted", false
	}
	if item.Group != nil {
		groupStatus := strings.ToLower(strings.TrimSpace(item.Group.Status))
		if groupStatus != "" && groupStatus != "active" {
			return "group_disabled", false
		}
	}
	return "active", true
}

func keyRecordAvailable(record model.UserSub2APIKey) bool {
	status := strings.ToLower(strings.TrimSpace(record.UpstreamStatus))
	return status == "" || status == "active"
}

func decodeModelsJSON(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{}
	}
	var list []string
	if err := json.Unmarshal([]byte(trimmed), &list); err != nil {
		return []string{}
	}
	return normalizeUniqueModels(list)
}

func encodeModelsJSON(models []string) string {
	normalized := normalizeUniqueModels(models)
	data, err := json.Marshal(normalized)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func normalizeUniqueModels(models []string) []string {
	seen := make(map[string]bool, len(models))
	out := make([]string, 0, len(models))
	for _, m := range models {
		trimmed := strings.TrimSpace(m)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	sort.Strings(out)
	return out
}

func readSub2APIImageDefault(raw string) model.Sub2APIDefaultItem {
	var defaults model.Sub2APIDefaults
	_ = json.Unmarshal([]byte(raw), &defaults)
	return defaults.Image
}

func writeSub2APIImageDefault(state *model.UserSub2APIState, image model.Sub2APIDefaultItem) error {
	// 保留暂停能力的设置，生图只更新自己的字段。
	var defaults map[string]json.RawMessage
	if state.DefaultsJSON != "" {
		if err := json.Unmarshal([]byte(state.DefaultsJSON), &defaults); err != nil {
			return err
		}
	}
	if defaults == nil {
		defaults = make(map[string]json.RawMessage, 1)
	}
	item, err := json.Marshal(image)
	if err != nil {
		return err
	}
	defaults["image"] = item
	data, err := json.Marshal(defaults)
	if err != nil {
		return err
	}
	state.DefaultsJSON = string(data)
	return nil
}

// IsSub2APIImageModel identifies image generation and editing models surfaced by the gateway model list.
func IsSub2APIImageModel(modelName, protocol string) bool {
	name := strings.ToLower(strings.TrimSpace(modelName))
	if slices.ContainsFunc([]string{"video", "seedance", "sora", "veo", "kling", "hailuo", "minimax-h3", "skyreels", "happyhorse", "runway", "aleph", "vidu", "pixverse", "omni-flash", "infinitalk", "animate-v4", "motion_retargeting", "r2v", "audio", "tts", "speech", "voice", "music", "sound", "elevenlabs", "suno", "lyrics", "vocal", "midi", "wav"}, func(marker string) bool {
		return strings.Contains(name, marker)
	}) {
		return false
	}
	if strings.Contains(name, "grok-imagine") && slices.ContainsFunc([]string{"/upscale", "/extend", "1-5-preview", "1.5-preview"}, func(marker string) bool {
		return strings.Contains(name, marker)
	}) {
		return false
	}
	if protocol == ModelChannelProtocolGemini {
		return strings.Contains(name, "image")
	}
	return slices.ContainsFunc([]string{"image", "nano-banana", "nanobanana", "seedream", "cogview", "dall-e", "dalle", "imagen", "flux", "kontext", "ideogram", "recraft", "sdxl", "stable-diffusion", "midjourney", "gemini-omni-character", "grok-imagine"}, func(marker string) bool {
		return strings.Contains(name, marker)
	})
}

func sub2APIImageModels(models []string, protocol string) []string {
	images := []string{}
	for _, name := range models {
		if IsSub2APIImageModel(name, protocol) {
			images = append(images, name)
		}
	}
	return images
}

func toSub2APIKeyView(record model.UserSub2APIKey) model.Sub2APIKeyView {
	models := []string{}
	if record.Enabled && keyRecordAvailable(record) {
		models = decodeModelsJSON(record.ModelsJSON)
	}
	protocol := Sub2APIProtocolForPlatform(record.Platform)
	return model.Sub2APIKeyView{
		ID:             record.KeyID,
		ChannelID:      FormatSub2APIKeyChannelID(record.KeyID),
		Name:           firstNonEmpty(strings.TrimSpace(record.Name), fmt.Sprintf("Key #%d", record.KeyID)),
		GroupID:        record.GroupID,
		GroupName:      strings.TrimSpace(record.GroupName),
		Platform:       strings.TrimSpace(record.Platform),
		Protocol:       protocol,
		UpstreamStatus: firstNonEmpty(strings.TrimSpace(record.UpstreamStatus), "active"),
		Available:      keyRecordAvailable(record),
		Enabled:        record.Enabled && keyRecordAvailable(record),
		Models:         models,
		ImageModels:    sub2APIImageModels(models, protocol),
		LastSyncedAt:   record.LastSyncedAt,
		SyncStale:      record.SyncStale,
		SyncError:      record.SyncError,
	}
}

func buildSub2APIPayload(records []model.UserSub2APIKey, state model.UserSub2APIState, upstreamTotal int, listSyncError string, staleIgnored bool) model.Sub2APIKeysPayload {
	views := make([]model.Sub2APIKeyView, 0, len(records))
	for _, record := range records {
		if record.UpstreamStatus == "deleted" && !record.Enabled {
			continue
		}
		views = append(views, toSub2APIKeyView(record))
	}
	if upstreamTotal < len(views) {
		upstreamTotal = len(views)
	}
	return model.Sub2APIKeysPayload{
		Keys:          views,
		Defaults:      model.Sub2APIDefaults{Image: revalidateSub2APIImageDefault(readSub2APIImageDefault(state.DefaultsJSON), records)},
		SyncRevision:  state.SyncRevision,
		UpstreamTotal: upstreamTotal,
		ListSyncError: listSyncError,
		StaleIgnored:  staleIgnored,
	}
}

func revalidateSub2APIImageDefault(item model.Sub2APIDefaultItem, keys []model.UserSub2APIKey) model.Sub2APIDefaultItem {
	if item.KeyID == 0 && item.Model == "" {
		return item
	}
	index := slices.IndexFunc(keys, func(key model.UserSub2APIKey) bool { return item.KeyID == key.KeyID })
	if index < 0 || !keys[index].Enabled || !keyRecordAvailable(keys[index]) {
		return model.Sub2APIDefaultItem{
			ReselectRequired: true,
			InvalidReason:    "原默认 API Key 已停用或不可用，请重新选择",
		}
	}
	key := keys[index]
	if !IsSub2APIImageModel(item.Model, Sub2APIProtocolForPlatform(key.Platform)) || !slices.Contains(decodeModelsJSON(key.ModelsJSON), item.Model) {
		return model.Sub2APIDefaultItem{
			ReselectRequired: true,
			InvalidReason:    "原默认生图模型在所选 API Key 下已不可用，请重新选择",
		}
	}
	return item
}

func revalidateStoredSub2APIImageDefault(state *model.UserSub2APIState, keys []model.UserSub2APIKey) (bool, error) {
	image := readSub2APIImageDefault(state.DefaultsJSON)
	next := revalidateSub2APIImageDefault(image, keys)
	if next == image {
		return false, nil
	}
	return true, writeSub2APIImageDefault(state, next)
}

// GetSub2APIConfigState 读取当前用户在服务端已持久化的 Sub2API Key 与默认模型状态（不请求 Sub2API 管理面）。
func GetSub2APIConfigState(userID string) (model.Sub2APIKeysPayload, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return model.Sub2APIKeysPayload{}, statusError{status: http.StatusUnauthorized, message: "未登录或权限不足"}
	}
	keys, err := repository.ListUserSub2APIKeys(userID)
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	state, _, err := repository.GetUserSub2APIState(userID)
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	return buildSub2APIPayload(keys, state, len(keys), "", false), nil
}

func claimSub2APIRevisions(userID string, bumpList bool, bumpSync bool) (int64, int64, error) {
	var listRev, syncRev int64
	err := repository.WithSub2APITransaction(func(tx *gorm.DB) error {
		state := model.UserSub2APIState{UserID: userID}
		_ = tx.Where("user_id = ?", userID).First(&state).Error
		if bumpList {
			state.ListRevision++
		}
		if bumpSync {
			state.SyncRevision++
		}
		listRev = state.ListRevision
		syncRev = state.SyncRevision
		timestamp := now()
		state.CreatedAt = firstNonEmpty(state.CreatedAt, timestamp)
		state.UpdatedAt = timestamp
		return tx.Save(&state).Error
	})
	return listRev, syncRev, err
}

func loadLatestSub2APIPayloadInTx(tx *gorm.DB, userID string, staleIgnored bool) (model.Sub2APIKeysPayload, error) {
	state := model.UserSub2APIState{UserID: userID}
	_ = tx.Where("user_id = ?", userID).First(&state).Error
	var keys []model.UserSub2APIKey
	if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&keys).Error; err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	return buildSub2APIPayload(keys, state, len(keys), "", staleIgnored), nil
}

func applyUpstreamKeysInTx(
	tx *gorm.DB,
	userID string,
	upstreamKeys []sub2APIUpstreamKey,
	selectedSet map[int64]bool,
	explicitSelection bool,
	purgeMissing bool,
	timestamp string,
) ([]gatewayModelSyncTask, error) {
	var existing []model.UserSub2APIKey
	if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&existing).Error; err != nil {
		return nil, err
	}
	existingByID := make(map[int64]model.UserSub2APIKey, len(existing))
	for _, item := range existing {
		existingByID[item.KeyID] = item
	}

	var syncTasks []gatewayModelSyncTask
	seenUpstream := make(map[int64]bool, len(upstreamKeys))
	for _, up := range upstreamKeys {
		seenUpstream[up.ID] = true
		status, available := resolveUpstreamKeyStatus(up)
		prev, hadPrev := existingByID[up.ID]
		groupID := int64(0)
		if up.GroupID != nil {
			groupID = *up.GroupID
		}
		groupName, platform := "", ""
		if up.Group != nil {
			if groupID == 0 {
				groupID = up.Group.ID
			}
			groupName = strings.TrimSpace(up.Group.Name)
			platform = strings.ToLower(strings.TrimSpace(up.Group.Platform))
		}
		record := model.UserSub2APIKey{
			UserID:         userID,
			KeyID:          up.ID,
			Name:           strings.TrimSpace(up.Name),
			GroupID:        groupID,
			GroupName:      groupName,
			Platform:       platform,
			UpstreamStatus: status,
			CreatedAt:      timestamp,
			UpdatedAt:      timestamp,
		}
		if hadPrev {
			record.CreatedAt = firstNonEmpty(prev.CreatedAt, timestamp)
			record.ModelsJSON = prev.ModelsJSON
			record.LastSyncedAt = prev.LastSyncedAt
			record.SyncStale = prev.SyncStale
			record.SyncError = prev.SyncError
		}
		enable := false
		if explicitSelection {
			enable = selectedSet[up.ID] && available
		} else {
			enable = hadPrev && prev.Enabled && available
		}
		record.Enabled = enable
		if enable {
			if strings.TrimSpace(up.Key) != "" {
				enc, encErr := encryptSub2APIKey(userID, up.ID, up.Key)
				if encErr != nil {
					return nil, encErr
				}
				record.Ciphertext = enc
				if explicitSelection {
					syncTasks = append(syncTasks, gatewayModelSyncTask{keyID: up.ID, plaintext: up.Key})
				}
			} else if !explicitSelection && hadPrev {
				record.Ciphertext = prev.Ciphertext
			}
		} else {
			record.Ciphertext = ""
			if explicitSelection {
				record.SyncError = ""
				record.SyncStale = false
			}
		}
		if err := tx.Save(&record).Error; err != nil {
			return nil, err
		}
	}

	if purgeMissing {
		// 上游已删除的 Key：停用并彻底移除本地记录与密文。
		for _, prev := range existing {
			if seenUpstream[prev.KeyID] {
				continue
			}
			if err := tx.Where("user_id = ? AND key_id = ?", userID, prev.KeyID).Delete(&model.UserSub2APIKey{}).Error; err != nil {
				return nil, err
			}
		}
	}
	return syncTasks, nil
}

// SyncSub2APIKeys 分页拉取 Sub2API /api/v1/keys 元数据并清理上游已删除/停用的启用凭据。
func SyncSub2APIKeys(ctx context.Context, userID string, sub2apiToken string, meta Sub2APIClientMeta) (model.Sub2APIKeysPayload, error) {
	userID = strings.TrimSpace(userID)
	if err := verifySub2APITokenMatchesUser(userID, sub2apiToken); err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	listRev, _, err := claimSub2APIRevisions(userID, true, false)
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	upstreamKeys, upstreamTotal, err := fetchAllSub2APIUpstreamKeys(ctx, userID, sub2apiToken, meta)
	if err != nil {
		if st, ok := err.(interface{ HTTPStatus() int }); ok && st.HTTPStatus() == http.StatusUnauthorized {
			return model.Sub2APIKeysPayload{}, err
		}
		// 非鉴权类上游读取失败：保留此前已核验的启用集合与默认模型，并向前端提示同步失败。
		fallback, loadErr := GetSub2APIConfigState(userID)
		if loadErr != nil {
			return model.Sub2APIKeysPayload{}, err
		}
		fallback.ListSyncError = err.Error()
		return fallback, nil
	}

	var (
		savedKeys    []model.UserSub2APIKey
		savedState   model.UserSub2APIState
		stalePayload model.Sub2APIKeysPayload
		staleIgnored bool
	)
	err = repository.WithSub2APITransaction(func(tx *gorm.DB) error {
		state := model.UserSub2APIState{UserID: userID}
		_ = tx.Where("user_id = ?", userID).First(&state).Error
		if state.ListRevision != listRev {
			staleIgnored = true
			var loadErr error
			stalePayload, loadErr = loadLatestSub2APIPayloadInTx(tx, userID, true)
			return loadErr
		}

		timestamp := now()
		if _, err := applyUpstreamKeysInTx(tx, userID, upstreamKeys, nil, false, true, timestamp); err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&savedKeys).Error; err != nil {
			return err
		}
		changed, err := revalidateStoredSub2APIImageDefault(&state, savedKeys)
		if err != nil {
			return err
		}
		if changed || state.CreatedAt == "" {
			state.CreatedAt = firstNonEmpty(state.CreatedAt, timestamp)
			state.UpdatedAt = timestamp
			if err := tx.Save(&state).Error; err != nil {
				return err
			}
		}
		savedState = state
		return nil
	})
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	if staleIgnored {
		return stalePayload, nil
	}
	return buildSub2APIPayload(savedKeys, savedState, upstreamTotal, "", false), nil
}

type gatewayModelSyncTask struct {
	keyID     int64
	plaintext string
}

type gatewayModelSyncResult struct {
	keyID  int64
	models []string
	err    error
}

func fetchGatewayModelsForKey(ctx context.Context, apiKey string) ([]string, error) {
	gatewayBase := strings.TrimRight(strings.TrimSpace(config.Cfg.Sub2APIGatewayBaseURL), "/")
	if gatewayBase == "" {
		return nil, errors.New("Sub2API 网关地址未配置")
	}
	endpoint := gatewayBase
	if !strings.HasSuffix(strings.ToLower(endpoint), "/v1") {
		endpoint += "/v1"
	}
	endpoint += "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	req.Header.Set("Accept", "application/json")
	resp, err := sub2APIGatewayModelsClient.Do(req)
	if err != nil {
		return nil, errors.New("连接 Sub2API 网关拉取模型失败")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, errors.New("读取网关模型响应失败")
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, errors.New("网关拒绝该 API Key 认证")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("网关返回 HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, errors.New("解析网关模型列表失败")
	}
	ids := make([]string, 0, len(payload.Data))
	for _, item := range payload.Data {
		if trimmed := strings.TrimSpace(item.ID); trimmed != "" {
			ids = append(ids, trimmed)
		}
	}
	return normalizeUniqueModels(ids), nil
}

// ConfirmEnabledSub2APIKeys 核验勾选的 Key 归属与状态，加密持久化已启用 Key，并逐把向固定网关拉取模型列表。
func ConfirmEnabledSub2APIKeys(ctx context.Context, userID string, sub2apiToken string, selectedKeyIDs []int64, meta Sub2APIClientMeta) (model.Sub2APIKeysPayload, error) {
	userID = strings.TrimSpace(userID)
	if err := verifySub2APITokenMatchesUser(userID, sub2apiToken); err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	listRev, revision, err := claimSub2APIRevisions(userID, true, true)
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}

	upstreamKeys, upstreamTotal, err := fetchAllSub2APIUpstreamKeys(ctx, userID, sub2apiToken, meta)
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	upstreamByID := make(map[int64]sub2APIUpstreamKey, len(upstreamKeys))
	for _, item := range upstreamKeys {
		upstreamByID[item.ID] = item
	}

	selectedSet := make(map[int64]bool, len(selectedKeyIDs))
	for _, id := range selectedKeyIDs {
		if id <= 0 {
			continue
		}
		up, exists := upstreamByID[id]
		if !exists {
			return model.Sub2APIKeysPayload{}, statusError{status: http.StatusBadRequest, message: fmt.Sprintf("所选 API Key #%d 不属于当前账号或已删除", id)}
		}
		if _, available := resolveUpstreamKeyStatus(up); !available {
			return model.Sub2APIKeysPayload{}, statusError{status: http.StatusBadRequest, message: fmt.Sprintf("API Key「%s」当前不可用，无法启用", firstNonEmpty(up.Name, strconv.FormatInt(up.ID, 10)))}
		}
		if strings.TrimSpace(up.Key) == "" {
			return model.Sub2APIKeysPayload{}, statusError{status: http.StatusBadGateway, message: fmt.Sprintf("Sub2API 未返回 API Key「%s」的可用凭据", firstNonEmpty(up.Name, strconv.FormatInt(up.ID, 10)))}
		}
		selectedSet[id] = true
	}

	var (
		syncTasks    []gatewayModelSyncTask
		stalePayload model.Sub2APIKeysPayload
		staleIgnored bool
	)
	err = repository.WithSub2APITransaction(func(tx *gorm.DB) error {
		state := model.UserSub2APIState{UserID: userID}
		_ = tx.Where("user_id = ?", userID).First(&state).Error
		if state.SyncRevision != revision {
			staleIgnored = true
			var loadErr error
			stalePayload, loadErr = loadLatestSub2APIPayloadInTx(tx, userID, true)
			return loadErr
		}

		timestamp := now()
		var applyErr error
		syncTasks, applyErr = applyUpstreamKeysInTx(tx, userID, upstreamKeys, selectedSet, true, state.ListRevision == listRev, timestamp)
		if applyErr != nil {
			return applyErr
		}

		var currentKeys []model.UserSub2APIKey
		if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&currentKeys).Error; err != nil {
			return err
		}
		if _, err := revalidateStoredSub2APIImageDefault(&state, currentKeys); err != nil {
			return err
		}
		state.CreatedAt = firstNonEmpty(state.CreatedAt, timestamp)
		state.UpdatedAt = timestamp
		return tx.Save(&state).Error
	})
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	if staleIgnored {
		return stalePayload, nil
	}

	return executeModelSyncForRevision(ctx, userID, revision, syncTasks, upstreamTotal, "")
}

// RefreshEnabledSub2APIKeyModels 手动触发已启用 Key 的模型刷新；如提供 sub2apiToken 则先同步上游 Key 可用状态。
func RefreshEnabledSub2APIKeyModels(ctx context.Context, userID string, sub2apiToken string, meta Sub2APIClientMeta) (model.Sub2APIKeysPayload, error) {
	userID = strings.TrimSpace(userID)
	hasToken := strings.TrimSpace(sub2apiToken) != ""
	if hasToken {
		if err := verifySub2APITokenMatchesUser(userID, sub2apiToken); err != nil {
			return model.Sub2APIKeysPayload{}, err
		}
	}
	listRev, revision, err := claimSub2APIRevisions(userID, hasToken, true)
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}

	var (
		upstreamKeys  []sub2APIUpstreamKey
		upstreamTotal int
		listSyncError string
	)
	if hasToken {
		fetchedKeys, fetchedTotal, fetchErr := fetchAllSub2APIUpstreamKeys(ctx, userID, sub2apiToken, meta)
		if fetchErr != nil {
			if st, ok := fetchErr.(interface{ HTTPStatus() int }); ok && st.HTTPStatus() == http.StatusUnauthorized {
				return model.Sub2APIKeysPayload{}, fetchErr
			}
			listSyncError = fetchErr.Error()
		} else {
			upstreamKeys = fetchedKeys
			upstreamTotal = fetchedTotal
		}
	}

	var (
		syncTasks    []gatewayModelSyncTask
		stalePayload model.Sub2APIKeysPayload
		staleIgnored bool
	)
	err = repository.WithSub2APITransaction(func(tx *gorm.DB) error {
		state := model.UserSub2APIState{UserID: userID}
		_ = tx.Where("user_id = ?", userID).First(&state).Error
		if state.SyncRevision != revision {
			staleIgnored = true
			var loadErr error
			stalePayload, loadErr = loadLatestSub2APIPayloadInTx(tx, userID, true)
			return loadErr
		}

		timestamp := now()
		if hasToken && listSyncError == "" && state.ListRevision == listRev {
			if _, applyErr := applyUpstreamKeysInTx(tx, userID, upstreamKeys, nil, false, true, timestamp); applyErr != nil {
				return applyErr
			}
		}

		var allKeys []model.UserSub2APIKey
		if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&allKeys).Error; err != nil {
			return err
		}
		if _, err := revalidateStoredSub2APIImageDefault(&state, allKeys); err != nil {
			return err
		}
		state.CreatedAt = firstNonEmpty(state.CreatedAt, timestamp)
		state.UpdatedAt = timestamp
		if err := tx.Save(&state).Error; err != nil {
			return err
		}

		for _, k := range allKeys {
			if !k.Enabled || !keyRecordAvailable(k) {
				continue
			}
			plain, decErr := decryptSub2APIKey(userID, k.KeyID, k.Ciphertext)
			if decErr != nil {
				return decErr
			}
			syncTasks = append(syncTasks, gatewayModelSyncTask{keyID: k.KeyID, plaintext: plain})
		}
		return nil
	})
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	if staleIgnored {
		return stalePayload, nil
	}
	return executeModelSyncForRevision(ctx, userID, revision, syncTasks, upstreamTotal, listSyncError)
}

func executeModelSyncForRevision(ctx context.Context, userID string, revision int64, tasks []gatewayModelSyncTask, upstreamTotal int, listSyncError string) (model.Sub2APIKeysPayload, error) {
	results := make(map[int64]gatewayModelSyncResult, len(tasks))
	for _, task := range tasks {
		models, err := fetchGatewayModelsForKey(ctx, task.plaintext)
		results[task.keyID] = gatewayModelSyncResult{keyID: task.keyID, models: models, err: err}
	}

	var (
		finalKeys    []model.UserSub2APIKey
		finalState   model.UserSub2APIState
		staleIgnored bool
	)
	err := repository.WithSub2APITransaction(func(tx *gorm.DB) error {
		state := model.UserSub2APIState{UserID: userID}
		if err := tx.Where("user_id = ?", userID).First(&state).Error; err != nil {
			return err
		}
		if state.SyncRevision != revision {
			// 已有更新的确认/同步请求抢先提交，丢弃本次过期的模型同步结果。
			staleIgnored = true
			finalState = state
			return tx.Where("user_id = ?", userID).Order("key_id asc").Find(&finalKeys).Error
		}

		timestamp := now()
		var keys []model.UserSub2APIKey
		if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&keys).Error; err != nil {
			return err
		}
		for i := range keys {
			res, tracked := results[keys[i].KeyID]
			if !tracked || !keys[i].Enabled {
				continue
			}
			if res.err == nil {
				keys[i].ModelsJSON = encodeModelsJSON(res.models)
				keys[i].LastSyncedAt = timestamp
				keys[i].SyncStale = false
				keys[i].SyncError = ""
			} else {
				keys[i].SyncError = res.err.Error()
				if keys[i].LastSyncedAt != "" {
					keys[i].SyncStale = true
				} else {
					keys[i].ModelsJSON = "[]"
					keys[i].SyncStale = false
				}
			}
			keys[i].UpdatedAt = timestamp
			if err := tx.Save(&keys[i]).Error; err != nil {
				return err
			}
		}

		if _, err := revalidateStoredSub2APIImageDefault(&state, keys); err != nil {
			return err
		}
		state.UpdatedAt = timestamp
		if err := tx.Save(&state).Error; err != nil {
			return err
		}
		finalKeys = keys
		finalState = state
		return nil
	})
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	return buildSub2APIPayload(finalKeys, finalState, upstreamTotal, listSyncError, staleIgnored), nil
}

func validateSub2APIImageDefault(item model.Sub2APIDefaultItem, keys []model.UserSub2APIKey) (model.Sub2APIDefaultItem, error) {
	modelName := strings.TrimSpace(item.Model)
	if item.KeyID == 0 {
		if modelName != "" {
			return model.Sub2APIDefaultItem{}, statusError{status: http.StatusBadRequest, message: "请先选择已启用的 API Key"}
		}
		return model.Sub2APIDefaultItem{}, nil
	}
	index := slices.IndexFunc(keys, func(key model.UserSub2APIKey) bool { return item.KeyID == key.KeyID })
	if index < 0 || !keys[index].Enabled || !keyRecordAvailable(keys[index]) {
		return model.Sub2APIDefaultItem{}, statusError{status: http.StatusBadRequest, message: "所选 API Key 未启用、不可用或不属于当前用户"}
	}
	key := keys[index]
	if !IsSub2APIImageModel(modelName, Sub2APIProtocolForPlatform(key.Platform)) {
		return model.Sub2APIDefaultItem{}, statusError{status: http.StatusBadRequest, message: "请选择所选 API Key 支持的生图模型"}
	}
	models := decodeModelsJSON(key.ModelsJSON)
	if !slices.Contains(models, modelName) {
		return model.Sub2APIDefaultItem{}, statusError{status: http.StatusBadRequest, message: fmt.Sprintf("所选 API Key「%s」不包含可用模型 %s", firstNonEmpty(key.Name, strconv.FormatInt(key.KeyID, 10)), modelName)}
	}
	return model.Sub2APIDefaultItem{KeyID: item.KeyID, Model: modelName}, nil
}

// SaveSub2APIDefaults 校验并保存当前用户的生图默认组合。
func SaveSub2APIDefaults(userID string, input model.Sub2APIDefaults) (model.Sub2APIKeysPayload, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return model.Sub2APIKeysPayload{}, statusError{status: http.StatusUnauthorized, message: "未登录或权限不足"}
	}

	var (
		savedKeys  []model.UserSub2APIKey
		savedState model.UserSub2APIState
	)
	err := repository.WithSub2APITransaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Order("key_id asc").Find(&savedKeys).Error; err != nil {
			return err
		}
		image, err := validateSub2APIImageDefault(input.Image, savedKeys)
		if err != nil {
			return err
		}

		state := model.UserSub2APIState{UserID: userID}
		if err := tx.Where("user_id = ?", userID).First(&state).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		timestamp := now()
		if err := writeSub2APIImageDefault(&state, image); err != nil {
			return err
		}
		state.CreatedAt = firstNonEmpty(state.CreatedAt, timestamp)
		state.UpdatedAt = timestamp
		if err := tx.Save(&state).Error; err != nil {
			return err
		}
		savedState = state
		return nil
	})
	if err != nil {
		return model.Sub2APIKeysPayload{}, err
	}
	return buildSub2APIPayload(savedKeys, savedState, len(savedKeys), "", false), nil
}

// SelectUserSub2APIChannel 校验当前用户已启用 Key 与模型组合，解密凭据并构造固定指向 Sub2APIGatewayBaseURL 的通道。
func SelectUserSub2APIChannel(userID string, keyRef string, modelName string) (model.ModelChannel, int64, error) {
	userID = strings.TrimSpace(userID)
	modelName = strings.TrimSpace(modelName)
	if userID == "" {
		return model.ModelChannel{}, 0, statusError{status: http.StatusUnauthorized, message: "请先登录"}
	}
	keyID, ok := ParseSub2APIKeyChannelID(keyRef)
	if !ok {
		return model.ModelChannel{}, 0, statusError{status: http.StatusBadRequest, message: "请先选择已启用的 Sub2API API Key"}
	}
	if modelName == "" {
		return model.ModelChannel{}, 0, statusError{status: http.StatusBadRequest, message: "缺少模型名称"}
	}
	record, found, err := repository.GetUserSub2APIKey(userID, keyID)
	if err != nil {
		return model.ModelChannel{}, 0, err
	}
	if !found || !record.Enabled || !keyRecordAvailable(record) {
		return model.ModelChannel{}, 0, statusError{status: http.StatusForbidden, message: "所选 Sub2API API Key 未启用或无权使用"}
	}
	models := decodeModelsJSON(record.ModelsJSON)
	if !slices.Contains(models, modelName) {
		return model.ModelChannel{}, 0, statusError{status: http.StatusBadRequest, message: "所选 Sub2API API Key 不支持该模型"}
	}
	plainKey, err := decryptSub2APIKey(userID, keyID, record.Ciphertext)
	if err != nil {
		return model.ModelChannel{}, 0, statusError{status: http.StatusInternalServerError, message: "解密 Sub2API API Key 凭据失败"}
	}
	gatewayBase := strings.TrimRight(strings.TrimSpace(config.Cfg.Sub2APIGatewayBaseURL), "/")
	if gatewayBase == "" {
		return model.ModelChannel{}, 0, statusError{status: http.StatusInternalServerError, message: "Sub2API 网关地址未配置"}
	}
	displayName := firstNonEmpty(strings.TrimSpace(record.Name), fmt.Sprintf("Key #%d", record.KeyID))
	if record.GroupName != "" {
		displayName = displayName + " · " + record.GroupName
	}
	return model.ModelChannel{
		ID:       FormatSub2APIKeyChannelID(record.KeyID),
		Protocol: Sub2APIProtocolForPlatform(record.Platform),
		Name:     displayName,
		BaseURL:  gatewayBase,
		APIKey:   plainKey,
		Models:   models,
		Weight:   1,
		Timeout:  600,
		Enabled:  true,
		Remark:   strings.TrimSpace(record.Platform),
	}, record.KeyID, nil
}

// DecryptEnabledSub2APIKeyForTask 供后台视频任务轮询使用：仅校验任务所属用户的原 Key 当前仍启用且凭据可解密，不耦合当前默认设置或最新模型列表。
func DecryptEnabledSub2APIKeyForTask(userID string, keyID int64) (model.ModelChannel, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" || keyID <= 0 {
		return model.ModelChannel{}, errors.New("凭据不可用：视频任务未绑定有效的 Sub2API API Key")
	}
	record, found, err := repository.GetUserSub2APIKey(userID, keyID)
	if err != nil {
		return model.ModelChannel{}, err
	}
	if !found || !record.Enabled || !keyRecordAvailable(record) {
		return model.ModelChannel{}, errors.New("凭据不可用：原 Sub2API API Key 已停用或已被删除")
	}
	plainKey, err := decryptSub2APIKey(userID, keyID, record.Ciphertext)
	if err != nil {
		return model.ModelChannel{}, errors.New("凭据不可用：原 Sub2API API Key 解密失败")
	}
	gatewayBase := strings.TrimRight(strings.TrimSpace(config.Cfg.Sub2APIGatewayBaseURL), "/")
	if gatewayBase == "" {
		return model.ModelChannel{}, errors.New("Sub2API 网关地址未配置")
	}
	return model.ModelChannel{
		ID:       FormatSub2APIKeyChannelID(record.KeyID),
		Protocol: Sub2APIProtocolForPlatform(record.Platform),
		Name:     firstNonEmpty(strings.TrimSpace(record.Name), fmt.Sprintf("Key #%d", record.KeyID)),
		BaseURL:  gatewayBase,
		APIKey:   plainKey,
		Weight:   1,
		Timeout:  600,
		Enabled:  true,
		Remark:   strings.TrimSpace(record.Platform),
	}, nil
}

// IsSub2APIGatewayURL 判断给定地址是否属于当前部署固定的 Sub2API 网关基址，防止向外部地址转发 Key。
func IsSub2APIGatewayURL(rawURL string) bool {
	gatewayBase := strings.TrimSpace(config.Cfg.Sub2APIGatewayBaseURL)
	if gatewayBase == "" || strings.TrimSpace(rawURL) == "" {
		return false
	}
	gwParsed, err1 := url.Parse(gatewayBase)
	targetParsed, err2 := url.Parse(strings.TrimSpace(rawURL))
	if err1 != nil || err2 != nil || gwParsed.Host == "" || targetParsed.Host == "" {
		return false
	}
	if !strings.EqualFold(gwParsed.Scheme, targetParsed.Scheme) || !strings.EqualFold(gwParsed.Host, targetParsed.Host) {
		return false
	}
	gwPath := strings.TrimRight(gwParsed.Path, "/")
	if gwPath == "" {
		return true
	}
	targetPath := strings.TrimRight(targetParsed.Path, "/")
	return targetPath == gwPath || strings.HasPrefix(targetPath, gwPath+"/")
}
