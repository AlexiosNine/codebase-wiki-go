# Phase 3 下一步详细计划

## 当前状态

**已完成 (Mock 实现)**:
- ✅ Provider 接口定义 (`internal/llm/provider.go`)
- ✅ Option 模式定义 (`internal/llm/options.go`)
- ✅ OpenAI Provider Mock 实现 (`internal/llm/openai.go`)
- ✅ Provider 工厂 (`internal/llm/factory.go`)
- ✅ YAML 配置文件 (`configs/llm.yaml`)
- ✅ 配置加载系统 (`internal/config/llm_config.go`)
- ✅ Chat Handler (`internal/api/handler/chat.go`)
- ✅ 路由注册 (`internal/api/router.go`)
- ✅ 9 个 Mock 单元测试通过

**待完成 (真实 API 集成)**:
- ⏳ 使用 sashabaranov/go-openai 替换 Mock 实现
- ⏳ 实际 API 集成测试
- ⏳ 其他 Provider 实现 (Google, Ollama 等)

---

## 下一步目标

将 Mock OpenAI Provider 替换为真实的 API 实现，并完成集成测试。

---

## 详细步骤

### 步骤 1: 添加真实 OpenAI 客户端依赖

**操作**:
```bash
go get github.com/sashabaranov/go-openai@v1.36.1
```

**说明**: 使用最新版本（v1.36.1 比 v1.17.9 更新）以获取完整功能支持。

---

### 步骤 2: 重构 `internal/llm/openai.go`

**当前 Mock 实现**:
```go
type OpenAIProvider struct {
    config ProviderConfig
}

func (p *OpenAIProvider) Chat(...) {
    // Mock 响应
}
```

**重构为真实实现**:
```go
import "github.com/sashabaranov/go-openai"

type OpenAIProvider struct {
    client *openai.Client
    config ProviderConfig
}

func NewOpenAIProvider(config ProviderConfig) (*OpenAIProvider, error) {
    clientConfig := openai.DefaultConfig(config.APIKey)
    if config.BaseURL != "" {
        clientConfig.BaseURL = config.BaseURL
    }

    return &OpenAIProvider{
        client: openai.NewClientWithConfig(clientConfig),
        config: config,
    }, nil
}

func (p *OpenAIProvider) Chat(ctx context.Context, messages []models.ChatMessage, opts ...Option) (*models.ChatCompletionResponse, error) {
    options := ApplyOptions(opts...)

    // 转换为 openai 格式
    openaiMessages := make([]openai.ChatCompletionMessage, len(messages))
    for i, msg := range messages {
        openaiMessages[i] = openai.ChatCompletionMessage{
            Role:    msg.Role,
            Content: msg.Content,
        }
    }

    req := openai.ChatCompletionRequest{
        Model:       p.getModel(options.Model),
        Messages:    openaiMessages,
        Temperature: float32(options.Temperature),
        MaxTokens:   options.MaxTokens,
    }

    resp, err := p.client.CreateChatCompletion(ctx, req)
    if err != nil {
        return nil, err
    }

    // 转换为内部格式
    return p.convertResponse(resp), nil
}
```

**文件变更**:
- 修改 `internal/llm/openai.go`
- 添加 `internal/llm/openai_real.go`（可选，分离 Mock 和真实实现）

---

### 步骤 3: 实现流式响应

**目标**: 实现真实的 SSE 流式响应

```go
func (p *OpenAIProvider) ChatStream(ctx context.Context, messages []models.ChatMessage, opts ...Option) (<-chan models.StreamChunk, error) {
    options := ApplyOptions(opts...)

    // 转换为 openai 格式
    openaiMessages := make([]openai.ChatCompletionMessage, len(messages))
    for i, msg := range messages {
        openaiMessages[i] = openai.ChatCompletionMessage{
            Role:    msg.Role,
            Content: msg.Content,
        }
    }

    req := openai.ChatCompletionRequest{
        Model:       p.getModel(options.Model),
        Messages:    openaiMessages,
        Temperature: float32(options.Temperature),
        MaxTokens:   options.MaxTokens,
        Stream:      true,
    }

    stream, err := p.client.CreateChatCompletionStream(ctx, req)
    if err != nil {
        return nil, err
    }

    out := make(chan models.StreamChunk)

    go func() {
        defer close(out)
        defer stream.Close()

        for {
            resp, err := stream.Recv()
            if err != nil {
                if err == io.EOF {
                    return
                }
                out <- models.StreamChunk{
                    Error: err.Error(),
                }
                return
            }

            chunk := p.convertStreamChunk(resp)
            out <- chunk
        }
    }()

    return out, nil
}
```

---

### 步骤 4: 添加响应转换函数

**需要实现的转换函数**:

```go
// convertResponse 将 openai.ChatCompletionResponse 转换为 models.ChatCompletionResponse
func (p *OpenAIProvider) convertResponse(resp *openai.ChatCompletionResponse) *models.ChatCompletionResponse {
    choices := make([]models.ChatChoice, len(resp.Choices))
    for i, choice := range resp.Choices {
        choices[i] = models.ChatChoice{
            Index: choice.Index,
            Message: models.ChatMessage{
                Role:    choice.Message.Role,
                Content: choice.Message.Content,
            },
            FinishReason: string(choice.FinishReason),
        }
    }

    return &models.ChatCompletionResponse{
        ID:      resp.ID,
        Created: resp.Created,
        Model:   resp.Model,
        Choices: choices,
        Usage: &models.ChatUsage{
            PromptTokens:     resp.Usage.PromptTokens,
            CompletionTokens: resp.Usage.CompletionTokens,
            TotalTokens:      resp.Usage.TotalTokens,
        },
    }
}

// convertStreamChunk 将 openai.ChatCompletionStreamResponse 转换为 models.StreamChunk
func (p *OpenAIProvider) convertStreamChunk(resp *openai.ChatCompletionStreamResponse) models.StreamChunk {
    chunk := models.StreamChunk{
        ID:      resp.ID,
        Created: resp.Created,
        Model:   resp.Model,
        Choices: make([]struct {
            Index int `json:"index"`
            Delta struct {
                Content string `json:"content,omitempty"`
                Role    string `json:"role,omitempty"`
            } `json:"delta"`
            FinishReason *string `json:"finish_reason"`
        }, len(resp.Choices))

    for i, choice := range resp.Choices {
        chunk.Choices[i].Index = choice.Index
        chunk.Choices[i].Delta.Content = choice.Delta.Content
        chunk.Choices[i].Delta.Role = choice.Delta.Role
        if choice.FinishReason != nil {
            finishReason := string(*choice.FinishReason)
            chunk.Choices[i].FinishReason = &finishReason
        }
    }

    return chunk
}

// getModel 获取模型名称
func (p *OpenAIProvider) getModel(requestedModel string) string {
    if requestedModel != "" {
        return requestedModel
    }
    return p.config.DefaultModel
}
```

---

### 步骤 5: 保留 Mock 用于测试

**建议**: 保留 Mock 实现用于单元测试，真实实现用于生产环境

**方案**:
1. 创建 `internal/llm/openai_mock.go` - Mock 实现（现有代码）
2. 创建 `internal/llm/openai_real.go` - 真实实现
3. 添加构建标签区分:

```go
//go:build mock

// Mock 版本

//go:build !mock

// 真实版本
```

或者使用依赖注入方式，在测试时传入 Mock。

---

### 步骤 6: 集成测试计划

**前置条件**:
```bash
export OPENAI_API_KEY=sk-xxx
```

**测试脚本**:

```bash
#!/bin/bash

# 启动服务
go run ./cmd/server &
SERVER_PID=$!
sleep 2

# 测试 1: 非流式聊天
echo "=== 测试 1: 非流式聊天 ==="
curl -X POST http://localhost:8001/chat/completions \
  -H "Content-Type: application/json" \
  -H "X-Provider-Type: openai" \
  -d '{
    "messages": [{"role": "user", "content": "Hello, who are you?"}]
  }'
echo ""

# 测试 2: 流式聊天
echo "=== 测试 2: 流式聊天 ==="
curl -X POST http://localhost:8001/chat/completions/stream \
  -H "Content-Type: application/json" \
  -H "X-Provider-Type: openai" \
  -d '{
    "messages": [{"role": "user", "content": "Tell me a short story"}]
  }'
echo ""

# 测试 3: 获取配置
echo "=== 测试 3: 获取配置 ==="
curl -X GET http://localhost:8001/models/config
echo ""

# 清理
kill $SERVER_PID
```

**预期输出**:
1. 非流式：返回完整的 JSON 响应，包含 `choices`, `usage`
2. 流式：返回 SSE 格式数据，每行 `data: {...}`
3. 配置：返回提供商列表和模型信息

---

### 步骤 7: 错误处理

**需要处理的错误场景**:

| 错误类型 | HTTP 状态码 | 响应 |
|----------|-------------|------|
| API Key 无效 | 401 | `{"error": "invalid API key"}` |
| 模型不存在 | 400 | `{"error": "model not found"}` |
| 请求超时 | 408 | `{"error": "request timeout"}` |
| 速率限制 | 429 | `{"error": "rate limit exceeded"}` |
| 服务器错误 | 500 | `{"error": "internal error"}` |

**实现**:
```go
func (p *OpenAIProvider) Chat(...) (...) {
    resp, err := p.client.CreateChatCompletion(ctx, req)
    if err != nil {
        // 判断错误类型
        var apiErr *openai.APIError
        if errors.As(err, &apiErr) {
            switch apiErr.HTTPStatusCode {
            case 401:
                return nil, fmt.Errorf("invalid API key")
            case 429:
                return nil, fmt.Errorf("rate limit exceeded")
            default:
                return nil, err
            }
        }
        return nil, err
    }
    return p.convertResponse(resp), nil
}
```

---

## 文件清单

| 文件 | 状态 | 操作 |
|------|------|------|
| `internal/llm/provider.go` | ✅ | 无需修改 |
| `internal/llm/options.go` | ✅ | 无需修改 |
| `internal/llm/openai.go` | ⏳ | 重构为真实实现 |
| `internal/llm/openai_real.go` | ⏳ | 新建（可选） |
| `internal/llm/openai_mock.go` | ⏳ | 新建（保留 Mock） |
| `internal/llm/factory.go` | ✅ | 无需修改 |
| `internal/llm/openai_test.go` | ✅ | 保留 Mock 测试 |
| `internal/llm/openai_integration_test.go` | ⏳ | 新建集成测试 |
| `configs/llm.yaml` | ✅ | 无需修改 |
| `internal/config/llm_config.go` | ✅ | 无需修改 |
| `internal/api/handler/chat.go` | ✅ | 无需修改 |

---

## 实现顺序

```
1. 添加依赖 (go get)
        ↓
2. 重构 openai.go (真实实现)
        ↓
3. 实现流式响应
        ↓
4. 添加转换函数
        ↓
5. 保留 Mock (可选)
        ↓
6. 编写集成测试
        ↓
7. 执行集成测试
        ↓
8. 修复问题
```

---

## 成功标准

- [ ] `go build ./...` 编译通过
- [ ] Mock 单元测试通过 (`go test ./internal/llm/... -v`)
- [ ] 实际 OpenAI API 调用成功
- [ ] 流式 SSE 响应正常
- [ ] 错误处理正确
- [ ] 配置正确加载

---

## 风险和问题

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| API Key 费用 | 高 | 使用 gpt-4o-mini 等低成本模型 |
| 网络延迟 | 中 | 设置合理的超时时间 |
| 速率限制 | 中 | 实现重试机制 |
| API 版本变更 | 低 | 锁定 go-openai 版本 |

---

## 时间估算

| 步骤 | 预估时间 |
|------|----------|
| 添加依赖 | 5 分钟 |
| 重构真实实现 | 2 小时 |
| 流式响应 | 1 小时 |
| 转换函数 | 30 分钟 |
| 集成测试 | 1 小时 |
| 调试修复 | 2 小时 |
| **总计** | **~6.5 小时** |

---

## 下一步决策

**问题**: 是否需要保留 Mock 实现？

**选项 A**: 保留 Mock（推荐）
- 优点：单元测试快速、无需 API Key
- 缺点：代码量增加

**选项 B**: 完全替换
- 优点：代码简洁
- 缺点：测试需要 API Key，可能失败

**建议**: 选择选项 A，使用构建标签或依赖注入区分 Mock 和真实实现。

---

## 参考资源

- [sashabaranov/go-openai](https://github.com/sashabaranov/go-openai)
- [OpenAI API 文档](https://platform.openai.com/docs/api-reference)
- [Chat Completion API](https://platform.openai.com/docs/guides/text-generation/chat-completions-api)
- [Streaming API](https://platform.openai.com/docs/guides/text-generation/streaming-responses)
