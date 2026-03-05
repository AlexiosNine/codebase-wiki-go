# Phase 1: Foundation

**状态**: 🔄 进行中
**预计时间**: 1-2 周
**开始日期**: 2024-03-04
**最后更新**: 2024-03-06

## 目标

搭建项目基础框架，确保服务器可以启动并响应基本请求。

## 任务清单

### 1.1 项目初始化

- [x] 初始化 Go module (`go.mod`)
- [x] 创建目录结构
- [x] 添加依赖到 `go.mod` (gin, zap, testify)
- [ ] 创建 `Makefile`

### 1.2 核心数据模型

- [x] `internal/models/wiki.go` - Wiki 相关数据结构
- [x] `internal/models/chat.go` - 聊天相关数据结构
- [x] `internal/models/repo.go` - 仓库相关数据结构
- [x] `internal/models/config.go` - 配置相关数据结构
- [x] 模型单元测试 (暂无，后续补充)

### 1.3 配置系统

- [x] `internal/config/config.go` - 配置加载器
- [x] 支持从 JSON 文件加载配置
- [x] 支持环境变量覆盖
- [x] 导出默认配置函数 (GetDefaultGeneratorConfig 等)
- [ ] 创建默认配置文件 (`configs/*.json`)

### 1.4 HTTP 服务器

- [x] `internal/api/handler/common.go` - 基础处理器 (health, models, auth)
- [x] `internal/api/middleware/cors.go` - CORS 中间件 + Logger + Recovery
- [x] `internal/api/middleware/cors_test.go` - CORS 单元测试 (4 测试通过)
- [x] `internal/api/middleware/logger_test.go` - Logger/Recovery 单元测试 (5 测试通过)
- [x] `internal/api/router.go` - 路由定义
- [ ] `internal/api/router_test.go` - 路由单元测试 (待修复)
- [ ] `internal/api/server.go` - 服务器启动和关闭
- [ ] `cmd/server/main.go` - 程序入口

### 1.5 测试状态

| 组件 | 测试文件 | 状态 | 通过/总数 |
|------|----------|------|-----------|
| CORS 中间件 | cors_test.go | ✅ | 4/4 |
| Logger 中间件 | logger_test.go | ✅ | 5/5 |
| Router | router_test.go | ❌ | 2/6 |

## 文件清单

### 已创建

```
go.mod ✅
go.sum ✅
CLAUDE.md ✅
internal/models/wiki.go ✅
internal/models/chat.go ✅
internal/models/repo.go ✅
internal/models/config.go ✅
internal/config/config.go ✅
internal/api/handler/common.go ✅
internal/api/middleware/cors.go ✅
internal/api/middleware/cors_test.go ✅
internal/api/middleware/logger_test.go ✅
internal/api/router.go ✅
internal/api/router_test.go ⚠️ (测试失败)
plans/README.md ✅
plans/phase-1-foundation.md ✅
plans/phase-2-pipeline.md ✅
plans/phase-3-llm.md ✅
plans/phase-4-embedding.md ✅
plans/phase-5-vector.md ✅
plans/phase-6-10-overview.md ✅
```

### 待创建

```
Makefile
configs/generator.json
configs/embedder.json
configs/repo.json
configs/lang.json
internal/api/server.go
cmd/server/main.go
```

## 当前问题

### Router 测试失败原因

测试中创建的 `config.Config` 对象未初始化全局配置实例，导致 handler 调用 `config.Get()` 返回 nil。

**解决方案**:
1. 在测试中调用 `config.Load()` 初始化全局配置
2. 或者修改 handler 接收配置作为参数而非使用全局实例

## 依赖

```go
require (
    github.com/gin-gonic/gin v1.12.0
    go.uber.org/zap v1.27.1
    github.com/stretchr/testify v1.11.1
)
```

## 验证命令

```bash
# 运行所有测试
go test ./...

# 运行中间件测试
go test -v ./internal/api/middleware/...

# 构建项目
go build -o bin/deepwiki ./cmd/server

# 运行服务器
./bin/deepwiki

# 测试健康检查
curl http://localhost:8001/health
```

## 更新日志

- **2024-03-06**: 继续开发
  - 完成 CORS 中间件及测试 (4 测试通过)
  - 完成 Logger/Recovery 中间件及测试 (5 测试通过)
  - 创建 router.go 路由定义
  - 创建 router_test.go (测试失败，待修复)
  - 导出 config 包默认配置函数

- **2024-03-04**: 开始 Phase 1
  - 完成 Go module 初始化
  - 完成目录结构创建
  - 完成核心数据模型
  - 完成配置系统基础
  - 开始 HTTP 处理器