package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

const userModelChannelHeader = "X-User-Model-Channel-ID"
const sub2APIKeyIDHeader = "X-Sub2API-Key-ID"

const textGenerationPaused = "独立 AI 文本生成已暂停"

func isSub2APIChannel(channel model.ModelChannel) bool {
	return strings.HasPrefix(strings.TrimSpace(channel.ID), "sub2api-key:")
}

func isTrustedChannelTargetURL(channel model.ModelChannel, targetURL string) bool {
	if !isSub2APIChannel(channel) {
		return true
	}
	return service.IsSub2APIGatewayURL(targetURL)
}

func selectAIRequestChannelWithKey(user model.AuthUser, modelName string, channelID string, userChannelID string, sub2apiKeyHeader string) (model.ModelChannel, string, int64, error) {
	keyRef := firstNonEmpty(strings.TrimSpace(sub2apiKeyHeader), strings.TrimSpace(userChannelID), strings.TrimSpace(channelID))
	channel, keyID, err := service.SelectUserSub2APIChannel(user.ID, keyRef, modelName)
	if err != nil {
		return model.ModelChannel{}, "", 0, err
	}
	return channel, channel.ID, keyID, nil
}

func failAIChannelSelect(w http.ResponseWriter, err error, fallback string) {
	if safe, ok := err.(interface{ SafeMessage() string }); ok {
		if st, hasStatus := err.(interface{ HTTPStatus() int }); hasStatus && st.HTTPStatus() > 0 {
			FailWithStatus(w, st.HTTPStatus(), safe.SafeMessage())
			return
		}
		Fail(w, safe.SafeMessage())
		return
	}
	message := strings.TrimSpace(err.Error())
	switch message {
	case "当前账号未开放云端渠道", "请先登录", "缺少模型名称", "缺少模型渠道", "本地渠道不存在", "本地渠道配置不完整", "本地渠道不支持该模型", "指定模型渠道不可用", "模型未开放":
		Fail(w, message)
	default:
		Fail(w, fallback)
	}
}

func AIImagesGenerations(w http.ResponseWriter, r *http.Request) {
	proxyAIRequest(w, r, "/images/generations")
}

func AIImagesEdits(w http.ResponseWriter, r *http.Request) {
	proxyAIRequest(w, r, "/images/edits")
}

func AIChatCompletions(w http.ResponseWriter, r *http.Request) {
	proxyAIRequest(w, r, "/chat/completions")
}

func AIResponses(w http.ResponseWriter, r *http.Request) {
	proxyAIRequest(w, r, "/responses")
}

func AIVideos(w http.ResponseWriter, _ *http.Request) {
	FailWithStatus(w, http.StatusForbidden, "视频生成已暂停")
}

func AIVideo(w http.ResponseWriter, r *http.Request, id string) {
	if serveAIVideoTask(w, r, id) {
		return
	}
	if isClientVideoTaskID(id) {
		OK(w, map[string]any{"id": id, "task_id": id, "object": "video", "status": "queued", "progress": 0})
		return
	}
	proxyAIGetRequest(w, r, "/videos/"+id)
}

func AIVideoContent(w http.ResponseWriter, r *http.Request, id string) {
	if serveStoredVideoTaskContent(w, r, id) {
		return
	}
	proxyAIGetRequest(w, r, "/videos/"+id+"/content")
}

func proxyAIGetRequest(w http.ResponseWriter, r *http.Request, path string) {
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	modelName := r.URL.Query().Get("model")
	if strings.TrimSpace(modelName) == "" {
		modelName = "Agnes-Video-V2.0"
	}
	channel, _, _, err := selectAIRequestChannelWithKey(user, modelName, r.Header.Get("X-Model-Channel-ID"), r.Header.Get(userModelChannelHeader), r.Header.Get(sub2APIKeyIDHeader))
	if err != nil {
		log.Printf("AI proxy select channel failed: model=%s err=%v", modelName, err)
		failAIChannelSelect(w, err, "AI 接口请求失败")
		return
	}
	proxyAIGetWithChannel(w, r, path, modelName, channel, user)
}

func proxyAIGetWithChannel(w http.ResponseWriter, r *http.Request, path, modelName string, channel model.ModelChannel, user model.AuthUser) {
	startedAt := time.Now()
	upstreamPath := resolveAIProxyPath(channel, modelName, path)
	method := http.MethodGet
	request, err := http.NewRequest(method, resolveAIProxyURL(channel, modelName, upstreamPath), nil)
	if err != nil || !isTrustedChannelTargetURL(channel, request.URL.String()) {
		Fail(w, "AI 接口请求失败")
		return
	}
	service.SetModelChannelAuthHeader(request, channel)
	copyAIResponse(w, request, channel, aiLogContext{StartedAt: startedAt, Endpoint: path, Method: method, Model: modelName, Channel: channel, UserID: user.ID, UserDisplayName: firstNonEmpty(user.DisplayName, user.Username), RequestBody: summarizeQueryParams(r.URL.Query())}, nil)
}

func proxyAIRequest(w http.ResponseWriter, r *http.Request, path string) {
	startedAt := time.Now()
	body, contentType, modelName, err := readAIRequest(r)
	if err != nil {
		log.Printf("AI proxy request read failed: %v", err)
		Fail(w, "AI 接口请求失败")
		return
	}
	user, ok := service.UserFromContext(r.Context())
	if !ok {
		Fail(w, "未登录或权限不足")
		return
	}
	imageModes := aiImageRequestModesFor(path, modelName, body)
	if imageModes == 0 {
		FailWithStatus(w, http.StatusForbidden, textGenerationPaused)
		return
	}
	channel, _, _, err := selectAIRequestChannelWithKey(user, modelName, r.Header.Get("X-Model-Channel-ID"), r.Header.Get(userModelChannelHeader), r.Header.Get(sub2APIKeyIDHeader))
	if err != nil {
		log.Printf("AI proxy select channel failed: model=%s err=%v", modelName, err)
		failAIChannelSelect(w, err, "AI 接口请求失败")
		return
	}
	if !imageModes.allowsChannel(channel, path, modelName, body) {
		FailWithStatus(w, http.StatusForbidden, textGenerationPaused)
		return
	}
	if serveParameterTranslation(w, r, body, path, channel, user, startedAt) {
		return
	}
	upstreamPath := resolveAIProxyPath(channel, modelName, path)
	prepared, err := prepareAIProtocolRequest(aiProtocolRequest{
		mode: aiProtocolProxyRequest, body: body, contentType: contentType, modelName: modelName,
		channel: channel, endpoint: path, path: upstreamPath,
	})
	if err != nil {
		log.Printf("AI proxy normalize %s request failed: model=%s err=%v", prepared.failureLabel, modelName, err)
		message := "AI 接口请求失败"
		if prepared.failureLabel == "AutoDL" {
			message = err.Error()
		}
		Fail(w, message)
		return
	}
	ctx := context.Background()
	if r.Header.Get("X-Canvas-Node-Request") == "true" {
		ctx = r.Context()
	}
	if ctx.Err() != nil {
		return
	}
	body, contentType, upstreamPath = prepared.body, prepared.contentType, prepared.path
	targetURL := service.BuildModelChannelURL(channel, upstreamPath)
	if !isTrustedChannelTargetURL(channel, targetURL) {
		Fail(w, "目标地址不在允许的 Sub2API 网关范围内")
		return
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		log.Printf("AI proxy build request failed: url=%s err=%v", service.BuildModelChannelURL(channel, upstreamPath), err)
		Fail(w, "AI 接口请求失败")
		return
	}
	service.SetModelChannelAuthHeader(request, channel)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	copyAIResponse(w, request, channel, aiLogContext{
		StartedAt:       startedAt,
		Endpoint:        path,
		Method:          http.MethodPost,
		Model:           modelName,
		Channel:         channel,
		UserID:          user.ID,
		UserDisplayName: firstNonEmpty(user.DisplayName, user.Username),
		RequestBody:     summarizeAIRequest(body, contentType),
	}, nil)
}

type aiImageRequestModes uint8

const (
	compatibleImageRequest aiImageRequestModes = 1 << iota
	geminiImageRequest
)

func (modes aiImageRequestModes) allowsChannel(channel model.ModelChannel, endpoint, modelName string, body []byte) bool {
	if !service.IsGeminiChannel(channel) || endpoint == "/responses" {
		return modes&compatibleImageRequest != 0
	}
	if endpoint == "/chat/completions" {
		return modes&geminiImageRequest != 0
	}
	// Gemini maps the dedicated image paths to the shared generateContent action.
	return chatImageRequestModes(modelName, body)&geminiImageRequest != 0
}

func requestsImageModality(modalities []string, imageModel bool) bool {
	if modalities == nil {
		return imageModel
	}
	return slices.ContainsFunc(modalities, func(modality string) bool { return strings.EqualFold(modality, "image") })
}

func chatImageRequestModes(modelName string, body []byte) aiImageRequestModes {
	var payload struct {
		Modalities       []string `json:"modalities"`
		GenerationConfig struct {
			ResponseModalities []string `json:"responseModalities"`
		} `json:"generationConfig"`
		NativeConfig struct {
			ResponseModalities []string `json:"response_modalities"`
		} `json:"generation_config"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return 0
	}
	var modes aiImageRequestModes
	modalities := payload.GenerationConfig.ResponseModalities
	if modalities == nil {
		modalities = payload.NativeConfig.ResponseModalities
	}
	imageModel := payload.Modalities == nil && modalities == nil && service.IsSub2APIImageModel(modelName, "")
	if requestsImageModality(payload.Modalities, imageModel) {
		modes |= compatibleImageRequest
	}
	if requestsImageModality(modalities, imageModel) {
		modes |= geminiImageRequest
	}
	return modes
}

func aiImageRequestModesFor(endpoint, modelName string, body []byte) aiImageRequestModes {
	switch endpoint {
	case "/chat/completions":
		return chatImageRequestModes(modelName, body)
	case "/responses":
		if isResponsesImageRequest(modelName, body) {
			return compatibleImageRequest
		}
		return 0
	default:
		return compatibleImageRequest | geminiImageRequest
	}
}

func isResponsesImageRequest(modelName string, body []byte) bool {
	type tool struct {
		Type string `json:"type"`
	}
	var payload struct {
		Tools      []tool          `json:"tools"`
		ToolChoice json.RawMessage `json:"tool_choice"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return false
	}
	if len(payload.Tools) == 0 && len(payload.ToolChoice) == 0 {
		return service.IsSub2APIImageModel(modelName, "")
	}
	var choice tool
	if json.Unmarshal(payload.ToolChoice, &choice) == nil && choice.Type == "image_generation" {
		return slices.ContainsFunc(payload.Tools, func(candidate tool) bool { return candidate.Type == "image_generation" })
	}
	if len(payload.Tools) != 1 || payload.Tools[0].Type != "image_generation" {
		return false
	}
	if len(payload.ToolChoice) == 0 {
		return true
	}
	var mode string
	return json.Unmarshal(payload.ToolChoice, &mode) == nil && (mode == "auto" || mode == "required")
}

func geminiStreamRequested(body []byte) bool {
	var payload struct {
		Stream *bool `json:"stream"`
	}
	return json.Unmarshal(body, &payload) == nil && payload.Stream != nil && *payload.Stream
}

type aiLogContext struct {
	StartedAt       time.Time
	Endpoint        string
	Method          string
	Model           string
	Channel         model.ModelChannel
	UserID          string
	UserDisplayName string
	RequestBody     string
	OutcomeKnown    bool
}

func copyAIResponse(w http.ResponseWriter, request *http.Request, channel model.ModelChannel, logContext aiLogContext, onFailure func()) {
	response, err := service.HTTPClientForChannel(channel).Do(request)
	if err != nil {
		log.Printf("AI proxy request failed: url=%s err=%v", request.URL.String(), err)
		if onFailure != nil {
			onFailure()
		}
		saveAIProxyLog(logContext, 0, "", err.Error())
		Fail(w, "AI 接口请求失败")
		return
	}
	defer response.Body.Close()

	if response.StatusCode >= http.StatusBadRequest {
		payload, _ := io.ReadAll(io.LimitReader(response.Body, 256*1024))
		log.Printf("AI upstream error: url=%s status=%d body=%s", request.URL.String(), response.StatusCode, strings.TrimSpace(string(payload)))
		if onFailure != nil {
			onFailure()
		}
		saveAIProxyLog(logContext, response.StatusCode, string(payload), strings.TrimSpace(string(payload)))
		message := readUpstreamAIErrorMessage(payload, response.StatusCode)
		Fail(w, message)
		return
	}

	if copyAIProtocolResponse(w, response, request, channel, logContext, onFailure) {
		return
	}

	for key, values := range response.Header {
		if strings.EqualFold(key, "Content-Length") {
			continue
		}
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	responseBody := copyAIResponseBody(w, response.Body, !strings.HasPrefix(strings.ToLower(response.Header.Get("Content-Type")), "video/"))
	saveAIProxyLog(logContext, response.StatusCode, responseBody, "")
}

func copyAIResponseBody(w http.ResponseWriter, body io.Reader, capture bool) string {
	flusher, canFlush := w.(http.Flusher)
	buffer := make([]byte, 32*1024)
	var logBuffer strings.Builder
	for {
		n, err := body.Read(buffer)
		if n > 0 {
			if _, writeErr := w.Write(buffer[:n]); writeErr != nil {
				return logBuffer.String()
			}
			if capture && logBuffer.Len() < 64*1024 {
				_, _ = logBuffer.Write(buffer[:min(n, 64*1024-logBuffer.Len())])
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if err != nil {
			return logBuffer.String()
		}
	}
}

func saveAIProxyLog(context aiLogContext, status int, responseBody string, errorMessage string) {
	if context.StartedAt.IsZero() {
		context.StartedAt = time.Now()
	}
	if service.IsGeminiChannel(context.Channel) {
		if context.Endpoint == "/images/generations" || context.Endpoint == "/images/edits" {
			responseBody = "[redacted Gemini media response]"
		} else if strings.TrimSpace(responseBody) != "" {
			responseBody = summarizeAIRequest([]byte(responseBody), "application/json")
		}
	}
	service.SaveAICallLog(service.AICallLogInput{
		UserID:          context.UserID,
		UserDisplayName: context.UserDisplayName,
		Endpoint:        context.Endpoint,
		Method:          context.Method,
		Model:           context.Model,
		ChannelID:       context.Channel.ID,
		ChannelName:     context.Channel.Name,
		Status:          status,
		DurationMs:      time.Since(context.StartedAt).Milliseconds(),
		RequestBody:     context.RequestBody,
		ResponseBody:    responseBody,
		Error:           errorMessage,
		OutcomeKnown:    context.OutcomeKnown,
	})
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func summarizeAIRequest(body []byte, contentType string) string {
	if strings.HasPrefix(contentType, "multipart/form-data") {
		return summarizeMultipartAIRequest(body, contentType)
	}
	var payload any
	if err := json.Unmarshal(body, &payload); err == nil {
		redactLargeImages(&payload)
		if encoded, err := json.MarshalIndent(payload, "", "  "); err == nil {
			return string(encoded)
		}
	}
	return string(body)
}

func summarizeQueryParams(values map[string][]string) string {
	if len(values) == 0 {
		return ""
	}
	encoded, _ := json.MarshalIndent(values, "", "  ")
	return string(encoded)
}

func summarizeMultipartAIRequest(body []byte, contentType string) string {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "multipart/form-data"
	}
	form, err := multipart.NewReader(bytes.NewReader(body), params["boundary"]).ReadForm(32 << 20)
	if err != nil {
		return "multipart/form-data"
	}
	defer form.RemoveAll()
	summary := map[string]any{"fields": form.Value}
	files := []map[string]any{}
	for field, headers := range form.File {
		for _, header := range headers {
			files = append(files, map[string]any{"field": field, "filename": header.Filename, "size": header.Size, "contentType": header.Header.Get("Content-Type")})
		}
	}
	summary["files"] = files
	encoded, _ := json.MarshalIndent(summary, "", "  ")
	return string(encoded)
}

func readUpstreamAIErrorMessage(body []byte, statusCode int) string {
	var payload struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Msg     string `json:"msg"`
		Message string `json:"message"`
	}
	if len(body) > 0 && json.Unmarshal(body, &payload) == nil {
		if payload.Error != nil && strings.TrimSpace(payload.Error.Message) != "" {
			return payload.Error.Message
		}
		if strings.TrimSpace(payload.Msg) != "" {
			return payload.Msg
		}
		if strings.TrimSpace(payload.Message) != "" {
			return payload.Message
		}
	}
	if statusCode > 0 {
		return fmt.Sprintf("AI 接口请求失败：%d", statusCode)
	}
	return "AI 接口请求失败"
}

func redactLargeImages(value *any) {
	switch typed := (*value).(type) {
	case map[string]any:
		for key, item := range typed {
			if text, ok := item.(string); ok && (strings.HasPrefix(text, "data:image/") || strings.HasPrefix(text, "data:video/") || strings.HasPrefix(text, "data:audio/") || len(text) > 2048 && looksLikeBase64(text)) {
				typed[key] = fmt.Sprintf("[redacted media/string len=%d]", len(text))
				continue
			}
			redactLargeImages(&item)
			typed[key] = item
		}
	case []any:
		for index, item := range typed {
			redactLargeImages(&item)
			typed[index] = item
		}
	}
}

func looksLikeBase64(value string) bool {
	for _, char := range value[:min(len(value), 200)] {
		if !(char >= 'A' && char <= 'Z' || char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || char == '+' || char == '/' || char == '=') {
			return false
		}
	}
	return true
}

func readAIRequest(r *http.Request) ([]byte, string, string, error) {
	contentType := r.Header.Get("Content-Type")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, "", "", err
	}
	modelName := ""
	if strings.HasPrefix(contentType, "multipart/form-data") {
		modelName = readMultipartModel(body, contentType)
	} else {
		var payload struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(body, &payload)
		modelName = payload.Model
	}
	if strings.TrimSpace(modelName) == "" {
		return nil, "", "", errMissingModel
	}
	return body, contentType, modelName, nil
}

func readMultipartModel(body []byte, contentType string) string {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	form, err := reader.ReadForm(32 << 20)
	if err != nil {
		return ""
	}
	defer form.RemoveAll()
	if values := form.Value["model"]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func resolveAIProxyURL(channel model.ModelChannel, modelName string, path string) string {
	for _, adapter := range builtinAIProtocols {
		if adapter.url != nil {
			if resolved, ok := adapter.url(channel, modelName, path); ok {
				return resolved
			}
		}
	}
	return service.BuildModelChannelURL(channel, path)
}

func agnesVideoQueryID(modelName string, path string) (string, bool) {
	if !isAgnesVideoModel(modelName) || !strings.HasPrefix(path, "/videos/") || strings.HasSuffix(path, "/content") {
		return "", false
	}
	id := strings.TrimPrefix(path, "/videos/")
	if strings.HasPrefix(id, "video_") {
		return id, true
	}
	return "", false
}

func resolveAIProxyPath(channel model.ModelChannel, modelName string, path string) string {
	for _, adapter := range builtinAIProtocols {
		if adapter.path != nil {
			if resolved, ok := adapter.path(channel, modelName, path); ok {
				return resolved
			}
		}
	}
	return path
}

func isCogVideoX3Model(modelName string) bool {
	return strings.EqualFold(strings.TrimSpace(modelName), "cogvideox-3")
}

func isAgnesVideoModel(modelName string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(modelName)), "agnes-video")
}

var errMissingModel = &aiError{"缺少模型名称"}

type aiError struct {
	message string
}

func (err *aiError) Error() string {
	return err.message
}
