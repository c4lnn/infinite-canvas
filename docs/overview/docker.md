---
title: Docker 部署
description: 使用 Docker Compose 与 Caddy 同源部署无限画布
---

# Docker 部署

无限画布作为 Sub2API 的同源配套应用运行，需通过 Caddy（或其他反向代理）挂载在同一域名的子路径下，以便直接复用同源浏览器的 Sub2API 登录会话。

## 环境变量准备

复制 `.env.example` 为 `.env` 并填写必需配置：

```bash
git clone https://github.com/c4lnn/infinite-canvas.git
cd infinite-canvas
cp .env.example .env
```

关键配置项说明：

- `NEXT_PUBLIC_BASE_PATH`：画布同源挂载子路径，默认 `/studio`（不能设为 `/`、`/admin`、`/assets`、`/api`、`/v1`）。预构建发布镜像内置 `/studio`；如需自定义子路径，请在本地构建时通过构建参数同步传入。
- `SUB2API_BASE_URL`：Sub2API 管理面地址（例如同容器网络 `http://sub2api:8080` 或 HTTPS 地址），用于校验用户身份与同步 API Key 元数据。
- `SUB2API_GATEWAY_BASE_URL`：Sub2API 模型网关地址（例如 `http://sub2api:8080`），用于拉取各分组模型与转发生成请求。
- `SUB2API_CREDENTIAL_KEY`：用于加密存储用户已启用 API Key 的 32 字节密钥（64 位 hex 或 base64），正式环境务必生成随机值并妥善备份。

## 启动容器

使用发布镜像：

```bash
docker compose up -d
```

或基于当前源码本地构建启动：

```bash
docker compose -f docker-compose.local.yml up -d --build
```

说明：

- `docker-compose.yml` 拉取的镜像是 `ghcr.io/c4lnn/infinite-canvas:latest`。
- 镜像由推送 `v*` tag 触发构建。首次发布前执行 `docker compose up` 会因镜像尚未发布而拉取失败，此时请使用本地构建方式。
- GHCR 上的包需要设置为 public，外部才能拉取。

## Caddy 同源反向代理与会话绑定配置

假设站点域名为 `your-domain.com`，画布子路径为 `/studio`：

```caddyfile
your-domain.com {
    handle /studio* {
        reverse_proxy infinite-canvas:3000
    }
    handle {
        reverse_proxy sub2api:8080
    }
}
```

Sub2API 侧配置前提：

1. **会话指纹透传（`trusted_proxies`）**：若 Sub2API 开启了 `session_binding`（IP + User-Agent 会话绑定），画布后端代调 `/api/v1/user/profile` 与 `/api/v1/keys` 时会原样透传浏览器的 `User-Agent` 与客户端转发 IP。请确保 Sub2API 的 `server.trusted_proxies` 包含 Caddy 与画布容器所在的内网网段，否则指纹不一致会触发会话撤销。
2. **自定义菜单入口**：可在 Sub2API 后台自定义菜单中添加入口，地址填写 `https://your-domain.com/studio/canvas`（或 `https://your-domain.com/studio`）。用户先在 Sub2API 登录后打开画布即可自动识别身份与管理员权限；未登录 Sub2API 时画布全站拦截。

## 数据目录

`docker-compose.yml` 会把本地 `./data` 挂载到容器内 `/app/data`，用于保存 SQLite 数据库、提示词数据和上传素材。

Docker 部署时建议把 `.env` 中的 SQLite 路径设置为：

```text
DATABASE_DSN=/app/data/infinite-canvas.db
```

## 版本更新检查

前端会读取本仓库 `main` 分支的 `VERSION` 和 `CHANGELOG.md` 来检查新版本：

- `https://raw.githubusercontent.com/c4lnn/infinite-canvas/main/VERSION`
- `https://raw.githubusercontent.com/c4lnn/infinite-canvas/main/CHANGELOG.md`

因此发版时必须先把这两个文件推送到 `main`，再打 `v*` tag。否则 tag 触发构建出的镜像内置版本与远端不一致。`CHANGELOG.md` 的格式不能改，前端按固定格式解析。
