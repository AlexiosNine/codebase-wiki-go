# Phase 3: LLM Integration

**状态**: ⏳ 待开始
**预计时间**: 2-3 周
**依赖**: Phase 1 完成

## 目标

实现多 LLM 提供商集成，支持流式响应。

## 任务清单

### 3.1 核心接口

- [ ] `internal/llm/provider.go` - LLM 提供商接口定义
- [ ] `internal/llm/options.go` - 请求选项

### 3.2 提供商实现

- [ ] `internal/llm/openai.go` - OpenAI (使用 sashabaranov/go-openai)
- [ ] `internal/llm/google.go` - Google Gemini (使用 google/generative-ai-go)
- [ ] `internal/llm/ollama.go` - Ollama 本地模型
- [ ] `internal/llm/azure.go` - Azure OpenAI
- [ ] `internal/llm/bedrock.go` - AWS Bedrock
- [ ] `internal/llm/openrouter.go` - OpenRouter

### 3.3 流式响应

- [ ] 实现流式聊天完成
- [ ] 支持 Server-Sent Events (SSE)
- [ ] 支持 WebSocket 流式

## 核心接口

```go
type Provider interface {
    Chat(ctx context.Context, messages []Message, opts ...Option) (string, error)
    ChatStream(ctx context.Context, messages []Message, opts ...Option) (<-chan StreamChunk, error)
    Name() string
    Models() []string
}
```

## 依赖

```go
require (
    github.com/sashabaranov/go-openai v1.17.9
    github.com/google/generative-ai-go v0.15.0
    github.com/tmc/langchaingo v0.1.10
    github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.7.0
)
```

## 完成标准

1. 所有 6 个提供商可以正常调用
2. 流式响应工作正常
3. 配置化选择提供商
4. 错误处理完善