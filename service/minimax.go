package service

import (
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
)

const ModelChannelProtocolMiniMax = "minimax"

var miniMaxModels = [...]string{
	"MiniMax-H3",
}

func MiniMaxModels() []string {
	return append([]string(nil), miniMaxModels[:]...)
}

func IsMiniMaxChannel(channel model.ModelChannel) bool {
	return strings.EqualFold(strings.TrimSpace(channel.Protocol), ModelChannelProtocolMiniMax)
}

func IsMiniMaxH3ModelName(modelName string) bool {
	return strings.EqualFold(strings.TrimSpace(modelName), miniMaxModels[0])
}
