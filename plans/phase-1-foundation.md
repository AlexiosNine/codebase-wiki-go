# Phase 1: Foundation

**状态**: 🔄 进行中
**预计时间**: 1-2 周
**开始日期**: 2024-03-04

## 目标

搭建项目基础框架，确保服务器可以启动并响应基本请求。

## 任务清单

### 1.1 项目初始化

- [x] 初始化 Go module (`go.mod`)
- [x] 创建目录结构
- [ ] 添加依赖到 `go.mod`
- [ ] 创建 `Makefile`

### 1.2 核心数据模型

- [x] `internal/models/wiki.go` - Wiki 相关数据结构
- [x] `internal/models/chat.go` - 聊天相关数据结构
- [x] `internal/models/repo.go` - 仓库相关数据结构
- [x] `internal/models/config.go` - 配置相关数据结构

### 1.3 配置系统

- [x] `internal/config/config.go` - 配置加载器
- [x] 支持从 JSON 文件加载配置
- [x] 支持环境变量覆盖
- [ ] 创建默认配置文件 (`configs/*.json`)

### 1.4 HTTP 服务器

- [x] `internal/api/handler/common.go` - 基础处理器
- [ ] `internal/api/middleware/cors.go` - CORS 中间件
- [ ] `internal/api/middleware/logging.go` - 日志中间件
- [ ] `internal/api/router.go` - 路由定义
- [ ] `internal/api/server.go` - 服务器启动和关闭
- [ ] `cmd/server/main.go` - 程序入口

### 1.5 验证

- [ ] 服务器可以启动
- [ ] `/health` 端点返回正确响应
- [ ] `/models/config` 返回提供商列表
- [ ] 配置可以从环境变量加载

## 文件清单

### 已创建

```
go.mod
CLAUDE.md
internal/models/wiki.go
internal/models/chat.go
internal/models/repo.go
internal/models/config.go
internal/config/config.go
internal/api/handler/common.go
```

### 待创建

```
go.sum
Makefile
configs/generator.json
configs/embedder.json
configs/repo.json
configs/lang.json
internal/api/middleware/cors.go
internal/api/middleware/logging.go
internal/api/router.go
internal/api/server.go
cmd/server/main.go
```

## 依赖

```go
require (
    github.com/gin-gonic/gin v1.9.1
    github.com/spf13/viper v1.18.2
    go.uber.org/zap v1.26.0
)
```

## 验证命令

```bash
# 构建项目
go build -o bin/deepwiki ./cmd/server

# 运行服务器
./bin/deepwiki

# 测试健康检查
curl http://localhost:8001/health

# 测试模型配置
curl http://localhost:8001/models/config
```

## 完成标准

1. `go build ./cmd/server` 成功
2. 服务器启动无错误
3. `/health` 返回 `{"status": "healthy"}`
4. `/models/config` 返回提供商列表
5. 环境变量可以覆盖配置

## 更新日志

- **2024-03-04**: 开始 Phase 1
  - 完成 Go module 初始化
  - 完成目录结构创建
  - 完成核心数据模型
  - 完成配置系统基础
  - 开始 HTTP 处理器