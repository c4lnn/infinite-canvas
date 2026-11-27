# no-workflow-execution Specification

## Purpose
定义无限画布在移除 ComfyUI Bridge、RunningHub 外部工作流渠道与创意生图模板工作流之后的纯粹生成与执行边界，确保画布、创作工作台及构建产线仅保留 Sub2API API Key 模型生成路径，不存在工作流表单、工作流任务队列或 Bridge 分发接口。

## Requirements

### Requirement: 创作工作台与画布仅通过模型渠道生成，不包含工作流入口或表单模板

无限画布、生图工作台、视频创作台、音乐创作台及全局模型选择器 SHALL 仅展示当前用户已启用的 Sub2API API Key 及其支持模型，SHALL 不展示或调度任何系统工作流、个人工作流或创意生图模板工作流；独立创意工作流页面与生图工作台悬浮工作流抽屉入口 SHALL 移除。

#### Scenario: 用户在画布与工作台选择生成器
- **WHEN** 已登录用户打开画布提示词节点、配置节点、生图工作台、视频创作台或音乐创作台的模型选择器
- **THEN** 下拉列表中仅展示当前用户已启用 Sub2API API Key 提供的对应能力模型，不出现任何 RunningHub、ComfyUI 系统工作流或个人工作流选项

#### Scenario: 用户访问生图工作台与原工作流页面路径
- **WHEN** 用户打开生图工作台
- **THEN** 页面不再渲染悬浮「工作流」抽屉按钮与创意工作流模板弹窗
- **WHEN** 用户访问 `/workflows` 路由
- **THEN** 服务返回 HTTP `404` 响应

#### Scenario: 已登录用户在画布与工作台正常生图、生成视频和音频
- **WHEN** 已登录用户通过画布、生图工作台、视频创作台或音乐创作台发起文本、生图、编辑、视频或音频任务
- **THEN** 系统按用户选定或默认的 Sub2API API Key 与模型执行请求并持久化/轮询标准任务记录，支持单条任务停止与重试

### Requirement: 工作流、模板与 ComfyUI Bridge 接口及构建产物全部移除

系统服务端 SHALL 不提供外部工作流任务执行、RunningHub 参数探测、ComfyUI Bridge 注册/轮询/结果回传以及创意工作流模板与 Agent 草稿生成接口，所有已移除路由 MUST 返回 `404`；容器镜像与构建流程 SHALL 不编译或分发 ComfyUI Bridge 本地二进制文件。

#### Scenario: 请求已移除的工作流与 Bridge 接口返回 404
- **WHEN** 客户端请求 `/api/v1/workflows`、`/api/v1/workflows/agent-draft`、`/api/v1/workflows/:id`、`/api/v1/workflow-providers/runninghub/inspect`、`/api/v1/workflow-tasks`、`/api/v1/workflow-tasks/:id`、`/api/v1/comfy-bridges`、`/api/v1/comfy-bridges/inspect`、`/api/v1/comfy-bridges/:id` 或 `/api/bridge/comfy/*`（含管理员对应路由）
- **THEN** 服务端返回 HTTP `404` 响应

#### Scenario: 构建发布产物不含 ComfyUI Bridge 二进制
- **WHEN** 执行容器构建或前端生产构建
- **THEN** 构建流程不触发 ComfyUI Bridge 交叉编译，静态资源目录不包含 ComfyUI Bridge 可执行文件，同时画布内置 Codex Agent 与外部 MCP 功能保持可用
