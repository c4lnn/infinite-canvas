---
title: 接口响应约定
description: 业务接口统一响应结构与前端处理约定
---

# 接口响应约定

后端业务接口统一返回 JSON：

```json
{
  "code": 0,
  "data": {},
  "msg": "ok"
}
```

- `code`: 业务状态码，`0` 表示成功，非 `0` 表示失败。
- `data`: 业务数据。失败时通常为 `null`。
- `msg`: 响应消息。成功默认为 `ok`，失败时放错误原因。

前端同时检查 HTTP 状态码和 `code`。部分业务错误返回 HTTP `200` 与非零 `code`，权限和暂停状态等错误也可返回非 `2xx` 状态码。

接口连接失败、服务不可达、返回体不是约定 JSON 时，前端按网络或接口异常处理。

## 生成渠道与已下线接口

- 画布和生图工作台向同源画布 API 提交生成请求，由后端按当前用户的已启用 Key 和模型组合向部署配置指定的 Sub2API 网关转发。客户端提供的渠道地址不会用于生成。
- `POST /api/ai/direct-request` 和 `POST /api/ai/autodl/workflows` 均返回 HTTP `404`。

## 暂停生成的接口

- `POST /api/v1/videos` 返回 HTTP `403`。原视频任务继续支持 `GET /api/v1/videos/:id`、`GET /api/v1/videos/:id/content` 以及 `POST /api/v1/canvas/tasks/stop`。
- `/api/v1/chat/completions`、`/api/v1/responses` 和使用共享协议的画布图片任务仅接受图片生成或编辑请求，独立文本生成返回 HTTP `403`。

## 已下线的音频生成接口

- `POST /api/v1/audio/speech`、`GET /api/v1/tts/voices`、`POST /api/v1/canvas/audio-tasks` 和 `GET /api/v1/canvas/audio-tasks/:id` 均返回 HTTP `404`。通用画布任务停止接口支持图片和视频。

## 渠道自定传参转译

- 新图片任务沿用 `/api/v1/images/generations`、`/api/v1/images/edits` 和现有画布图片任务入口。命中自定义的账号请求携带 `{ model, n, _parameterTranslation: { kind: "image", variables } }`。
- `_parameterTranslation` 是系统内部负载。后端按账号或公共渠道读取保存的原文，转译后只向供应商发送配置里的方法、地址、请求头、查询参数和请求体。
- 图片 JSON 结果归一为 `{ data: [{ url }] }`。配置直接返回文件时沿用二进制响应及 MIME。失败仍用现有 `Fail` 业务结构。
- 已提交视频任务沿用现有查询、结果与失败响应，并返回 `parameter_translation: true` 标记。私有查询快照和公共渠道脚本保留在后端。
