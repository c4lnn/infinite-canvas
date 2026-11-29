# model-channel-settings Specification

## Purpose

约束前端模型协议定义与配置界面不得包含带推广参数的第三方注册外链或历史推广导出项，保证配置流程遵循 `sub2api-embedded-access` 与 `admin-system-settings` 规范。

## Requirements

### Requirement: 模型协议定义与配置界面不包含带推广参数的外部跳转

前端模型协议定义与用户/后台配置界面 SHALL 不包含跳转到第三方服务商获取 API Key 的推广入口，任何对外链接与源码 SHALL 不携带推广码、返利码、推荐参数或已移除的 TokenDance OAuth 入口。

#### Scenario: 检查模型协议定义与前端源码里的推广参数
- **WHEN** 检查模型协议定义与前端源码中的所有对外链接及导出项
- **THEN** 不存在 `apiKeyUrl`、`modelChannelApiKeyUrls`、TokenDance 授权跳转，也不存在 `aff=`、`ref=`、`s=tt` 等推广或返利参数

#### Scenario: 打开个人配置弹窗与后台系统设置
- **WHEN** 用户打开个人「配置与用户偏好」弹窗，或管理员打开后台「系统设置」
- **THEN** 界面仅保留 Sub2API Key 管理或系统设置卡片，不渲染「获取 API Key」推广跳转按钮、TokenDance 登录按钮或旧版通用渠道抽屉
