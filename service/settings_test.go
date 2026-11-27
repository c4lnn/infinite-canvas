package service

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

func TestBuildModelChannelURLNormalizesArkPlanTaskPath(t *testing.T) {
	got := BuildModelChannelURL(model.ModelChannel{BaseURL: "https://ark.cn-beijing.volces.com/api/plan/v3/contents/generations/tasks?debug=1"}, "/models")
	want := "https://ark.cn-beijing.volces.com/api/plan/v3/models"
	if got != want {
		t.Fatalf("BuildModelChannelURL = %q, want %q", got, want)
	}
}

func TestBuildModelChannelURLZhipuV4(t *testing.T) {
	tests := []struct {
		baseURL string
		path    string
		want    string
	}{
		{"https://open.bigmodel.cn/api/paas/v4", "/chat/completions", "https://open.bigmodel.cn/api/paas/v4/chat/completions"},
		{"https://open.bigmodel.cn/api/paas/v4/", "/models", "https://open.bigmodel.cn/api/paas/v4/models"},
		{"https://open.bigmodel.cn/api/paas/v4", "/images/generations", "https://open.bigmodel.cn/api/paas/v4/images/generations"},
		{"https://ark.cn-beijing.volces.com/api/plan/v3", "/chat/completions", "https://ark.cn-beijing.volces.com/api/plan/v3/chat/completions"},
		{"https://api.openai.com", "/chat/completions", "https://api.openai.com/v1/chat/completions"},
	}
	for _, tt := range tests {
		got := BuildModelChannelURL(model.ModelChannel{BaseURL: tt.baseURL}, tt.path)
		if got != tt.want {
			t.Fatalf("BuildModelChannelURL(%q, %q) = %q, want %q", tt.baseURL, tt.path, got, tt.want)
		}
	}
}

func TestSettingsDropLegacyWorkflowChannelsAndPrompts(t *testing.T) {
	const marker = "SETTINGS_NO_WORKFLOW_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSettingsDropLegacyWorkflowChannelsAndPrompts$", "-test.timeout=30s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated settings test: %v\n%s", err, output)
		}
		return
	}
	config.Cfg = config.Config{StorageDriver: "sqlite", DatabaseDSN: ":memory:"}
	db, err := repository.DB()
	if err != nil {
		t.Fatal(err)
	}
	connection, _ := db.DB()
	connection.SetMaxOpenConns(1)
	defer connection.Close()

	var payload model.Settings
	raw := []byte(`{
		"public": {
			"modelChannel": {
				"availableWorkflows": ["system|runninghub|rh|workflow|wf-1"],
				"channels": [{"id": "rh", "protocol": "runninghub"}],
				"systemPrompts": {
					"image": "image-rule",
					"video": "video-rule",
					"text": "text-rule",
					"workflow": "legacy-workflow",
					"workflowAgent": "legacy-agent"
				}
			}
		},
		"private": {
			"channels": [{"id": "rh", "protocol": "runninghub", "apiKey": "secret"}]
		}
	}`)
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveSettings(payload); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}

	admin, err := AdminSettings()
	if err != nil {
		t.Fatalf("AdminSettings: %v", err)
	}
	public, err := PublicSettings()
	if err != nil {
		t.Fatalf("PublicSettings: %v", err)
	}
	if public.ModelChannel.SystemPrompts.Image != "image-rule" ||
		public.ModelChannel.SystemPrompts.Video != "video-rule" ||
		public.ModelChannel.SystemPrompts.Text != "text-rule" {
		t.Fatalf("unexpected system prompts: %+v", public.ModelChannel.SystemPrompts)
	}

	encodedPublic, _ := json.Marshal(public)
	var publicMap map[string]any
	_ = json.Unmarshal(encodedPublic, &publicMap)
	mc := publicMap["modelChannel"].(map[string]any)
	for _, forbidden := range []string{"availableWorkflows", "channels"} {
		if _, exists := mc[forbidden]; exists {
			t.Fatalf("public.modelChannel must not expose %q: %s", forbidden, encodedPublic)
		}
	}
	prompts := mc["systemPrompts"].(map[string]any)
	for _, forbidden := range []string{"workflow", "workflowAgent"} {
		if _, exists := prompts[forbidden]; exists {
			t.Fatalf("public.modelChannel.systemPrompts must not expose %q: %s", forbidden, encodedPublic)
		}
	}

	encodedAdmin, _ := json.Marshal(admin)
	var adminMap map[string]any
	_ = json.Unmarshal(encodedAdmin, &adminMap)
	privateMap := adminMap["private"].(map[string]any)
	if _, exists := privateMap["channels"]; exists {
		t.Fatalf("admin.private must not expose channels: %s", encodedAdmin)
	}
}
