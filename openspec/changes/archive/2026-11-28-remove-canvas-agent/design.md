# Design

## Context

参见 `proposal.md` 的动机与范围。当前实现的关键约束：

- 画布编辑器核心（节点、连线、分组、撤销重做、导入导出、任务轮询）与 Agent 无依赖；Agent 通过 `onExecuteAction` 单向调用画布已有动作。
- 创作 Agent 运行入口只有 `canvas-assistant-panel.tsx` 的 `sendMessage`，`runCanvasAgent` 无其他调用点。
- Codex 由前端直连本机服务（`EventSource` + `POST /rpc`），外部 MCP 复用同一通道；删除网页侧后，`canvas-agent/` 包在仓库内失去对端。
- `canvas-prompt-chip-input.tsx` 同时被助手 composer 与节点提示词面板引用；`codexCli` 配置是 AI 接口兼容参数，与 Codex Agent 无关。
- 项目尚未上线，按仓库约定不写旧数据兼容、迁移兜底或清理脚本。

## Goals / Non-Goals

**Goals**

- 画布只保留手工编辑与手动触发的生成，删除全部 Agent、Codex、Skill、MCP 入口。
- 数据结构、后端表与路由、独立包、文档与实现一致。
- 删除过程中不改变节点生成、任务恢复、素材与提示词库的现有行为。

**Non-Goals**

- 不提供替代的对话式 AI 助手或新的自动化入口。
- 不处理已发布 npm 包的废弃（仓库外操作，仅在文档记录）。
- 不为旧项目做数据迁移；字段直接忽略。
- 不改动节点内图片、视频、音频生成的协议、参数与任务链路。

## Decisions

### 1. 直接删除，不保留开关或隐藏模式

项目未上线且没有兼容要求，隐藏入口会保留面板状态、会话字段和大量死代码。选择整体删除，避免两套产品形态并存。

替代方案：增加 `enableAgent` 配置隐藏入口。拒绝，因为状态、接口与数据结构仍需保留，维护成本不降。

### 2. 按依赖方向分层删除

顺序固定为：

1. 前端：先移除 `canvas-client-page.tsx` 中的面板挂载、引用同步、`executeAction` 映射和 `pendingAgentRequest` 消费；
2. 删除 `canvas/agent/` 与四个 Agent 专用组件、三个 API 客户端；
3. 改造首页与画布列表入口；
4. 后端：删路由 → handler → service → repository → model → 数据库表；
5. 删除 `canvas-agent/` 包与插件定义；
6. 文档与进度记录。

理由：画布核心不依赖 Agent，先拆挂载点可以保证剩余代码可独立存在；后端的删除顺序避免路由仍指向已删除符号。

### 3. 首页保留提示词展示区，只替换顶部入口

首页底部「沉淀每一次好结果」展示区来自提示词库，与 Agent 无关，保留。顶部 composer 替换为与画布列表页一致的「新建画布」按钮，创建后直接进入画布。

替代方案：保留输入框并在创建画布后插入文本节点。超出本次范围，且会引入新的节点创建语义。

### 4. 项目字段显式过滤，旧值在读写与导入导出时丢弃

`CanvasProject` 删除 `chatSessions`、`activeChatId`、`agentConfig`、`agentPanel`、`pendingAgentRequest`、`autoTitlePending`。前端通过 `sanitizeCanvasProject` 对 `CanvasProject` 声明字段做白名单投影（覆盖本地缓存读取、云端列表合并/同步、导入与导出），服务端 `service/canvas_project.go` 在读写 `project_data` JSON 时同步剔除上述 6 个旧字段（保留正常画布扩展字段），不依赖 `JSON.parse` 自动丢弃，也不写数据迁移。

### 5. 后端删除 Skill 与视频分析能力

删除 `agent_skills`、`agent_skill_files` 表及内嵌 `service/skills/` 默认包，删除六条 agent-skills 路由与视频分析三条路由，后台 `/admin/skills` 页面与导航入口一并移除。

替代方案：保留表但停用接口。拒绝，死表会持续出现在数据库文档与迁移中。

### 6. 复用组件按实际引用处理

`canvas-prompt-chip-input.tsx` 保留，供节点提示词面板使用；只移除助手 composer 对它的 Agent 专用 props。`canvas-resource-references.ts` 保留节点引用与标签工具函数，删除仅供助手会话同步使用的函数。

### 7. 保留 `codexCli` 配置项

`app-config-modal.tsx` 的「Codex CLI 兼容模式」与 `image/page.tsx` 的 `codexCli` 是文本接口参数兼容选项，不涉及 Codex Agent，保留。

## Risks / Trade-offs

- [误删节点提示词面板依赖] → 删除前用引用检查确认 `canvas-prompt-chip-input`、`canvas-resource-references` 的全部消费者，只移除 Agent 专用导出。
- [旧项目反序列化残留字段导致类型或持久化错误] → 读取路径不再声明字段，导入后用空白画布与含旧字段的画布各验证一次。
- [后端仍有调用方引用 Skill 或视频分析] → 删除按路由 → handler → service → repository → model 顺序执行，最后全局搜索符号确认无残留。
- [文档遗漏造成用户仍尝试安装插件] → tasks 中列明 README、功能介绍、快速开始、Docker、系统配置、数据库说明的检查项。
- [已发布 npm 包无法撤回] → 仅在变更说明中记录后续可执行 `npm deprecate`，不在仓库内处理。

## Migration Plan

项目未上线，直接以新版本发布：

1. 后端删除路由、表与迁移后启动，确认服务正常。
2. 前端同版本发布，旧项目打开时忽略 Agent 字段。
3. 回滚使用 `git revert`，不提供数据回滚。

## Open Questions

无。
