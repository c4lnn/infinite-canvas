# Spec Delta

## MODIFIED Requirements

### Requirement: 工作流、模板与 ComfyUI Bridge 接口及构建产物全部移除

系统服务端 SHALL 不提供外部工作流任务执行、RunningHub 参数探测、ComfyUI Bridge 注册/轮询/结果回传以及创意工作流模板与 Agent 草稿生成接口，所有已移除路由 MUST 返回 `404`；容器镜像与构建流程 SHALL 不编译或分发 ComfyUI Bridge 本地二进制文件。

#### Scenario: 请求已移除的工作流与 Bridge 接口返回 404
- **WHEN** 客户端请求 `/api/v1/workflows`、`/api/v1/workflows/agent-draft`、`/api/v1/workflows/:id`、`/api/v1/workflow-providers/runninghub/inspect`、`/api/v1/workflow-tasks`、`/api/v1/workflow-tasks/:id`、`/api/v1/comfy-bridges`、`/api/v1/comfy-bridges/inspect`、`/api/v1/comfy-bridges/:id` 或 `/api/bridge/comfy/*`（含管理员对应路由）
- **THEN** 服务端返回 HTTP `404` 响应

#### Scenario: 构建发布产物不含 ComfyUI Bridge 二进制
- **WHEN** 执行容器构建或前端生产构建
- **THEN** 构建流程不触发 ComfyUI Bridge 交叉编译，静态资源目录不包含 ComfyUI Bridge 可执行文件，且画布不包含对话式 Agent、Codex 或外部 MCP 能力
