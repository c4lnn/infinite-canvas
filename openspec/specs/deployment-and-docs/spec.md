# deployment-and-docs Specification

## Purpose

约束仓库里的部署配置和项目文档对外部地址的引用，保证部署拉取的是本项目自己的镜像，文档指向本项目自己的仓库，且不含赞助、打赏和推广内容。

## Requirements

### Requirement: Compose 默认使用本项目发布的镜像

默认的 Compose 配置 SHALL 从本项目自己的镜像仓库拉取镜像，SHALL 不引用上游作者的镜像。

#### Scenario: 使用默认 Compose 配置启动
- **WHEN** 执行 `docker compose up -d`
- **THEN** Compose 拉取的镜像是 `ghcr.io/c4lnn/infinite-canvas:latest`

#### Scenario: 基于源码本地构建
- **WHEN** 执行 `docker compose -f docker-compose.local.yml up -d --build`
- **THEN** Compose 使用当前源码构建镜像，不从任何镜像仓库拉取

### Requirement: 文档中的仓库地址指向本项目

项目文档里出现的仓库克隆地址 SHALL 指向本项目仓库 `c4lnn/infinite-canvas`，SHALL 不出现上游作者的仓库克隆地址。

#### Scenario: 按快速开始文档克隆仓库
- **WHEN** 用户按快速开始或 Docker 部署文档执行 `git clone`
- **THEN** 克隆地址是 `c4lnn/infinite-canvas`

### Requirement: 文档不含赞助、打赏和推广内容

项目文档和 README SHALL 不包含赞助商介绍、打赏或捐赠说明、商务合作联系方式、交流群二维码，以及带推广参数的第三方注册链接。

#### Scenario: 查看 README
- **WHEN** 用户查看 README
- **THEN** 没有赞助商表格、打赏说明、交流群二维码和 Star 历史图表

#### Scenario: 查看文档索引
- **WHEN** 用户查看文档索引
- **THEN** 没有“赞助支持”和“商务合作”分区，也没有指向已删除文档的链接

### Requirement: 保留上游出处和开源协议说明

README SHALL 保留对上游项目的出处声明和开源协议说明。

#### Scenario: 查看 README 的出处和协议
- **WHEN** 用户查看 README
- **THEN** 能看到本项目基于的上游项目，以及采用的 GNU Affero General Public License v3.0 协议
