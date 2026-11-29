# Tasks

## 1. 画布前端解耦

- [x] 1.1 修改 `web/src/app/(user)/canvas/[id]/canvas-client-page.tsx`：移除 `CanvasAssistantPanel` 挂载、`assistantMounted`、`chatSessions`/`activeChatId`/`agentConfig`/`agentPanel` 状态、`pendingAgentRequest` 消费、`syncAssistantReferences`、`executeCanvasAgentAction`、`insertAssistantImage`/`pasteAssistantImage`、`agentUrl`/`agentToken` hash 处理与自动项目标题逻辑。验证：`rg -n "CanvasAssistant|chatSessions|agentPanel|agentConfig|pendingAgentRequest|autoTitlePending|executeCanvasAgentAction|agentUrl" web/src/app/(user)/canvas/[id]/canvas-client-page.tsx` 无结果。
- [x] 1.2 删除目录与文件：`web/src/app/(user)/canvas/agent/`、`canvas-assistant-panel.tsx`、`canvas-assistant-composer.tsx`、`canvas-agent-skill-popover.tsx`、`canvas-codex-connect-view.tsx`、`web/src/services/api/{canvas-agent,codex-agent,canvas-video-analysis,agent-skills}.ts`、`web/src/stores/use-agent-skill-store.ts`、`web/src/components/agent-skill-cover.tsx`。验证：上述路径均不存在。
- [x] 1.3 修改 `web/src/app/(user)/canvas/types.ts`、`stores/use-canvas-store.ts`：删除 `CanvasAgentConfig`、`CanvasAgentState`、`CanvasAssistant*`、`CanvasPendingAgentRequest`、`PendingAgentAsset`、`MAX_CANVAS_AGENT_SKILLS` 等类型，`CanvasProject` 删除 `chatSessions`、`activeChatId`、`agentConfig`、`agentPanel`、`pendingAgentRequest`、`autoTitlePending`，`createProject`/`importProject`/`updateProject` 同步收窄。验证：`rg -n "CanvasAgent|CanvasAssistant|chatSessions|agentConfig|agentPanel|pendingAgentRequest|autoTitlePending" web/src/app/(user)/canvas/types.ts web/src/app/(user)/canvas/stores/use-canvas-store.ts` 无结果。
- [x] 1.4 修改 `web/src/app/(user)/canvas/utils/canvas-resource-references.ts`、`components/canvas-prompt-chip-input.tsx`、`components/canvas-node-prompt-panel.tsx`：删除仅供助手会话同步的引用函数与 props，保留节点提示词面板仍在使用的 chip 输入与资源标签工具。验证：`rg -n "Assistant|assistant" web/src/app/(user)/canvas/utils/canvas-resource-references.ts web/src/app/(user)/canvas/components/canvas-prompt-chip-input.tsx web/src/app/(user)/canvas/components/canvas-node-prompt-panel.tsx` 无结果，且节点提示词面板仍引用 chip 输入组件。
- [x] 1.5 修改 `web/src/stores/use-asset-store.ts` 与 `cleanupUnusedImages` 调用链：移除 `loadLocalAgentSkills`、`useAgentSkillStore` 与 `skills` 保留参数。验证：`rg -n "AgentSkill|useAgentSkill|skills:" web/src/stores/use-asset-store.ts web/src/services/image-storage.ts` 无结果。
- [x] 1.6 修改 `web/src/services/api/admin.ts`：删除 Agent Skill 管理接口函数。验证：`rg -n "AgentSkill|agent-skills" web/src/services/api/admin.ts` 无结果。

## 2. 首页与画布入口

- [x] 2.1 重做 `web/src/app/(user)/page.tsx` 顶部：删除 `CanvasAssistantComposer`、提示词/素材/Skill/Agent 配置状态、上传与 `AssetPickerModal`，替换为「新建画布」按钮，点击后 `createProject` 并进入画布；保留底部提示词展示区与提示词库链接。验证：`rg -n "CanvasAssistantComposer|pendingAgentRequest|selectedSkills|agentConfig|AssetPickerModal|uploadInputRef" web/src/app/(user)/page.tsx` 无结果，页面仍渲染提示词展示区。
- [x] 2.2 修改画布顶部工具栏：删除 `assistantCollapsed` 的 Agent 展开按钮与 `Bot` 图标引用。验证：`rg -n "assistantCollapsed|onExpandAssistant|\bBot\b" web/src/app/(user)/canvas/[id]/canvas-client-page.tsx` 无结果。

## 3. 后端删除

- [x] 3.1 修改 `router/router.go`：删除 `/api/v1/agent-skills`、`/api/agent-skills`、`/api/admin/agent-skills` 及其子路径，删除 `/api/v1/canvas/video-analysis` 三条路由。验证：`rg -n "agent-skills|video-analysis" router/router.go` 无结果。
- [x] 3.2 删除后端文件：`handler/agent_skill.go`、`handler/canvas_agent_video.go`、`service/agent_skill.go`、`service/agent_skill_defaults.go`、`service/canvas_agent_video.go`、`service/canvas_video_ffmpeg.go`、`model/agent_skill.go`、`model/agent_skill_file.go`、`repository/agent_skill.go` 与 `service/skills/` 内嵌目录。验证：上述路径均不存在。
- [x] 3.3 修改 `main.go`、`repository/db.go`、`model/setting.go`：移除 `EnsureDefaultAgentSkills`、`AgentSkill`/`AgentSkillFile` 的 AutoMigrate 与 `SettingKeyAgentSkillsInitialized`。验证：`rg -n "AgentSkill|agent_skill|agent-skills" main.go repository/db.go model/setting.go` 无结果。
- [x] 3.4 修改 `handler/ai.go`：移除 `CanUseCanvasVideoAnalysis` 的视频帧权限分支。验证：`rg -n "CanvasVideoAnalysis|videoAnalysis" handler/ai.go` 无结果。
- [x] 3.5 修改 `docs/backend/backend-database.md`：删除 `agent_skills`、`agent_skill_files` 表结构说明与表清单条目。验证：`rg -n "agent_skill" docs/backend/backend-database.md` 无结果。

## 4. 独立包与插件

- [x] 4.1 删除 `canvas-agent/` 整目录（npm 包源码、MCP 服务、插件、Skill）与 `.agents/plugins/marketplace.json`。验证：两个路径均不存在。
- [x] 4.2 修改 `README.md`：删除 Agent、Codex 插件、本地服务、MCP 与安装命令相关段落。验证：`rg -n "canvas-agent|Codex|MCP|插件|npx -y" README.md` 无结果。

## 5. 文档与进度

- [x] 5.1 修改 `docs/overview/features.md`：删除「Agent」「Codex 与本地 Agent」「Codex 插件与 MCP」「Agent Skill」章节及画布功能中的 Agent 条目，保留手工画布、生图、视频、音频、素材、提示词库说明。验证：`rg -n "创作 Agent|Codex|Agent Skill|Skill 选择|MCP" docs/overview/features.md` 无结果。
- [x] 5.2 修改 `docs/overview/quick-start.md`、`docs/overview/docker.md`、`docs/backend/system-settings.md`、`docs/backend/canvas-data-structure.md`：删除本地 Agent 连接、插件安装、Skill 表与 Agent 项目字段说明。验证：`rg -n "canvas-agent|Codex|Agent Skill|agent_skills|chatSessions|agentConfig|agentPanel" docs/overview/quick-start.md docs/overview/docker.md docs/backend/system-settings.md docs/backend/canvas-data-structure.md` 无结果。
- [x] 5.3 修改 `docs/progress/pending-test.md`：删除第 22 行「（保留 AutoDL 与 Codex Agent 相关能力）」中的 Codex Agent 表述，改为仅保留 AutoDL；记录本次可测试项（画布无助手入口、首页仅新建画布、节点生成仍需手动、旧项目正常打开、已删接口 404、后台无 Skill 页面）。验证：`rg -n "Codex|MCP|创作 Agent|Codex Agent" docs/progress/pending-test.md` 无结果，且文件包含本次可测试项。
- [x] 5.4 修改 `docs/progress/todo.md`：删除与 Agent、Codex、Skill 相关的待办。验证：`rg -n "Agent|Codex|Skill" docs/progress/todo.md` 无结果。
- [x] 5.5 修改 `CHANGELOG.md` 的 `Unreleased`：增加版本级归纳条目，说明移除创作 Agent、Codex、Agent Skill、视频分析接口与本地 Agent 包。验证：`Unreleased` 下存在对应 `+ [调整]` 条目。
- [x] 5.6 全局残留检查：`rg -n "CanvasAssistant|CanvasAgent|canvas-agent|agent-skills|use-agent-skill|Codex" web/src handler service model repository router main.go README.md docs --glob '!**/node_modules/**'`。验证：只剩 `codexCli`（AII 接口兼容参数）与历史 `CHANGELOG.md` 记录。

## 6. 集成验证（由用户在浏览器确认）

- [x] 6.1 用户确认：打开画布无助手面板与 Agent 按钮，新建图片节点不产生生成任务，节点内手动生成图片/视频/音频正常。（2026-11-27 有头 Chromium 实测：`[data-canvas-agent-panel]` 0 个、无 Agent 按钮；点击图片工具新增空节点仅产生 `POST /api/v1/canvas/projects`，无生成请求；临时节点已撤销）
- [x] 6.2 用户确认：首页只有「新建画布」入口与提示词展示区，点击后进入空白画布且无自动消息。（实测：登录 Sub2API 后 `/studio` 仅显示标题、说明、「新建画布」和「沉淀每一次好结果」；进入画布 0 节点、无自动消息；测试画布已删除）
- [x] 6.3 用户确认：打开旧画布项目正常显示节点与连线，无报错；`/admin/skills` 不可访问，后台无 Skill 导航。（实测：旧项目「无限画布 4」正常渲染 1 个节点、console 0 错误；`/studio/admin/skills` 返回 404；后台菜单仅用户管理、AI 日志、提示词管理、素材库、系统设置）

## Workflow follow-up

- 归档前按项目要求在浏览器完成第 6 组人工验证并在 tasks 中记录结果。
- 归档后确认 `manual-canvas-operation` 主 spec 已生成，`no-workflow-execution` 的 Scenario 已更新。
