# Spec Delta

## Purpose

定义本项目支持的账号登录方式，以及管理员可以配置的登录相关公开设置范围。

## ADDED Requirements

### Requirement: 仅支持用户名密码登录和注册

系统 SHALL 只提供用户名密码方式的登录和注册，SHALL 不提供任何第三方 OAuth 登录入口。

#### Scenario: 用户打开登录页
- **WHEN** 用户打开登录页
- **THEN** 页面只有用户名、密码输入框和“登录”按钮，以及注册切换，没有第三方登录按钮

#### Scenario: 请求已移除的 Linux.do 授权接口
- **WHEN** 客户端请求 `GET /api/auth/linux-do/authorize` 或 `GET /api/auth/linux-do/callback`
- **THEN** 接口返回 404，不发生任何向 Linux.do 的跳转或请求

#### Scenario: 后端启动时的外部 OAuth 配置
- **WHEN** 后端进程启动
- **THEN** 进程不读取任何 Linux.do OAuth 相关的环境变量

### Requirement: 公开登录配置只包含注册开关

公开设置中的登录部分 SHALL 只包含“是否允许用户注册”一项；后台返回给客户端的设置数据 SHALL 不包含任何第三方登录的启用状态、Client ID 或 Client Secret。

#### Scenario: 读取公开设置
- **WHEN** 客户端请求 `GET /api/settings`
- **THEN** 返回数据的 `auth` 字段只包含 `allowRegister`

#### Scenario: 管理员查看后台公开设置
- **WHEN** 管理员打开后台设置页的公开设置标签页
- **THEN** 登录相关只有“是否允许用户注册”开关，没有 Linux.do 登录卡片

#### Scenario: 后台私有设置里的登录配置
- **WHEN** 管理员查看或保存后台私有设置
- **THEN** 数据里没有 Linux.do 的 Client ID 或 Client Secret 字段
