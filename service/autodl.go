package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tigerowo/infinite-canvas/model"
)

const autoDLAPIPath = "/api/v1/comfyui"

type autoDLInputRule struct {
	Type      string   `json:"type"`
	Required  bool     `json:"required"`
	Default   any      `json:"default,omitempty"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	Options   []struct {
		Label string `json:"label"`
	} `json:"options,omitempty"`
}

type autoDLWorkflow struct {
	UUID       string                     `json:"uuid"`
	InputRules map[string]autoDLInputRule `json:"input_rules"`
}

type autoDLMetadataEntry struct {
	data    json.RawMessage
	expires time.Time
}

var autoDLMetadataCache = struct {
	sync.Mutex
	items map[string]autoDLMetadataEntry
}{items: make(map[string]autoDLMetadataEntry)}

func IsAutoDLChannel(channel model.ModelChannel) bool {
	return strings.EqualFold(strings.TrimSpace(channel.Protocol), ModelChannelProtocolAutoDL)
}

func AutoDLModelKind(modelName string) string {
	switch strings.TrimSpace(modelName) {
	case "minimax_h3_b99_002", "minimax_h3_b99_001", "minimax_h3_b99_003_12s",
		"wan2.2animate-v4-motion_retargeting", "minimax_h3_image_audio_to_video_v2_15s",
		"minimax_h3_lightx2v_v5_15s", "minimax_h3_image_audio_to_video_v2",
		"minimax_h3_image_audio_to_video", "minimax_h3_lightx2v_v5",
		"minimax_h3_lightx2v_no_pic", "minimax_h3_lightx2v",
		"minimax_h3_zm_u24", "minimax_h3_zm_u08":
		return "video"
	default:
		return "unsupported"
	}
}

func BuildAutoDLURL(baseURL string, path string) string {
	return strings.TrimRight(strings.TrimSpace(baseURL), "/") + path
}

func AutoDLTaskPath(id string, poll bool) string {
	prefix := autoDLAPIPath + "/comfyui_workflow/"
	if poll {
		prefix += "result/"
	}
	return prefix + url.PathEscape(strings.TrimSpace(id))
}

func autoDLWorkflowDetail(baseURL string, id string) (autoDLWorkflow, error) {
	data, err := readAutoDLMetadata(baseURL, autoDLAPIPath+"/workflows/"+url.PathEscape(strings.TrimSpace(id)))
	if err != nil {
		return autoDLWorkflow{}, err
	}
	var workflow autoDLWorkflow
	if json.Unmarshal(data, &workflow) != nil || workflow.UUID != strings.TrimSpace(id) || len(workflow.InputRules) == 0 {
		return autoDLWorkflow{}, errors.New("AutoDL 工作流详情格式错误")
	}
	return workflow, nil
}

func readAutoDLMetadata(baseURL string, path string) (json.RawMessage, error) {
	parsed, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("AutoDL 渠道地址格式错误")
	}
	requestURL := BuildAutoDLURL(baseURL, path)
	autoDLMetadataCache.Lock()
	cached, found := autoDLMetadataCache.items[requestURL]
	autoDLMetadataCache.Unlock()
	if found && time.Now().Before(cached.expires) {
		return cached.data, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := SafeProxyHTTPClient().Do(request)
	if err != nil {
		return nil, fmt.Errorf("AutoDL 工作流读取失败：%w", err)
	}
	defer response.Body.Close()
	var root struct {
		Code string          `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&root) != nil {
		return nil, errors.New("AutoDL 工作流响应格式错误")
	}
	if response.StatusCode >= http.StatusBadRequest || !strings.EqualFold(root.Code, "Success") {
		return nil, errors.New(firstNonEmpty(root.Msg, root.Code, "AutoDL 工作流读取失败"))
	}
	autoDLMetadataCache.Lock()
	for entry, value := range autoDLMetadataCache.items {
		if time.Now().After(value.expires) {
			delete(autoDLMetadataCache.items, entry)
		}
	}
	autoDLMetadataCache.items[requestURL] = autoDLMetadataEntry{root.Data, time.Now().Add(10 * time.Minute)}
	autoDLMetadataCache.Unlock()
	return root.Data, nil
}

// TranslateAutoDLRequest maps generation fields using the upstream workflow rules.
func TranslateAutoDLRequest(baseURL string, modelName string, input map[string]any) ([]byte, error) {
	workflow, err := autoDLWorkflowDetail(baseURL, modelName)
	if err != nil {
		return nil, err
	}
	rules := workflow.InputRules
	output := map[string]any{}
	for source, target := range map[string]string{
		"prompt": "prompt", "input": "prompt_text", "reference_audio": "prompt_simple",
		"first_frame_url": "first_frame", "last_frame_url": "last_frame",
	} {
		if _, exists := rules[target]; exists {
			if value := autoDLString(input[source]); value != "" {
				output[target] = value
			}
		}
	}
	for source, prefix := range map[string]string{"input_reference": "ref_image", "audio_reference": "ref_audio", "video_reference": "ref_video"} {
		values := autoDLStrings(input[source+"[]"])
		limit := 0
		for field := range rules {
			if field == prefix || strings.HasPrefix(field, prefix+"_") {
				limit++
			}
		}
		if limit > 0 && len(values) > limit {
			return nil, fmt.Errorf("AutoDL 当前工作流最多支持 %d 个 %s 参考素材", limit, source)
		}
		for index, item := range values {
			field := prefix + "_" + strconv.Itoa(index)
			if _, exists := rules[prefix]; exists && index == 0 {
				field = prefix
			}
			if _, exists := rules[field]; exists {
				output[field] = item
			}
		}
	}
	for _, field := range []string{"duration", "audio_duration"} {
		if rule, exists := rules[field]; exists {
			value := autoDLString(input["seconds"])
			if value == "" {
				value = autoDLString(rule.Default)
			}
			seconds, err := strconv.ParseFloat(value, 64)
			if err != nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
				return nil, errors.New("AutoDL 时长格式错误")
			}
			if rule.Type == "integer" {
				seconds = math.Floor(seconds)
			}
			if rule.Min != nil {
				seconds = math.Max(seconds, *rule.Min)
			}
			if rule.Max != nil {
				seconds = math.Min(seconds, *rule.Max)
			}
			output[field] = seconds
		}
	}
	if rule, exists := rules["resolution"]; exists {
		output["resolution"] = autoDLResolution(input, rule)
	}
	for field, rule := range rules {
		if rule.Required && field != "seed" && (!strings.HasPrefix(field, "emo_") || field == "emo_control_method") && autoDLString(output[field]) == "" {
			return nil, fmt.Errorf("AutoDL 缺少必填参数：%s", field)
		}
	}
	return json.Marshal(output)
}

func autoDLString(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func autoDLStrings(value any) []string {
	items, _ := value.([]any)
	result := []string{}
	for _, item := range items {
		if value := autoDLString(item); value != "" {
			result = append(result, value)
		}
	}
	return result
}

func autoDLResolution(input map[string]any, rule autoDLInputRule) string {
	quality := autoDLString(input["resolution_name"])
	if quality == "" && autoDLString(input["size"]) == "" {
		return autoDLString(rule.Default)
	}
	for _, option := range rule.Options {
		if option.Label == quality {
			return option.Label
		}
	}
	quality = strings.TrimSuffix(strings.ToLower(quality), "p")
	if quality == "2k" {
		quality = "1440"
	} else if quality == "4k" {
		quality = "2160"
	}
	target, _ := strconv.ParseFloat(quality, 64)
	if target <= 0 || math.IsNaN(target) || math.IsInf(target, 0) {
		numeric, _, _ := strings.Cut(autoDLString(rule.Default), "p")
		_, _ = fmt.Sscanf(numeric, "%f", &target)
	}
	size := strings.NewReplacer(":", "x", "*", "x").Replace(autoDLString(input["size"]))
	var width, height float64
	_, _ = fmt.Sscanf(size, "%fx%f", &width, &height)
	orientation := ""
	if width > 0 && height > 0 {
		switch {
		case width > height:
			orientation = "横"
		case width < height:
			orientation = "竖"
		default:
			orientation = "(1:1)"
		}
	}
	best, bestOrientation, distance := "", false, math.Inf(1)
	for _, option := range rule.Options {
		var pixels float64
		numeric, _, _ := strings.Cut(option.Label, "p")
		_, _ = fmt.Sscanf(numeric, "%f", &pixels)
		if strings.Contains(option.Label, "px(") {
			var width, height float64
			_, _ = fmt.Sscanf(numeric, "%f*%f", &width, &height)
			pixels = math.Min(width, height)
		}
		matchesOrientation := orientation == "" || strings.Contains(option.Label, orientation)
		delta := math.Abs(pixels - target)
		if best == "" || matchesOrientation && !bestOrientation || matchesOrientation == bestOrientation && delta < distance {
			best, bestOrientation, distance = option.Label, matchesOrientation, delta
		}
	}
	if best != "" {
		return best
	}
	return autoDLString(rule.Default)
}

type AutoDLTaskResult struct {
	ID       string
	Status   string
	URL      string
}

func ReadAutoDLTask(payload []byte) (AutoDLTaskResult, error) {
	var root struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			TaskID  string `json:"task_id"`
			Status  string `json:"status"`
			Message string `json:"message"`
			Results []struct {
				Type       string `json:"type"`
				URL        string `json:"url"`
				OutputType string `json:"output_type"`
			} `json:"results"`
		} `json:"data"`
	}
	if json.Unmarshal(payload, &root) != nil {
		return AutoDLTaskResult{}, errors.New("AutoDL 任务响应格式错误")
	}
	result := AutoDLTaskResult{ID: strings.TrimSpace(root.Data.TaskID), Status: NormalizeVideoTaskStatus(root.Data.Status)}
	if !strings.EqualFold(root.Code, "Success") {
		return result, errors.New(firstNonEmpty(root.Data.Message, root.Msg, root.Code, "AutoDL 任务生成失败"))
	}
	if result.Status == "failed" {
		return result, errors.New(firstNonEmpty(root.Data.Message, root.Msg, "AutoDL 任务生成失败"))
	}
	for _, item := range root.Data.Results {
		parsed, err := url.Parse(strings.TrimSpace(item.URL))
		if item.Type == "video" && (item.OutputType == "" || item.OutputType == "output") && err == nil && parsed.Host != "" && (parsed.Scheme == "https" || parsed.Scheme == "http") {
			result.URL = strings.TrimSpace(item.URL)
			break
		}
	}
	if result.Status == "completed" && result.URL == "" {
		return result, errors.New("AutoDL 任务完成但没有返回结果地址")
	}
	return result, nil
}
