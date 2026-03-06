# DeepWiki Open Go

> 高性能 Go 实现的自动化 Wiki 生成系统，使用 RAG (Retrieval Augmented Generation) 技术为代码仓库生成交互式文档。

[![Go Version](https://img.shields.io/badge/Go-1.25-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Tests](https://img.shields.io/badge/Tests-99%25-brightgreen.svg)](tests)
[![Coverage](https://img.shields.io/badge/Coverage-80%25-green.svg)](tests)

---

## 🎯 项目简介

DeepWiki Open Go 是 [deepwiki-open](https://github.com/AsyncFuncAI/deepwiki-open) 的高性能 Go 语言实现，能够自动分析 GitHub/GitLab/Bitbucket 仓库，使用 RAG 技术生成交互式 Wiki 文档。

### 核心特性

- ✅ **多源支持**: GitHub, GitLab, Bitbucket, 本地仓库
- ✅ **智能文档处理**: 自动识别编码、过滤无关文件、智能分块
- ✅ **多 LLM 支持**: OpenAI, Google Gemini, Ollama, Azure, Bedrock, OpenRouter
- ✅ **多 Embedding 支持**: OpenAI, Google AI, Ollama, Bedrock
- ✅ **向量检索**: Memory (纯 Go) + FAISS (高性能)
- ✅ **索引缓存**: LRU 缓存 + 持久化，63-218x 性能提升
- ✅ **流式响应**: 实时生成，WebSocket/SSE 支持
- ✅ **线程安全**: 所有组件支持并发访问

---

## 🚀 快速开始

### 前置要求

- Go 1.25+
- Git

### 安装

```bash
# 克隆仓库
git clone https://github.com/AlexiosNine/codebase-wiki-go.git
cd codebase-wiki-go

# 安装依赖
go mod download

# 构建
go build -o deepwiki ./cmd/server
```

### 配置

创建 `.env` 文件：

```bash
# LLM 配置
OPENAI_API_KEY=your-api-key
OPENAI_BASE_URL=https://api.openai.com/v1
LLM_MODEL=gpt-4o-mini

# Embedding 配置
EMBEDDING_API_KEY=your-api-key
EMBEDDING_BASE_URL=https://api.openai.com/v1
EMBEDDING_MODEL_NAME=text-embedding-3-small

# 服务器配置
PORT=8001
```

### 运行

```bash
# 启动服务器
./deepwiki

# 或使用 go run
go run ./cmd/server
```

服务器将在 `http://localhost:8001` 启动。

### FAISS 高性能检索（可选）

默认使用纯 Go 实现的 Memory Retriever（适合 <10k 向量）。如需处理大规模向量数据，可安装 FAISS：

```bash
# macOS
brew install faiss

# Ubuntu/Debian
sudo apt-get install libfaiss-dev

# 或使用安装脚本
./scripts/install-faiss.sh

# 使用 FAISS 构建
go build -tags faiss -o bin/deepwiki ./cmd/server
```

**性能对比**:
- Memory: 适合 <10k 向量，3ms 搜索延迟
- FAISS: 适合 >100k 向量，10-100x 性能提升

**自动降级**: 如果 FAISS 不可用，系统会自动降级到 Memory Retriever。

---

## 📖 API 文档

### 健康检查

```bash
GET /health
```

### 获取模型配置

```bash
GET /models/config
```

### 聊天完成（非流式）

```bash
POST /chat/completions
Content-Type: application/json

{
  "messages": [
    {"role": "user", "content": "Hello"}
  ],
  "model": "gpt-4o-mini"
}
```

### 聊天完成（流式）

```bash
POST /chat/completions/stream
Content-Type: application/json

{
  "messages": [
    {"role": "user", "content": "Hello"}
  ],
  "stream": true
}
```

### RAG 查询

```bash
POST /rag/query
Content-Type: application/json

{
  "query": "How does authentication work?",
  "repo_url": "https://github.com/user/repo",
  "top_k": 5
}
```

### 向量检索（新增）

```bash
POST /api/search
Content-Type: application/json

{
  "repo_url": "https://github.com/user/repo",
  "query": "authentication implementation",
  "top_k": 5
}
```

**性能**: 首次查询 29-41s，缓存命中 0.11-0.31s（63-218x 提升）

### Wiki 生成

```bash
POST /wiki/generate
Content-Type: application/json

{
  "repo_url": "https://github.com/user/repo",
  "title": "Project Documentation"
}
```

---

## 🏗️ 架构设计

### 系统架构

```
┌─────────────────────────────────────────────┐
│              API Layer (Gin)                │
│  /chat, /models, /health, /wiki             │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│            Service Layer                    │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  │
│  │   LLM    │  │ Embedder │  │Retriever │  │
│  └──────────┘  └──────────┘  └──────────┘  │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
���         Infrastructure Layer                │
│  HTTP Client, File I/O, Git, Vector DB      │
└─────────────────────────────────────────────┘
```

### RAG 流程

```
User Query
    ↓
Embedder (向量化查询)
    ↓
Index Cache (检查缓存)
    ↓
Retriever (检索相关文档)
    ↓
Context Builder (构建上下文)
    ↓
LLM (生成回答)
    ↓
Response (流式返回)
```

---

## 📁 项目结构

```
deepwiki-open-go/
├── cmd/
│   └── server/              # 主程序入口
├── internal/
│   ├── api/                 # HTTP 处理器和路由
│   │   ├── handler/         # API 处理器
│   │   │   ├── testutil/    # 测试工具
│   │   │   ├── chat.go      # 聊天端点
│   │   │   ├── rag.go       # RAG 端点
│   │   │   ├── search.go    # 搜索端点
│   │   │   └── wiki.go      # Wiki 端点
│   │   ├── middleware/      # 中间件
│   │   └── router.go        # 路由配置
│   ├── config/              # 配置管理
│   ├── llm/                 # LLM 提供商
│   │   ├── provider.go      # Provider 接口
│   │   ├── openai.go        # OpenAI 实现
│   │   └── factory.go       # 工厂模式
│   ├── rag/                 # RAG 引擎
│   │   ├── cache/           # 索引缓存
│   │   ├── embedder/        # 文本向量化
│   │   ├── retriever/       # 向量检索
│   │   ├── engine.go        # RAG 引擎
│   │   └── search_service.go # 搜索服务
│   ├── pipeline/            # 文档处理管道
│   ├── wiki/                # Wiki 生成
│   └── models/              # 数据模型
├── configs/                 # 配置文件
│   ├── llm.example.yaml
│   ├── embedder.yaml
│   └── retriever.yaml
├── scripts/                 # 工具脚本
├── tests/                   # 测试
│   ├── e2e/                 # 端到端测试
│   ├── whitebox/            # 白盒测试
│   └── blackbox/            # 黑盒测试
└── plans/                   # 开发计划和文档
```

---

## 🧪 测试

### 运行所有测试

```bash
go test ./...
```

### 运行特定包的测试

```bash
go test -v ./internal/rag/retriever/
```

### 运行集成测试

```bash
# Embedder 集成测试
export EMBEDDING_API_KEY=your-key
./scripts/test-embedder-integration.sh

# Retriever 集成测试
./scripts/test-retriever-integration.sh
```

### 性能基准测试

```bash
go test ./internal/rag/retriever/ -bench=. -benchmem
```

---

## 📊 性能指标

### Embedder

- 单个文本嵌入: ~200ms
- 批量嵌入（5 个）: ~180ms
- 并发批量: 5x 并行处理
- 向量维度: 768/1536

### 索引缓存（新增）

| 场景 | 无缓存 | 有缓存 | 提升 |
|------|--------|--------|------|
| 首次查询 | 29-41s | 29-41s | 1x |
| 重复查询 | 29-41s | 0.11-0.31s | **63-218x** |

**特性**:
- LRU 缓存策略
- 7天 TTL 自动过期
- 持久化存储
- 并发安全

### Retriever (Memory)

- L2 距离计算: 299.5 ns/op
- 内积计算: 299.6 ns/op
- 余弦相似度: 1,094 ns/op
- 搜索延迟（10k 向量）: ~3ms
- 吞吐量: 333 QPS
- 内存分配: 0 B/op ✅

### 端到端

- 索引 5 个文档: 180ms
- 语义搜索（缓存命中）: 0.11-0.31s
- 语义搜索（缓存未命中）: 29-41s
- RAG 查询: <2.5s

---

## 🔧 配置说明

### LLM 配置 (`configs/llm.yaml`)

```yaml
providers:
  openai:
    model: gpt-4o-mini
    api_key: ${OPENAI_API_KEY}
    base_url: ${OPENAI_BASE_URL}
    temperature: 0.7
    max_tokens: 4096
```

### Embedder 配置 (`configs/embedder.yaml`)

```yaml
embedders:
  openai:
    model: text-embedding-3-small
    api_key: ${EMBEDDING_API_KEY}
    base_url: ${EMBEDDING_BASE_URL}
    dimension: 1536
```

### Retriever 配置 (`configs/retriever.yaml`)

```yaml
retrievers:
  memory:
    metric: cosine  # l2, ip, cosine
    cache_dir: ~/.deepwiki/databases

  faiss:
    index_type: hnsw  # flat, ivf, hnsw
    metric: cosine
```

---

## 🛠️ 开发

### 开发环境设置

```bash
# 安装开发工具
go install github.com/air-verse/air@latest

# 热重载开发
air
```

### 代码规范

```bash
# 格式化代码
go fmt ./...

# 代码检查
go vet ./...

# 运行 linter
golangci-lint run
```

---

## 📈 开发进度

- ✅ Phase 1: Foundation (100%)
- ✅ Phase 2: Document Pipeline (100%)
- ✅ Phase 3: LLM Integration (100%)
- ✅ Phase 4: Embedding System (100%)
- ✅ Phase 5: Vector Database (100%)
- ✅ Phase 6: RAG Engine (100%)
- ✅ Phase 7: Wiki Generation (100%)
- ✅ Phase 8: Vector Search + Cache (100%)

**项目状态**: ✅ 核心功能完成，可投入使用

详细进度请查看 [PROJECT_STATUS.md](PROJECT_STATUS.md)

---

## 🤝 贡献

欢迎贡献！请查看 [CONTRIBUTING.md](CONTRIBUTING.md) 了解详情。

### 开发流程

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

---

## 📝 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件

---

## 🙏 致谢

- [deepwiki-open](https://github.com/AsyncFuncAI/deepwiki-open) - 原始 Python 实现
- [go-openai](https://github.com/sashabaranov/go-openai) - OpenAI Go 客户端
- [tiktoken-go](https://github.com/pkoukk/tiktoken-go) - Token 计数工具
- [Gin](https://github.com/gin-gonic/gin) - Web 框架
- [go-faiss](https://github.com/DataIntelligenceCrew/go-faiss) - FAISS Go 绑定
- [golang-lru](https://github.com/hashicorp/golang-lru) - LRU 缓存

---

## 📧 联系方式

- 项目主页: [https://github.com/AlexiosNine/codebase-wiki-go](https://github.com/AlexiosNine/codebase-wiki-go)
- 问题反馈: [Issues](https://github.com/AlexiosNine/codebase-wiki-go/issues)

---

## 🌟 Star History

如果这个项目对你有帮助，请给我们一个 ⭐️！

---

**Built with ❤️ using Go**
