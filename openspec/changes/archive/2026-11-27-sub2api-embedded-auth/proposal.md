# Proposal

## Why

无限画布作为 Sub2API 的同源配套应用运行，用户应当直接沿用当前浏览器在 Sub2API 已登录的账号与分组 API Key，不需要在画布侧再次注册、登录或手工复制渠道密钥。保留独立部署开关、本地账号密码、第三方渠道授权和自定义渠道会引入多余分支与攻击面，需要将鉴权和模型入口彻底收敛为单一的 Sub2API 同源模式。

## What Changes

- **BREAKING** 改为纯 Sub2API 同源单模式，移除独立部署模式与嵌入开关。画布挂载在 Caddy 同源子路径（`basePath`）下，前端直接读取同源 `localStorage.auth_token` 向画布后端换取会话；无有效 Sub2API 登录态时全站统一拦截并提示先在 Sub2API 登录，不再提供未登录访客模式。
- **BREAKING** 彻底删除项目内所有其他登录、注册与会话切换入口：移除 `/login` 页面、顶栏与后台的「登录 / 退出登录」按钮、404 页「去登录」按钮；移除 `POST /api/auth/login`、`POST /api/auth/register`、`POST /api/admin/login` 接口；移除启动默认管理员创建（`EnsureDefaultAdmin` 及 `ADMIN_USERNAME`、`ADMIN_PASSWORD`）、公开设置注册开关（`allowRegister`）、后台新增本地用户与改密码/改角色能力，以及用户表 `Password`、`LinuxDoID`、`GithubID`、`WechatID` 等历史残留字段。
- **BREAKING** 彻底删除 TokenDance OAuth 登录（回调页、PKCE 工具、协议适配与配置界面登录按钮）、URL `?baseUrl=&apiKey=` 渠道导入以及本地手工填写模型渠道入口。
- 在「配置与用户偏好」中集中管理当前 Sub2API 用户的 API Key 与默认模型：勾选并确认启用的 Key 后自动逐把拉取模型，支持手动刷新；生图、视频、文本、音频分别先选 Key 再选该 Key 下的模型；账号尚无 Key 时引导前往同源 `/keys` 页面创建。
- 服务端按用户加密持久化已启用 Key 的凭据；画布 AI 请求与后台视频轮询均使用所选 Key 经部署固定的 Sub2API 网关发出。

## Capabilities

### New Capabilities

- `sub2api-embedded-access`: 提供同源 Sub2API 身份鉴权与全站未登录拦截、唯一登录入口约束、按用户管理已启用 Key 与四类默认模型，以及经对应 Key 发起固定网关请求和后台轮询视频任务。

### Modified Capabilities

## Impact

- **部署与路由**：Next.js 增加可配置 `basePath` 子路径能力，通过 Caddy 与 Sub2API 同源反向代理部署；环境变量移除 `ADMIN_USERNAME`、`ADMIN_PASSWORD`，新增画布子路径、Sub2API 内网/同源管理面与网关基址及凭据加密密钥配置。
- **后端（Go）**：重构 `config`、`router`、`handler/auth.go`、`service/auth.go`、`model/user.go`、`model/setting.go`，移除密码注册登录、默认管理员、注册开关、TokenDance 协议适配；新增 Sub2API 资料核验、Key 清单同步、凭据加密存储及固定网关代理与视频轮询绑定。
- **前端（`web/src`）**：删除 `app/(user)/login/page.tsx`、`app/(user)/tokendance/callback/page.tsx`、`lib/tokendance-oauth.ts` 及相关协议文件；改造 `client-root-init.tsx`、顶栏与后台布局、配置弹窗和模型选择器，实现同源 `auth_token` 监听、未登录全站拦截与两段式 Key/模型选择。
- **数据与文档**：更新 `users` 表结构、系统设置结构及新增的用户 Sub2API Key 凭据表，同步更新数据库、系统设置、部署与待验收文档。
