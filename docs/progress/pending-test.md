---
title: 待测试
description: 当前版本已实现但仍需人工验证的变更项
---

# 待测试

- 首页无轮播图，仅保留标题、说明、“新建画布”按钮和提示词展示区；点击“新建画布”直接进入新画布，不显示素材、Skill、配置或上传入口。
- 首页展示区的「提示词库」链接保留部署子路径（如 `/studio/prompts`）。提示词卡片和大图预览加载同源封面，跨源、空白或无效地址统一显示本站占位图。
- 全站页面无公告条。
- 顶栏无 GitHub 图标，404 页面无公告条。
- 普通用户的顶栏版本号为纯文本。管理员可打开版本弹窗，只有点击「检查更新」才请求受管理员权限保护的管理接口。检查失败保留已有信息，切换账号清除弹窗和检查结果。
- 模型协议定义与配置界面无 MiniMax、APIMart、88API、MiMo 等推广跳转按钮，且全站已彻底移除 TokenDance 登录、回调页及通用渠道配置抽屉。
- 后台设置页无 Linux.do 登录卡片、无“是否允许用户注册”开关；后台用户管理无“新增”按钮、密码输入、角色切换及 Linux.do 列。
- `docker-compose.yml` 默认拉取 `ghcr.io/c4lnn/infinite-canvas:latest`。
- 通过 Caddy 同源反向代理挂载在非根子路径（如 `/studio`）时，页面跳转、静态资源（Logo、图标、3D 导演台、WebDAV Service Worker）与 `/api/*` 请求均携带子路径前缀正常加载；缺少必需环境变量（`SUB2API_BASE_URL`、`SUB2API_GATEWAY_BASE_URL`、`SUB2API_CREDENTIAL_KEY` 或非法 `NEXT_PUBLIC_BASE_PATH`）时服务拒绝启动并提示明确错误。
- 全站无任何独立登录页（`/login` 返回 404）、注册接口、顶栏或后台「登录 / 退出登录」按钮及 URL `?baseUrl=&apiKey=` 渠道导入；未登录 Sub2API、登录态失效、在同源 Sub2API 退出登录或切换账号时，全站所有路由统一展示「请先在 Sub2API 登录后打开无限画布」拦截页且不进入访客模式。
- 同源已登录 Sub2API 时自动建立 `sub2api:<id>` 会话，仅当上游 `role == "admin"` 时授予画布管理员权限，上游角色升降级后重新验证会话实时同步；开启 Sub2API `enforceSessionBinding` 并配置 `trusted_proxies` 时，画布透传客户端 IP 与 `User-Agent` 不触发踢号。
- 同浏览器切换同源 Sub2API 账号或退出登录时，画布项目与「我的素材」按账号隔离本地缓存并清空原账号内存状态与待同步队列，切换后不再展示或自动上传原账号本地画布/素材。
- 「配置与用户偏好」分页列出 Sub2API Key，确认启用后拉取模型。生图默认配置先选 Key 再选图片模型，切换 Key 清空模型，失效项提示重选，保存生图默认项后旧视频、文本默认项仍保留。
- 生图请求使用当前选定的 Sub2API Key 转发至固定网关，由 Sub2API 结算。历史视频任务使用原 Key 与上游任务 ID 继续轮询，原 Key 停用或网关返回 `401`、`403` 时提示凭据不可用。
- 验收旧缓存、导入项目或请求中的第三方渠道地址不会改变生图目的地。旧直连规划与 AutoDL 元数据接口 `POST /api/ai/direct-request`、`POST /api/ai/autodl/workflows` 均返回 HTTP `404`，不发起上游请求。

- 画布右上角不再显示算力点余额，生成/配置节点的生成按钮不再显示闪电点数；后台侧边栏无「算力点日志」，`/admin/credit-logs` 返回 404，用户管理无「算力点」列与调点表单，AI 日志无「扣点」列；`POST /api/admin/users/:id/credits`、`/api/admin/credit-logs*` 均返回 404。额度不足时由 Sub2API 网关请求失败并提示。
- 已彻底移除 ComfyUI Bridge、RunningHub 工作流渠道与「创意生图模板」工作流：`/workflows`、`/api/v1/workflows*`、`/api/v1/workflow-providers/runninghub/inspect`、`/api/v1/workflow-tasks*`、`/api/v1/comfy-bridges*`、`/api/admin/workflow-providers/runninghub/inspect`、`/api/admin/comfy-bridges*`、`/api/bridge/comfy/*`、`POST /api/admin/settings/channel-models` 与 `/channel-test` 均返回 404；`/image` 页面无悬浮工作流抽屉；画布与各工作台模型选择器仅展示已启用 Sub2API Key 的模型；`/admin/settings` 公开配置仅保留「内置/系统提示词（`image`、`video`、`text`）」与存储配置，私有配置仅保留 `promptSync`、`aiLog`、`storage`（保存时自动忽略遗留 `channels` 字段）；Docker 镜像与构建脚本不再交叉编译 Bridge 二进制。
- 已彻底移除画布 Agent、Codex 与本地 MCP/插件、Agent Skill 和视频分析能力：首页无 Agent 输入框，画布无 Agent 浮层和工具栏入口，`/admin/skills` 返回 404；`/api/v1/agent-skills*`、`/api/v1/canvas/video-analysis*`、`/api/agent-skills*`、`/api/admin/agent-skills*` 均返回 404；仓库不再包含 `canvas-agent` 包与插件市场配置。
- 验收桌面与移动导航、首页及旧 `/music` 和 `/video` 地址。旧语音合成、音色查询和画布音频任务入口返回 HTTP `404`。旧 `/video` 跳转到相同部署路径下的 `/image`。
- 验收新视频及独立 AI 文本请求返回 HTTP `403`，且不创建任务或转发上游。历史视频仍可查询、停止、播放和下载。打开本地、账号同步和导入项目时，旧配置模式、节点、连线与结果均保留。
- 验收画布与生图工作台通过专用和共享协议进行文生图、参考图编辑、轮询、停止与重试，并覆盖普通文本节点手动编辑后用于生图的路径。
- 验收音频的导入、播放、下载、截取及视频音轨提取。旧音频任务无结果时结束加载并保留节点与连线。
