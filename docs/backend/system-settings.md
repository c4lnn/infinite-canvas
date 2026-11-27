---
title: 系统配置数据结构
description: settings 表中 public 和 private 配置结构说明
---

# 系统配置数据结构

系统配置保存在 `settings` 表中，目前使用两行主要配置：

| key | 说明 |
| --- | --- |
| `public` | 公开配置，前端可以读取 |
| `private` | 私有配置，只给后端和管理员使用 |

## public.value

```json
{
  "modelChannel": {
    "systemPrompt": "",
    "systemPrompts": {
      "image": "",
      "video": "",
      "text": ""
    }
  },
  "storage": {
    "mode": "local_indexeddb",
    "allowUserProvider": false,
    "allowUserGlobalProvider": true
  }
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `modelChannel` | object | 系统内置提示词公开配置（`image`、`video`、`text`） |
| `storage` | object | 存储模式与用户存储提供方开关 |

说明：

- 用户身份完全复用同源 Sub2API 登录态，系统不提供本地注册或密码登录，`public.value` 不再包含 `auth` 字段。
- 常规生图、视频、文本和音频调用均通过用户各自启用的 Sub2API API Key 发往部署固定的 Sub2API 网关，费用由 Sub2API 侧按 Key 结算；本项目不做本地计费，额度不足时由 Sub2API 请求失败。
- `public.value` 不再包含工作流配置（`availableWorkflows`、`channels`、`systemPrompts.workflow`、`systemPrompts.workflowAgent`）及旧模型白名单/计费配置。

## private.value

```json
{
  "promptSync": {
    "enabled": true,
    "cron": "0 0 * * *"
  },
  "aiLog": {
    "localDirectReportEnabled": false,
    "cleanup": {
      "enabled": false,
      "retentionDays": 14,
      "cron": "0 3 * * *"
    }
  }
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `promptSync` | object | GitHub 远程提示词定时同步配置 |
| `aiLog` | object | AI 调用日志与定时清理配置 |
| `storage` | object | 私有对象存储与 WebDAV 提供方列表及容量巡检配置 |

`promptSync` 字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `enabled` | boolean | 是否开启定时同步，默认开启 |
| `cron` | string | Cron 表达式，默认每天 0 点 |
