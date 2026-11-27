package service

import (
	"net/http"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
)

const (
	ModelChannelProtocolOpenAI   = "openai"
	ModelChannelProtocolGrok2API = "grok2api"
	ModelChannelProtocolAPIMart  = "apimart"
	ModelChannelProtocolKIE      = "kie"
	ModelChannelProtocolAutoDL   = "autodl"
	ModelChannelProtocolArk      = "ark"
)

type modelProtocolAdapter struct {
	buildURL  func(model.ModelChannel, string) string
	setAuth   func(*http.Request, model.ModelChannel)
}

type modelProtocolRule struct {
	id      string
	matches func(model.ModelChannel, string) bool
}

var modelProtocolRegistry map[string]modelProtocolAdapter
var modelProtocolIDs = []string{ModelChannelProtocolOpenAI, ModelChannelProtocolGemini, ModelChannelProtocolGrok2API, ModelChannelProtocolMiniMax, ModelChannelProtocolAPIMart, ModelChannelProtocolKIE, ModelChannelProtocolMiMo, ModelChannelProtocolAutoDL, ModelChannelProtocolArk}

func init() {
	compatible := modelProtocolAdapter{
		buildURL: buildOpenAIModelChannelURL,
		setAuth: func(request *http.Request, channel model.ModelChannel) {
			request.Header.Set("Authorization", "Bearer "+channel.APIKey)
		},
	}
	modelProtocolRegistry = make(map[string]modelProtocolAdapter, 11)
	for _, id := range modelProtocolIDs {
		modelProtocolRegistry[id] = compatible
	}
	gemini := compatible
	gemini.buildURL = BuildGeminiChannelURL
	gemini.setAuth = func(request *http.Request, channel model.ModelChannel) {
		request.Header.Set("x-goog-api-key", channel.APIKey)
	}
	modelProtocolRegistry[ModelChannelProtocolGemini] = gemini

	minimax := compatible
	minimax.buildURL = func(channel model.ModelChannel, path string) string {
		return normalizeModelChannelBaseURL(channel.BaseURL) + path
	}
	modelProtocolRegistry[ModelChannelProtocolMiniMax] = minimax

	autodl := compatible
	autodl.buildURL = func(channel model.ModelChannel, path string) string {
		return BuildAutoDLURL(channel.BaseURL, path)
	}
	autodl.setAuth = func(request *http.Request, channel model.ModelChannel) {
		request.Header.Set("Authorization", channel.APIKey)
	}
	modelProtocolRegistry[ModelChannelProtocolAutoDL] = autodl
}

func modelProtocolForChannel(channel model.ModelChannel) modelProtocolAdapter {
	protocol := strings.TrimSpace(channel.Protocol)
	if adapter, ok := modelProtocolRegistry[protocol]; ok {
		return adapter
	}
	for _, id := range modelProtocolIDs {
		if strings.EqualFold(protocol, id) {
			return modelProtocolRegistry[id]
		}
	}
	return modelProtocolRegistry[ModelChannelProtocolOpenAI]
}

func IsArkChannel(channel model.ModelChannel) bool {
	return strings.EqualFold(strings.TrimSpace(channel.Protocol), ModelChannelProtocolArk)
}
