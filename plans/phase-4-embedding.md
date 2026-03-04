# Phase 4: Embedding System

**状态**: ⏳ 待开始
**预计时间**: 1-2 周
**依赖**: Phase 1 完成

## 目标

实现多提供商的文本向量化系统。

## 任务清单

### 4.1 核心接口

- [ ] `internal/rag/embedder/embedder.go` - Embedder 接口定义

### 4.2 提供商实现

- [ ] `internal/rag/embedder/openai.go` - OpenAI Embeddings
- [ ] `internal/rag/embedder/google.go` - Google AI Embeddings
- [ ] `internal/rag/embedder/ollama.go` - Ollama Embeddings
- [ ] `internal/rag/embedder/bedrock.go` - Bedrock Titan Embeddings

### 4.3 Token 计算

- [ ] `pkg/tokenizer/tiktoken.go` - Token 计数工具

## 核心接口

```go
type Embedder interface {
    Embed(ctx context.Context, text string) ([]float32, error)
    EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
    Dimension() int
    Type() string
}
```

## 依赖

```go
require (
    github.com/pkoukk/tiktoken-go v0.1.6
)
```

## 完成标准

1. 所有 4 个 embedder 可以正常工作
2. 批量嵌入支持
3. Token 计数准确
4. 嵌入维度一致