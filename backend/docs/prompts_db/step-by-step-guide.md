# 提示词落库 — 分步任务引导

本文件用于跨 session 或中断后无缝接续任务。每一阶段可独立执行。

---

## 假如需要重新搭建后端

### 前置条件
- Go 1.20+
- MySQL 数据库可访问
- 网络可访问 GitHub raw 文件

### 步骤

**1. 创建项目骨架**
```bash
mkdir -p backend/cmd/server backend/internal/{config,database,model,repository,service,handler,router,crawler}
```

**2. 初始化 Go module**
```bash
cd backend
go mod init yulai-canvas/backend
```

**3. 安装依赖**
```go.mod 中需要:\n  github.com/gin-gonic/gin v1.9.1\n  github.com/joho/godotenv v1.5.1\n  github.com/rs/zerolog v1.31.0\n  gorm.io/driver/mysql v1.5.4\n  gorm.io/gorm v1.25.7
```

**4. 创建各层源码**
按以下顺序创建（每个文件的具体内容参考对应命名空间的源码）：
- config/config.go → database/mysql.go → model/prompt.go
- repository/prompt_repo.go → service/prompt_service.go → handler/prompt_handler.go
- router/router.go → crawler/prompt_crawler.go → cmd/server/main.go

**5. 配置 .env**
```bash
cp .env.example .env
# 编辑数据库连接信息
```

**6. 编译并运行**
```bash
go build ./...
go run ./cmd/server/
```

---

## 假如需要新增数据分类

1. 在 `crawler/prompt_crawler.go` 的 `categories` 中添加新的 `categoryDef`
2. 实现对应的 `build` 函数
3. 在 `Run()` 中检查 `githubURLs` map 中是否有对应的仓库 URL

---

## 假如需要修改表结构

1. 更新 `model/prompt.go` 中的 Prompt 结构体
2. GORM AutoMigrate 会自动处理新增字段（但不处理删除/改名）
3. 如果涉及 int 改 string 等类型变更，需手动执行 SQL

---

## 假如前端接口不兼容

1. 检查 `web/src/services/api/prompts.ts` 中的 `fetchPrompts` 函数
2. 确认 `API_BASE` 环境变量指向正确的后端地址
3. 确认响应解析逻辑与后端 `{code, msg, data}` 格式一致
4. 确认 `id` 字段类型（Go 返回 number，前端接受 number）
