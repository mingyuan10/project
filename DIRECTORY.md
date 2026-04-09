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
│   ├── handler/                   # HTTP 处理器层
│   ├── service/                   # 业务逻辑层
│   ├── repository/                # 数据访问层
│   ├── model/                     # 数据模型/领域实体
│   ├── middleware/                # 中间件
│   ├── router/                    # 路由配置
│   ├── config/                    # 配置管理
│   └── bootstrap/                 # 应用初始化（数据库、缓存等）
│
├── pkg/                           # 公共库代码（可被外部导入）
│   ├── logger/                    # 日志封装
│   ├── httputil/                  # HTTP 工具函数
│   ├── cache/                     # 缓存封装
│   ├── database/                  # 数据库驱动封装
│   ├── metrics/                   # 监控指标
│   └── response/                  # 响应封装
│
├── api/                           # API 定义文件
│   ├── openapi/                   # OpenAPI/Swagger 规范
│   ├── proto/                     # gRPC Protocol Buffers 定义
│   └── graphql/                   # GraphQL schema
│
├── web/                           # Web 特定资源（可选）
│   ├── static/                    # 静态资源（CSS、JS、图片）
│   ├── templates/                 # 服务端模板文件
│   └── assets/
│
├── configs/                       # 配置文件模板
│   ├── config.yaml                # 默认配置
│   ├── config.dev.yaml            # 开发环境配置
│   └── config.prod.yaml           # 生产环境配置
│
├── scripts/                       # 构建/安装/分析脚本
│   ├── build.sh
│   └── test.sh
│
├── deployments/                   # 部署配置（Docker、K8s 等）
│   └── docker-compose.yaml
│
├── test/                          # 外部测试（集成测试、测试数据）
│   └── integration/
│
├── data/                          # 数据存储（数据库文件等）
│
├── docs/                          # 项目文档
├── tools/                         # 项目使用的工具代码
├── main.go                        # 应用启动入口
├── go.mod                         # Go 模块定义
├── go.sum                         # 依赖校验和
├── Makefile                       # 构建任务定义
├── README.md                      # 项目说明
├── DIRECTORY.md                   # 目录结构说明
├── .editorconfig                  # 编辑器配置
└── .gitignore                     # Git 忽略配置
```

## 目录详细说明

### `/cmd` - 可执行程序入口

存放项目的主要应用程序入口点和命令定义。使用 Cobra 框架实现命令行工具。

- **`root.go`**: Cobra 根命令定义
  - 定义应用程序的基本信息和全局标志
  - 注册所有子命令

- **`serve.go`**: 服务器启动命令
  - 实现 `serve` 子命令，用于启动 Web 服务器
  - 支持自定义端口和主机地址参数

- **`version.go`**: 版本信息命令
  - 实现 `version` 子命令，显示版本信息
  - 支持版本号、构建时间、Git 提交信息

- **`migrate.go`**: 数据库迁移命令
  - 实现 `migrate` 子命令，用于数据库迁移操作
  - 支持数据库初始化和升级

**设计原则**: 
- 使用 Cobra 实现命令行工具，支持子命令和标志
- 保持命令定义简洁，具体实现委托给 `internal/` 包
- 每个命令专注于单一职责

### `/internal` - 私有代码

Go 编译器强制执行的私有包目录，外部项目无法导入。这是项目的核心业务逻辑所在。

#### 分层架构

1. **`handler/`** - HTTP 处理器层
   - 负责处理 HTTP 请求、参数解析、响应格式化
   - 协调调用 service 层完成业务逻辑
   - 包含路由定义和请求验证
   - 示例：`user.go` 处理用户相关的 HTTP 端点

2. **`service/`** - 业务逻辑层
   - 实现核心业务规则和流程
   - 协调多个 repository 完成复杂操作
   - 包含业务验证和事务管理
   - 示例：`user.go` 包含用户业务逻辑

3. **`repository/`** - 数据访问层
   - 封装数据库操作，提供数据持久化
   - 定义数据访问接口，便于测试和替换实现
   - 示例：`user.go` 定义用户数据访问接口

4. **`model/`** - 数据模型/领域实体
   - 定义业务实体和数据结构
   - 包含数据验证标签
   - 示例：`user.go` 定义 User 结构体

5. **`middleware/`** - 中间件
   - 认证、授权、日志记录、错误恢复等横切关注点
   - 示例：`auth.go` 实现认证中间件

6. **`router/`** - 路由配置
   - 集中管理所有路由定义和路由组
   - 配置中间件和路由处理器绑定
   - 支持路由分组和版本管理
   - 示例：`router.go` 定义所有 API 路由

7. **`config/`** - 配置管理
   - 使用 Viper 库加载和管理配置
   - 支持多种配置格式（YAML、JSON、环境变量）
   - 提供配置验证和默认值
   - 示例：`config.go` 定义配置结构体和加载逻辑

8. **`bootstrap/`** - 应用初始化
   - 管理数据库连接池和连接生命周期
   - 初始化缓存、监控等组件
   - 提供应用启动时的初始化逻辑
   - 示例：`database.go` 初始化数据库连接

**依赖方向**: `handler` → `service` → `repository` → `model`

### `/pkg` - 公共库代码

可被外部项目安全导入的库代码。放置在此目录的代码应具有通用性和稳定性。

- **`logger/`**: 日志封装，提供统一的日志接口
- **`httputil/`**: HTTP 工具函数，如请求处理、响应封装等
- **`cache/`**: 缓存封装，支持本地缓存和 Redis
- **`database/`**: 数据库驱动封装，提供统一的数据库接口
- **`metrics/`**: 监控指标封装，支持 Prometheus 等监控系统
- **`response/`**: 响应封装，统一 API 响应格式

**使用建议**: 仅将确实可复用且稳定的代码放入此目录，避免将项目特定逻辑放在此处。

### `/api` - API 定义文件

存放 API 规范和定义文件，支持多种 API 风格。

- **`openapi/`**: OpenAPI/Swagger 规范文件
  - `swagger.yaml`: RESTful API 文档和规范
- **`proto/`**: gRPC Protocol Buffers 定义
- **`graphql/`**: GraphQL schema 定义

**用途**: 
- API 文档生成
- 客户端 SDK 生成
- 接口契约管理

### `/web` - Web 特定资源

存放 Web 应用相关的静态资源和模板文件（可选目录）。

- **`static/`**: 静态资源文件
  - CSS 样式表
  - JavaScript 文件
  - 图片资源
- **`templates/`**: 服务端模板文件
  - HTML 模板
  - 邮件模板
- **`assets/`**: 其他资源文件

### `/configs` - 配置文件

存放应用程序配置文件模板和默认配置。

- **`config.yaml`**: 默认/基础配置
- **`config.dev.yaml`**: 开发环境配置
- **`config.prod.yaml`**: 生产环境配置

**配置管理**: 
- 使用环境变量覆盖敏感配置
- 支持配置热重载
- 配置验证和默认值处理

### `/scripts` - 脚本文件

存放各种自动化脚本，保持根目录 Makefile 简洁。

- **`build.sh`**: 构建脚本
- **`test.sh`**: 测试脚本

**扩展**: 可添加部署脚本、数据库迁移脚本、代码生成脚本等。

### `/deployments` - 部署配置

存放部署相关的配置文件和模板。

- **`docker-compose.yaml`**: Docker Compose 配置

**支持平台**: Docker、Kubernetes、Terraform、Ansible 等。

### `/test` - 外部测试

存放集成测试、端到端测试和测试数据。

- **`integration/`**: 集成测试
- 可添加 `testdata/` 目录存放测试数据

**注意**: Go 会忽略以 `.` 或 `_` 开头的目录，可用于存放测试数据。

### `/data` - 数据存储

存放应用程序运行时产生的数据文件，如数据库文件、上传文件等。

- SQLite 数据库文件
- 上传文件存储
- 临时文件缓存

**注意**: 此目录通常不应提交到版本控制，建议在 `.gitignore` 中排除。

### `/docs` - 项目文档

存放设计文档、用户手册等项目文档。

- 架构设计文档
- API 使用指南
- 部署文档
- 故障排除指南

### `/tools` - 工具代码

存放项目支持工具，这些工具可以导入 `pkg/` 和 `internal/` 包。

- 代码生成工具
- 数据库迁移工具
- 监控和分析工具

## 设计原则

### 1. 关注点分离
- **分层架构**: 清晰的 handler → service → repository 分层
- **单一职责**: 每个包专注于特定职责
- **依赖方向**: 依赖关系清晰，避免循环依赖

### 2. 可测试性
- **接口驱动**: 通过接口定义依赖，便于 mock 测试
- **依赖注入**: 支持依赖注入，提高可测试性
- **测试分离**: 单元测试与集成测试分离

### 3. 可维护性
- **代码组织**: 按功能模块组织代码
- **配置管理**: 环境相关配置分离
- **文档完善**: 完整的项目文档和注释

### 4. 可扩展性
- **模块化设计**: 便于添加新功能模块
- **插件架构**: 支持插件化扩展
- **版本兼容**: API 版本管理

## 使用指南

### 快速开始

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd myproject
   ```

2. **安装依赖**
   ```bash
   make deps
   # 或者
   go mod download
   ```

3. **配置应用**
   ```bash
   # 复制配置文件
   cp configs/config.yaml configs/config.local.yaml
   
   # 编辑配置文件，设置数据库连接等
   vim configs/config.local.yaml
   ```
   
   配置文件示例：
   ```yaml
   server:
     host: 0.0.0.0
     port: 8080
   
   database:
     host: localhost
     port: 5432
     user: postgres
     password: your_password
     name: mydb
     sslmode: disable
   
   log:
     level: info
     format: json
   ```

4. **初始化数据库**
   ```bash
   # 确保 PostgreSQL 已安装并运行
   # 创建数据库
   createdb mydb

   ```

5. **运行应用**
   ```bash
   # 使用 Makefile
   make run
   
   # 或者直接使用编译后的二进制文件
   ./api-server serve
   
   # 使用自定义配置文件
   ./api-server serve --config configs/config.local.yaml
   
   # 使用自定义端口
   ./api-server serve -p 8081
   ```

5. **构建应用**
   ```bash
   make build
   # 或者
   go build -o api-server .
   ```

### 开发工作流

1. **添加新功能**
   - 在 `internal/` 相应目录添加代码
   - 更新 `api/` 中的 API 定义（如需要）
   - 添加相应的单元测试

2. **修改配置**
   - 更新 `configs/` 中的配置文件
   - 添加配置验证逻辑

3. **部署更新**
   - 更新 `deployments/` 中的部署配置
   - 使用 `scripts/` 中的部署脚本

### 代码规范

- **命名**: 遵循 Go 官方命名规范
- **导入**: 按标准库、第三方库、项目内部包分组
- **错误处理**: 统一错误处理模式
- **日志**: 使用 `pkg/logger` 统一日志接口

## 最佳实践

### 1. 避免常见错误
- ❌ 不要在 `cmd/` 放置业务逻辑
- ❌ 不要将私有代码放入 `pkg/`
- ❌ 不要在 `internal/` 外部暴露内部实现
- ✅ 保持 `main.go` 简洁
- ✅ 使用接口定义依赖关系
- ✅ 编写清晰的文档和注释

### 2. 性能考虑
- 使用连接池管理数据库连接
- 实现适当的缓存策略
- 优化数据库查询
- 使用并发处理提高吞吐量

### 3. 安全性
- 配置文件中不要包含敏感信息
- 使用环境变量管理密钥
- 实现适当的认证和授权
- 定期更新依赖项

## 扩展指南

### 添加新的 API 端点

1. 在 `internal/model/` 定义数据模型
2. 在 `internal/repository/` 添加数据访问方法
3. 在 `internal/service/` 实现业务逻辑
4. 在 `internal/handler/` 添加 HTTP 处理器
5. 更新 `api/openapi/swagger.yaml` 文档

### 添加新的中间件

1. 在 `internal/middleware/` 创建中间件文件
2. 实现中间件逻辑
3. 在 `internal/router/router.go` 中注册中间件

### 添加新的路由

1. 在 `internal/handler/` 添加 HTTP 处理器方法
2. 在 `internal/router/router.go` 中注册路由
3. 更新 `api/openapi/swagger.yaml` 文档

### 添加新的工具

1. 在 `tools/` 创建工具目录
2. 实现工具逻辑
3. 更新 `Makefile` 添加相应的 make 命令

## 相关资源

- [Go 项目布局标准](https://github.com/golang-standards/project-layout)
- [Go 官方文档](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)

---

*本文档最后更新: 2026年3月22日*