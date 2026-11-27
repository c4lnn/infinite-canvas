# Tasks

## 1. 后端：删除 Linux.do 登录流程和设置结构体

- [x] 1.1 在 `config/config.go` 删除 `LinuxDoAuthorizeURL`、`LinuxDoTokenURL`、`LinuxDoUserInfoURL` 三个字段；在 `router/router.go` 删除 `/auth/linux-do/authorize` 和 `/auth/linux-do/callback` 两条路由；在 `handler/auth.go` 删除 `LinuxDoAuthorize`、`LinuxDoCallback`、`loginRedirect`，并删除不再使用的 `net/url`、`strings` import。验证：`go build ./...` 通过，且 `grep -rn "LinuxDo\|linux-do" config router handler` 无结果。
- [x] 1.2 在 `service/auth.go` 删除 `userExtra`、`LinuxDoAuthorizeURL`、`LoginWithLinuxDo`、`linuxDoTokenResponse`、`linuxDoUserResponse`、`linuxDoAccessToken`、`linuxDoRedirectURI`、`linuxDoProfile`、`doLinuxDoJSON`、`linuxDoUsername`、`linuxDoAvatar`、`decodeState`，并删除随之不再使用的 `bytes`、`encoding/base64`、`io`、`net/url`、`fmt` import；保留 `safeRedirectPath`、`RequestOrigin`、`firstNonEmpty` 和保存用户时沿用已存 `LinuxDoID` 的逻辑。`firstNonEmpty` 在 `service` 包内被 `autodl.go`、`comfy_bridge.go`、`workflow_agent.go`、`workflow_task.go` 共 12 处调用，不能删。验证：`go build ./...` 和 `go vet ./...` 通过，`grep -n "linuxDo\|LinuxDo\|decodeState\|userExtra" service/auth.go` 只剩 `LinuxDoID` 沿用逻辑那两行，`grep -c "func firstNonEmpty" service/auth.go` 输出 1。
- [x] 1.3 在 `service/auth_redirect_test.go` 删除 `TestDecodeStateRejectsOpenRedirect` 及不再使用的 `encoding/base64` import，保留 `TestSafeRedirectPath`。验证：`go test ./service/ -run "TestSafeRedirectPath" -v` 显示该测试通过且为 PASS。
- [x] 1.4 在 `model/setting.go` 删除 `PublicAuthSetting.LinuxDo` 字段、`PublicLinuxDoAuthSetting`、`PrivateAuthSetting`、`PrivateLinuxDoAuthSetting`，以及 `PrivateSetting.Auth` 字段；在 `service/settings.go` 删除 `hidePrivateAPIKeys` 里的 LinuxDo 分支、`keepPrivateAuthSecrets` 函数及其在 `SaveSettings` 中的调用。验证：`go build ./...` 和 `go vet ./...` 通过，`grep -rn "LinuxDo\|PrivateAuthSetting\|keepPrivateAuthSecrets" model service` 无结果。
- [x] 1.5 在 `repository/user.go` 删除 `GetUserByLinuxDoID` 函数及其注释，保留列表搜索里的 `linux_do_id` 条件。验证：`go build ./...` 通过，`grep -n "GetUserByLinuxDoID" -r . --include=*.go` 无结果，`grep -n "linux_do_id" repository/user.go` 仍有列表搜索那一处。

## 2. 前端：删除首页轮播、公告条、GitHub 图标，版本检查改为本仓库

- [x] 2.1 删除 `web/src/app/(user)/home-banner-carousel.tsx`、`web/src/components/layout/announcement-banner.tsx`、`web/src/components/layout/github-link.tsx` 三个文件。`version-release-modal.tsx`、`use-version-check.ts`、`lib/release.ts`、`constant/env.ts` 属于版本更新功能，保留不删。验证：`ls` 确认这三个路径不存在，另外四个文件仍然存在。
- [x] 2.2 修改 `web/src/app/(user)/page.tsx`：删除 `HOME_BANNERS` 数组和 `HomeBannerCarousel` 的 import 与使用，删除跳转外站的“提示词仓库”按钮，去掉输入框容器的 `mt-12`；标题区删除“提示词仓库”按钮后把 `md:grid-cols-[1fr_auto_1fr]` 三栏布局和空的 `<div />` 占位改成 `md:grid-cols-[1fr_auto]` 两栏：标题和说明靠左，“提示词库”链接靠右。原来标题居中靠的是三栏两侧对称占位，只剩两栏后无法保持居中。验证：`cd web && npx tsc --noEmit` 通过，`grep -n "HOME_BANNERS\|HomeBannerCarousel\|gcore.jsdelivr\|prompts.tdeh.top\|mt-12" "src/app/(user)/page.tsx"` 无结果。
- [x] 2.3 修改 `web/src/components/layout/app-top-nav.tsx` 和 `web/src/app/not-found.tsx`：删除 `AnnouncementBanner` 的 import 和使用。验证：`npx tsc --noEmit` 通过，`grep -rn "AnnouncementBanner\|announcement-banner" src` 无结果。
- [x] 2.4 修改 `web/src/components/layout/user-status-actions.tsx`：删除 `GitHubLink` 的 import 和使用，删除 `gitHubClassName`、`gitHubStyle` 两个变量和不再使用的 `cn` import。`VersionReleaseModal`、`versionStyle`、`iconStyle`、`CSSProperties`、`RefObject` 仍被版本弹窗和其他代码使用，保留。验证：`npx tsc --noEmit` 通过，`grep -n "GitHubLink\|github-link\|gitHub\|\bcn\b" src/components/layout/user-status-actions.tsx` 无结果，`grep -c "VersionReleaseModal" src/components/layout/user-status-actions.tsx` 输出 2。
- [x] 2.5 修改 `web/src/hooks/use-version-check.ts` 第 6-7 行：把 `latestVersionUrl` 和 `latestChangelogUrl` 里的 `tigerowo/infinite-canvas` 换成 `c4lnn/infinite-canvas`，其余不动；`web/next.config.ts`、`lib/release.ts`、`constant/env.ts`、`version-release-modal.tsx` 不改。验证：`npx tsc --noEmit` 通过，`grep -n "raw.githubusercontent.com" src/hooks/use-version-check.ts` 的两行都是 `c4lnn/infinite-canvas/main/`，`grep -rn "tigerowo/infinite-canvas" src/hooks src/lib/release.ts src/constant src/components/layout` 无结果。

## 3. 前端：删除推广按钮和 Linux.do 登录入口

- [x] 3.1 修改 `web/src/lib/model-channel.ts`：删除 minimax、apimart、88api、mimo 四项的 `apiKeyUrl` 字段和 `modelChannelApiKeyUrls` 导出，其余字段和 `tokenDanceAppUrl`、`modelChannelAttributionHeaders` 不动。验证：`npx tsc --noEmit` 通过，`grep -n "apiKeyUrl\|ApiKeyUrls\|aff=\|s=tt\|ref=JFZQR2" src/lib/model-channel.ts` 无结果。
- [x] 3.2 修改 `web/src/lib/model-channel.test.ts`：删除 `modelChannelApiKeyUrls` 的 import 和第 37-41 行的断言，其余三个测试保持不变。验证：`cd web && npx tsc --noEmit` 通过，且用 `node --input-type=module -e` 配合 `--experimental-strip-types` 直接 import `./src/lib/model-channel.ts`，断言 `modelChannelProtocols` 仍有 13 项、`modelChannelDefaultBaseUrls.tokendance` 仍为 `https://tokendance.space/gateway/v1`、`directAIProviderForProtocol("kie")` 为 `"kie"`、`directAIProviderForProtocol("openai")` 为 `null`，脚本输出 ok。测试文件本身用 `./model-channel` 无扩展名导入，本机没有 `bun` 和 `tsx`，不要用 `node --test` 直接跑它。
- [x] 3.3 修改 `web/src/components/layout/app-config-modal.tsx` 和 `web/src/app/(admin)/admin/settings/page.tsx`：删除 `modelChannelApiKeyUrls` 的 import 和使用，两处按钮的条件改为只在协议为 `tokendance` 时渲染“登录”；后台设置页同时删除 `channelApiKeyUrl` 变量，并把按钮上恒为 `undefined` 的 `href`、`target` 属性去掉。验证：`npx tsc --noEmit` 通过，`grep -rn "获取 API Key\|modelChannelApiKeyUrls\|channelApiKeyUrl" src` 无结果。
- [x] 3.4 修改 `web/src/app/(user)/login/page.tsx`：删除 `linuxDoEnabled` 变量和“使用 Linux.do 登录”按钮，`useConfigStore` 仍被 `allowRegister` 使用，保留。验证：`npx tsc --noEmit` 通过，`grep -n "linuxDo\|linuxdo\|Linux.do" "src/app/(user)/login/page.tsx"` 无结果。
- [x] 3.5 修改 `web/src/app/(admin)/admin/settings/page.tsx`：删除“Linux.do 登录”整张卡片，`emptySettings` 里 `public.auth` 改为只含 `allowRegister`、`private` 里删除 `auth` 项，`normalizePublicSetting` 的 `auth` 只保留 `allowRegister`，`normalizePrivateSetting` 里删除 `auth` 项；`Row`、`Col`、`Switch`、`Input`、`Space`、`Typography`、`Card` 在别处仍有使用，保留 import。验证：`npx tsc --noEmit` 通过，`grep -n "linuxDo\|linuxdo\|Linux.do\|LinuxDO" "src/app/(admin)/admin/settings/page.tsx"` 无结果。
- [x] 3.6 修改 `web/src/services/api/admin.ts`：`AdminPublicSettings.auth` 只保留 `allowRegister`，`AdminPrivateSettings` 里删除 `auth` 项；`AdminUser.linuxDoId` 保留。验证：`npx tsc --noEmit` 通过。
- [x] 3.7 删除 `web/public/icons/linuxdo.svg`。验证：`ls web/public/icons` 不包含 `linuxdo.svg`，`grep -rn "linuxdo.svg" web/src` 无结果。

## 4. 部署配置和仓库文件

- [x] 4.1 修改 `docker-compose.yml`：`image` 改为 `ghcr.io/c4lnn/infinite-canvas:latest`，`pull_policy`、`build`、`env_file`、`volumes`、`ports`、`restart` 不动。验证：`docker compose config` 输出里的 `image` 是 `ghcr.io/c4lnn/infinite-canvas:latest`。
- [x] 4.2 删除 `.github/workflows/canvas-agent.yml`。验证：`ls .github/workflows` 只有 `ci.yml` 和 `docker-image.yml`。
- [x] 4.3 删除 `docs/support/donate.md`、`docs/business/business.md`、`assets/88.webp`、`assets/metaso.png`、`assets/wc.png`，并删除因此变空的 `docs/support` 目录；`docs/business/license.md` 和 `assets` 目录里若还有其他文件则保留。验证：`ls docs/support docs/business assets` 确认上述五个路径不存在。

## 5. 文档同步

- [x] 5.1 重写 `README.md`，结构为项目简介、核心功能、技术栈、快速开始、文档、开源协议；快速开始使用 `git clone https://github.com/c4lnn/infinite-canvas.git`，Docker 一节写明 `docker compose up -d` 拉取 `ghcr.io/c4lnn/infinite-canvas:latest`、本地构建用 `docker compose -f docker-compose.local.yml up -d --build`；保留上游出处声明和 AGPL-3.0 协议说明；不包含赞助商、打赏、交流群、Star 历史、徽章、作者图床图片和 `chatgpt2api` 链接。验证：`grep -nE "aff=|tdeh|star-history|img.shields|赞助|打赏|交流群|chatgpt2api|basketikun/" README.md` 只命中出处声明那一行里的上游仓库名。
- [x] 5.2 修改 `docs/index.md`：删除“商务合作”分区下的“商务合作”条目和整个“赞助支持”分区；“开源协议”条目移到“项目介绍”分区下。验证：`grep -n "商务合作\|赞助\|打赏\|donate\|business" docs/index.md` 只剩 `business/license` 一处。
- [x] 5.3 修改 `docs/business/license.md`：删除末尾“如果你需要私有化部署支持、定制开发服务，请查看商务合作”那一句。验证：`grep -n "商务合作\|business\"" docs/business/license.md` 无结果。
- [x] 5.4 修改 `docs/overview/docker.md` 和 `docs/overview/quick-start.md`：`git clone` 地址改为 `https://github.com/c4lnn/infinite-canvas.git`；Docker 文档补充说明三点：镜像由推送 `v*` tag 触发构建，首次发布前 `docker compose up` 会拉取失败，GHCR 包需设为 public 才能被外部拉取。另在 Docker 文档里说明版本更新检查读取本仓库 `main` 分支的 `VERSION` 和 `CHANGELOG.md`，发版时必须先把这两个文件推到 `main` 再打 tag，且 `CHANGELOG.md` 的格式不能改。验证：`grep -rn "tigerowo" docs/overview/docker.md docs/overview/quick-start.md` 无结果，`grep -n "VERSION" docs/overview/docker.md` 能命中发版顺序说明。
- [x] 5.5 修改 `docs/backend/backend-database.md`：删除公开设置里 `auth.linuxDo` 字段表和私有设置里 `auth.linuxDo` 字段表，删除 `private.value` 字段表里的 `auth` 一行；`users` 表的 `linux_do_id` 行保留。验证：`grep -n "linuxDo\|Linux.do" docs/backend/backend-database.md` 只剩 `users` 表的 `linux_do_id` 一行。实际还剩第 63 行：`users.extra` 字段说明“扩展信息，第三方资料按平台命名空间保存，如 `linuxDo`”，它描述的是 `extra` 字段本身，`linuxDo` 只是举例，不在本次删除清单内，未改动。代码里已无往 `extra` 写入 `linuxDo` 的地方，这句举例是否保留待用户决定。
- [x] 5.6 修改 `docs/backend/system-settings.md`：公开设置示例 JSON 里 `auth` 只保留 `allowRegister`，字段表删除 `linuxDo.enabled` 一行，私有设置示例 JSON 和字段表里删除 `auth.linuxDo` 相关内容。验证：`grep -n "linuxDo\|Linux.do\|clientId\|clientSecret" docs/backend/system-settings.md` 无结果。
- [x] 5.7 在 `docs/progress/pending-test.md` 记录本次变更的可测试项：首页无轮播、全站无公告条、顶栏无 GitHub 图标、版本号和版本弹窗正常且检查的是本仓库、渠道设置无“获取 API Key”按钮且 TokenDance 登录可用、登录页无 Linux.do 按钮、后台设置无 Linux.do 卡片、Compose 镜像地址。验证：文件里能看到这些条目。
- [x] 5.8 在 `CHANGELOG.md` 的 `Unreleased` 下补充版本级归纳，用已有的 `[调整]` 类型标记，写明移除广告和推广链接、移除 Linux.do 登录、版本更新检查和 Compose 镜像改为本仓库。保持现有格式：条目以 `+ [类型] ` 开头，`Unreleased` 标题本身不改。验证：`git diff --stat CHANGELOG.md` 只增加行，`cd web && node --input-type=module -e 'import { parseChangelog } from "./src/lib/release.ts"; import { readFileSync } from "node:fs"; const r = parseChangelog(readFileSync("../CHANGELOG.md","utf8")); console.log(r[0].version, r[0].items.length)'` 输出的版本是 `Unreleased` 且条目数比改动前多。

## 6. 集成验证

- [x] 6.1 运行 `go build ./... && go vet ./... && go test ./service/ ./config/ ./handler/ ./repository/`。验证：全部通过，无未使用 import 或未定义符号的报错。结果：`go build`、`go vet` 无报错；`service`、`config`、`handler` 三个包测试 `ok`，`repository` 没有测试文件。
- [x] 6.2 在 `web` 目录运行 `npx tsc --noEmit`，并重跑 3.2 的内联断言脚本。验证：类型检查零错误，内联断言输出 ok。实际结果：内联断言输出 ok；`tsc --noEmit` 退出码 2，报 19 个错误，“类型检查零错误”这一条未达到。19 个错误全部是改动前就存在的：在 HEAD `b1f10a1` 的干净检出上运行同一条命令，同样报 19 个，按文件、错误码、消息逐条比对完全一致，只有 `admin/settings/page.tsx` 的 6 条行号整体前移 1 行（该文件第 101 行被删除）。分布在 6 个文件：`admin/settings/page.tsx` 6 条（`resolution` 属性不存在）、`canvas/[id]/canvas-client-page.tsx` 9 条（`string | undefined` 不能赋给 `string`）、`canvas-video-analysis.ts` 2 条（隐式 any）、`audio-settings-panel.tsx` 和 `minimax-tts-voice-select.tsx` 各 1 条（未类型化调用不能带类型参数）。这些都不是本次改动引入的，未修复；`next.config.ts` 设置了 `ignoreBuildErrors: true`，所以 CI 和构建一直不会拦住它们。是否清理这 19 个既有错误，待用户决定。
- [x] 6.3 在 `web` 目录运行 `npx next build`。验证：构建成功，`output: "standalone"` 产物正常生成。本机没有 `bun`，直接运行 `npx next build`，跳过了 `package.json` 里 `build` 脚本的前置步骤 `build:bridge`（ComfyUI Bridge 预构建，与本次改动无关）。结果：退出码 0，21 个路由生成，`.next/standalone/server.js` 存在。注意 `next.config.ts` 设置了 `typescript.ignoreBuildErrors: true`，构建日志显示 `Skipping validation of types`，因此构建成功不代表类型检查通过，类型检查见 6.2。
- [ ] 6.4 启动前后端，在浏览器里逐项检查：首页无轮播、输入框上方无多余间距、提示词展示区标题布局正常；顶栏无公告条、无 GitHub 图标；404 页面无公告条；登录页只有账号密码；个人设置弹窗里选择 MiniMax、APIMart、88API、MiMo 时无跳转按钮，选择 TokenDance 时有“登录”按钮；后台设置页公开标签页无 Linux.do 卡片，渠道抽屉行为与个人设置一致；后台用户列表仍有 Linux.do ID 列。版本功能单独检查：顶栏显示当前版本号 `v0.8.4`，点击弹出“版本更新”弹窗，“最新版本”显示 `v0.8.4`，更新日志列表非空，点击“检查更新”提示“已获取最新版本信息”。验证：浏览器开发者工具的 Network 面板里没有发往 `gcore.jsdelivr.net`、`connect.linux.do` 的请求，发往 `raw.githubusercontent.com` 的请求只有 `c4lnn/infinite-canvas/main/VERSION` 和 `c4lnn/infinite-canvas/main/CHANGELOG.md` 两个地址，没有任何指向 `tigerowo` 的请求。
- [x] 6.5 运行 `git status --short` 和 `git diff --stat`，确认改动范围只包含本 change 的 proposal 列出的文件，没有带入无关的格式化改动。验证：`git diff --stat` 里的每个文件都能在 proposal.md 的 Impact 一节找到。首次核对时 `repository/user.go` 不在 proposal 的后端清单里（任务 1.5 要求删除 `GetUserByLinuxDoID`，design.md 也列了，但 proposal 漏写），已在 proposal.md 的 Impact 补上，补后 39 个改动路径全部能找到。
- [ ] 6.6 修复上方任一项验证暴露的问题后，重跑对应的检查。

## Workflow follow-up

- 按 `/openspec-archive-change` 流程归档本 change，归档时会在 `openspec/specs/` 下生成 4 个能力的主 spec。
- 提交并推送后，按项目发版流程打 `v*` tag 触发镜像构建；到 GitHub 把 `ghcr.io/c4lnn/infinite-canvas` 包改为 public。
- 用户在 `docs/progress/pending-test.md` 确认测试通过后，再把变更写入 `docs/overview/features.md`。
