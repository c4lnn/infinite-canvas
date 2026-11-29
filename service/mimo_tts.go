package service

import (
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
)

const ModelChannelProtocolMiMo = "mimo"

func MiMoModels() []string {
	return []string{
		"mimo-v2.5",
		"mimo-v2.5-pro",
	}
}

func IsMiMoChannel(channel model.ModelChannel) bool {
	protocol := strings.ToLower(strings.TrimSpace(channel.Protocol))
	baseURL := strings.ToLower(strings.TrimSpace(channel.BaseURL))
	return protocol == ModelChannelProtocolMiMo || strings.Contains(baseURL, "xiaomimimo.com")
}
