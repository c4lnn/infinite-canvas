# Design

## Context

- 见 `proposal.md - Why`：完成 `sub2api-embedded-auth` 与 `remove-credits-billing` 后，系统核心 AI 生成已完全收敛到「用户启用 Sub2API API Key -> 固定 Sub2API 网关」，同时个人端配置弹窗里的 ComfyUI / RunningHub 渠道配置界面已随重构移除。
- 当前代码中仍保留两套完整工作流基础设施：
  1. **外部工作流引擎（ComfyUI Bridge + RunningHub）**：涵盖 `canvas-agent/native/comfy-bridge/` Go 客户端源码与 `Dockerfile` 三端交叉编译、`comfy_bridges` / `comfy_bridge_requests` 两张数据库表、服务端队列/租约轮询器与 RunningHub 任务轮询、后台渠道抽屉以及画布/工作台所有 `workflowRef` 分支（总计约 5,400+ 行专属代码与大量跨模块条件分支）。
  2. **创意生图模板工作流（`CreativeWorkflow`）**：涵盖 `creative_workflows` 表、模板保存/Agent 草稿生成接口，以及生图工作台内约 2,100+ 行的 `CreativeWorkflowWorkspace` 表单系统。
- 项目尚未正式上线，表结构、配置 JSON 和路由可直接简化清理，无需保留历史数据迁移脚本或旧工作流兜底兼容逻辑。

## Goals / Non-Goals

**Goals:**
- 彻底移除 ComfyUI Bridge 与 RunningHub 的前端、后端、数据库模型声明及 Docker 交叉编译构建流程。
- 彻底移除创意生图模板工作流（`CreativeWorkflow`）与工作流创建 Agent，包括 `/workflows` 独立路由及生图工作台悬浮抽屉。
- 将 `settings` 与 `/admin/settings` 收敛为纯粹的系统提示词（生图/视频/文本）+ 提示词同步 + AI 日志 + 数据存储（S3/WebDAV）面板。
- 清理 `model-picker.tsx`、`use-config-store.ts`、`canvas-client-page.tsx`、`image/page.tsx`、`video/page.tsx` 等调用方里的全部工作流分支，只留 Sub2API API Key 生成主干。

**Non-Goals:**
- 不移除 `AutoDL` 上游协议适配逻辑（`service/autodl.go`、`handler/autodl.go`、`/api/ai/autodl/workflows` 与 `use-autodl-workflow.ts` 属于模型协议转译辅助，非用户/后台自定义工作流系统）。
- 不影响 `canvas-agent` 中的画布内置 Codex RPC 与 MCP 工具（`canvas-agent/index.mjs`、`codex.mjs`）。
- 不编写物理删除线上历史数据库 `comfy_bridges`、`comfy_bridge_requests`、`creative_workflows` 表或旧 `workflow_ref` 列的 SQL 迁移脚本；仅从 GORM `AutoMigrate` 与模型定义中移除。

## Decisions

### 1. 一并拆除外部工作流引擎（ComfyUI Bridge + RunningHub）与 Task 耦合分支

```text
Before:
  Canvas / Workbench --> ModelPicker (Sub2API Model OR workflowRef)
                       |-- Sub2API Model --> /api/v1/{images,videos,canvas/*}
                       '-- workflowRef   --> /api/v1/workflow-tasks --> RunningHub / ComfyBridge Queue

After:
  Canvas / Workbench --> ModelPicker (Sub2API Key + Model only)
                       '--> /api/v1/{images,videos,canvas/*} --> Sub2API Gateway
```

- **决策**：
  - 从 `Dockerfile` 删除 `bridge-build` 阶段、`COPY --from=bridge-build` 与 `CANVAS_PREBUILT_BRIDGE=1`；更新 `web/package.json` 中的 `build` 为 `next build` 并移除 `build:bridge`；删除 `canvas-agent/native/comfy-bridge/` 与 `canvas-agent/scripts/build-comfy-bridge.ts`（注意保留 `canvas-agent` 目录中用于 Codex/MCP 的 `package.json`、`index.mjs`、`codex.mjs`、`README.md`、`.codex-plugin/`、`.mcp.json`、`skills/`）。
  - 后端删除 `model/comfy_bridge.go`、`handler/{comfy_bridge,runninghub_workflow,workflow_task}.go`、`repository/{comfy_bridge,workflow_task}.go`、`service/{comfy_bridge,runninghub_execution,runninghub_fields,runninghub_workflow,workflow_mapping,workflow_resolve,workflow_task}.go` 与 `service/workflow_mapping_test.go`；从 `repository/db.go` 移除 `&model.ComfyBridge{}`、`&model.ComfyBridgeRequest{}`；从 `main.go` 移除 `service.WakeComfyBridgePoller()`。
  - 在共享任务代码中拆除工作流分支：
    - `model/{canvas_image_task,canvas_audio_task,video_task}.go` 移除 `WorkflowRef` 字段。
    - `service/{canvas_image_task,canvas_audio_task,video_task}.go` 移除 `WorkflowRef` 入参、响应字段和 `repository.InsertWorkflowTask` 分支；`service/video_task.go` 删除 RunningHub 轮询器循环，只保留标准 Sub2API `VideoTask` 轮询；`handler/video_task.go` 的 `readVideoTaskSource` 保留现有来源字段即可（不再产生 `workflow` 来源）。
    - `service/canvas_task_stop.go` 与 `repository/canvas_task_stop.go` 简化 `StopCanvasTask(userID, kind, id, source)`，去掉 `workflow bool` 参数与 `ComfyBridgeRequest` 清理；同步简化前端 `web/src/services/api/canvas-tasks.ts`。
  - **运行时结构复用说明**：`model.ModelChannel` 结构体在 `handler/ai.go`、`handler/video_task.go`、`service/sub2api_keys.go`、`service/model_protocol.go` 中作为 Sub2API 上游请求通道的内存传输模型（承载 `BaseURL`、`APIKey`、`Protocol`、`Timeout`）继续使用；仅从 `model.ModelChannel` 中删去专用于 ComfyUI/RunningHub 的 `UploadAPIKey`、`BridgeID`、`ComfyURL`、`WorkflowDir`、`Workflows` 字段，并移除 `WorkflowFieldMapping`、`WorkflowEntry`、`WorkflowSummary` 类型定义。
- **理由**：`workflowRef` 与 ComfyUI Bridge 的轮询、停止、存储键（`comfy:`）渗透到了几乎所有创作页面的核心状态机；只有连带这些条件分支一并清除，画布与工作台的代码密度才能真正降下来，Dockerfile 构建也无需交叉编译三份无关的 Go 程序。
- **备选方案**：只隐藏前端入口而留着后端代码——无法消除 `Dockerfile` 三端编译耗时、`main.go` 后台 Goroutine、`video_task.go` 每轮冗余 DB 查询以及画布组件里的死代码维护成本。

### 2. 移除创意生图模板工作流（`CreativeWorkflow`）与前置前端同步遗留

- **决策**：
  - 后端删除 `model/workflow.go`、`repository/workflow.go`、`handler/workflow.go`、`service/{workflow,workflow_agent}.go`，从 `repository/db.go` 的 `AutoMigrate` 移除 `&model.CreativeWorkflow{}`，从 `router/router.go` 移除 `/api/v1/workflows*`，从 `service/user_data.go` 移除 `SyncCapabilities["workflows"]`。
  - 前端删除 `web/src/app/(user)/workflows/`、`web/src/components/workflows/creative-workflow-workspace.tsx`（及整个 `components/workflows/` 目录）、`web/src/components/workflow/`、`web/src/lib/{comfy-workflow-json,workflow-channel,workflow-field-options}.ts`、`web/src/services/api/{comfy-bridge,runninghub,workflow-generation}.ts`、`web/src/services/workflow-channel-storage.ts`。
  - 前端生图工作台（`web/src/app/(user)/image/page.tsx`）移除悬浮工作流按钮与 `Drawer` 中的 `<CreativeWorkflowWorkspace />`、`providerWorkflowRef`、`submitWorkflowTask`；画布、视频台、`ModelPicker`、`app-config-modal.tsx`、`client-root-init.tsx`、`use-config-store.ts`、`image-storage.ts`、`model-channel.ts` 中所有工作流状态字段与 `comfyui`/`runninghub` 协议枚举全部清理。
- **理由**：创意生图模板完全独立于画布主链路，当前也不在导航栏暴露；配合删掉前端早已在 `app-config-modal` 废弃的 `workflowChannels` 同步逻辑与 `client-root-init` 中的 `replaceWorkflowChannels`，前后端概念与实现彻底对齐。

### 3. 将 `settings` 与 `/admin/settings` 彻底收敛为「基础提示词 + 运维存储」

```text
PublicSetting.ModelChannel
  KEEP: systemPrompts.{image, video, text}, systemPrompt (legacy fallback if read internally)
  DROP: availableWorkflows, channels, systemPrompts.workflow, systemPrompts.workflowAgent

PrivateSetting
  KEEP: promptSync, aiLog, storage
  DROP: channels (JSON 中的旧 channels 不再解析和持久化), PublicSetting.ModelChannel.Channels
```

- **决策**：
  - `model.PublicModelChannelSetting` 仅保留 `SystemPrompt` 与精简后的 `SystemPrompts`（`Image`、`Video`、`Text`），删除 `AvailableWorkflows` 与 `Channels`（及 `PublicModelChannelInfo` 中仅渠道摘要使用的定义；注意确认 `handler/` 或 `service/` 是否有其他文件引用 `PublicModelChannelInfo`）。
  - `model.PrivateSetting` 删除 `Channels []ModelChannel`；`service/settings.go` 删除 `DefaultSystemPrompts()` 中的 `Workflow`/`WorkflowAgent` 文本、渠道密钥掩码/保留函数（`hidePrivateAPIKeys` 中的 channels 循环、`keepPrivateAPIKeys`、`resolveAdminChannel`、`isWorkflowChannelProtocol`、`publicChannelInfos`）。
  - 前端 [web/src/app/(admin)/admin/settings/page.tsx](file:///D:/repo/infinite-canvas/web/src/app/%28admin%29/admin/settings/page.tsx) 与 [web/src/services/api/admin.ts](file:///D:/repo/infinite-canvas/web/src/services/api/admin.ts) 同步删除公开配置里的「系统可用工作流」选择框和「工作流运行/创建 Agent 系统提示词」，以及私有配置里的「新增工作流渠道」按钮、渠道表格和抽屉弹窗。
- **理由**：在 `remove-credits-billing` 阶段 `PrivateSetting.Channels` 已经被收敛为“只保存工作流渠道”；现在工作流渠道全部取消，`PrivateSetting.Channels` 与 `PublicModelChannelSetting.AvailableWorkflows` 不再有任何消费方，应当直接从结构与界面移除，避免留空表给管理员造成迷惑。

## Risks / Trade-offs

- [现有浏览器缓存（`localStorage` / `localforage`）中存有旧 `imageWorkflowRef` / `videoWorkflowRef` / `workflowChannels` 字段] → `use-config-store.ts` 的 `merge` 与页面读取逻辑应忽略或清理 persisted JSON 中的遗留工作流字段，避免旧浏览器状态里带有失效 `workflowRef` 导致 `isWorkflow` 误判或界面报错；删除 `workflow_channels` localforage 访问代码后，仅残留离线无害 key，不影响正常使用。
- [`canvas_image_tasks` / `canvas_audio_tasks` / `video_tasks` 历史上曾有 `workflow_ref != ''` 的终态或旧记录] → 移除了工作流轮询器与 `/api/v1/workflow-tasks/:id` 后，历史已完成的图片/视频成果仍在画布 JSON 与历史记录中（正常 URL 或 `server:<id>` 仍可展示），唯正在进行中的外部工作流任务不再继续轮询；项目未上线且为自测阶段，符合直接清理的预期。
- [未归档 OpenSpec 变更间的规范更新] → 本变更直接替代并精简未归档变更 `remove-credits-billing` 与 `remove-ads-and-upstream-links` 中涉及 `/admin/settings` 系统工作流与渠道配置的条款；归档顺序应先归档前置变更、最后归档 `remove-workflows`。
- [`web/public/` 中若本地残留之前手工/测试生成的 `InfiniteCanvas-ComfyBridge*` 文件] → 提交或构建清理前确认检查工作区与构建输出不包含多余二进制文件。

## Migration Plan

1. 清理后端与前端代码、Dockerfile 与构建脚本，确认全部 Go 单测与 TypeScript / Next 构建通过。
2. 重新构建本地 Docker 镜像 `infinite-canvas:local`（不再编译 ComfyUI Bridge），重启本地容器。
3. 在 `http://localhost:8888/studio` 验证画布、生图/视频/音乐工作台与 `/admin/settings` 无工作流残余，已移除工作流路由与 `/workflows` 返回 `404`，Sub2API 生图与常规能力正常。
