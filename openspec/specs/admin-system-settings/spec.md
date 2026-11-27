# admin-system-settings Specification

## Purpose
定义彻底移除工作流后的管理后台「系统设置」边界，使公开设置与私有设置仅围绕纯 Sub2API 架构下的核心生图/视频/文本内置系统提示词、提示词库定时同步、AI 调用日志及对象存储策略展开。

## Requirements

### Requirement: 公开系统设置仅管理三类基础内置系统提示词与存储标识

公开系统设置（`GET /api/settings` 及管理后台「系统设置 -> 公开配置」）SHALL 仅维护生图、视频、文本三类内置系统提示词（与对外公开的存储配置开关），SHALL 不包含任何可用工作流列表、工作流渠道摘要或工作流运行/工作流创建 Agent 系统提示词。

#### Scenario: 管理员打开公开系统设置可视化编辑页
- **WHEN** 管理员进入管理后台「系统设置 -> 公开配置」
- **THEN** 页面仅展示「生图系统提示词」「视频系统提示词」「文本/问答系统提示词」三项系统提示词编辑框，不展示「系统可用工作流」「工作流运行系统提示词」或「工作流创建 Agent 系统提示词」

#### Scenario: 读取公开配置接口
- **WHEN** 客户端请求 `GET /api/settings`
- **THEN** 响应中的 `modelChannel` 仅包含系统提示词配置与基础存储公开字段，不包含 `availableWorkflows`、`channels`、旧模型白名单或计费配置字段

### Requirement: 私有系统设置与管理后台不再包含任何渠道或 ComfyUI/RunningHub 管理能力

管理后台「系统设置 -> 私有配置」SHALL 仅管理「提示词定时同步」「AI 调用日志」与「数据存储（S3/R2、WebDAV）」，SHALL 不展示渠道列表、新增工作流渠道按钮或渠道配置抽屉；管理员 Bridge 与 RunningHub 检查接口 MUST 返回 `404`。

#### Scenario: 管理员查看与保存私有系统设置
- **WHEN** 管理员进入「系统设置 -> 私有配置」并编辑或通过 JSON 保存设置
- **THEN** 可视化页面仅渲染「提示词定时同步」「AI 调用日志」「数据存储」三组配置卡片，不渲染「新增工作流渠道」按钮、渠道表格或 ComfyUI/RunningHub 编辑抽屉；即使请求 JSON 中携带历史 `channels` 字段，保存结果也会忽略并不再持久化或下发工作流渠道配置

#### Scenario: 请求已移除的管理员工作流配置接口
- **WHEN** 客户端请求 `/api/admin/workflow-providers/runninghub/inspect` 或 `/api/admin/comfy-bridges*`
- **THEN** 服务端返回 HTTP `404` 响应
