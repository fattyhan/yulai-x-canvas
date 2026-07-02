# 提示词落库 — 架构设计

## 1. 系统架构角色

```
┌─────────────────────┐     ┌──────────────────────┐
│                     │     │                      │
│   Next.js Frontend  │────▶│   Go Backend (Gin)   │
│   (web/)            │     │   (backend/)         │
│                     │     │                      │
└─────────────────────┘     └──────────┬───────────┘
                                       │
                                       ▼
                               ┌───────────────┐
                               │               │
                               │   MySQL RDS   │
                               │ (阿里云 美东)  │
                               │               │
                               └───────────────┘
                                       ▲
                                       │
                               ┌───────┴───────┐
                               │               │
                               │   GitHub RAW  │
                               │  (7 仓库)      │
                               │               │
                               └───────────────┘
```

### 数据流向

1. **爬取阶段**：启动时爬虫从 7 个 GitHub 仓库的 markdown/json 文件中解析数据，存入 `canvas_prompts` 表。
2. **查询阶段**：前端通过 `fetch` 请求 Go 后端 `/api/v1/prompts`，后端从 MySQL 读取数据，经过筛选分页后返回。

## 2. 数据库设计

### 表: `canvas_prompts`

| 字段 | 类型 | 说明 |
|---|---|---|
| id | BIGINT PK AUTO_INCREMENT | 主键 |
| source_id | VARCHAR(100) UNIQUE | 原始来源 ID |
| title | VARCHAR(500) NOT NULL | 标题 |
| cover_url | TEXT | 封面图 |
| prompt | TEXT NOT NULL | 提示词内容 |
| tags | JSON | 标签数组 |
| category | VARCHAR(100) | 分类 |
| github_url | TEXT | 来源仓库 URL |
| preview | TEXT | 预览内容（markdown 图片）|
| created_at | DATETIME(3) | 创建时间 |
| updated_at | DATETIME(3) | 更新时间 |

## 3. 后端分层

| 层 | 文件 | 职责 |
|---|---|---|
| config | `internal/config/config.go` | 从 .env 读取数据库连接等配置 |
| database | `internal/database/mysql.go` | 初始化 GORM、AutoMigrate |
| model | `internal/model/prompt.go` | Prompt 结构体、GORM 标签 |
| repository | `internal/repository/prompt_repo.go` | DB 查询（List、AllTags、AllCategories、Upsert） |
| service | `internal/service/prompt_service.go` | 业务逻辑（标签/分类汇总、分页封装） |
| handler | `internal/handler/prompt_handler.go` | HTTP 入参解析、调用 service、返回 {code, msg, data} |
| router | `internal/router/router.go` | 路由注册、CORS 中间件 |
| crawler | `internal/crawler/prompt_crawler.go` | 从 GitHub 仓库爬取并解析 prompts |

## 4. 响应格式

所有业务接口统一返回：

```json
{
  "code": 0,
  "msg": "ok",
  "data": { ... }
}
```

## 5. 前端对接

前端 `web/src/services/api/prompts.ts` 中 `fetchPrompts` 函数：

- 请求地址：`${NEXT_PUBLIC_API_BASE}/api/v1/prompts`
- 解析 `body.data` 获取分页结果
- 支持参数：keyword, tag, category, page, pageSize
