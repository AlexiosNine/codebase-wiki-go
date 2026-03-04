# DeepWiki-Open-Go 总体规划

## 项目概述

将 [deepwiki-open](https://github.com/AsyncFuncAI/deepwiki-open) 从 Python/FastAPI 移植到 Go，实现更高性能、单二进制部署。

## 技术选型

| 组件 | 选择 | 说明 |
|------|------|------|
| 向量数据库 | FAISS (go-faiss) | 用户指定，需 CGO 绑定 |
| 前端 | 复用 Next.js | Go 仅提供 API |
| LLM 客户端 | langchaingo + 自定义 | 平衡开发效率和灵活性 |
| 部署 | 单二进制 + Docker | 两者都需要 |

## 实现阶段

| 阶段 | 名称 | 状态 | 详情文件 |
|------|------|------|----------|
| 1 | Foundation | 🔄 进行中 | [phase-1-foundation.md](./phase-1-foundation.md) |
| 2 | Document Pipeline | ⏳ 待开始 | [phase-2-pipeline.md](./phase-2-pipeline.md) |
| 3 | LLM Integration | ⏳ 待开始 | [phase-3-llm.md](./phase-3-llm.md) |
| 4 | Embedding System | ⏳ 待开始 | [phase-4-embedding.md](./phase-4-embedding.md) |
| 5 | Vector Database | ⏳ 待开始 | [phase-5-vector.md](./phase-5-vector.md) |
| 6 | RAG Engine | ⏳ 待开始 | [phase-6-rag.md](./phase-6-rag.md) |
| 7 | API Endpoints | ⏳ 待开始 | [phase-7-api.md](./phase-7-api.md) |
| 8 | Cache System | ⏳ 待开始 | [phase-8-cache.md](./phase-8-cache.md) |
| 9 | Testing | ⏳ 待开始 | [phase-9-testing.md](./phase-9-testing.md) |
| 10 | Docker Deployment | ⏳ 待开始 | [phase-10-docker.md](./phase-10-docker.md) |

## 项目结构

```
deepwiki-open-go/
├── cmd/server/main.go           # 入口
├── internal/
│   ├── api/                     # HTTP 路由、处理器、中间件
│   ├── rag/                     # RAG 引擎
│   ├── pipeline/                # 文档处理
│   ├── llm/                     # LLM 提供商
│   ├── websocket/               # WebSocket 处理
│   ├── cache/                   # 缓存管理
│   ├── config/                  # 配置加载
│   └── models/                  # 数据结构
├── pkg/                         # 公共库
├── configs/                     # JSON 配置文件
├── plans/                       # 规划和进度跟踪
├── scripts/                     # 构建脚本
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## 进度统计

- **总任务数**: 待统计
- **已完成**: 4
- **进行中**: 1
- **待开始**: 5 个阶段

## 更新日志

- **2024-03-04**: 项目启动，完成 Phase 1 部分工作
  - ✅ Go module 初始化
  - ✅ 目录结构创建
  - ✅ 核心数据模型
  - ✅ 配置系统
  - 🔄 HTTP 服务器进行中