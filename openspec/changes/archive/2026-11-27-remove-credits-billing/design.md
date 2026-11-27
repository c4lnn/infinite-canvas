# Design

## Context

- 见 `proposal.md - Why`：完成 `sub2api-embedded-auth` 后，所有通用 AI 模型调用（生图、图片编辑、视频生成与轮询、文本、音频、工作流规划 Agent）已全部通过用户启用的 Sub2API API Key 发往固定 Sub2API 网关；画布本地既不参与模型路由分发，也不再承担计费职责。
- 代码库中仍存在两块相互耦合的历史遗留：
  1. **本地算力点（Credits）体系**：跨越 `users.credits`、`credit_logs` 表、各任务/日志模型的 `Credits` 列、`ConsumeUserCredits` / `RefundUserCredits` / `ModelCost` 服务层、`/api/admin/credit-logs*` 与 `/api/admin/users/:id/credits` 路由，以及前端画布状态栏、节点按钮和管理后台 4 个页面。
  2. **后台旧版通用 API 模型渠道配置**：`/admin/settings` 的公开配置仍暴露 `availableModels`、四个全局默认模型、`allowCustomChannel`、`allowUserRemoteChannel` 与 `modelCosts`；私有配置仍允许添加 OpenAI / Gemini / Grok 等非工作流 API 渠道并提供 `/api/admin/settings/channel-models`、`/api/admin/settings/channel-test` 在线拉取与测试；后端 `handler/ai.go` 与 `handler/video_task.go` 仍保留永不可达的非 Sub2API 渠道分支。
- 项目尚未正式上线，数据库与配置结构可直接按目标模型演进，无需编写旧字段迁移、兼容分支或删表清理脚本。

## Goals / Non-Goals

**Goals:**
- 从数据模型、仓储、服务、路由、前端画布与管理后台彻底删除本地算力点相关代码与表结构声明。
- 将 `settings` 中的渠道配置收敛为纯粹的「系统工作流提供方（ComfyUI Bridge / RunningHub）+ 内置系统提示词」，清理不可达的后台通用 API 模型渠道代码与测试接口。
- 保证现有的 Sub2API 固定网关调用、ComfyUI Bridge / RunningHub 系统与个人工作流、对象存储/WebDAV、提示词同步和 AI 调用日志继续正常工作。

**Non-Goals:**
- 不在画布前端接入或同步展示 Sub2API 账户余额（额度耗尽时直接由 Sub2API 网关报错提示）。
- 不移除 ComfyUI Bridge 或 RunningHub 工作流能力，也不移除用户个人工作流配置。
- 不编写删除既有 SQLite/MySQL/PostgreSQL 旧列或旧 `credit_logs` 物理表的兼容迁移脚本。

## Decisions

### 1. 直接移除算力点模型字段与任务扣退点事务封装

```text
Before:
  Handler / WorkflowTask --> ModelCost() --> ConsumeUserCredits(tx: update users.credits + insert credit_logs + insert task)
                         --> Upstream error --> RefundUserCredits(tx: update users.credits + insert credit_logs)

After:
  Handler / WorkflowTask --> Insert task directly (repository.Create*)
                         --> Upstream / workflow error --> Mark task failed directly (no credit refund)
```

- **决策**：
  - 删除 `model/user.go` 中的 `CreditLog`、`CreditLogType`、`CreditLogList` 及 `User.Credits`、`AuthUser.Credits`，从 `repository/db.go` 的 `AutoMigrate` 列表中移除 `&model.CreditLog{}`。
  - 删除 `model/{ai_log,video_task,canvas_image_task,canvas_audio_task}.go` 与 `service/ai_log.go` 中的 `Credits` 字段。
  - 在 `service/{canvas_image_task,canvas_audio_task,video_task,workflow_task}.go` 与 `repository/{user,video_task,workflow_task}.go` 中，将原先耦合在 `ConsumeUserCredits` / `CompleteWorkflowTask` / `SaveFailedTranslatedVideoTask` 里的扣退点事务简化为纯粹的任务创建与状态更新。
  - 前端删除 `web/src/constant/credits.tsx` 及 `web/src/app/(admin)/admin/credit-logs/` 目录，移除画布顶栏与节点面板中的 `<CreditSymbol />` 渲染。
- **理由**：没有任何业务路径再产生或消费算力点，直接删除模型字段和事务包装可消除跨层死代码，避免画布节点常驻显示误导性的 `0`。
- **备选方案**：仅在前端隐藏 `CreditSymbol` 而保留后端字段——会留下无用的管理后台菜单、API 路由与复杂的扣退点事务分支，违背精简原则。

### 2. 收敛 `settings` 模型与 `/admin/settings` 为「系统提示词 + 工作流渠道」

```text
PublicSetting.ModelChannel
  KEEP: systemPrompts, systemPrompt (legacy text fallback if used internally), availableWorkflows, channels (workflow summaries only)
  DROP: availableModels, modelCosts, defaultModel, defaultImageModel, defaultVideoModel, defaultTextModel, allowCustomChannel, allowUserRemoteChannel

PrivateSetting
  KEEP: channels (ONLY workflow protocols: comfyui, runninghub), promptSync, aiLog, storage
  DROP: non-workflow API model channels, /api/admin/settings/channel-models, /api/admin/settings/channel-test
```

- **决策**：
  - `model.PublicModelChannelSetting` 删除 `AvailableModels`、`ModelCosts`、`DefaultModel`、`DefaultImageModel`、`DefaultVideoModel`、`DefaultTextModel`、`AllowCustomChannel`、`AllowUserRemoteChannel` 及 `model.ModelCost` 类型；`PublicSetting` 返回的 `modelChannel.channels` 仅保留已启用工作流提供方的摘要信息（供前端画布发现可用系统工作流）。
  - `service.normalizePrivateSetting` 过滤掉非工作流协议（非 `comfyui` / `runninghub`）的渠道项，使可视化编辑和 JSON 编辑保存时保持一致约束。
  - `service/workflow_resolve.go` 中解析 `scope == "system"` 工作流时移除 `!UserCanUseRemoteModelChannel(user)` 判断，仅按工作流自身启用状态及 `availableWorkflows` 列表（管理员不受限，普通用户仅可调用已公开工作流）做权限校验。
  - 删除路由与处理器 `POST /api/admin/settings/channel-models`、`POST /api/admin/settings/channel-test`，同步清理 `handler/ai.go` 与 `handler/video_task.go` 中不再可达的 `SelectModelChannelForModel` / `SelectUserLocalModelChannelForModel` 回退分支（统一走 `SelectUserSub2APIChannel`）。
  - 前端 `web/src/app/(admin)/admin/settings/page.tsx` 公开配置仅保留「系统可用工作流」与「内置/系统提示词」；私有配置将「新增渠道」收敛为「新增工作流渠道」（协议选择器仅保留 ComfyUI 与 RunningHub），删除通用渠道字段、`ChannelModelSelectorModal` 引用与批量模型测试弹窗。
- **理由**：以前普通用户能否调用系统工作流意外复用了 `allowUserRemoteChannel` 开关，删除该开关后直接由 `availableWorkflows` 控制工作流公开范围语义更清晰、零歧义；同时可删除数百行失效的后台渠道表单与模型测试代码。
- **备选方案**：保留 `PrivateSetting.Channels` 支持任意协议但不在前端消费——管理员在后台看到「新增渠道 / 测试模型」会误以为配完就能给画布生图用，制造严重认知偏差。

## Risks / Trade-offs

- [移除 `allowUserRemoteChannel` 后系统工作流的访问控制变化] → 原先普通用户调用系统工作流同时受 `allowUserRemoteChannel` 与 `availableWorkflows` 双重限制；移除前者后，若管理员在私有配置启用了工作流但 `availableWorkflows` 为空，需确认空列表语义。为避免未勾选时默认向普通用户全量暴露私有工作流，普通用户访问 `scope == "system"` 工作流统一要求该工作流显式包含在 `availableWorkflows` 中（管理员仍可访问全部工作流）。
- [参数转换（ParameterTranslation）单测依赖旧本地渠道选择函数] → 若部分协议转换逻辑仍被前端/代理复用，仅删除已废弃的本地/公共渠道选择与扣退点断言，保留必要的协议转换能力单测或将其对齐到 Sub2API 渠道入参。
- [与未归档变更 `remove-ads-and-upstream-links` 的规范重叠] → 本变更彻底移除了后台通用 API 模型渠道抽屉，归档时本变更的 `admin-system-settings` 直接覆盖 `remove-ads-and-upstream-links` 中的 `model-channel-settings` 条款。

## Migration Plan

1. 部署更新后的前后端服务（GORM `AutoMigrate` 不再创建 `credit_logs` 表，既有开发库中的多余旧列不影响查询写入）。
2. 若后台曾配置需要向普通用户开放的系统级 ComfyUI / RunningHub 工作流，在 `/admin/settings` 的「系统可用工作流」中确认已勾选对应工作流并保存。
