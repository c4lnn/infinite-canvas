# Design

## Context

动机见 proposal.md 的 Why。这里只说明影响实现方式的现状。

**要删的东西分布在三层，彼此独立：**

```
前端页面层     首页轮播 / 公告条 / GitHub 图标 / 推广按钮 / Linux.do 登录按钮
                                版本弹窗（保留，只改检查地址）
                        |
前端数据层     model-channel.ts 的 apiKeyUrl      admin.ts 的 linuxDo 类型     use-version-check.ts 的检查地址
                        |
                        v
后端层         Linux.do 路由 / handler / service / config / 设置结构体
```

**几个约束：**

- 项目此前没有任何 spec，`openspec/specs/` 为空。本次的 4 个能力是项目首批 spec。
- `web/next.config.ts` 在构建时读取根目录 `CHANGELOG.md` 和 `VERSION`，解析后注入 `NEXT_PUBLIC_APP_VERSION` 和 `NEXT_PUBLIC_APP_RELEASES`，供版本弹窗在远程读取失败时回退使用。这部分保留不动。
- `service/auth.go` 里的 `decodeState` 只被 Linux.do 流程使用。同文件的 `firstNonEmpty` 不是：它在 `service` 包内被 `autodl.go`、`comfy_bridge.go`、`workflow_agent.go`、`workflow_task.go` 共 12 处调用，必须保留。`safeRedirectPath`、`RequestOrigin` 仍被普通登录使用。
- `repository.GetUserByLinuxDoID` 只被 Linux.do 登录流程调用。
- `handler/loginRedirect` 只被 Linux.do 回调使用。
- 项目规则：未上线，不做旧数据兼容和迁移兜底。
- Go 代码库当前有 122 个文件不符合 `gofmt`，本次涉及的 7 个文件都在其中。不能整文件跑 `gofmt -w`，会带入大量无关格式改动。

## Goals / Non-Goals

**Goals:**

- 应用运行时不向作者的图床、作者仓库、Linux.do 发起任何请求；对 `raw.githubusercontent.com` 的请求只指向本仓库的版本信息文件。
- 应用界面上没有广告、推广链接、作者仓库入口、第三方登录入口；版本号和版本更新弹窗保留。
- 默认 Compose 配置拉本项目镜像。
- 文档和 README 与实际行为一致。
- 删除后不留死代码、未使用的 import、未使用的变量。

**Non-Goals:**

- 不改 Go module 名、npm 包名、ffmpeg release 下载地址等功能性依赖。
- 不动 `users.linux_do_id` 字段和用户列表列。
- 不给 TokenDance 渠道加任何新入口或去掉现有入口。
- 不发布镜像、不打 tag、不提交、不推送。
- 不修复 `gofmt` 的历史遗留问题。

## Decisions

### D1：公告条整个删除，而不是只删两条广告

公告条现有 3 条内容，删掉 TokenDance 广告和微信群两条后只剩一条 RunningHub 功能公告。

选择整个删除。理由：

- 公告条本身是上游向用户推送推广内容的入口，留着组件就留着这个入口。
- 只剩一条内容时，轮播指示器和自动轮播逻辑都不再渲染，组件变成一个为多内容设计的单行通知，没有保留价值。
- 删除后顶栏上移，首页首屏更干净。

备选“只删广告内容、保留组件”被用户否决。

### D2：版本号和版本弹窗保留，只把检查地址换成仓库

顶栏版本号、版本更新弹窗和新版本提示是在线升级入口，本项目以镜像方式分发，用户靠它发现新版本，所以整个功能保留。

这个功能唯一和作者相关的是两个检查地址：`use-version-check.ts` 里读取 `VERSION` 和 `CHANGELOG.md` 的 URL 指向作者仓库。只把这两行里的仓库路径换成 `c4lnn/infinite-canvas`，其余代码、`lib/release.ts`、`constant/env.ts`、`next.config.ts` 的构建时注入都不动。

发版时有一个顺序要求：`VERSION` 和 `CHANGELOG.md` 必须先推到 `main`，再打 tag 构建镜像。顺序反了，已部署的旧版本会提示有新版，但用户拉到的仍是旧镜像。`CHANGELOG.md` 的格式也不能变，`lib/release.ts` 按固定格式解析，格式一变更新日志显示不出来。

被否决的备选“连版本号和弹窗一起删除”：那会把在线升级提示一并删掉，用户无从得知有新版本。

### D3：Linux.do 删除深度为“流程 + 设置结构体”，保留用户字段

```
+--------------------------------------------------------------+
| 删除                                                          |
|   路由            /api/auth/linux-do/authorize、/callback     |
|   handler         LinuxDoAuthorize、LinuxDoCallback、         |
|                   loginRedirect（仅被回调使用）                |
|   service         LinuxDoAuthorizeURL、LoginWithLinuxDo、      |
|                   linuxDoAccessToken、linuxDoProfile、         |
|                   linuxDoRedirectURI、doLinuxDoJSON、          |
|                   linuxDoUsername、linuxDoAvatar、             |
|                   linuxDoTokenResponse、linuxDoUserResponse、   |
|                   userExtra、decodeState                       |
|   repository      GetUserByLinuxDoID（删除后无调用方）         |
|   config          LinuxDoAuthorizeURL、LinuxDoTokenURL、        |
|                   LinuxDoUserInfoURL                          |
|   model           PublicAuthSetting.LinuxDo、                  |
|                   PublicLinuxDoAuthSetting、                   |
|                   PrivateAuthSetting、PrivateLinuxDoAuthSetting|
|   settings.go     hidePrivateAPIKeys 里的 LinuxDo 分支、        |
|                   keepPrivateAuthSecrets 及其调用               |
|   前端            登录页按钮、后台设置卡片、admin.ts 类型、      |
|                   icons/linuxdo.svg                           |
+--------------------------------------------------------------+
| 保留                                                          |
|   users.linux_do_id 字段、model.User.LinuxDoID                 |
|   repository/user.go 的 linux_do_id 搜索条件                   |
|   后台用户列表的 Linux.do ID 列、AdminUser.linuxDoId            |
|   service/auth.go 保存用户时沿用已存的 LinuxDoID                |
|   safeRedirectPath、RequestOrigin、firstNonEmpty                |
|                   （普通登录和同包其他文件仍在用）               |
|   TestSafeRedirectPath                                        |
+--------------------------------------------------------------```

理由：

- 用户选择浅删，明确要保留用户字段和列表列。
- 设置结构体一并删除是用户确认的 Q7。后台卡片删除后，这些结构体既无写入入口也无读取方，是死代码。
- `PrivateSetting.Auth` 字段本身也删除：它唯一的子字段就是 `linuxDo`。
- `GetUserByLinuxDoID` 删除后没有任何调用方。保留一个无人调用的导出函数不符合“删除后不留死代码”的目标，且用户要求保留的是字段和列表列，不包含这个函数。

`keepPrivateAuthSecrets` 的作用是“提交时空 Client Secret 沿用已保存值”。删除后，已存在数据库里的 `auth.linuxDo` 内容不再被读取，符合项目“不做旧数据兼容”的规则。

### D4：推广按钮整删，TokenDance 登录保留

两处设置页的按钮当前是一个混合分支：

```
channel.protocol === "tokendance"  ->  "登录"（OAuth）
modelChannelApiKeyUrls[protocol]   ->  "获取 API Key"（外链）
```

`modelChannelApiKeyUrls` 只有 minimax、apimart、88api、mimo 四个键，全部带推广码。

选择删除 `apiKeyUrl` 字段、`modelChannelApiKeyUrls` 导出和两处按钮里的外链分支，只保留 TokenDance 分支。

没有选择“去推广码保留按钮”：四个按钮的作用只是跳转到服务商官网，用户在配置时可以直接搜索官网，保留按钮的收益很小，而每个按钮都要维护一个外部地址。

`model-channel.test.ts` 里 `modelChannelApiKeyUrls` 的断言随导出一起删除。该测试没有 `88api` 的 `apiKeyUrl` 断言，其余断言不受影响。

### D5：`docker-compose.yml` 保留 `pull_policy: always`，只改镜像地址

用户选择让 Compose 拉自己的镜像。

`ghcr.io/c4lnn/infinite-canvas:latest` + `pull_policy: always` 的含义是每次 `up` 都拉取最新镜像，这与用户意图一致，所以 `pull_policy` 不动。

两个已知后果，写进文档：

- 镜像由 `.github/workflows/docker-image.yml` 在推送 `v*` tag 时构建。本仓库目前没有 tag，所以镜像尚不存在，在那之前 `docker compose up` 会拉取失败。
- GHCR 包首次推送后默认私有，需要手动改为 public，其他人才能拉取。

README 和部署文档的快速开始写 `docker compose up -d`，并说明本地构建用 `docker-compose.local.yml`。

### D6：README 重写，保留出处声明和协议说明

现有 README 有 55 个外部链接，绝大多数指向作者的徽章、发布页、图床、赞助商和交流群。逐段清理不如重写。

新 README 的结构：项目简介、核心功能、技术栈、快速开始、文档、开源协议。

保留两类内容：

- 上游出处声明（“本项目基于 basketikun、HuFakai 的版本”）。本项目是 AGPL-3.0，去掉版权声明有合规风险，上游 README 也要求二次开发保留原作者信息。
- 开源协议说明，指向 `LICENSE` 和 `docs/business/license.md`。

`docs/business/license.md` 末尾有一句指向 `business.md` 的“私有化部署支持、定制开发服务”，随 `business.md` 一起删除该句。

`docs/overview/features.md`、`canvas-agent/README.md` 等文档里关于 `@tigerowo/canvas-agent` 的说明属于功能依赖，不动。

### D7：删除 `canvas-agent.yml` workflow

该 workflow 在推送 `main` 且 `canvas-agent/package.json` 变更时执行 `npm publish`。包名 `@tigerowo/canvas-agent` 属于上游作者，本仓库没有发布权限，触发后必然失败。

删除 workflow，包名不动。两者独立：包名决定用户装谁的包，workflow 决定谁来发布新版本。删除后用户仍然通过 `npx -y @tigerowo/canvas-agent@latest` 装到上游发布的包，功能不变。

### D8：不整文件跑 gofmt

本次涉及的 7 个 Go 文件原本就不符合 `gofmt`。整文件格式化会带入大量与本次无关的改动，违反“不要顺手重构”。

做法是手工删除代码块，并确认删除后没有留下空 import、连续空行或错位缩进。验证用 `go build` 和 `go vet`，不把 `gofmt -l` 作为通过条件。

### D9：前端单元测试用内联断言，不用 `node --test` 直接跑测试文件

`web/src/lib/model-channel.test.ts` 用 `from "./model-channel"` 无扩展名导入，Node 原生 ESM 不会自动补 `.ts` 扩展名。这个测试只能由 `bun test` 跑，而当前环境没有 `bun`，`web/node_modules` 里也没有 `tsx` 或 `ts-node`；`web/package.json` 没有 `test` 脚本，上游靠 CI 的 `bun run build` 间接覆盖。

选择不新增依赖：`model-channel.ts` 本身没有无扩展名的相对导入，可以直接用 `node --input-type=module -e` 配合 `--experimental-strip-types` 加载，对导出值做内联断言。类型正确性由 `npx tsc --noEmit` 覆盖，测试文件本身也包含在 `tsc` 的检查范围内。

备选“安装 `bun` 或 `tsx`”会往环境里引入新工具，且 CI 已经用 `bun` 覆盖这一项，本地没有必要重复。

## Risks / Trade-offs

- [Compose 镜像在首个 tag 之前不存在，`docker compose up` 失败] → README 和部署文档明确写出这一点，并给出 `docker-compose.local.yml` 的本地构建命令作为当前可用的方式。
- [GHCR 包默认私有，外部用户拉不到镜像] → 在部署文档里说明需要把包改为 public。
- [已启用 Linux.do 登录的部署升级后，用户无法再用 Linux.do 登录] → 本项目未上线，按规则不做兼容；CHANGELOG 记为破坏性变更。
- [发版时先打 tag、后推 `VERSION`，已部署实例会提示有新版但用户拉到的还是旧镜像] → 在部署文档里写明顺序：先把 `VERSION` 和 `CHANGELOG.md` 推到 `main`，再打 tag。
- [`CHANGELOG.md` 格式被改动后，版本弹窗里的更新日志解析为空] → 在部署文档里说明更新日志格式不能变；格式约定以根目录 `CHANGELOG.md` 现有写法为准。
- [内网或无法访问 GitHub 的环境读不到远程版本信息] → 这是现有行为，不新增处理：读取失败时静默回退到构建时内置的更新日志，“最新版本”显示为当前版本，不报错。
- [四个渠道没有“获取 API Key”入口，新用户需要自己找官网] → 用户已确认接受；TokenDance 保留登录。
- [4 个能力是项目首批 spec，后续上游合并时这些 spec 没有对应改动] → spec 只约束本次清理后的行为，与上游代码无耦合。
- [Go 文件手工删除可能留下未使用 import] → `go build`、`go vet` 会报未使用的 import，作为验证项。

## Migration Plan

1. 按 tasks.md 完成代码和文档修改。
2. 本地验证通过后提交。
3. 需要让 `docker compose up` 可用时，按发版流程打 `v*` tag，触发镜像构建，然后在 GitHub 把 `ghcr.io/c4lnn/infinite-canvas` 包改为 public。
4. 回滚：还原本次涉及的提交即可，`users` 表结构没有变化，数据库无需回滚。
