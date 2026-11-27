---
title: 快速开始
description: 用最少步骤将无限画布与 Sub2API 同源运行起来
---

# 快速开始

无限画布唯一复用同源 Sub2API 的登录身份与分组 API Key，不提供独立的账号注册或密码登录入口。

## 1. 配置环境变量并启动

```bash
git clone https://github.com/c4lnn/infinite-canvas.git
cd infinite-canvas
cp .env.example .env
```

修改 `.env` 中的 `SUB2API_BASE_URL`、`SUB2API_GATEWAY_BASE_URL` 与 32 字节密钥 `SUB2API_CREDENTIAL_KEY`，然后启动：

```bash
docker compose up -d
```

如需基于当前源码本地构建镜像启动：

```bash
docker compose -f docker-compose.local.yml up -d --build
```

## 2. 配置 Caddy 同源反代

将画布子路径（默认 `/studio`）与 Sub2API 挂载在同一域名下：

```caddyfile
your-domain.com {
    handle /studio* {
        reverse_proxy 127.0.0.1:3000
    }
    handle {
        reverse_proxy 127.0.0.1:8080
    }
}
```

若 Sub2API 启用了 IP/UA 会话绑定，请同时把 Caddy 与画布后端地址加入 Sub2API 的 `server.trusted_proxies`。

## 3. 首次使用步骤

1. 先打开 `https://your-domain.com/login` 登录 Sub2API（Sub2API 的 `admin` 角色会自动映射为画布管理员）。
2. 访问 `https://your-domain.com/studio` 进入无限画布。
3. 打开右上角「配置与用户偏好」弹窗，勾选并确认要启用的 Sub2API API Key（若尚无 Key 可按弹窗提示前往 `/keys` 创建），随后分别为生图、视频、文本、音频选择 Key 与默认模型即可开始创作。
