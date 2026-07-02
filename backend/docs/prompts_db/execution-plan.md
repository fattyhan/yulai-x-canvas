# 提示词落库 — 执行计划

## 阶段总览

| 阶段 | 内容 | 状态 |
|---|---|---|
| 1 | Go 后端骨架搭建 | ✅ |
| 2 | 定义表 + 自动迁移 | ✅ |
| 3 | 爬虫模块编写 | ✅ |
| 4 | 查询 API | ✅ |
| 5 | 前端改造 | ✅ |
| 6 | 文档创建 | ✅ |

---

## 阶段 1：搭建后端骨架

### 背景
原 prompts 数据在前端 Next.js API Route 中处理，没有后端服务。需要新建 Go 后端工程。

### 步骤
1. 在 `backend/` 下创建 Go 项目结构
2. 创建 `cmd/server/main.go` 作为入口
3. 创建 `internal/config/` 读取 .env
4. 创建 `internal/database/` 初始化 GORM + MySQL 连接
5. 创建 `internal/model/` 定义 Prompt 结构体
6. 创建 `internal/repository/` 实现 DB 查询
7. 创建 `internal/service/` 实现业务逻辑
8. 创建 `internal/handler/` 实现 HTTP 接口
9. 创建 `internal/router/` 注册路由和 CORS

**验收**: `go build ./...` 编译通过

---

## 阶段 2：定义表 + 自动迁移

### 背景
需要在 MySQL 中新建 `canvas_prompts` 表存储提示词数据。

### 步骤
1. 在 `model/prompt.go` 中定义 Prompt 结构体，使用 `canvas_prompts` 作为表名
2. 在 `database/mysql.go` 的 AutoMigrate 中注册 Prompt 模型
3. 在 `.env` 中配置正确的数据库连接信息

**验收**: 首次启动时自动创建 `canvas_prompts` 表

---

## 阶段 3：爬虫模块

### 背景
原前端 API Route 启动时从 7 个 GitHub 仓库拉取数据并解析。需要将解析逻辑移植到 Go，并在首次启动时自动爬取入库。

### 步骤
1. 创建 `internal/crawler/` 目录
2. 实现 fetchText/fetchJSON 从 GitHub raw 拉取数据
3. 移植 6 个分类的解析逻辑到 Go：
   - gpt-image-2-prompts (JSON + markdown 解析)
   - awesome-gpt-image (markdown 分段解析)
   - awesome-gpt4o-image-prompts (markdown 解析)
   - youmind-gpt-image-2 (markdown 解析)
   - youmind-nano-banana-pro (markdown 解析)
   - davidwu-gpt-image2-prompts (JSON 解析)
4. 实现 Upsert 逻辑避免重复插入
5. 在 main.go 中首次启动时判断数据为空则自动爬取

**验收**: 运行后 `canvas_prompts` 表中有数据

---

## 阶段 4：查询 API

### 背景
需要提供接口给前端查询 prompts 数据。

### 步骤
1. 在 repository 中实现 List(query)、AllTags()、AllCategories()
2. 在 service 中组装 tags、categories 元数据
3. 在 handler 中实现 `GET /api/v1/prompts`
4. 支持参数：keyword, tag, category, page, pageSize

**验收**: 请求 `/api/v1/prompts` 返回正确格式的分页数据

---

## 阶段 5：前端改造

### 背景
前端原先调用 Next.js API Route `/api/prompts`，现在改为调用 Go 后端。

### 步骤
1. 修改 `web/src/services/api/prompts.ts` 中 `fetchPrompts`：
   - URL 改为 `${NEXT_PUBLIC_API_BASE}/api/v1/prompts`
   - 响应解析改为 `body.data`
2. 修改 `Prompt` 类型中 `id` 从 `string` 改为 `number`

**验收**: 前端 prompts 页面正常加载数据

---

## 阶段 6：文档创建

### 背景
需要创建文档供后续开发参考和跨 session 接续。

### 步骤
1. 创建 `backend/README.md` — 后端工程总说明
2. 创建 `backend/docs/prompts_db/architecture.md` — 架构设计
3. 创建 `backend/docs/prompts_db/execution-plan.md` — 执行计划
4. 创建 `backend/docs/prompts_db/step-by-step-guide.md` — 分步任务引导
5. 创建 `backend/docs/prompts_db/README.md` — 执行记录

**验收**: 所有文档创建完毕
