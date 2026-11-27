# Design

## Context

- Sub2API 登录成功后不写 Cookie，仅将面板 JWT 写入浏览器 `localStorage.auth_token`（并由前端自动刷新），且 `CustomPageView.vue` 的 `embedded-url.ts` 已移除 iframe URL 中的 `token` 参数，跨源部署无法在不改动 Sub2API 代码的前提下获取用户 JWT。
- Sub2API 的管理面接口（`GET /api/v1/user/profile`、`GET /api/v1/keys`）受 `jwt_auth.go` 保护，开启 `enforceSessionBinding` 时会比对请求客户端 IP 与 `User-Agent` 指纹，不匹配会撤销整组登录会话；模型网关 `/v1/models`、生图、文本、视频和音频使用 API Key 鉴权。
- Sub2API 已占用根路径 `/`、`/login`、`/keys`、`/admin`、`/assets/*`、`/api/v1/*` 与 `/v1/*`，直接同源根路径混部会与画布现有的 `/`、`/admin`、`/assets`、`/api/*` 路由冲突。
- 项目尚未上线（见 `proposal.md - Why`），无需保留独立部署兼容开关、旧用户密码字段迁移或第三方登录残留。

## Goals / Non-Goals

**Goals**

- 在不修改 Sub2API 源码的前提下，通过 Caddy 同源反向代理让画布安全复用 Sub2API 登录态与用户 API Key。
- 彻底清除画布内所有本地登录注册、TokenDance OAuth 和手工模型渠道代码，保持单一鉴权与单一网关模型。
- 隔离浏览器可见配置与服务端加密存储的 Sub2API API Key 明文，保证页面关闭或进程重启后视频任务仍能用原 Key 轮询。

**Non-Goals**

- 在画布内提供独立的账号注册、密码登录、跳转式 OAuth 授权按钮或未登录本地访客（guest）模式。
- 在画布内创建、编辑或删除 Sub2API API Key，或允许用户自定义第三方网关 URL 与协议。
- 修改 Sub2API 仓库源码。

## Decisions

### 1. Caddy 同源反向代理与 `basePath` 子路径隔离

```text
                       https://your-domain.com (Caddy)
                                      |
                +---------------------+---------------------+
                | /* (默认)                                 | /<basePath>/*
                v                                           v
      +-------------------+                       +-------------------+
      |      Sub2API      |                       |  Infinite Canvas  |
      |  /, /login, /keys |                       |  /<basePath>/...  |
      |  /admin, /assets  |                       |  /<basePath>/api  |
      |  /api/v1, /v1     |                       +-------------------+
      +-------------------+                                 ^
                |                                           |
                +-----> Browser localStorage["auth_token"] -+
```

- **决策**：通过环境变量 `NEXT_PUBLIC_BASE_PATH`（默认如 `/studio`，必须以 `/` 开头且非 `/`）配置 Next.js `basePath`。画布所有前端路由、静态资源（如 `/logo.svg`、`/director/index.html`、Service Worker）及前端发往画布自身 `/api/*` 的请求统一挂载在 `<basePath>` 下；Caddy 将 `/<basePath>*` 反代至画布容器，其余路径交给 Sub2API。
- **理由**：彻底避开 Sub2API 的 `/`、`/admin`、`/assets/*` 与 `/api/v1/*`，同时保证画布与 Sub2API 处于完全相同的浏览器 Origin（协议 + 域名 + 端口），无需修改 Sub2API 即可直接读取 `window.localStorage.getItem("auth_token")`，且在 Sub2API 自定义页面 iframe 内打开时天然同源。
- **备选方案**：跨子域部署并通过 URL `?token=` 或 `postMessage` 传递凭据——前者已被上游 Sub2API 移除且有日志泄漏风险，后者需要改动 Sub2API 前端代码，均不符合“不改 Sub2API 代码”的约束。

### 2. 同源 JWT 实时读取、指纹透传与全站未登录拦截

- **决策**：
  1. 前端启动及监听 `window` 的 `storage` 事件（以及页面重新可见时）读取同源 `localStorage.getItem("auth_token")`。
  2. 当 `auth_token` 缺失、为空或经后端核验无效时，清除画布本地会话，全站统一渲染「请先在 Sub2API 登录后打开无限画布」拦截视图，不渲染业务页面，不提供 guest 模式，也不渲染任何登录或退出登录按钮。
  3. 当存在 `auth_token` 时，前端调用画布会话交换接口建立或刷新画布 JWT 会话；后续打开配置弹窗读取/确认 `/api/v1/keys` 时，前端通过请求头携带当前最新的 `auth_token` 供画布后端即时向 Sub2API 管理面请求，**服务端不再在内存中驻留用户的 Sub2API 面板 JWT**。
  4. 画布后端请求 Sub2API 管理面（`GET /api/v1/user/profile`、`GET /api/v1/keys`）时，原样转发浏览器请求的 `User-Agent` 与客户端真实 IP（`X-Forwarded-For` / `X-Real-IP`），部署文档明确 Caddy 与 Sub2API `trusted_proxies` 配置要求，使 `enforceSessionBinding` 计算出的指纹与浏览器一致。
  5. 以 `/api/v1/user/profile` 返回的 `id` 建立确定性的本地 `sub2api:<id>` 用户，显示名同步上游资料；仅当上游 `role == "admin"` 时授予画布管理员角色，其余角色一律映射为普通用户（重新交换时实时同步升降级）；本地被封禁（`status == ban`）的账号仍可拒绝访问画布。
- **理由**：Sub2API 前端会自动轮转刷新 `localStorage.auth_token`，按需从同源 `localStorage` 读取可避免画布进程重启或上游 token 轮转后丢失 Key 管理能力；透传 IP/UA 则避免了服务端代调触发 Sub2API 会话撤销。

### 3. 彻底清理本地登录注册、TokenDance 与自定义渠道

- **决策**：直接删除而非隐藏以下模块：
  - **后端鉴权与用户模型**：删除 `POST /api/auth/register`、`POST /api/auth/login`、`POST /api/admin/login`；删除 `service.EnsureDefaultAdmin` 及 `config` 中的 `ADMIN_USERNAME`、`ADMIN_PASSWORD`；删除 `PublicAuthSetting.AllowRegister`（公开设置若无其他认证字段则精简对应配置项）；`model.User` 删除 `Password`、`GithubID`、`LinuxDoID`、`WechatID` 字段；后台用户管理接口移除新建用户、修改密码、修改用户名和修改角色逻辑（仅保留列表查看、状态启禁、算力点记录查看/调整或删除）。
  - **前端登录与布局**：删除 `web/src/app/(user)/login/page.tsx`；删除 `not-found.tsx` 的「去登录」按钮；删除 `user-status-actions.tsx` 的未登录「登录」链接及已登录下拉菜单中的「退出登录」项；删除 `admin/layout.tsx` 侧栏底部的「退出登录」按钮及跳 `/login` 逻辑；`admin/users/page.tsx` 移除「新增」按钮、密码与角色编辑项及 `Linux.do` 列；`admin/settings/page.tsx` 移除 `allowRegister` 开关。
  - **TokenDance 与自定义模型渠道**：删除 `web/src/app/(user)/tokendance/callback/page.tsx`、`web/src/lib/tokendance-oauth.ts`、`web/src/services/api/protocols/tokendance.ts`、`handler/tokendance.go`、`service/tokendance.go` 及各处的 TokenDance 分支与登录按钮；删除 `client-root-init.tsx` 中读取 URL `baseUrl` / `apiKey` 参数导入渠道的逻辑；移除个人配置弹窗中手工增删本地 OpenAI 兼容渠道的界面，统一替换为 Sub2API Key 与模型配置（ComfyUI Bridge / RunningHub 工作流若仍需保留则仅保留工作流自身配置，不混入通用模型渠道密钥输入）。
- **理由**：项目只服务于 Sub2API 同源集成，删除死代码可显著减少维护成本并杜绝绕过 Sub2API 鉴权的旁路入口。

### 4. 按用户和 Key ID 管理已启用 Key 与两段式配置弹窗

```text
Desktop
[ API Key checklist                          ]
[ Confirm enabled ] [ Fetch models ] [ Sync ]
[ Image   Key select  | Model select         ]
[ Video   Key select  | Model select         ]
[ Text    Key select  | Model select         ]
[ Audio   Key select  | Model select         ]
[                          Preference actions ]

Narrow
[ API Key checklist       ]
[ Confirm enabled         ]
[ Fetch models            ]
[ Sync                    ]
[ Image                   ]
[ Key select              ]
[ Model select            ]
[ ...                     ]
[ Preference actions      ]
```

- **决策**：
  - 服务端分页拉取当前 Sub2API 用户的完整 `/api/v1/keys` 列表，向浏览器仅返回 `id`、名称、分组、状态与同步元数据，丢弃未启用 Key 的明文。
  - 用户勾选并点击「确认启用」或手动「拉取模型」时，后端核验该 Key 归属当前 Sub2API 用户且状态可用，使用上游返回的 Key 明文逐把请求固定网关 `GET <gateway>/v1/models`，并以部署配置的对称加密密钥（AES-GCM，AAD 绑定用户 ID 与 Key ID）持久化已启用 Key 的密文与模型列表。较旧的并发同步结果按版本号/时间戳丢弃，不得覆盖较新的确认结果。
  - 四种能力（生图、视频、文本、音频）分别保存默认 `{ keyId, model }`；切换 Key 时清空对应模型，画布内模型选择器沿用 `keyId::model` 区分不同 Key 下的同名模型并展示 Key 名称与分组。
  - 零 Key 状态在弹窗内提示「请前往 Sub2API 创建 API Key」，提供打开同源 `/keys` 的入口与返回后刷新按钮；上游删除或禁用某把 Key 时自动停用、清理密文并将关联默认项置为待重选。

### 5. 固定网关代理与后台视频任务绑定

- **决策**：
  - 所有文本、生图、视频与音频 AI 请求均经画布后端代理，按当前认证用户、所选 `keyId` 与 `model` 解密已启用凭据并转发至部署配置的固定 Sub2API 网关，忽略客户端传入的任何自定义网关地址或明文 API Key。用量与计费由 Sub2API 网关按该 Key 处理，画布侧不重复扣减本地算力点。
  - 音频能力根据 Key 实际分组模型与端点适配，针对 Sub2API Grok 分组的 `POST /v1/tts` 做请求转换；无音频模型的 Key 不展示音频可选项。
  - 视频任务在提交 `/v1/videos` 时持久化用户 ID、Key ID 与上游任务 ID；后台轮询 `/v1/videos/:request_id` 时按原用户 ID 与原 Key ID 解密当前仍启用的凭据，不依赖浏览器在线、Sub2API 面板会话或当前默认模型设置。原 Key 被停用或上游拒绝认证时将任务标记为凭据不可用，不自动切换至其他 Key；下载生成结果时严禁向非配置网关转发 API Key。

## Risks / Trade-offs

- [同源共享 `localStorage` 的前端安全边界] → 画布与 Sub2API 同源意味着任一侧 XSS 都可访问同源存储；画布移除所有外部推广脚本与第三方渠道导入，收敛 CSP，且服务端仍独立签发画布会话并加密存储 API Key。
- [Sub2API 开启 `enforceSessionBinding` 导致服务端代调 401] → 画布后端调用 `/api/v1/user/profile` 与 `/api/v1/keys` 时严格透传客户端 IP 与 `User-Agent`，并在部署文档写明 Caddy 转发头与 Sub2API `trusted_proxies` 配置步骤；若上游返回 401 则提示用户回到 Sub2API 刷新登录态。
- [加密密钥丢失或更换绑定 Sub2API 实例] → 启动时强校验加密密钥长度与格式，无效则拒绝启动；文档明确备份密钥要求，更换 Sub2API 实例需使用独立数据库。
- [与未归档变更 `remove-ads-and-upstream-links` 的规范重叠] → 本变更彻底删除本地账号密码登录与 TokenDance 登录，归档时直接覆盖并取代该变更中的 `account-login` 及 `model-channel-settings` TokenDance 条款。

## Migration Plan

1. 在环境变量中配置 `NEXT_PUBLIC_BASE_PATH`（如 `/studio`）、Sub2API 管理面与网关地址、以及稳定的 32 字节凭据加密密钥，移除旧的 `ADMIN_USERNAME`、`ADMIN_PASSWORD`。
2. 在 Caddy 中配置同源规则：`handle /studio*` 转发至画布容器，其余流量转发至 Sub2API，并确保传递真实客户端 IP 头；在 Sub2API `trusted_proxies` 中放行 Caddy 与画布容器内网地址，并在自定义菜单中填入同源 `/studio/canvas`（或 `/studio`）。
3. 启动服务自动迁移新表结构后，分别使用 Sub2API 普通用户与管理员账号验证同源自动登录、未登录拦截、Key 启用与四类模型调用及后台视频轮询。
