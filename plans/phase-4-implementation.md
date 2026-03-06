# Phase 4: Embedding System 实现计划

## 概述

实现多提供商的文本向量化系统，支持 OpenAI、Google、Ollama、Bedrock 四种 Embedding 提供商。

**状态**: 🚧 进行中
**开始时间**: 2026-03-06

---

## 实现步骤

### 步骤 1: 定义核心接口 ✅

**文件**: `internal/rag/embedder/embedder.go`

```go
type Embedder interface {
    // Embed 对单个文本进行向量化
    Embed(ctx context.Context, text string) ([]float32, error)

    // EmbedBatch 批量向量化多个文本
    EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)

    // Dimension 返回向量维度
    Dimension() int

    // Type 返回 embedder 类型
    Type() string

    // Model 返回使用的模型名称
    Model() string
}

type Config struct {
    Type      string  // openai, google, ollama, bedrock
    Model     string  // 模型名称
    APIKey    string  // API 密钥
    BaseURL   string  // 自定义端点（可选）
    Dimension int     // 向量维度
}
```

### 步骤 2: 实现 OpenAI Embedder

**文件**: `internal/rag/embedder/openai.go`

- 使用 `github.com/sashabaranov/go-openai` 客户端
- 支持模型: `text-embedding-3-small`, `text-embedding-3-large`, `text-embedding-ada-002`
- 支持批量处理（最多 2048 个文本）
- 实现 token 截断（最大 8191 tokens）

### 步骤 3: 实现 Google Embedder

**文件**: `internal/rag/embedder/google.go`

- 使用 `github.com/google/generative-ai-go/genai` 客户端
- 支持模型: `text-embedding-004`, `embedding-001`
- 批量处理支持
- 维度: 768

### 步骤 4: 实现 Ollama Embedder

**文件**: `internal/rag/embedder/ollama.go`

- HTTP 客户端调用本地 Ollama API
- 默认端点: `http://localhost:11434`
- 支持模型: `nomic-embed-text`, `mxbai-embed-large`
- 维度可配置

### 步骤 5: 实现 Bedrock Embedder

**文件**: `internal/rag/embedder/bedrock.go`

- 使用 AWS SDK v2
- 支持模型: `amazon.titan-embed-text-v1`, `amazon.titan-embed-text-v2:0`
- 维度: 1024 (v1), 1536 (v2)

### 步骤 6: 实现 Token 计数工具

**文件**: `pkg/tokenizer/tiktoken.go`

- 使用 `github.com/pkoukk/tiktoken-go`
- 支持 cl100k_base 编码（OpenAI）
- 提供 `CountTokens(text string) int` 函数
- 提供 `TruncateToTokens(text string, maxTokens int) string` 函数

### 步骤 7: 实现 Factory 模式

**文件**: `internal/rag/embedder/factory.go`

```go
func NewEmbedder(config Config) (Embedder, error)
func SupportedTypes() []string
```

### 步骤 8: 添加配置文件

**文件**: `configs/embedder.yaml`

```yaml
embedders:
  openai:
    model: text-embedding-3-small
    api_key: ${OPENAI_API_KEY}
    dimension: 1536

  google:
    model: text-embedding-004
    api_key: ${GOOGLE_API_KEY}
    dimension: 768

  ollama:
    model: nomic-embed-text
    base_url: http://localhost:11434
    dimension: 768

  bedrock:
    model: amazon.titan-embed-text-v2:0
    region: us-east-1
    dimension: 1536

default: openai
```

### 步骤 9: 编写单元测试

**文件**: `internal/rag/embedder/*_test.go`

- 测试单个文本嵌入
- 测试批量嵌入
- 测试维度正确性
- 测试错误处理
- 测试 context 取消

### 步骤 10: 编写集成测试

**文件**: `internal/rag/embedder/integration_test.go`

- 使用真实 API 测试（需要 API Key）
- 验证向量维度
- 验证批量处理
- 性能测试

---

## 依赖包

```bash
go get github.com/sashabaranov/go-openai
go get github.com/google/generative-ai-go
go get github.com/pkoukk/tiktoken-go
go get github.com/aws/aws-sdk-go-v2/service/bedrockruntime
```

---

## 测试策略

1. **单元测试**: Mock HTTP 响应，测试逻辑正确性
2. **集成测试**: 使用真实 API，验证实际功能
3. **性能测试**: 批量处理性能，token 计数性能

---

## 完成标准

- [ ] 所有 4 个 embedder 实现完成
- [ ] 单元测试覆盖率 > 80%
- [ ] 集成测试通过（至少 OpenAI）
- [ ] Token 计数准确
- [ ] 批量处理正常工作
- [ ] 配置文件加载正确
- [ ] Factory 模式工作正常

---

## 参考资料

- OpenAI Embeddings API: https://platform.openai.com/docs/guides/embeddings
- Google AI Embeddings: https://ai.google.dev/gemini-api/docs/embeddings
- Ollama Embeddings: https://github.com/ollama/ollama/blob/main/docs/api.md#generate-embeddings
- AWS Bedrock Titan: https://docs.aws.amazon.com/bedrock/latest/userguide/titan-embedding-models.html
