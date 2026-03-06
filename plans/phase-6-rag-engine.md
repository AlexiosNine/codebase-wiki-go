# Phase 6: RAG Engine Implementation

**开始时间**: 2026-03-06
**预计时间**: 1-2 周
**状态**: 📋 Planning

---

## 🎯 目标

整合 Embedder + Retriever + LLM 构建完整的 RAG (Retrieval Augmented Generation) 引擎，实现：
- 查询处理和向量化
- 文档检索和排序
- 上下文构建和优化
- LLM 生成（流式和非流式）
- 对话记忆管理

---

## 📋 前置条件

### 已完成组件

✅ **Phase 4: Embedding System**
- `internal/rag/embedder/` - OpenAI Embedder 实现
- 支持单个和批量文本向量化
- 维度: 1536 (text-embedding-3-small)

✅ **Phase 5: Vector Database**
- `internal/rag/retriever/` - Memory Retriever 实现
- 支持 k-近邻搜索和元数据过滤
- 线程安全，支持持久化

✅ **Phase 3: LLM Integration**
- `internal/llm/` - OpenAI Provider 实现
- 支持流式和非流式聊天
- 统一的 Provider 接口

### 依赖关系

```
RAG Engine
├── Embedder (Phase 4) ✅
├── Retriever (Phase 5) ✅
└── LLM Provider (Phase 3) ✅
```

---

## 🏗️ 架构设计

### 核心组件

```
internal/rag/
├── engine.go           # RAG Engine 核心接口
├── query_processor.go  # 查询处理器
├── context_builder.go  # 上下文构建器
├── reranker.go         # 重排序器（可选）
└── memory.go           # 对话记忆管理
```

### 数据流

```
用户查询
    ↓
[Query Processor] - 查询预处理、向量化
    ↓
[Retriever] - 向量检索 top-k 文档
    ↓
[Reranker] - 重排序（可选）
    ↓
[Context Builder] - 构建 LLM 上下文
    ↓
[LLM Provider] - 生成回答
    ↓
响应（流式/非流式）
```

---

## 📝 详细实施步骤

### Step 1: RAG Engine 接口设计 (Day 1)

**文件**: `internal/rag/engine.go`

**接口定义**:

```go
// Engine 定义 RAG 引擎接口
type Engine interface {
    // Query 执行 RAG 查询（非流式）
    Query(ctx context.Context, req *QueryRequest) (*QueryResponse, error)

    // QueryStream 执行 RAG 查询（流式）
    QueryStream(ctx context.Context, req *QueryRequest) (<-chan StreamChunk, error)

    // Index 索引文档到向量数据库
    Index(ctx context.Context, chunks []models.Chunk) error

    // Clear 清空索引
    Clear(ctx context.Context) error
}

// QueryRequest RAG 查询请求
type QueryRequest struct {
    Query       string              // 用户查询
    TopK        int                 // 检索文档数量
    Filter      *MetadataFilter     // 元数据过滤
    Temperature float32             // LLM 温度
    MaxTokens   int                 // 最大生成 token
    History     []models.ChatMessage // 对话历史（可选）
}

// QueryResponse RAG 查询响应
type QueryResponse struct {
    Answer       string              // LLM 生成的回答
    Sources      []SourceDocument    // 引用的源文档
    TokensUsed   int                 // 使用的 token 数
    RetrievalTime time.Duration      // 检索耗时
    GenerationTime time.Duration     // 生成耗时
}

// SourceDocument 源文档引用
type SourceDocument struct {
    Chunk    models.Chunk // 文档块
    Score    float32      // 相似度分数
    Rank     int          // 排序位置
}
```

**配置结构**:

```go
// Config RAG Engine 配置
type Config struct {
    Embedder  embedder.Embedder   // 向量化器
    Retriever retriever.Retriever // 检索器
    LLM       llm.Provider        // LLM 提供商

    // 检索配置
    DefaultTopK      int     // 默认检索数量 (5)
    MinScore         float32 // 最小相似度阈值 (0.5)
    MaxContextTokens int     // 最大上下文 token (4000)

    // 生成配置
    DefaultTemperature float32 // 默认温度 (0.7)
    DefaultMaxTokens   int     // 默认最大 token (1000)

    // 系统提示词
    SystemPrompt string // RAG 系统提示词
}
```

**实现要点**:
- 使用组合模式整合三个组件
- 支持配置默认参数
- 提供清晰的错误处理

**测试**:
- 接口定义测试
- 配置验证测试

---

### Step 2: 查询处理器 (Day 2)

**文件**: `internal/rag/query_processor.go`

**功能**:
1. 查询预处理（清理、规范化）
2. 查询向量化
3. 查询扩展（可选）

**实现**:

```go
// QueryProcessor 查询处理器
type QueryProcessor struct {
    embedder embedder.Embedder
}

// Process 处理查询
func (p *QueryProcessor) Process(ctx context.Context, query string) (*ProcessedQuery, error) {
    // 1. 预处理查询文本
    cleaned := p.cleanQuery(query)

    // 2. 向量化
    embedding, err := p.embedder.Embed(ctx, cleaned)
    if err != nil {
        return nil, fmt.Errorf("embed query: %w", err)
    }

    return &ProcessedQuery{
        Original:  query,
        Cleaned:   cleaned,
        Embedding: embedding,
    }, nil
}

// cleanQuery 清理查询文本
func (p *QueryProcessor) cleanQuery(query string) string {
    // 去除多余空格
    query = strings.TrimSpace(query)
    // 规范化换行符
    query = strings.ReplaceAll(query, "\r\n", "\n")
    return query
}
```

**测试**:
- 查询清理测试
- 向量化测试
- 错误处理测试

---

### Step 3: 上下文构建器 (Day 3)

**文件**: `internal/rag/context_builder.go`

**功能**:
1. 从检索结果构建 LLM 上下文
2. Token 计数和截断
3. 格式化源文档引用

**实现**:

```go
// ContextBuilder 上下文构建器
type ContextBuilder struct {
    maxTokens int
    tokenizer string
}

// Build 构建 LLM 上下文
func (b *ContextBuilder) Build(
    query string,
    results []retriever.SearchResult,
    systemPrompt string,
) ([]models.ChatMessage, []SourceDocument, error) {

    // 1. 构建系统提示词
    messages := []models.ChatMessage{
        {Role: "system", Content: systemPrompt},
    }

    // 2. 构建上下文文本
    contextText := b.formatContext(results)

    // 3. 检查 token 限制
    if b.exceedsTokenLimit(contextText) {
        contextText = b.truncateContext(contextText)
    }

    // 4. 构建用户消息
    userMessage := fmt.Sprintf(
        "Context:\n%s\n\nQuestion: %s",
        contextText, query,
    )
    messages = append(messages, models.ChatMessage{
        Role:    "user",
        Content: userMessage,
    })

    // 5. 构建源文档列表
    sources := b.buildSources(results)

    return messages, sources, nil
}

// formatContext 格式化上下文
func (b *ContextBuilder) formatContext(results []retriever.SearchResult) string {
    var sb strings.Builder
    for i, result := range results {
        sb.WriteString(fmt.Sprintf(
            "[Document %d] (Score: %.2f)\n",
            i+1, result.Score,
        ))
        sb.WriteString(fmt.Sprintf(
            "File: %s\n",
            result.Chunk.Metadata.FilePath,
        ))
        sb.WriteString(result.Chunk.Content)
        sb.WriteString("\n\n")
    }
    return sb.String()
}
```

**测试**:
- 上下文格式化测试
- Token 截断测试
- 源文档构建测试

---

### Step 4: RAG Engine 核心实现 (Day 4-5)

**文件**: `internal/rag/engine.go` (实现部分)

**实现**:

```go
// ragEngine RAG 引擎实现
type ragEngine struct {
    config    *Config
    processor *QueryProcessor
    builder   *ContextBuilder
}

// NewEngine 创建 RAG 引擎
func NewEngine(config *Config) (Engine, error) {
    if err := validateConfig(config); err != nil {
        return nil, err
    }

    return &ragEngine{
        config: config,
        processor: &QueryProcessor{
            embedder: config.Embedder,
        },
        builder: &ContextBuilder{
            maxTokens: config.MaxContextTokens,
            tokenizer: "cl100k_base",
        },
    }, nil
}

// Query 执行 RAG 查询（非流式）
func (e *ragEngine) Query(ctx context.Context, req *QueryRequest) (*QueryResponse, error) {
    startTime := time.Now()

    // 1. 处理查询
    processed, err := e.processor.Process(ctx, req.Query)
    if err != nil {
        return nil, fmt.Errorf("process query: %w", err)
    }

    // 2. 检索文档
    retrievalStart := time.Now()
    topK := req.TopK
    if topK == 0 {
        topK = e.config.DefaultTopK
    }

    results, err := e.config.Retriever.Search(ctx, processed.Embedding, topK)
    if err != nil {
        return nil, fmt.Errorf("retrieve documents: %w", err)
    }
    retrievalTime := time.Since(retrievalStart)

    // 3. 过滤低分结果
    results = e.filterByScore(results, e.config.MinScore)

    // 4. 构建上下文
    messages, sources, err := e.builder.Build(
        req.Query,
        results,
        e.config.SystemPrompt,
    )
    if err != nil {
        return nil, fmt.Errorf("build context: %w", err)
    }

    // 5. 添加对话历史
    if len(req.History) > 0 {
        messages = append(messages[:1], append(req.History, messages[1:]...)...)
    }

    // 6. 调用 LLM
    generationStart := time.Now()
    opts := []llm.Option{
        llm.WithTemperature(req.Temperature),
        llm.WithMaxTokens(req.MaxTokens),
    }

    response, err := e.config.LLM.Chat(ctx, messages, opts...)
    if err != nil {
        return nil, fmt.Errorf("llm chat: %w", err)
    }
    generationTime := time.Since(generationStart)

    return &QueryResponse{
        Answer:         response.Choices[0].Message.Content,
        Sources:        sources,
        TokensUsed:     response.Usage.TotalTokens,
        RetrievalTime:  retrievalTime,
        GenerationTime: generationTime,
    }, nil
}
```

**测试**:
- 端到端查询测试
- 错误处理测试
- 性能测试

---

### Step 5: 流式查询实现 (Day 6)

**文件**: `internal/rag/engine.go` (流式部分)

**实现**:

```go
// QueryStream 执行 RAG 查询（流式）
func (e *ragEngine) QueryStream(ctx context.Context, req *QueryRequest) (<-chan StreamChunk, error) {
    // 1-4 步骤与 Query 相同（检索和构建上下文）
    processed, err := e.processor.Process(ctx, req.Query)
    if err != nil {
        return nil, err
    }

    results, err := e.config.Retriever.Search(ctx, processed.Embedding, req.TopK)
    if err != nil {
        return nil, err
    }

    messages, sources, err := e.builder.Build(req.Query, results, e.config.SystemPrompt)
    if err != nil {
        return nil, err
    }

    // 5. 调用流式 LLM
    opts := []llm.Option{
        llm.WithTemperature(req.Temperature),
        llm.WithMaxTokens(req.MaxTokens),
        llm.WithStream(true),
    }

    llmStream, err := e.config.LLM.ChatStream(ctx, messages, opts...)
    if err != nil {
        return nil, err
    }

    // 6. 包装流式响应，添加源文档信息
    outChan := make(chan StreamChunk, 10)
    go func() {
        defer close(outChan)

        // 首先发送源文档
        outChan <- StreamChunk{
            Type:    "sources",
            Sources: sources,
        }

        // 转发 LLM 流式响应
        for chunk := range llmStream {
            outChan <- StreamChunk{
                Type:    "content",
                Content: chunk.Content,
                Done:    chunk.Done,
            }
        }
    }()

    return outChan, nil
}
```

**测试**:
- 流式响应测试
- 取消测试
- 错误传播测试

---

### Step 6: 对话记忆管理 (Day 7)

**文件**: `internal/rag/memory.go`

**功能**:
1. 管理对话历史
2. Token 限制和截断
3. 会话持久化（可选）

**实现**:

```go
// ConversationMemory 对话记忆管理
type ConversationMemory struct {
    messages   []models.ChatMessage
    maxTokens  int
    mu         sync.RWMutex
}

// NewConversationMemory 创建对话记忆
func NewConversationMemory(maxTokens int) *ConversationMemory {
    return &ConversationMemory{
        messages:  make([]models.ChatMessage, 0),
        maxTokens: maxTokens,
    }
}

// Add 添加消息到历史
func (m *ConversationMemory) Add(message models.ChatMessage) {
    m.mu.Lock()
    defer m.mu.Unlock()

    m.messages = append(m.messages, message)
    m.truncateIfNeeded()
}

// GetHistory 获取对话历史
func (m *ConversationMemory) GetHistory() []models.ChatMessage {
    m.mu.RLock()
    defer m.mu.RUnlock()

    result := make([]models.ChatMessage, len(m.messages))
    copy(result, m.messages)
    return result
}

// truncateIfNeeded 截断历史以满足 token 限制
func (m *ConversationMemory) truncateIfNeeded() {
    // 保留最近的消息，丢弃旧消息
    totalTokens := m.countTokens()
    for totalTokens > m.maxTokens && len(m.messages) > 1 {
        m.messages = m.messages[1:]
        totalTokens = m.countTokens()
    }
}
```

**测试**:
- 添加消息测试
- 截断测试
- 并发安全测试

---

### Step 7: 索引功能实现 (Day 8)

**文件**: `internal/rag/engine.go` (索引部分)

**实现**:

```go
// Index 索引文档到向量数据库
func (e *ragEngine) Index(ctx context.Context, chunks []models.Chunk) error {
    if len(chunks) == 0 {
        return nil
    }

    // 1. 提取文本内容
    texts := make([]string, len(chunks))
    for i, chunk := range chunks {
        texts[i] = chunk.Content
    }

    // 2. 批量向量化
    embeddings, err := e.config.Embedder.EmbedBatch(ctx, texts)
    if err != nil {
        return fmt.Errorf("embed batch: %w", err)
    }

    // 3. 添加到检索器
    if err := e.config.Retriever.Add(ctx, chunks, embeddings); err != nil {
        return fmt.Errorf("add to retriever: %w", err)
    }

    return nil
}

// Clear 清空索引
func (e *ragEngine) Clear(ctx context.Context) error {
    return e.config.Retriever.Clear()
}
```

**测试**:
- 批量索引测试
- 大规模索引测试
- 错误恢复测试

---

### Step 8: 集成测试 (Day 9-10)

**文件**: `internal/rag/integration_test.go`

**测试场景**:

1. **端到端 RAG 流程**
   - 索引文档 → 查询 → 验证回答

2. **流式响应**
   - 流式查询 → 接收所有 chunk → 验证完整性

3. **对话上下文**
   - 多轮对话 → 验证上下文保持

4. **元数据过滤**
   - 带过滤的查询 → 验证结果来源

5. **性能测试**
   - 大规模索引 → 查询延迟 → 吞吐量

**示例测试**:

```go
func TestRAGEngine_EndToEnd(t *testing.T) {
    // 1. 创建组件
    embedder := createTestEmbedder(t)
    retriever := createTestRetriever(t)
    llm := createTestLLM(t)

    // 2. 创建 RAG Engine
    engine, err := NewEngine(&Config{
        Embedder:  embedder,
        Retriever: retriever,
        LLM:       llm,
        DefaultTopK: 3,
        SystemPrompt: "You are a helpful assistant.",
    })
    require.NoError(t, err)

    // 3. 索引文档
    chunks := createTestChunks()
    err = engine.Index(context.Background(), chunks)
    require.NoError(t, err)

    // 4. 执行查询
    resp, err := engine.Query(context.Background(), &QueryRequest{
        Query: "What is Go programming language?",
        TopK:  3,
    })
    require.NoError(t, err)

    // 5. 验证结果
    assert.NotEmpty(t, resp.Answer)
    assert.Len(t, resp.Sources, 3)
    assert.Greater(t, resp.TokensUsed, 0)
}
```

---

### Step 9: 配置文件 (Day 11)

**文件**: `configs/rag.yaml`

```yaml
# RAG Engine 配置
rag:
  # 检索配置
  retrieval:
    default_top_k: 5
    min_score: 0.5
    max_context_tokens: 4000

  # 生成配置
  generation:
    default_temperature: 0.7
    default_max_tokens: 1000
    stream_buffer_size: 10

  # 系统提示词
  system_prompt: |
    You are a helpful AI assistant that answers questions based on the provided context.

    Instructions:
    1. Answer based ONLY on the context provided
    2. If the context doesn't contain the answer, say "I don't have enough information"
    3. Cite the source documents when possible
    4. Be concise and accurate

  # 对话记忆
  memory:
    max_history_tokens: 2000
    max_messages: 10
```

---

### Step 10: 文档和示例 (Day 12)

**文件**: `examples/rag_example.go`

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/alexioschen/deepwiki-open-go/internal/rag"
    "github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
    "github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
    "github.com/alexioschen/deepwiki-open-go/internal/llm"
)

func main() {
    // 1. 创建组件
    emb := embedder.NewOpenAI(&embedder.Config{
        APIKey: "your-api-key",
        Model:  "text-embedding-3-small",
    })

    ret := retriever.NewMemory(&retriever.Config{
        Dimension: 1536,
        Metric:    "cosine",
    })

    llmProvider := llm.NewOpenAI(&llm.Config{
        APIKey: "your-api-key",
        Model:  "gpt-4",
    })

    // 2. 创建 RAG Engine
    engine, err := rag.NewEngine(&rag.Config{
        Embedder:  emb,
        Retriever: ret,
        LLM:       llmProvider,
    })
    if err != nil {
        log.Fatal(err)
    }

    // 3. 索引文档
    chunks := loadDocuments()
    if err := engine.Index(context.Background(), chunks); err != nil {
        log.Fatal(err)
    }

    // 4. 查询
    resp, err := engine.Query(context.Background(), &rag.QueryRequest{
        Query: "How does the authentication work?",
        TopK:  5,
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Answer: %s\n", resp.Answer)
    fmt.Printf("Sources: %d documents\n", len(resp.Sources))
}
```

---

## 🧪 测试策略

### 单元测试

| 组件 | 测试文件 | 覆盖率目标 |
|------|---------|-----------|
| QueryProcessor | `query_processor_test.go` | 90% |
| ContextBuilder | `context_builder_test.go` | 90% |
| ConversationMemory | `memory_test.go` | 90% |
| RAG Engine | `engine_test.go` | 85% |

### 集成测试

- 端到端 RAG 流程
- 流式响应
- 对话上下文
- 元数据过滤
- 性能基准测试

### 测试脚本

```bash
#!/bin/bash
# scripts/test-rag-integration.sh

export OPENAI_API_KEY="your-key"

echo "Running RAG integration tests..."
go test -v ./internal/rag -run Integration -timeout 5m

echo "Running performance tests..."
go test -v ./internal/rag -run Benchmark -bench=. -benchtime=10s
```

---

## 📊 性能指标

### 目标性能

| 指标 | 目标值 | 说明 |
|------|--------|------|
| 索引速度 | >100 docs/s | 批量索引吞吐量 |
| 查询延迟 | <2s | 端到端查询时间 |
| 检索延迟 | <200ms | 向量检索时间 |
| 生成延迟 | <1.5s | LLM 生成时间 |
| 内存占用 | <500MB | 10k 文档索引 |

### 优化策略

1. **批量处理**: 批量向量化和索引
2. **并发控制**: 使用 goroutine pool
3. **缓存**: 缓存常见查询的向量
4. **连接池**: 复用 HTTP 连接

---

## 🔧 配置管理

### 环境变量

```bash
# Embedder
DEEPWIKI_EMBEDDER_TYPE=openai
DEEPWIKI_EMBEDDER_MODEL=text-embedding-3-small

# Retriever
DEEPWIKI_RETRIEVER_TYPE=memory
DEEPWIKI_RETRIEVER_METRIC=cosine

# LLM
DEEPWIKI_LLM_PROVIDER=openai
DEEPWIKI_LLM_MODEL=gpt-4

# RAG
DEEPWIKI_RAG_TOP_K=5
DEEPWIKI_RAG_MIN_SCORE=0.5
DEEPWIKI_RAG_MAX_CONTEXT_TOKENS=4000
```

---

## 📦 交付物

### 代码文件

- [x] `internal/rag/engine.go` - RAG Engine 接口和实现
- [x] `internal/rag/query_processor.go` - 查询处理器
- [x] `internal/rag/context_builder.go` - 上下文构建器
- [x] `internal/rag/memory.go` - 对话记忆管理
- [x] `internal/rag/engine_test.go` - 单元测试
- [x] `internal/rag/integration_test.go` - 集成测试

### 配置文件

- [x] `configs/rag.yaml` - RAG 配置

### 文档

- [x] `examples/rag_example.go` - 使用示例
- [x] `docs/rag-architecture.md` - 架构文档

### 测试脚本

- [x] `scripts/test-rag-integration.sh` - 集成测试脚本

---

## 🚀 下一步计划

### Phase 7: API Endpoints

完成 RAG Engine 后，下一步实现：
1. REST API 端点 (`/api/search`, `/api/chat`)
2. WebSocket 端点 (`/ws/chat`)
3. 流式响应处理
4. API 文档

---

## 📝 注意事项

### 关键决策

1. **系统提示词**: 使用可配置的系统提示词，支持不同场景
2. **Token 管理**: 严格控制上下文 token，避免超出限制
3. **错误处理**: 提供详细的错误信息，便于调试
4. **流式响应**: 支持流式和非流式两种模式

### 潜在问题

1. **Token 超限**: 上下文过长导致 LLM 调用失败
   - 解决: 实现智能截断策略

2. **检索质量**: 检索结果不相关
   - 解决: 调整 min_score 阈值，实现重排序

3. **并发安全**: 多个请求同时访问
   - 解决: 使用 sync.RWMutex 保护共享状态

---

## ✅ 验收标准

- [ ] 所有单元测试通过（覆盖率 >85%）
- [ ] 集成测试通过（端到端流程）
- [ ] 性能测试达标（查询延迟 <2s）
- [ ] 流式响应正常工作
- [ ] 对话记忆功能正常
- [ ] 配置文件完整
- [ ] 示例代码可运行
- [ ] 文档完整清晰

---

**预计完成时间**: 2026-03-18
**负责人**: Phase 6 Implementation Team
