# Proposal

## Why

本项目基于上游开源仓库二次开发，代码和文档里带有上游作者的赞助商广告、推广返利链接、微信群二维码和指向作者账号的外链。这些内容对本项目用户是无关噪声，部分链接还带着上游的推广码。仓库已迁到 `c4lnn/infinite-canvas`，需要把这些内容清理干净。

## What Changes

- **BREAKING** 删除首页广告轮播：移除 2 张返利推广卡片（88API、秘塔）、4 张托管在作者图床的功能图，以及跳转到作者站点的“提示词仓库”按钮。
- 删除站点公告条：其中含 TokenDance 补贴广告和微信群二维码外链。
- 删除顶栏 GitHub 图标（指向作者仓库）。
- 版本更新检查改为读取本仓库：顶栏版本号、版本更新弹窗和新版本提示保留，检查地址从作者仓库改为 `c4lnn/infinite-canvas`。
- 删除模型渠道设置里 4 个带推广码的“获取 API Key”跳转按钮（MiniMax & METASO、APIMart、88API、MiMo）。
- **BREAKING** 删除 Linux.do OAuth 登录：移除授权与回调接口、相关后端逻辑、环境配置项、登录页入口和后台设置卡片。
- 删除 npm 发布 workflow `canvas-agent.yml`（推送到本仓库后必然失败）。
- `docker-compose.yml` 的镜像改为 `ghcr.io/c4lnn/infinite-canvas:latest`。
- README 重写为项目简介、核心功能、技术栈、快速开始、文档入口和开源协议；文档中的仓库地址改为本仓库。
- 删除商务合作、打赏支持文档及其索引入口，删除赞助商图片。

### 明确不做

- 保留 Go module 名（`github.com/tigerowo/infinite-canvas`）等基础模块标识。
- 保留 README 的上游出处声明和开源协议说明。
- 说明：早期立项时曾暂留的 `users.linux_do_id`、TokenDance OAuth 登录、URL 参数（`?baseUrl=&apiKey=`）自动填充及 `canvas-agent` / `ffmpeg` 相关依赖，已随现行 `sub2api-embedded-access` 与 `remove-canvas-agent` 规范彻底移除，不再保留。

## Capabilities

### New Capabilities

以下能力随本变更建立于 `specs/<capability-path>/spec.md`，并与现行主规范（`sub2api-embedded-access`、`admin-system-settings`、`no-local-billing`、`no-workflow-execution`、`manual-canvas-operation`）保持一致：

- `app-entry-pages`：应用入口页面（首页、404 页、顶栏）的可见内容约束，规定不得出现广告、公告条和作者仓库外链，首页展示区保留部署子路径且封面仅从本站同源加载，版本更新检查只读取本仓库。
- `model-channel-settings`：前端模型协议定义与配置界面的外部跳转约束，规定不含带推广参数的链接，也不包含 `apiKeyUrl`、`modelChannelApiKeyUrls`、TokenDance 授权跳转或旧版通用渠道抽屉。
- `account-login`：移除 Linux.do 第三方 OAuth 登录后的接口与设置边界，规定不提供任何授权/回调入口或登录开关，身份认证统一遵循 `sub2api-embedded-access`。
- `deployment-and-docs`：仓库部署配置和文档的外部引用约束，规定镜像地址、仓库地址和不出现赞助、打赏内容。

### Modified Capabilities

无（不直接修改既有主规范 `openspec/specs/`）。

## Impact

**前端代码（`web/src`）**

- 删除文件：`app/(user)/home-banner-carousel.tsx`、`components/layout/announcement-banner.tsx`、`components/layout/github-link.tsx`、`public/icons/linuxdo.svg`。
- 修改文件：`app/(user)/page.tsx`、`app/not-found.tsx`、`components/layout/app-top-nav.tsx`、`components/layout/user-status-actions.tsx`、`components/layout/app-config-modal.tsx`、`app/(admin)/admin/settings/page.tsx`、`app/(user)/login/page.tsx`、`services/api/admin.ts`、`lib/model-channel.ts`、`lib/model-channel.test.ts`、`hooks/use-version-check.ts`；并在 6.2/6.3 类型检查收尾中同步更新 `web/package.json`、`web/next.config.ts`、`app/(user)/canvas/[id]/canvas-client-page.tsx`、`components/audio-settings-panel.tsx`、`components/minimax-tts-voice-select.tsx` 与 `.github/workflows/ci.yml`。

**后端代码（Go）**

- 修改文件：`config/config.go`、`router/router.go`、`handler/auth.go`、`service/auth.go`、`service/auth_redirect_test.go`、`service/settings.go`、`model/setting.go`、`repository/user.go`（本变更移除 `GetUserByLinuxDoID`；后续同源登录改造已进一步清理本地认证与 `linux_do_id` 残留）。
- API 变化：`GET /api/auth/linux-do/authorize` 和 `GET /api/auth/linux-do/callback` 不再存在（在现行架构下 `/login`、TokenDance 回调等同样不再提供）。
- 配置变化：环境变量 `LINUX_DO_AUTHORIZE_URL`、`LINUX_DO_TOKEN_URL`、`LINUX_DO_USERINFO_URL` 不再被读取。
- 数据影响：`settings` 表里不再读取、保存或下发 `auth.linuxDo` 与注册开关。

**仓库与文档**

- 删除文件：`.github/workflows/canvas-agent.yml`、`docs/support/donate.md`、`docs/business/business.md`、`assets/88.webp`、`assets/metaso.png`、`assets/wc.png`。
- 修改文件：`docker-compose.yml`、`README.md`、`docs/index.md`、`docs/business/license.md`、`docs/overview/docker.md`、`docs/overview/quick-start.md`、`docs/backend/backend-database.md`、`docs/backend/system-settings.md`、`docs/progress/pending-test.md`、`CHANGELOG.md`。

**运行时行为变化**

- 版本更新检查请求 `raw.githubusercontent.com` 上本仓库 `main` 分支的 `VERSION` 和 `CHANGELOG.md`，不再请求作者仓库。
- 首页不再从 `gcore.jsdelivr.net` 加载任何资源。
- `docker compose up` 在 `ghcr.io/c4lnn/infinite-canvas:latest` 镜像发布前会拉取失败；在此之前本地运行需使用 `docker-compose.local.yml`。
