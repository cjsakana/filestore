# FileStore — 分布式云存储文件分享系统

## 项目简介

FileStore 是一个基于 Go 的分布式云存储与文件分享服务，支持用户注册登录、文件上传下载、秒传（去重上传）以及异步持久化到对象存储。系统采用多服务架构，将用户管理、文件操作和后台传输解耦为三个独立进程，通过 MySQL 存储元数据、RabbitMQ 实现异步削峰、S3 兼容对象存储完成文件持久化。

## 核心亮点

### 1. 秒传 + 异步持久化的文件上传架构

针对传统大文件上传慢、占用资源久的问题，设计了**两阶段上传 + 消息队列异步迁移**方案：

- **本地暂存 + SHA-256 指纹**：用户上传文件后先写入本地临时目录，同时计算文件 SHA-256 哈希值作为唯一指纹
- **秒传（Instant Upload）**：若同一文件的哈希已在系统中存在，直接创建用户-文件关联记录，无需实际传输文件数据，实现"零等待"上传体验
- **RabbitMQ 异步削峰**：通过 fanout 交换机将文件传输任务发布到消息队列，由独立的 transfer worker 消费并上传至 S3 兼容对象存储，解除 HTTP 请求与持久化操作的耦合
- **断线重连**：RabbitMQ 连接层实现了 channel 自动重连机制，保障后台 Worker 在网络抖动时不丢失消息

### 2. 基于 JWT 的多服务统一鉴权中间件

设计了可复用的认证中间件，支撑多个独立 HTTP 服务的统一鉴权：

- **自定义 Token 生成/解析**：登录成功后签发包含用户标识的 JWT，后续请求通过中间件自动校验签名和有效期
- **上下文注入**：鉴权通过后从数据库查询完整用户信息并注入到 Gin Context，业务 Handler 可直接使用 `c.Get("user")` 获取当前用户
- **跨服务复用**：所有服务（用户服务 9090、文件服务 9091）共享同一套鉴权逻辑，新服务接入只需挂载中间件即可

## 技术栈

| 类别 | 技术选型 |
|------|----------|
| 语言 | Go 1.22 |
| Web 框架 | Gin |
| ORM | GORM (MySQL) |
| 对象存储 | AWS S3 SDK v2 (MinIO/Ceph 兼容) |
| 消息队列 | RabbitMQ (AMQP) |
| 认证 | JWT (HS256) |
| 配置管理 | Viper (YAML) |
| 日志 | Logrus + file-rotatelogs |

## 系统架构

```
┌─────────────┐     ┌──────────────┐     ┌──────────────┐
│   Client    │────▶│ User Service │────▶│   MySQL      │
│  (Browser/  │     │  (:9090)     │     │  (元数据)     │
│   App)      │────▶│              │     └──────────────┘
└─────────────┘     │  用户管理     │
                    └──────┬───────┘
                           │
                    ┌──────▼───────┐     ┌──────────────┐     ┌──────────────┐
                    │  File Service│────▶│  MySQL       │────▶│   S3/MinIO   │
                    │  (:9091)     │     │  (文件索引)   │     │  (对象存储)   │
                    │              │     └──────────────┘     └──────────────┘
                    │  文件操作     │              │
                    └──────┬───────┘              │
                           │                      ▼
                    ┌──────▼───────┐     ┌──────────────┐
                    │  RabbitMQ    │────▶│ Transfer     │
                    │  (Fanout)    │     │ Worker       │
                    └──────────────┘     │ (异步持久化)  │
                                         └──────────────┘
```

## 目录结构

```
filestore/
├── api/                    # HTTP 路由定义 & Handler
│   ├── user/               # 用户服务路由 (router + handler)
│   └── file/               # 文件服务路由 (router + handler)
├── cmd/                    # 各服务入口
│   ├── user/mainUser.go    # 用户服务启动
│   ├── file/mainFile.go    # 文件服务启动
│   └── transfer/main.go    # 后台传输 Worker
├── conf/                   # 全局配置 (YAML)
├── constant/               # 常量定义 (AWS/COS 凭证等)
├── doc/                    # 数据库建表脚本
├── internal/               # 私有包
│   ├── service/            # 业务逻辑层 (User / File)
│   ├── model/              # 数据模型 (User / File / UserFile)
│   ├── store/              # 对象存储客户端 (S3)
│   ├── repository/         # 基础设施连接 (MySQL)
│   └── mq/                 # RabbitMQ 连接 & Consumer
├── pkg/                    # 公共工具包
│   ├── auth/               # JWT 鉴权中间件
│   ├── response/           # 统一 JSON 响应封装
│   ├── middleware/          # CORS / JWT 工具函数
│   ├── util/               # Viper 初始化 / SHA-256 哈希
│   └── logs/               # Logrus + 日志轮转配置
└── vendor/                 # 依赖 vendor
```

## API 接口

### 用户服务 (:9090)

| 方法 | 路径 | 说明 | 鉴权 |
|------|------|------|------|
| POST | `/user` | 注册 | 否 |
| POST | `/user/login` | 登录 | 否 |
| GET | `/user/logout` | 登出 | 是 |
| PUT | `/user` | 更新信息 | 是 |
| DELETE | `/user` | 注销账号 | 是 |

### 文件服务 (:9091)

| 方法 | 路径 | 说明 | 鉴权 |
|------|------|------|------|
| POST | `/file` | 普通上传 | 是 |
| POST | `/file/fast` | 秒传 | 是 |
| GET | `/file/:hash` | 下载 | 是 |
| GET | `/user_file` | 文件列表 | 是 |
| PUT | `/file` | 重命名 | 是 |
| DELETE | `/file/:id` | 删除 | 是 |

## 快速开始

### 前置条件

- Go 1.22+
- MySQL 8.0+
- RabbitMQ
- S3 兼容对象存储 (如 MinIO)

### 环境准备

```bash
# 1. 导入数据库
mysql -u root -p < doc/file_store.sql

# 2. 安装依赖
go mod vendor

# 3. 修改配置文件
cp conf/config.yaml.example conf/config.yaml
# 编辑 config.yaml 中的 MySQL / RabbitMQ / S3 连接信息
```

### 启动服务

```bash
# 终端 1 — 用户服务
go run cmd/user/mainUser.go

# 终端 2 — 文件服务
go run cmd/file/mainFile.go

# 终端 3 — 后台传输 Worker
go run cmd/transfer/main.go
```

## 设计决策

- **为什么选择两阶段上传？** 传统方式在文件上传到对象存储完成后才返回成功，大文件场景下用户体验差。改为先本地暂存即返回成功、后台异步迁移到对象存储，显著降低用户等待时间
- **为什么用消息队列？** 文件上传是突发型 IO 密集型操作，通过 RabbitMQ 削峰可以保护对象存储和数据库不被瞬时流量压垮
- **为什么拆成多服务？** 用户服务和文件服务是独立的业务域，拆分后可以独立扩缩容、独立部署，符合单一职责原则
