package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/service"
)

func prepareAutoDLRequest(input aiProtocolRequest) (aiProtocolRequest, bool, error) {
	if !service.IsAutoDLChannel(input.channel) {
		return input, false, nil
	}
	input.failureLabel = "AutoDL"
	kind := service.AutoDLModelKind(input.modelName)
	if input.endpoint != "/videos" || kind != "video" {
		return input, true, errors.New("该 AutoDL 工作流不支持当前生成接口")
	}
	payload := map[string]any{}
	if json.Unmarshal(input.body, &payload) != nil {
		return input, true, errors.New("AutoDL 请求参数格式错误")
	}
	var err error
	input.body, err = service.TranslateAutoDLRequest(input.channel.BaseURL, input.modelName, payload)
	input.contentType = "application/json"
	return input, true, err
}

func transformAutoDLVideoResponse(payload []byte) []byte {
	result, err := service.ReadAutoDLTask(payload)
	output := map[string]any{"id": result.ID, "task_id": result.ID, "status": result.Status, "progress": 0}
	if err != nil {
		output["status"], output["error"] = "failed", map[string]string{"message": err.Error()}
	} else if result.URL != "" && result.Status == "completed" {
		output["video_url"], output["progress"] = result.URL, 100
	}
	encoded, _ := json.Marshal(output)
	return encoded
}

func copyAutoDLResponse(w http.ResponseWriter, response *http.Response, _ *http.Request, channel model.ModelChannel, logContext aiLogContext, onFailure func()) bool {
	if !service.IsAutoDLChannel(channel) {
		return false
	}
	if !strings.HasPrefix(logContext.Endpoint, "/videos/") {
		return false
	}
	payload, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		if onFailure != nil {
			onFailure()
		}
		saveAIProxyLog(logContext, response.StatusCode, string(payload), err.Error())
		Fail(w, err.Error())
		return true
	}
	encoded := transformAutoDLVideoResponse(payload)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(encoded)
	saveAIProxyLog(logContext, response.StatusCode, string(encoded), "")
	return true
}
