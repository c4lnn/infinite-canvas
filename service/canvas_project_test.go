package service

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/model"
	"github.com/tigerowo/infinite-canvas/repository"
)

func TestCanvasProjectStripsLegacyAgentFields(t *testing.T) {
	const marker = "CANVAS_PROJECT_STRIP_TEST_CHILD"
	if os.Getenv(marker) != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCanvasProjectStripsLegacyAgentFields$", "-test.timeout=15s", "-test.v")
		cmd.Env = append(os.Environ(), marker+"=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated canvas project test failed: %v\n%s", err, output)
		}
		return
	}

	prevCfg := config.Cfg
	config.Cfg = config.Config{
		StorageDriver: "sqlite",
		DatabaseDSN:   ":memory:",
	}
	t.Cleanup(func() { config.Cfg = prevCfg })

	db, err := repository.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	user := model.AuthUser{ID: "sub2api:7", Username: "canvas-user", Role: model.UserRoleUser}
	ctx := WithUser(context.Background(), user)

	rawWithLegacy := json.RawMessage(`{
		"id":"proj-1",
		"title":"测试画布",
		"createdAt":"2026-11-27T00:00:00Z",
		"updatedAt":"2026-11-27T01:00:00Z",
		"nodes":[{"id":"n1","type":"text","title":"T","position":{"x":0,"y":0},"width":200,"height":120}],
		"connections":[],
		"backgroundMode":"lines",
		"showImageInfo":true,
		"viewport":{"x":0,"y":0,"k":1},
		"sidePanel":{"open":true,"width":280},
		"chatSessions":[{"id":"c1"}],
		"activeChatId":"c1",
		"agentConfig":{"textApiMode":"responses"},
		"agentPanel":{"open":true,"width":390},
		"pendingAgentRequest":{"prompt":"hi"},
		"autoTitlePending":true
	}`)

	saved, err := SaveCurrentUserCanvasProject(ctx, rawWithLegacy)
	if err != nil {
		t.Fatalf("SaveCurrentUserCanvasProject failed: %v", err)
	}
	assertNoLegacyAgentFields(t, string(saved))

	synced, err := SyncCurrentUserCanvasProjects(ctx, []json.RawMessage{
		json.RawMessage(`{"id":"proj-sync","title":"同步画布","createdAt":"2026-11-27T00:00:00Z","updatedAt":"2026-11-27T02:00:00Z","nodes":[],"connections":[],"chatSessions":[{"id":"s1"}],"activeChatId":"s1","agentConfig":{},"agentPanel":{"open":false},"pendingAgentRequest":{},"autoTitlePending":false}`),
	})
	if err != nil {
		t.Fatalf("SyncCurrentUserCanvasProjects failed: %v", err)
	}
	for _, item := range synced {
		assertNoLegacyAgentFields(t, string(item))
	}

	var stored model.CanvasProject
	if err := db.First(&stored, "user_id = ? AND id = ?", user.ID, "proj-1").Error; err != nil {
		t.Fatal(err)
	}
	assertNoLegacyAgentFields(t, stored.ProjectData)

	// 模拟数据库中已存在的历史脏记录，读取接口也必须剔除旧 Agent 字段并保留正常画布字段。
	legacyRow := model.CanvasProject{
		UserID:      user.ID,
		ID:          "proj-legacy-db",
		ProjectData: `{"id":"proj-legacy-db","title":"历史画布","createdAt":"2026-11-26T00:00:00Z","updatedAt":"2026-11-26T00:00:00Z","nodes":[],"connections":[],"chatSessions":[{"id":"old"}],"activeChatId":"old","agentConfig":{},"agentPanel":{"open":true},"pendingAgentRequest":{},"autoTitlePending":true}`,
		CreatedAt:   "2026-11-26T00:00:00Z",
		UpdatedAt:   "2026-11-26T00:00:00Z",
	}
	if err := db.Create(&legacyRow).Error; err != nil {
		t.Fatal(err)
	}

	listed, err := CurrentUserCanvasProjects(ctx)
	if err != nil {
		t.Fatalf("CurrentUserCanvasProjects failed: %v", err)
	}
	if len(listed) != 3 {
		t.Fatalf("expected 3 projects, got %d", len(listed))
	}
	for _, item := range listed {
		assertNoLegacyAgentFields(t, string(item))
	}
	if !strings.Contains(string(listed[1]), `"showImageInfo":true`) {
		t.Fatalf("expected valid canvas fields to be preserved, got %s", string(listed[1]))
	}
}

func assertNoLegacyAgentFields(t *testing.T, payload string) {
	t.Helper()
	for _, field := range legacyCanvasAgentFields {
		if strings.Contains(payload, `"`+field+`"`) {
			t.Fatalf("unexpected legacy agent field %q in %s", field, payload)
		}
	}
}
