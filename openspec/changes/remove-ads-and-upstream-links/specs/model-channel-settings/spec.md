# Spec Delta

## Purpose

约束模型渠道配置界面上除渠道接口地址以外的外部跳转，保证用户在配置渠道时不会被引导到带推广参数的注册链接。

## ADDED Requirements

### Requirement: 渠道配置不提供带推广参数的外部跳转

个人渠道配置和后台渠道配置 SHALL 不提供跳转到第三方服务商注册页面的入口，任何对外链接 SHALL 不携带推广码、返利码或推荐参数。

#### Scenario: 个人设置弹窗配置 MiniMax 渠道
- **WHEN** 用户在个人设置弹窗中选择 MiniMax & METASO 协议
- **THEN** 渠道行只有协议、接口地址、API Key、“选择”和“删除”，没有“获取 API Key”按钮

#### Scenario: 后台配置 APIMart 渠道
- **WHEN** 管理员在后台渠道抽屉中选择 APIMart、88API 或 MiMo 协议
- **THEN** 接口地址旁边没有跳转按钮

#### Scenario: 检查前端产物里的推广参数
- **WHEN** 检查前端源码中的所有对外链接
- **THEN** 没有 `aff=`、`ref=`、`s=tt` 这类推广或返利参数

### Requirement: TokenDance 渠道保留登录入口

个人渠道配置和后台渠道配置 SHALL 为 TokenDance 协议保留“登录”入口，用于通过 TokenDance 授权自动填入 API Key。

#### Scenario: 个人设置弹窗选择 TokenDance 协议
- **WHEN** 用户在个人设置弹窗中选择 TokenDance 协议并点击“登录”
- **THEN** 浏览器跳转到 TokenDance 授权页，授权完成后回到当前页面并自动填入 API Key

#### Scenario: 后台渠道抽屉选择 TokenDance 协议
- **WHEN** 管理员在后台渠道抽屉中选择 TokenDance 协议
- **THEN** 接口地址旁边显示“登录”按钮
