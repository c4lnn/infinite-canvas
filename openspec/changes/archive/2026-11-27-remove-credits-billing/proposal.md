# Proposal

## Why

无限画布已切换为同源复用 Sub2API 登录态并统一经由用户各自启用的 Sub2API API Key 调用固定网关，所有模型额度校验与计费均由 Sub2API 负责；同时项目明确不再维护任何本地计费逻辑（包括系统工作流也不单独扣点）。当前前后端、数据库与管理后台仍残留完整的「算力点（Credits）」体系（画布顶栏与节点按钮常驻误导性的 `0` 点数、后台算力点流水页、用户调点接口、`credit_logs` 表及扣退点代码）以及 `/admin/settings` 中早已失效的旧版通用 API 模型渠道、可用模型白名单、全局默认模型和自定义/云端渠道开关，不仅造成界面混淆，也增加了大量无用维护负担。由于项目尚未上线，适合一次性彻底清理。

## What Changes

- **BREAKING** **彻底移除本地算力点（Credits）数据模型、计费逻辑与管理接口**：
  - 删除 `model.CreditLog`、`CreditLogType`、`CreditLogList` 及数据库 `credit_logs` 表的自动迁移与仓储方法；删除 `model.User`、`model.AuthUser`、`model.AICallLog`、`model.VideoTask`、`model.CanvasImageTask`、`model.CanvasAudioTask` 及对应 DTO/日志结构中的 `Credits` 字段。
  - 删除 `POST /api/admin/users/:id/credits`、`GET /api/admin/credit-logs`、`POST /api/admin/credit-logs`、`DELETE /api/admin/credit-logs/:id` 路由、处理器与服务方法（`AdjustUserCredits`、`ConsumeUserCredits`、`RefundUserCredits`、`ListCreditLogs`、`SaveCreditLog`、`DeleteCreditLog`、`ModelCost`）。
  - 移除 AI 代理、参数转换、视频任务与系统级工作流（`workflow_task.go`）中的所有本地扣点与失败退点分支；额度不足直接由上游 Sub2API 网关拒绝并透传错误提示。
- **彻底清理前端画布与后台中的算力点界面**：
  - 删除 `web/src/constant/credits.tsx`；移除画布右上角状态栏（`user-status-actions.tsx`）的闪电余额展示，以及画布提示词节点与配置节点按钮上的闪电点数徽标。
  - 删除管理后台侧边栏「算力点日志」菜单及 `web/src/app/(admin)/admin/credit-logs/` 整目录；移除 `/admin/users` 用户表的「算力点」列与调点表单；移除 `/admin/ai-logs` 的「扣点」列。
- **BREAKING** **彻底清理 `/admin/settings` 与 `settings` 结构中失效的旧版通用模型渠道配置**：
  - 在公开配置（`PublicModelChannelSetting` 与 `/admin/settings` 公开配置面板）中删除 `availableModels`、`modelCosts`、`defaultModel`、`defaultImageModel`、`defaultVideoModel`、`defaultTextModel`、`allowCustomChannel`、`allowUserRemoteChannel`，仅保留仍生效的 `systemPrompts`（内置系统提示词）与 `availableWorkflows`（对用户开放的系统工作流列表及摘要）。
  - 在私有配置（`PrivateSetting.Channels` 与 `/admin/settings` 私有配置面板）中移除非工作流协议的通用 API 模型渠道增删改测能力，删除 `POST /api/admin/settings/channel-models` 与 `POST /api/admin/settings/channel-test` 路由及处理器，将渠道抽屉收敛为仅管理 ComfyUI Bridge 与 RunningHub 工作流提供方。
  - 清理后端 `SelectModelChannelForModel`、`SelectUserLocalModelChannelForModel`、`UserCanUseRemoteModelChannel` 等已不再可达的旧版公共/本地模型渠道分发分支。
- **同步文档与测试**：更新 `docs/backend/backend-database.md`、`docs/backend/system-settings.md`、`docs/progress/pending-test.md` 与 `CHANGELOG.md`，清理或更新关联单测。

## Capabilities

### New Capabilities
- `no-local-billing`: 定义画布无本地计费边界——前后端、数据模型与管理后台不维护或展示任何算力点余额、单价、扣减、退还或流水，所有生成请求的计费与额度控制完全委托给上游网关。
- `admin-system-settings`: 定义纯 Sub2API 架构下的管理后台系统设置范围——公开配置仅管理内置系统提示词与开放的系统工作流，私有配置仅管理工作流提供方（ComfyUI Bridge / RunningHub）、提示词定时同步、AI 调用日志策略与存储提供方，不再包含通用 API 模型渠道或渠道开放开关。

### Modified Capabilities

## Impact

- **后端代码**：`router/router.go`、`handler/{auth,ai,settings,video_task,model_parameter_translation}.go`、`service/{auth,settings,ai_log,video_task,canvas_image_task,canvas_audio_task,workflow_task,workflow_agent}.go`、`repository/{db,user,video_task,workflow_task}.go`、`model/{user,setting,ai_log,video_task,canvas_image_task,canvas_audio_task}.go` 及相关测试文件。
- **前端代码**：`web/src/constant/credits.tsx`（删除）、`web/src/components/layout/user-status-actions.tsx`、`web/src/app/(user)/canvas/components/{canvas-node-prompt-panel,canvas-config-node-panel}.tsx`、`web/src/app/(admin)/admin/credit-logs/`（删除）、`web/src/app/(admin)/admin/{layout,users/page,users/use-admin-users,ai-logs/page,settings/page}.tsx`、`web/src/services/api/{admin,auth,image,video}.ts`、`web/src/stores/use-config-store.ts`。
- **文档与规范协同**：`docs/backend/backend-database.md`、`docs/backend/system-settings.md`、`docs/progress/pending-test.md`、`CHANGELOG.md`；本变更直接覆盖并取代未归档变更 `remove-ads-and-upstream-links` 中关于后台通用 API 模型渠道抽屉的 `model-channel-settings` 条款。
