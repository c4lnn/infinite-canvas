# Tasks

## 1. 后端本地算力点模型、路由与扣退点逻辑清理

- [x] 1.1 在 `model/{user,ai_log,video_task,canvas_image_task,canvas_audio_task}.go` 与 `repository/{db,user,video_task,workflow_task}.go` 中删除 `CreditLog`、`CreditLogType`、`CreditLogList` 及各表的 `Credits` 字段，移除 `AutoMigrate` 中的 `&model.CreditLog{}` 与仓储层扣退点/流水查询方法；同步更新 `docs/backend/backend-database.md` 移除 `credit_logs` 表与 `credits` 字段说明，运行 `go build ./...` 确认数据与仓储层结构编译通过。
- [x] 1.2 在 `router/router.go`、`handler/{auth,ai,video_task,model_parameter_translation}.go` 与 `service/{auth,ai_log,video_task,canvas_image_task,canvas_audio_task,workflow_task,workflow_agent}.go` 中移除 `POST /api/admin/users/:id/credits`、`/api/admin/credit-logs*` 路由与处理器，删除 `AdjustUserCredits`、`ConsumeUserCredits`、`RefundUserCredits` 及所有生成/工作流任务中的扣退点分支；更新路由与处理器单测，运行 `go test ./router/... ./service/... ./handler/...` 验证已移除算力点接口返回 404 且生成/工作流测试通过。

## 2. 后端系统设置收敛与旧通用模型渠道清理

- [x] 2.1 在 `model/setting.go`、`service/settings.go` 与 `service/workflow_resolve.go` 中移除 `ModelCost`、`AvailableModels`、`ModelCosts`、`Default*Model`、`AllowCustomChannel`、`AllowUserRemoteChannel`，在 `normalizePrivateSetting` 与 `publicChannelInfos` 中仅保留工作流协议（`comfyui`、`runninghub`）渠道，并将普通用户调用 `scope == "system"` 工作流的权限统一收敛为校验工作流已启用且包含在 `availableWorkflows` 中；同步更新 `docs/backend/system-settings.md`，编写服务层单测覆盖非工作流渠道过滤及普通用户/管理员调用系统工作流的公开权限校验。
- [x] 2.2 在 `router/router.go`、`handler/{settings,ai,video_task}.go`、`service/{settings,user_data,model_protocol}.go` 中移除 `POST /api/admin/settings/channel-models`、`POST /api/admin/settings/channel-test` 路由与实现，删除不再可达的 `SelectModelChannelForModel`、`SelectUserLocalModelChannelForModel`、`UserCanUseRemoteModelChannel` 及关联旧渠道拉取/测试代码；清理并更新 `settings_test.go`、`model_protocol_contract_test.go`、`model_parameter_translation_test.go`，运行 `go test ./...` 确认全部通过且已移除设置接口返回 404。

## 3. 前端画布算力点标识与管理后台清理

- [x] 3.1 删除 `web/src/constant/credits.tsx`；在 `web/src/components/layout/user-status-actions.tsx`、`web/src/app/(user)/canvas/components/{canvas-node-prompt-panel,canvas-config-node-panel}.tsx`、`web/src/services/api/{auth,image,video}.ts` 中移除右上角算力点余额与节点按钮闪电点数徽标及 `credits` 字段引用，确认代码库检索 `CreditSymbol`、`requestCreditCost`、`modelCreditCost` 无残留引用。
- [x] 3.2 删除 `web/src/app/(admin)/admin/credit-logs/` 目录；在 `web/src/app/(admin)/admin/{layout,users/page,users/use-admin-users,ai-logs/page}.tsx` 与 `web/src/services/api/admin.ts` 中移除侧边栏「算力点日志」菜单、用户表「算力点」列与调点表单、AI 日志「扣点」列及对应前端 API 方法，确认访问 `/admin/credit-logs` 返回 404。
- [x] 3.3 重构 `web/src/app/(admin)/admin/settings/page.tsx` 与 `web/src/stores/use-config-store.ts`：公开配置仅保留「系统可用工作流」与「内置/系统提示词」；私有配置渠道管理仅支持 ComfyUI 与 RunningHub 工作流提供方，移除通用 API 渠道表单字段、`ChannelModelSelectorModal` 引用与批量模型测试弹窗；同步检查并更新 `docs/progress/todo.md`、`docs/progress/pending-test.md` 与 `CHANGELOG.md`，在 `web/` 下执行 TypeScript 类型检查确认改动文件无新增类型错误。

## 4. 端到端集成验证

- [x] 4.1 在同源 Caddy + Sub2API 联调环境下验证：画布顶栏与生成/配置节点不再显示任何闪电算力点标识；后台侧边栏、用户管理、AI 日志与系统设置页面均无算力点及旧通用模型渠道残留；已移除后台接口均返回 404；Sub2API 模型生成与系统/个人工作流配置保存均正常运作。

## Workflow follow-up

- 归档顺序建议：归档前处理未归档的 `remove-ads-and-upstream-links` 与 `sub2api-embedded-auth`；本变更的 `admin-system-settings` 直接覆盖 `remove-ads-and-upstream-links` 中针对后台通用 API 模型渠道抽屉的 `model-channel-settings` 条款。
- 用户确认 `docs/progress/pending-test.md` 中的验收项测试通过后，再同步更新 `docs/overview/features.md`。
