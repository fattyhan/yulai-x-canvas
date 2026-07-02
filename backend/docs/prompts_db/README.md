# prompts_db — 提示词落库

将前端 Next.js API Route 中从 7 个 GitHub 仓库爬取并解析的 prompts 数据迁移到 MySQL 数据库，前端改为直接查询 Go 后端。

## 执行记录

- [x] 搭建 Go 后端工程骨架（config、database、model、repository、service、handler、router）
- [x] 定义 `canvas_prompts` 表并实现 AutoMigrate
- [x] 编写爬虫模块（prompt_crawler），从 7 个 GitHub 仓库爬取并解析数据
- [x] 实现 prompts 查询 API（keyword/tag/category/page/pageSize 筛选、分页）
- [x] 改造前端 `fetchPrompts`，改为调用 Go 后端接口
- [x] 配置 .env 数据库连接 + 首次启动自动初始化和爬取
- [x] 创建本文档体系（architecture、execution-plan、step-by-step-guide）

## 相关文件

- 后端源码：`backend/internal/` 下 config/database/model/repository/service/handler/router/crawler
- 表定义：`backend/internal/model/prompt.go`
- 爬虫逻辑：`backend/internal/crawler/prompt_crawler.go`
- 前端修改：`web/src/services/api/prompts.ts`
- 环境配置：`backend/.env`
