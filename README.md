# 项目目录结构说明

本文档详细说明本项目的目录组织结构、设计原则和使用指南。

## 目录概览

```
myproject/
├── cmd/                           # 可执行程序入口
│   ├── root.go                    # Cobra 根命令
│   ├── serve.go                   # 服务器启动命令
│   ├── version.go                 # 版本信息命令
│   └── migrate.go                 # 数据库迁移命令
│
├── internal/                      # 私有代码（禁止外部导入）
│   ├── controller/                # C - HTTP 控制器层
│   ├── service/                   # M - 业务逻辑层
│   ├── repository/                # M - 数据访问实现层
│   ├── model/                     # M - 领域实体
│   ├── dto/                       # M - 数据传输对象
│   ├── middleware/                # 跨切面中间件
│   ├── router/                    # 路由注册
│   ├── config/                    # 配置管理
│   ├── bootstrap/                 # 应用初始化
│   ├── response/                  # 统一 HTTP 响应
│   ├── database/                  # 数据库连接管理
│   ├── cache/                     # 缓存客户端
│   ├── logger/                    # 日志封装
│   └── metrics/                   # Prometheus 指标
│
├── configs/                       # 配置文件模板
│   ├── config.yaml                # 默认配置
│   ├── config.dev.yaml            # 开发环境配置
│   └── config.prod.yaml           # 生产环境配置
│
├── deployments/                   # 部署配置（Docker 等）
│   └── docker-compose.yaml
│
├── api/                           # API 定义文件
│   └── openapi/
│       └── swagger.yaml
│
├── main.go                        # 应用启动入口
├── go.mod                         # Go 模块定义
├── go.sum                         # 依赖校验和
├── Makefile                       # 构建任务定义
└── README.md                      # 项目说明
```

## 架构设计

### MVC 分层架构

```
┌─────────────────────────────────────────────────────────┐
│  cmd/  +  main.go              (入口层)                  │
├─────────────────────────────────────────────────────────┤
│  controller/                   (C - 控制层)              │
│    ├─ 解析 HTTP 请求、参数校验                             │
│    ├─ 调用 service 处理业务                                │
│    └─ ctx := c.Context() 向下传递                         │
├──────────────────────────┬──────────────────────────────┤
│  service/                │  dto/                        │
│  (M - 业务逻辑)          │  (M - 数据传输对象)            │
│  repository/             │                              │
│  (M - 数据访问实现)       │                              │
│  model/                  │                              │
│  (M - 领域实体)           │                              │
├──────────────────────────┴──────────────────────────────┤
│  bootstrap/  router/  middleware/                       │
│  config/  response/                                     │
├─────────────────────────────────────────────────────────┤
│  database/  cache/  logger/  metrics/  (基础设施)        │
└─────────────────────────────────────────────────────────┘
```

**依赖方向**: `controller → service → repository → model`，禁止反向依赖。

**Context 贯穿**: controller 通过 `c.Context()` 获取 context，逐层传递到 service → repository，repository 使用 `db.WithContext(ctx)` 注入 GORM，实现请求级超时控制和 trace_id 日志追踪。

### 各层职责

| 层 | 包 | 职责 |
|---|---|---|
| **C** | `controller/` | HTTP 请求解析、参数校验、响应格式化。保留 `ctx := c.Context()` 向下传递 |
| **M** | `service/` | 业务规则编排和验证，接收 ctx 传播超时和 trace_id |
| **M** | `repository/` | 数据访问实现，使用 `db.WithContext(ctx)` 注入 GORM 请求上下文 |
| **M** | `model/` | 领域实体定义，GORM 表映射 |
| **M** | `dto/` | API 请求/响应结构体，与领域实体分离 |
| | `middleware/` | 认证、恢复、请求追踪、Prometheus 等跨切面 |
| | `router/` | 路由注册，构造函数注入依赖 |
| | `bootstrap/` | 应用初始化编排，创建依赖图 |
| | `config/` | Viper 配置加载与管理 |
| | `response/` | 统一 JSON 响应格式 |

## 目录详细说明

### `/cmd` - 可执行程序入口

使用 Cobra 框架实现命令行工具。

- **`root.go`**: Cobra 根命令，定义全局标志
- **`serve.go`**: 启动 HTTP 服务器，编排 bootstrap → app → router → listen
- **`version.go`**: 显示版本、构建时间、Git 提交信息
- **`migrate.go`**: 执行 GORM AutoMigrate

### `/internal/controller` - 控制器层 (C)

处理 HTTP 请求，接收 `*service.XxxService` 具体结构体，保持 `ctx := c.Context()` 并传递到 service。

```
UserController  → 依赖 *service.UserService
ItemController  → 依赖 *service.ItemService
```

### `/internal/service` - 业务逻辑层 (M)

实现业务规则，接收 `*repository.XxxRepository`，接收 ctx 并传递到 repository。

```
UserService  → 依赖 *repository.UserRepository
ItemService  → 依赖 *repository.ItemRepository
```

### `/internal/repository` - 数据访问实现层 (M)

封装 GORM 操作，所有查询使用 `db.WithContext(ctx)` 确保 context 传递。

### `/internal/model` - 领域实体 (M)

定义 `User`、`Item` 等 GORM 实体结构体及表名映射。

### `/internal/dto` - 数据传输对象 (M)

定义 API 请求/响应的结构体，与领域模型分离，避免 API 契约侵入内部模型。

### `/internal/middleware` - 中间件

| 中间件 | 职责 |
|---|---|
| `Recover(l)` | Panic 恢复，接收 `*logger.Logger` 记录堆栈 |
| `RequestID()` | 从 Header 提取或生成 UUID，注入 context |
| `AuthMiddleware()` | 校验 Authorization 头 |
| `CORSMiddleware()` | 跨域配置 |
| `PrometheusMiddleware(m)` | 记录请求数/耗时/并发量，接收 `*metrics.Metrics` |

### `/internal/router` - 路由注册

组合根（composition root），通过构造函数注入 service 和 middleware 依赖，注册路由到 Fiber app。

### `/internal/bootstrap` - 应用初始化

创建完整依赖图：`Init()` → 初始化 logger → 数据库 → metrics → 创建 repository → 创建 service → 返回 `AppDependencies`。

### 基础设施层

| 包 | 说明 |
|---|---|
| `database/` | PostgreSQL / SQLite 连接管理，`InitPgsql()` / `InitSQLite()` 返回 `*gorm.DB` 实例 |
| `cache/` | Redis / BigCache 初始化，返回实例而非全局单例 |
| `logger/` | 基于 zap + rotatelogs 的结构化日志，`New(Config)` 返回 `*Logger` 实例 |
| `metrics/` | Prometheus 指标，`New(Config)` 返回 `*Metrics` 实例 |
| `config/` | Viper 加载 YAML 配置 |
| `response/` | 统一响应格式 `{code, data, msg}` |

## 添加新 API 端点

1. 在 `internal/model/` 定义实体结构体
2. 在 `internal/dto/` 定义请求/响应结构体
3. 在 `internal/repository/` 添加数据访问方法
4. 在 `internal/service/` 添加业务逻辑方法
5. 在 `internal/controller/` 添加 HTTP 处理器
6. 在 `internal/router/` 注册路由

## 设计原则

### 1. 关注点分离
- **MVC 分层**: controller → service → repository 单向依赖
- **单一职责**: 每个包专注于特定职责

### 2. 可测试性
- **结构体注入**: 通过构造函数注入具体依赖
- **Context 传递**: 各层通过 ctx 传递超时和 trace_id

### 3. 无全局状态
- database、cache、logger、metrics 均通过构造函数返回实例，消除包级全局变量

## 快速开始

```bash
make deps
cp configs/config.yaml configs/config.local.yaml
./api-server migrate --config configs/config.local.yaml
./api-server serve --config configs/config.local.yaml
```

---

*本文档最后更新: 2026年5月22日*
