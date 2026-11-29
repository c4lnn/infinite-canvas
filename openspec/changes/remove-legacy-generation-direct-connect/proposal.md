## Why

画布已采用固定的 Sub2API 生成网关，前端仍保留旧渠道直连分支，后端也继续提供直连请求规划和 AutoDL 工作流查询。清理这些入口可以让实际请求路径与当前部署模式一致。

## What Changes

- **BREAKING** 移除旧生成直连分支，以及 `POST /api/ai/direct-request` 和 `POST /api/ai/autodl/workflows`。
- 画布和生图工作台统一由后端使用当前用户已启用的 Sub2API Key 和有效模型处理图片生成及编辑，继续支持现有生图协议。
- 沿用历史视频任务的原 Key 查询、停止与结果读取流程。素材读取、结果下载、可信网关重定向、存储和提示词库沿用现有行为。

## Capabilities

### New Capabilities

### Modified Capabilities

- `sub2api-embedded-access` 明确生成渠道由部署者配置，移除旧直连和 AutoDL 查询接口，覆盖保留的图片与历史任务流程。

## Impact

涉及前端生成客户端、后端路由和专用处理器、仍由网关使用的协议适配及相应文档。生成能力的开放范围沿用 `remove-audio-generation`。
