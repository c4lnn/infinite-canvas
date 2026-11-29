# manual-canvas-operation Specification

## Purpose

定义纯手工画布边界：画布只保留节点编辑、连线与手动触发的内容生成，不提供对话式 Agent、外部 Codex、Agent Skill 或相关后端接口。

## Requirements

### Requirement: 画布不提供对话式 Agent 或外部代理入口

画布编辑器 SHALL 不展示创作 Agent 面板、Codex 模式、Agent 设置、Skill 选择或本地代理连接入口。URL 中的 `agentUrl`、`agentToken` 参数 MUST 被忽略，MUST NOT 展开任何助手面板或建立本地服务连接。

#### Scenario: 打开画布检查界面
- **WHEN** 用户打开任意画布项目
- **THEN** 界面不显示助手面板、Agent 按钮、模式切换或 Skill 选择入口，只保留画布工具栏与节点操作

#### Scenario: 使用带 Agent 参数的链接打开画布
- **WHEN** 用户打开包含 `agentUrl` 或 `agentToken` 的列表页 hash 的画布链接
- **THEN** 画布正常打开并忽略这些参数，不展开助手面板、不连接本地服务，也不写入连接信息

### Requirement: 首页仅创建空白画布

站点首页 SHALL 只提供新建画布入口与提示词库展示内容，SHALL NOT 收集创作提示词、素材或 Skill，也 MUST NOT 在创建画布时预置任何待处理的 Agent 请求。

#### Scenario: 首页新建画布
- **WHEN** 用户在首页点击「新建画布」
- **THEN** 系统创建一个空白画布并进入该画布，画布中没有自动发送的消息、节点或生成任务

### Requirement: 节点内容生成仅由用户手动触发

画布与各工作台的图片、视频、音频生成 SHALL 仅由用户显式操作发起。画布 MUST NOT 因新建节点、粘贴、导入项目或打开画布而自动调用模型或提交生成任务。

#### Scenario: 新建图片节点
- **WHEN** 用户通过工具栏、右键、粘贴或拖拽在画布中新建图片节点
- **THEN** 系统只创建节点，不调用模型、不提交生成任务，也不产生助手消息

#### Scenario: 节点内手动生成
- **WHEN** 用户在节点提示词面板中填写内容并点击生成
- **THEN** 系统按现有图片、视频或音频任务链路提交请求并轮询结果，行为与移除 Agent 前一致

### Requirement: 画布项目数据不包含 Agent 字段

画布项目结构 SHALL NOT 包含聊天会话、活动会话、Agent 配置、助手面板、待处理 Agent 请求或自动标题状态。打开或导入含这些字段的旧项目时，系统 MUST 直接忽略这些字段，不迁移、不报错。

#### Scenario: 打开旧版本画布项目
- **WHEN** 用户打开本地或云端保存的、曾包含 Agent 会话与配置的画布项目
- **THEN** 画布正常加载节点、连线、视口和背景，Agent 相关字段被忽略，界面不报错

### Requirement: 服务端不提供 Agent Skill 与画布视频分析接口

服务端 SHALL 不提供系统或用户 Agent Skill 的列表、保存、删除与附属文件读取接口，也 SHALL 不提供画布视频分析接口。已移除的路由 MUST 返回 `404`。管理后台 MUST NOT 提供 Skill 管理页面。

#### Scenario: 请求已移除的 Skill 与视频分析接口
- **WHEN** 客户端请求 `/api/v1/agent-skills`、`/api/agent-skills`、`/api/admin/agent-skills` 或其子路径，或请求 `/api/v1/canvas/video-analysis` 及其子路径
- **THEN** 服务端返回 HTTP `404` 响应

#### Scenario: 访问后台 Skill 管理页面
- **WHEN** 管理员访问 `/admin/skills`
- **THEN** 页面不存在，后台导航不显示 Skill 管理入口

### Requirement: 仓库不包含本地 Agent 包与插件

仓库 SHALL 不包含本地 Agent 服务、npm 包、Codex 插件、MCP 服务及其 Skill 文件。项目文档 MUST NOT 指示用户安装插件或连接本地服务。

#### Scenario: 检查仓库与文档
- **WHEN** 检查仓库目录与项目文档
- **THEN** 不存在 `canvas-agent/` 包、Codex 插件定义或 MCP 安装说明，快速开始只描述网页端的使用方式
