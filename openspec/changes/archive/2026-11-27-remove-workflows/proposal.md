# Proposal

## Why

当前项目内部并存两套「工作流」体系：**外部工作流引擎渠道（ComfyUI Bridge 与 RunningHub）** 与 **创意生图模板工作流（`CreativeWorkflow`）**。其中 ComfyUI Bridge 与 RunningHub 横跨三平台 Go Bridge 二进制编译打包、持久化任务队列、画布/工作台双分支执行与后台渠道抽屉（超过 5,400 行核心代码），且普通用户个人侧入口已在前置 Sub2API 改造中移除、只剩偏重的后端和后台残余链路；创意生图模板（`CreativeWorkflow`）则在生图工作台内单独维护了一套超过 2,100 行的前端表单与 `creative_workflows` 表，功能与「无限画布 + 创作 Agent / Skill + 提示词库」高度重叠。为让无限画布回归轻量、清晰的纯 Sub2API 网关架构，现一次性同时移除两套工作流体系。

## What Changes

- **BREAKING** **彻底移除外部工作流引擎渠道（ComfyUI Bridge 与 RunningHub）**：
  - 删除 `canvas-agent/native/comfy-bridge/` 全部源码、`canvas-agent/scripts/build-comfy-bridge.ts`，移除 `Dockerfile` 中的 `bridge-build` 多端交叉编译阶段与 `CANVAS_PREBUILT_BRIDGE` / `build:bridge` 构建步骤。
  - 删除后端 `ComfyBridge`、`ComfyBridgeRequest` 数据模型及数据库表迁移、`handler/{comfy_bridge,runninghub_workflow,workflow_task}.go`、`repository/{comfy_bridge,workflow_task}.go` 与 `service/{comfy_bridge,runninghub_execution,runninghub_fields,runninghub_workflow,workflow_mapping,workflow_resolve,workflow_task}.go`（含 `workflow_mapping_test.go`）；在 `main.go` 中移除 `WakeComfyBridgePoller()`，在 `service/video_task.go`、`service/{canvas_image_task,canvas_audio_task,canvas_task_stop}.go` 与 `repository/canvas_task_stop.go` 中移除 `WorkflowRef` 校验与 `RunningHub` / `ComfyBridge` 轮询清理分支。
  - 移除路由 `/api/v1/workflow-providers/runninghub/inspect`、`/api/v1/workflow-tasks*`、`/api/v1/comfy-bridges*`、`/api/admin/workflow-providers/runninghub/inspect`、`/api/admin/comfy-bridges*` 以及 `/api/bridge/comfy/*`。
- **BREAKING** **彻底移除创意生图模板工作流（`CreativeWorkflow`）**：
  - 删除 `model/workflow.go`（`CreativeWorkflow` 表与模型）、`repository/workflow.go`、`handler/workflow.go`、`service/{workflow,workflow_agent}.go`，移除 `router/router.go` 中的 `GET/POST /api/v1/workflows`、`POST /api/v1/workflows/agent-draft`、`DELETE /api/v1/workflows/:id`，以及 `service/user_data.go` 中的 `workflows` 同步能力标记。
  - 删除前端独立工作流页面与组件：`web/src/app/(user)/workflows/`、`web/src/components/workflows/creative-workflow-workspace.tsx`、`web/src/components/workflow/` 整目录、`web/src/lib/{comfy-workflow-json,workflow-channel,workflow-field-options}.ts`、`web/src/services/api/{comfy-bridge,runninghub,workflow-generation}.ts`、`web/src/services/workflow-channel-storage.ts`。
  - 清理生图工作台（`web/src/app/(user)/image/page.tsx`）悬浮工作流抽屉入口，清理画布与各工作台（`canvas/`、`video/page.tsx`、`model-picker.tsx`、`app-config-modal.tsx`、`client-root-init.tsx`、`use-config-store.ts`、`image-storage.ts`、`canvas-tasks.ts`）中的 `workflowRef` / `providerWorkflowRef` / `workflowChannels` / `comfy:` 存储判断。
- **BREAKING** **进一步收敛系统设置（`settings` 与 `/admin/settings`）**：
  - 在 `model/setting.go`、`service/settings.go` 及 `/admin/settings` 页面中移除 `availableWorkflows`、`PublicSetting.ModelChannel.Channels`、`PrivateSetting.Channels`、`WorkflowFieldMapping`/`WorkflowEntry`/`WorkflowSummary`、系统提示词中的 `workflow` 与 `workflowAgent` 两项，以及私有配置底部的「新增工作流渠道」表格、抽屉和对应本地持久化逻辑；保留 `systemPrompts.{image,video,text}`、`promptSync`、`aiLog` 与 `storage`。
- **保持纯 Sub2API 能力与独立模块不受影响**：
  - 保留用户在「配置与用户偏好」中绑定 Sub2API API Key 与四类默认模型的能力，保留生图/编辑/视频/音频/对话的 Sub2API 固定网关调用、`AutoDL` 模型协议路径辅助、画布与创作 Agent/Skill、提示词库、素材库及 S3/WebDAV 存储功能。
- **同步文档与测试**：
  - 更新 `docs/backend/backend-database.md`、`docs/backend/system-settings.md`、`docs/progress/pending-test.md`、`docs/progress/todo.md` 与 `CHANGELOG.md`，并更新前后端相关单元测试与端到端回归脚本。

## Capabilities

### New Capabilities
- `no-workflow-execution`: 定义系统无工作流执行边界——移除外部工作流引擎（ComfyUI Bridge、RunningHub）与创意生图模板工作流（`CreativeWorkflow`），前后端、模型选择器与创作工作台统一通过 Sub2API API Key 模型接口完成生成；已移除的工作流、Bridge 与模板路由均返回 `404`。
- `admin-system-settings`: 定义无工作流、纯 Sub2API 架构下的管理后台系统设置边界——公开系统设置仅管理内置 `image`/`video`/`text` 三类系统提示词，私有系统设置仅管理提示词定时同步、AI 调用日志策略与媒体存储提供方，不再包含任何工作流渠道、Bridge 设备或可用工作流配置（直接覆盖并简化此前 `remove-credits-billing` 与 `remove-ads-and-upstream-links` 中关于渠道与工作流的条款）。

### Modified Capabilities

## Impact

- **构建与打包**：`Dockerfile`（移除 `bridge-build` 阶段与预构建标志）、`web/package.json`（`build` 去除 `build:bridge`、`build:bridge` 脚本移除）、`canvas-agent/native/comfy-bridge/` 与 `canvas-agent/scripts/build-comfy-bridge.ts`（删除）。
- **后端代码**：`main.go`、`router/router.go`、`model/{comfy_bridge,workflow,setting,canvas_image_task,canvas_audio_task,video_task}.go`、`repository/{db,comfy_bridge,workflow,workflow_task,canvas_task_stop}.go`、`handler/{comfy_bridge,runninghub_workflow,workflow,workflow_task,canvas_task}.go`、`service/{comfy_bridge,runninghub_execution,runninghub_fields,runninghub_workflow,workflow,workflow_agent,workflow_mapping,workflow_resolve,workflow_task,settings,user_data,video_task,canvas_image_task,canvas_audio_task,canvas_task_stop}.go` 及关联测试。
- **前端代码**：`web/src/app/(user)/workflows/`、`web/src/components/workflow/`、`web/src/components/workflows/` 等整个工作流专属目录与文件删除；`web/src/app/(user)/{image/page,video/page,canvas/types,canvas/[id]/canvas-client-page,canvas/components/canvas-node-prompt-panel,canvas/components/canvas-config-node-panel}.tsx`、`web/src/app/(admin)/admin/settings/page.tsx`、`web/src/components/{model-picker,layout/app-config-modal,layout/client-root-init}.tsx`、`web/src/lib/{model-channel,model-channel.test}.{ts}`、`web/src/services/{image-storage,api/admin,api/image,api/video,api/user-config,api/canvas-tasks}.ts`、`web/src/stores/use-config-store.ts`。
- **文档与规范协同**：`docs/backend/backend-database.md`、`docs/backend/system-settings.md`、`docs/progress/pending-test.md`、`CHANGELOG.md`；归档时本变更中的 `admin-system-settings` 规范完全覆盖 `remove-credits-billing` 与 `remove-ads-and-upstream-links` 中对渠道和系统工作流的描述。
