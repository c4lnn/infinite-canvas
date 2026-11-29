# Proposal

## Why

画布当前内置两条 AI 对话路径：前端直连模型的创作 Agent（含 Skill 体系、会话历史、上下文压缩、工具白名单）与经本地服务运行的 Codex（含外部 MCP 桥）。两者合计约 4600 行前端代码，并牵出后端 Agent Skill 表与接口、视频分析接口、Skill 管理后台和独立 npm 包。用户确定画布只需要手工节点编辑与节点级生成，对话式 Agent 与 Codex 不再保留，删除后可显著收敛产品面、数据结构与维护成本。

## What Changes

- **BREAKING** 删除创作 Agent：移除右侧助手面板的 API 模式、`canvas/agent/` 运行时、工具定义、Skill 路由、会话历史、上下文压缩、引用同步和 Agent 设置。
- **BREAKING** 删除 Codex 集成：移除面板 Codex 模式、本地服务连接与 RPC/EventSource 客户端、工具桥、连接教程、插件自动连接与 URL 中的 `agentUrl` / `agentToken` 处理。
- **BREAKING** 删除首页创作入口：`/` 顶部 composer（提示词、素材、Skill 选择、Agent 设置）替换为「新建画布」按钮；底部提示词展示区保留。
- **BREAKING** 删除后端 Agent Skill 能力：移除 `/api/v1/agent-skills`、`/api/agent-skills`、`/api/admin/agent-skills` 路由，`agent_skills`、`agent_skill_files` 表及默认 Skill 内嵌包，并删除后台 `/admin/skills` 页面。
- **BREAKING** 删除画布视频分析接口：移除 `/api/v1/canvas/video-analysis` 的启动、取帧和关闭路由及其 handler/service，删除前端 `canvas-video-analysis.ts`。
- **BREAKING** 删除本地 Agent 包：移除仓库内 `canvas-agent/`（含 npm 包源码、MCP 服务、插件与 Skill）、`.agents/plugins/marketplace.json` 及相关文档；已发布 npm 版本不在本变更处理。
- **BREAKING** 简化画布项目数据：`CanvasProject` 移除 `chatSessions`、`activeChatId`、`agentConfig`、`agentPanel`、`pendingAgentRequest`、`autoTitlePending`；旧本地与云端项目中的这些字段直接丢弃，不做兼容或迁移。
- 保留画布节点与连线编辑、分组与整理、撤销重做、导入导出、小地图、主题、账号同步，以及节点内图片/视频/音频生成、任务持久化与轮询、生图工作台、视频创作台、导演台、素材库和提示词库。
- 更新 `no-workflow-execution` 中「画布内置 Codex Agent 与外部 MCP 功能保持可用」的表述，使规范与删除后的实现一致。
- 同步 README、功能介绍、快速开始、Docker、系统配置、数据库说明、CHANGELOG 与进度文档。

## Capabilities

### New Capabilities

- `manual-canvas-operation`: 定义纯手工画布边界——画布不提供对话式 Agent、外部 Codex 或 Agent Skill 入口，首页只创建空白画布，节点内容生成仅由用户手动触发，项目数据与后端接口不包含 Agent 相关字段和能力。

### Modified Capabilities

- `no-workflow-execution`: 原规范在构建产物 Scenario 中声明「画布内置 Codex Agent 与外部 MCP 功能保持可用」，本变更删除该能力，需要同步修改这条 Scenario。

## Impact

- **前端**：`web/src/app/(user)/canvas/agent/` 整目录、`canvas-assistant-panel.tsx`、`canvas-assistant-composer.tsx`、`canvas-agent-skill-popover.tsx`、`canvas-codex-connect-view.tsx`、`services/api/{canvas-agent,codex-agent,canvas-video-analysis}.ts`、`app/(user)/page.tsx`、`app/(user)/canvas/page.tsx` 与 `[id]/canvas-client-page.tsx` 中的面板挂载/引用同步/执行器映射、`use-canvas-store.ts`、`types.ts`、`export-types.ts`、`utils/canvas-resource-references.ts`、`app/(admin)/admin/skills/`。`canvas-prompt-chip-input.tsx` 同时被节点提示词面板复用，保留文件，仅移除 Agent 专用引用。
- **后端**：`handler/agent_skill.go`、`handler/canvas_agent_video.go`、`service/agent_skill.go`、`service/agent_skill_defaults.go`、`service/skills/` 内嵌目录、`service/canvas_agent_video.go`、`service/canvas_video_ffmpeg.go`、`model/agent_skill.go`、`model/agent_skill_file.go`、`repository/agent_skill.go`、`router/router.go` 中相关路由、数据库迁移与 `docs/backend/backend-database.md`。
- **独立包与插件**：`canvas-agent/` 整目录、`.agents/plugins/marketplace.json`。
- **文档**：`README.md`、`docs/overview/features.md`（Agent、Codex 与本地 Agent、Codex 插件与 MCP、Agent Skill 章节）、`docs/overview/quick-start.md`、`docs/overview/docker.md`、`docs/backend/system-settings.md`、`docs/progress/todo.md`、`docs/progress/pending-test.md`、`CHANGELOG.md`。
