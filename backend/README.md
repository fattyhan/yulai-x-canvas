# yulai-canvas 后端工程

本工程是 yulai-canvas 的 Go 后端服务，提供画布、提示词库、素材管理等核心功能的 API。

## 技术栈

- **语言**: Go 1.20
- **Web 框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL 8.0（阿里云 RDS）
- **日志**: zerolog
- **配置**: godotenv (.env)

## 项目架构

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── config/                  # 配置加载 (env 解析)
│   ├── database/                # 数据库初始化、自动迁移
│   ├── model/                   # 数据结构定义、枚举
│   ├── repository/              # 数据库访问层 (GORM 查询)
│   ├── service/                 # 业务逻辑层
│   ├── handler/                 # HTTP 处理器 (入参校验、响应)
│   ├── router/                  # 路由注册、中间件
│   └── crawler/                 # 数据爬虫（从外部源拉取数据）
├── docs/                        # 需求文档（按功能子目录组织）
│   └── prompts_db/              # 提示词库落库需求
├── .env                         # 环境配置
├── go.mod / go.sum
└── README.md
```

## 分层职责

| 层 | 职责 | 约束 |
|---|---|---|
| `handler/` | HTTP 入参解析、调用 service、返回统一 JSON | 不包含业务逻辑 |
| `service/` | 业务规则、默认值、校验 | 不直接访问 DB |
| `repository/` | GORM 查询、数据库操作 | 只做数据存取 |
| `model/` | 数据结构、GORM 标签、枚举、简单方法 | 不引入三方依赖 |
| `crawler/` | 外部数据爬取和解析 | 只做数据采集入库 |

## 快速开始

### 1. 配置环境变量

```bash
cp .env .env.local   # 编辑 .env.local 填入数据库信息
```

### 2. 运行

```bash
cd backend
go run ./cmd/server/
```

首次运行会自动：
- 创建 `canvas_prompts` 表（AutoMigrate）
- 从 7 个 GitHub 仓库爬取提示词数据并入库

### 3. API 端点

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/health` | 健康检查 |
| GET | `/api/v1/prompts` | 提示词列表查询（支持 keyword、tag、category、page、pageSize） |

### 4. 前端对接

前端设置环境变量 `NEXT_PUBLIC_API_BASE` 指向后端地址，例如：

```bash
NEXT_PUBLIC_API_BASE=http://localhost:1800
```

Canvas 后端对接网关时使用三段配置，分别对应网关前端、网关服务 API 和 OpenAI 兼容 Relay Base URL：

```bash
GATEWAY_WEB_BASE_URL=http://localhost:5173
GATEWAY_API_BASE_URL=http://localhost:3000
GATEWAY_RELAY_BASE_URL=http://localhost:3000/v1
GATEWAY_PROXY_LOG_BODY=true
GATEWAY_PROXY_LOG_BODY_MAX_BYTES=8192
```

## 开发规约

1. **阅读本文档**：开发前需阅读本 README 了解工程概况。
2. **新增功能**：在 `docs/` 下新建功能子目录，包含架构设计、执行计划、分步引导、执行记录。
3. **分层遵守**：handler/service/repository/model 各层职责分明，禁止跨层调用。
4. **表名**：业务表以 `canvas_` 开头。
5. **自动迁移**：新增数据模型后在 `database.AutoMigrate()` 中注册。
6. **兼容旧数据**：项目尚未上线，不需要写旧字段兼容逻辑，直接按新设计修改。
7. **需求变更**：完成新功能后酌情在本文档补充增量说明。
