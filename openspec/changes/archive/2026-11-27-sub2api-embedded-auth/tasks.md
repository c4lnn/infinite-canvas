# Tasks

## 1. 同源子路径配置与旧鉴权/渠道清理

- [x] 1.1 在 `config` 中移除 `ADMIN_USERNAME`、`ADMIN_PASSWORD`，新增画布子路径（`NEXT_PUBLIC_BASE_PATH` / `BASE_PATH`）、Sub2API 管理面地址、Sub2API 固定网关地址和 32 字节凭据加密密钥配置及启动强校验。编写配置单测验证合法配置加载与缺失/非法配置拒绝启动，并更新 `.env.example`、`docs/overview/docker.md` 与 `docs/overview/quick-start.md`（写明 Caddy 同源转发规则与 Sub2API `trusted_proxies` 前提）。
- [x] 1.2 在后端彻底删除本地登录注册与历史字段：移除 `router/router.go` 中的 `/auth/register`、`/auth/login`、`/admin/login`；删除 `main.go` 与 `service/auth.go` 中的 `EnsureDefaultAdmin`、`Register`、`Login` 及密码哈希逻辑；删除 `model/user.go` 的 `Password`、`GithubID`、`LinuxDoID`、`WechatID` 字段；删除 `model/setting.go` 与 `service/settings.go` 中的 `AllowRegister`；限制后台 `SaveUser` 仅允许管理用户启禁状态与算力点，不可新建用户或改写用户名与角色。运行 `go test ./config/... ./service/... ./handler/...` 并确认已移除路由返回 404。
- [x] 1.3 在前后端彻底清理 TokenDance OAuth 与本地自定义模型渠道：删除 `handler/tokendance.go`、`service/tokendance.go`、`web/src/app/(user)/tokendance/callback/page.tsx`、`web/src/lib/tokendance-oauth.ts`、`web/src/services/api/protocols/tokendance.ts` 及相关协议引用；删除 `client-root-init.tsx` 中 `?baseUrl=&apiKey=` URL 导入逻辑。确认代码库检索 `tokendance`、`allowRegister`、`ADMIN_PASSWORD` 无残留业务引用，同步更新 `docs/backend/system-settings.md`。

## 2. 同源 Sub2API 会话交换与全站拦截

- [x] 2.1 在 `handler/auth.go`、`service/auth.go` 与 `router/router.go` 实现 Sub2API 会话交换接口（如 `POST /api/auth/sub2api`）：接收前端同源读取的 `auth_token`，原样透传请求 `User-Agent` 与客户端转发 IP 调用 Sub2API `GET /api/v1/user/profile`，按 `sub2api:<id>` 创建/更新本地用户并严格按 `role == "admin"` 同步管理员角色，签发受上游 `exp` 约束的画布会话。用受控上游测试覆盖首次进入、角色升降级、封禁账号、上游 401 及透传请求头行为。
- [x] 2.2 在 Next.js（`web/next.config.ts`、`web/src/services/api/request.ts`、静态资源引用与 API 代理路由）接入 `NEXT_PUBLIC_BASE_PATH` 子路径支持；删除 `web/src/app/(user)/login/page.tsx`、`not-found.tsx`「去登录」按钮、`user-status-actions.tsx`「登录 / 退出登录」及 `admin/layout.tsx`「退出登录」和跳 `/login` 逻辑，清理 `admin/users/page.tsx` 的新增用户、密码、角色与 `Linux.do` 列。在 `client-root-init.tsx` 与布局层接入同源 `localStorage.auth_token` 读取、`storage` 事件同步及无有效会话时的全站统一拦截提示页，验证未登录、切换账号、登出时全站均被拦截且无残留登录入口。

## 3. Sub2API Key 管理与两段式配置弹窗

- [x] 3.1 新增用户 Sub2API Key 加密凭据模型与仓储，实现携带当前浏览器 `auth_token`（透传 IP/UA）分页拉取 Sub2API `GET /api/v1/keys` 元数据、确认启用集合、AES-GCM 绑定用户与 Key ID 加密存储，以及逐把 Key 请求固定网关 `GET /v1/models` 同步模型与并发防旧覆盖逻辑。编写服务层单测验证多页拉取、零 Key、单 Key 失败保留上次成功结果、上游撤销清理及响应不含 Key 明文，并同步更新 `docs/backend/backend-database.md`。
- [x] 3.2 按用户持久化生图、视频、文本、音频四类默认 `{ keyId, model }` 组合，在模型刷新与 Key 变更时自动校验有效性并将失效组合置为待重选，禁止跨用户引用 Key。编写单测验证同名模型跨 Key 隔离、切换 Key 清空模型及失效重选状态。
- [x] 3.3 重构 `web/src/components/layout/app-config-modal.tsx` 的「配置与用户偏好」为两段式 Sub2API Key 勾选确认 + 四类能力默认 `{ keyId, model }` 级联选择（宽屏双列对齐、窄屏单列堆叠），移除本地手工渠道增删表单，零 Key 时展示前往同源 `/keys` 的链接与刷新入口；同步改造 `model-picker.tsx` 及画布/生图/视频各模型选择入口按 `keyId::model` 传递所选 Key 与模型并区分显示 Key 名称与分组。

## 4. 固定网关代理与后台视频轮询

- [x] 4.1 在 `handler/ai.go` 及各 AI 生成入口改为按当前认证用户、所选 `keyId` 与 `model` 解密服务端已启用凭据并转发至固定 Sub2API 网关（忽略客户端自定义地址或明文 Key，不扣减本地算力点），适配 Grok 分组的 `POST /v1/tts` 音频请求且仅在 Key 含可用音频模型时暴露音频选项。编写处理器单测验证有效代理、未启用/越权 Key 拒绝、Grok 音频转换及下载资源不泄漏 Key。
- [x] 4.2 在 `model/video_task.go`、`repository/video_task.go`、`handler/video_task.go` 中持久化提交视频任务的原 `keyId` 与上游任务 ID，改造后台轮询按任务所属用户与原 `keyId` 解密当前仍启用的凭据查询 `/v1/videos/:request_id`，原 Key 停用或上游 401/403 时标记凭据不可用且不切换其他 Key。编写测试验证进程重启续查、修改默认 Key 不影响存量任务及凭据失效报错。

## 5. 文档同步与集成验收

- [x] 5.1 检查并更新 `docs/progress/todo.md` 与 `docs/progress/pending-test.md`，记录同源子路径部署、无独立登录入口、全站未登录拦截、两段式 Key/模型配置及固定网关四类生成与视频轮询的待测试验收项，并在 `CHANGELOG.md` 的 `Unreleased` 补充版本级归纳。
- [x] 5.2 在 Caddy 同源反向代理 + 目标 Sub2API 实例环境下完成端到端验收：验证未登录 Sub2API 时全站拦截、普通用户与管理员登录后角色自动同步、开启 `enforceSessionBinding` 时管理面同步不触发踢号、宽窄屏与键盘操作配置弹窗（零 Key / 未启用 / 部分失败 / 失效重选），以及不同分组 Key 下的文本、生图、视频轮询与音频请求正常完成。

## Workflow follow-up

- 归档前先处理工作区未归档的 `remove-ads-and-upstream-links`：本变更彻底移除了本地用户名密码登录与 TokenDance OAuth 登录，归档合并主 spec 时以本变更的 `sub2api-embedded-access` 取代 `account-login`，并移除 `model-channel-settings` 中保留 TokenDance 登录入口的要求。
- 用户在 `docs/progress/pending-test.md` 确认验收通过后，再将正式功能说明更新至 `docs/overview/features.md`。
