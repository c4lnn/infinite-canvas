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

- 保留 `users` 表的 `linux_do_id` 字段、用户列表的 Linux.do ID 列和相关查询。
- 保留 TokenDance 渠道的 OAuth 登录功能。
- 保留 `@tigerowo/canvas-agent` npm 包名、Go module 名、ffmpeg release 下载地址等功能性依赖。
- 保留 README 的上游出处声明和开源协议说明。
- 保留 URL 参数自动填充配置（`apiKey` / `baseUrl`）的功能代码。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

无。项目 `openspec/specs/` 目前为空，没有既有能力可修改。

### 本次引入的能力

本项目此前没有任何 spec，以下能力随本次变更首次建立，各自新建 `specs/<capability-path>/spec.md`：

- `app-entry-pages`：应用入口页面（首页、404 页、顶栏）的可见内容约束，规定不得出现广告、公告条和作者仓库外链，以及版本更新检查只读取本仓库。
- `model-channel-settings`：模型渠道配置界面的外部跳转约束，规定除 TokenDance 登录外不得有跳转按钮，且不含推广码。
- `account-login`：账号登录方式与公开登录配置，规定只支持用户名密码登录和注册开关，不存在 Linux.do 登录。
- `deployment-and-docs`：仓库部署配置和文档的外部引用约束，规定镜像地址、仓库地址和不出现赞助、打赏内容。

## Impact

**前端代码（`web/src`）**

- 删除文件：`app/(user)/home-banner-carousel.tsx`、`components/layout/announcement-banner.tsx`、`components/layout/github-link.tsx`、`public/icons/linuxdo.svg`。
- 修改文件：`app/(user)/page.tsx`、`app/not-found.tsx`、`components/layout/app-top-nav.tsx`、`components/layout/user-status-actions.tsx`、`components/layout/app-config-modal.tsx`、`app/(admin)/admin/settings/page.tsx`、`app/(user)/login/page.tsx`、`services/api/admin.ts`、`lib/model-channel.ts`、`lib/model-channel.test.ts`、`hooks/use-version-check.ts`。

**后端代码（Go）**

- 修改文件：`config/config.go`、`router/router.go`、`handler/auth.go`、`service/auth.go`、`service/auth_redirect_test.go`、`service/settings.go`、`model/setting.go`、`repository/user.go`（删除 `GetUserByLinuxDoID`，保留列表搜索里的 `linux_do_id` 条件）。
- API 变化：`GET /api/auth/linux-do/authorize` 和 `GET /api/auth/linux-do/callback` 不再存在。
- 配置变化：环境变量 `LINUX_DO_AUTHORIZE_URL`、`LINUX_DO_TOKEN_URL`、`LINUX_DO_USERINFO_URL` 不再被读取。
- 数据影响：`settings` 表里已存的 `auth.linuxDo` 内容不再被读取或下发；`users.linux_do_id` 字段保留。

**仓库与文档**

- 删除文件：`.github/workflows/canvas-agent.yml`、`docs/support/donate.md`、`docs/business/business.md`、`assets/88.webp`、`assets/metaso.png`、`assets/wc.png`。
- 修改文件：`docker-compose.yml`、`README.md`、`docs/index.md`、`docs/business/license.md`、`docs/overview/docker.md`、`docs/overview/quick-start.md`、`docs/backend/backend-database.md`、`docs/backend/system-settings.md`、`docs/progress/pending-test.md`、`CHANGELOG.md`。

**运行时行为变化**

- 版本更新检查请求 `raw.githubusercontent.com` 上本仓库 `main` 分支的 `VERSION` 和 `CHANGELOG.md`，不再请求作者仓库。
- 首页不再从 `gcore.jsdelivr.net` 加载任何资源。
- `docker compose up` 在 `ghcr.io/c4lnn/infinite-canvas:latest` 镜像发布前会拉取失败；在此之前本地运行需使用 `docker-compose.local.yml`。
