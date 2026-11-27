---
title: 待测试
description: 当前版本已实现但仍需人工验证的变更项
---

# 待测试

- 首页无轮播图，仅保留标题、说明、“新建画布”按钮和提示词展示区；点击“新建画布”直接进入新画布，不显示素材、Skill、配置或上传入口。
- 全站页面无公告条。
- 顶栏无 GitHub 图标，404 页面无公告条。
- 顶栏版本号正常显示，点击弹出“版本更新”弹窗，检查的是本仓库的版本信息。
- 后台渠道设置里选择 MiniMax、APIMart、88API、MiMo 时无推广跳转按钮，且全站已彻底移除 TokenDance 登录与回调页。
- 后台设置页无 Linux.do 登录卡片、无“是否允许用户注册”开关；后台用户管理无“新增”按钮、密码输入、角色切换及 Linux.do 列。
- `docker-compose.yml` 默认拉取 `ghcr.io/c4lnn/infinite-canvas:latest`。
- 通过 Caddy 同源反向代理挂载在非根子路径（如 `/studio`）时，页面跳转、静态资源（Logo、图标、3D 导演台、WebDAV Service Worker）与 `/api/*` 请求均携带子路径前缀正常加载；缺少必需环境变量（`SUB2API_BASE_URL`、`SUB2API_GATEWAY_BASE_URL`、`SUB2API_CREDENTIAL_KEY` 或非法 `NEXT_PUBLIC_BASE_PATH`）时服务拒绝启动并提示明确错误。
- 全站无任何独立登录页（`/login` 返回 404）、注册接口、顶栏或后台「登录 / 退出登录」按钮及 URL `?baseUrl=&apiKey=` 渠道导入；未登录 Sub2API、登录态失效、在同源 Sub2API 退出登录或切换账号时，全站所有路由统一展示「请先在 Sub2API 登录后打开无限画布」拦截页且不进入访客模式。
- 同源已登录 Sub2API 时自动建立 `sub2api:<id>` 会话，仅当上游 `role == "admin"` 时授予画布管理员权限，上游角色升降级后重新验证会话实时同步；开启 Sub2API `enforceSessionBinding` 并配置 `trusted_proxies` 时，画布透传客户端 IP 与 `User-Agent` 不触发踢号。
- 「配置与用户偏好」弹窗采用两段式布局：第一阶段完整分页拉取当前账号 API Key 清单（响应不含 Key 明文），零 Key 时引导打开同源 `/keys` 并支持刷新，勾选「确认启用」自动拉取模型且「拉取模型」支持单 Key 失败保留上次成功结果、上游撤销自动停用清理密文；第二阶段按生图、视频、文本、音频四类能力「先选 Key、再选模型」（宽屏双列对齐、窄屏单列堆叠），切换 Key 清空模型，失效默认项提示待重选，画布与各工作台模型选择器区分展示同名模型所属 Key 与分组。
- 文本、生图、视频、音频请求均按当前用户已启用 Key 解密凭据转发至固定 Sub2API 网关且不扣减本地算力点，下载外部媒体资源不携带 Key；Grok 分组音频请求自动适配网关 `POST /v1/tts` 且无音频模型的 Key 不暴露音频可选项；视频任务持久化原 `keyId` 与上游任务 ID，关闭页面、修改默认 Key 或重启服务后仍使用原 Key 轮询直至完成，原 Key 停用或网关 401/403 时标记凭据不可用且不切换其他 Key。

- 画布右上角不再显示算力点余额，生成/配置节点的生成按钮不再显示闪电点数；后台侧边栏无「算力点日志」，`/admin/credit-logs` 返回 404，用户管理无「算力点」列与调点表单，AI 日志无「扣点」列；`POST /api/admin/users/:id/credits`、`/api/admin/credit-logs*` 均返回 404。额度不足时由 Sub2API 网关请求失败并提示。
- 已彻底移除 ComfyUI Bridge、RunningHub 工作流渠道与「创意生图模板」工作流（保留 AutoDL 相关能力）：`/workflows`、`/api/v1/workflows*`、`/api/v1/workflow-providers/runninghub/inspect`、`/api/v1/workflow-tasks*`、`/api/v1/comfy-bridges*`、`/api/admin/workflow-providers/runninghub/inspect`、`/api/admin/comfy-bridges*`、`/api/bridge/comfy/*`、`POST /api/admin/settings/channel-models` 与 `/channel-test` 均返回 404；`/image` 页面无悬浮工作流抽屉；画布与各工作台模型选择器仅展示已启用 Sub2API Key 的模型；`/admin/settings` 公开配置仅保留「内置/系统提示词（`image`、`video`、`text`）」与存储配置，私有配置仅保留 `promptSync`、`aiLog`、`storage`（保存时自动忽略遗留 `channels` 字段）；Docker 镜像与构建脚本不再交叉编译 Bridge 二进制。
- 已彻底移除画布 Agent、Codex 与本地 MCP/插件、Agent Skill 和视频分析能力：首页无 Agent 输入框，画布无 Agent 浮层和工具栏入口，`/admin/skills` 返回 404；`/api/v1/agent-skills*`、`/api/v1/canvas/video-analysis*`、`/api/agent-skills*`、`/api/admin/agent-skills*` 均返回 404；仓库不再包含 `canvas-agent` 包与插件市场配置。
