# account-login Specification

## Purpose

约束系统移除历史 Linux.do 第三方 OAuth 登录后的接口与设置边界，确保服务端与管理后台不再提供任何 Linux.do 授权入口、配置开关或凭据字段（同源 Sub2API 鉴权规范以 `sub2api-embedded-access` 为准）。

## Requirements

### Requirement: 不提供 Linux.do 第三方 OAuth 登录

系统 SHALL 不提供任何 Linux.do OAuth 授权入口、回调接口或本地登录注册页，认证入口统一遵循 `sub2api-embedded-access` 规范。

#### Scenario: 请求已移除的 Linux.do 授权接口
- **WHEN** 客户端请求 `GET /api/auth/linux-do/authorize` 或 `GET /api/auth/linux-do/callback`
- **THEN** 接口返回 404，不发生任何向 Linux.do 的跳转或请求

#### Scenario: 后端启动时的外部 OAuth 配置
- **WHEN** 后端进程启动
- **THEN** 进程不读取任何 Linux.do OAuth 相关的环境变量

### Requirement: 系统设置不包含第三方登录与注册开关配置

系统公开设置与管理后台设置 SHALL 不包含第三方登录启用状态、Client ID、Client Secret 或本地注册开关（`allowRegister`）字段。

#### Scenario: 读取公开设置
- **WHEN** 客户端请求 `GET /api/settings`
- **THEN** 返回数据不包含 `auth` 及任何 Linux.do 登录或注册开关字段

#### Scenario: 管理员查看后台设置页
- **WHEN** 管理员打开后台设置页的公开设置与私有设置标签页
- **THEN** 页面不展示 Linux.do 登录卡片、Client ID/Secret 输入项或「是否允许用户注册」开关
