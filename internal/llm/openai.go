package llm

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/sashabaranov/go-openai"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// ProviderConfig OpenAI 提供商配置。
type ProviderConfig struct {
	APIKey       string // API 密钥
	BaseURL      string // 自定义 API 基础 URL（兼容 Ollama/OpenRouter）
	DefaultModel string // 默认模型名称
}

// OpenAIProvider OpenAI LLM 提供商实现。
type OpenAIProvider struct {
	client *openai.Client
	config ProviderConfig
}

// NewOpenAIProvider 创建 OpenAI Provider 实例。
//
// 参数:
//   - config: OpenAI 提供商配置
//
// 返回：
//   - *OpenAIProvider: OpenAI Provider 实例
//   - error: 配置错误时返回
func NewOpenAIProvider(config ProviderConfig) (*OpenAIProvider, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("API key is required")
	}
	if config.DefaultModel == "" {
		config.DefaultModel = "gpt-4o-mini"
	}
	if config.BaseURL == "" {
		config.BaseURL = openai.DefaultConfig(config.APIKey).BaseURL
	}

	// 创建 OpenAI 客户端配置
	clientConfig := openai.DefaultConfig(config.APIKey)
	if config.BaseURL != "" && config.BaseURL != openai.DefaultConfig("").BaseURL {
		clientConfig.BaseURL = config.BaseURL
	}

	return &OpenAIProvider{
		client: openai.NewClientWithConfig(clientConfig),
		config: config,
	}, nil
}

// Name 返回提供商名称。
func (p *OpenAIProvider) Name() string {
	return "openai"
}

// Models 返回支持的模型列表。
func (p *OpenAIProvider) Models() []string {
	return []string{
		"gpt-4o-mini",
		"gpt-4o",
		"gpt-4-turbo",
		"gpt-3.5-turbo",
	}
}

// Chat 实现非流式聊天完成。
//
// 参数:
//   - ctx: 请求上下文
//   - messages: 对话消息列表
//   - opts: 配置选项
//
// 返回：
//   - *models.ChatCompletionResponse: 聊天响应
//   - error: 请求错误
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
		return nil, p.handleError(err)
	}

	return p.convertResponse(resp), nil
}

// ChatStream 实现流式聊天。
//
// 参数:
//   - ctx: 请求上下文
//   - messages: 对话消息列表
//   - opts: 配置选项
//
// 返回：
//   - <-chan models.StreamChunk: 流式数据块 channel
//   - error: 请求错误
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
		return nil, p.handleError(err)
	}

	out := make(chan models.StreamChunk)

	go func() {
		defer close(out)
		defer stream.Close()

		for {
			resp, err := stream.Recv()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				// 错误时直接关闭 channel，调用方可以通过 ctx 感知错误
				return
			}

			chunk := p.convertStreamChunk(&resp)
			out <- chunk
		}
	}()

	return out, nil
}

// convertResponse 将 openai.ChatCompletionResponse 转换为 models.ChatCompletionResponse。
func (p *OpenAIProvider) convertResponse(resp openai.ChatCompletionResponse) *models.ChatCompletionResponse {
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

	var usage *models.ChatUsage
	if resp.Usage.PromptTokens > 0 || resp.Usage.CompletionTokens > 0 {
		usage = &models.ChatUsage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		}
	}

	return &models.ChatCompletionResponse{
		ID:      resp.ID,
		Created: resp.Created,
		Model:   resp.Model,
		Choices: choices,
		Usage:   usage,
	}
}

// convertStreamChunk 将 openai.ChatCompletionStreamResponse 转换为 models.StreamChunk。
func (p *OpenAIProvider) convertStreamChunk(resp *openai.ChatCompletionStreamResponse) models.StreamChunk {
	chunk := models.StreamChunk{
		ID:      resp.ID,
		Created: resp.Created,
		Model:   resp.Model,
	}

	for _, choice := range resp.Choices {
		var finishReason *string
		if choice.FinishReason != "" {
			fr := string(choice.FinishReason)
			finishReason = &fr
		}

		chunk.Choices = append(chunk.Choices, struct {
			Index int `json:"index"`
			Delta struct {
				Content string `json:"content,omitempty"`
				Role    string `json:"role,omitempty"`
			} `json:"delta"`
			FinishReason *string `json:"finish_reason"`
		}{
			Index: choice.Index,
			Delta: struct {
				Content string `json:"content,omitempty"`
				Role    string `json:"role,omitempty"`
			}{
				Content: choice.Delta.Content,
				Role:    choice.Delta.Role,
			},
			FinishReason: finishReason,
		})
	}

	return chunk
}

// getModel 获取模型名称。
func (p *OpenAIProvider) getModel(requestedModel string) string {
	if requestedModel != "" {
		return requestedModel
	}
	return p.config.DefaultModel
}

// handleError 处理 OpenAI API 错误。
func (p *OpenAIProvider) handleError(err error) error {
	var apiErr *openai.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.HTTPStatusCode {
		case 401:
			return fmt.Errorf("invalid API key: %w", err)
		case 429:
			return fmt.Errorf("rate limit exceeded: %w", err)
		case 500, 502, 503:
			return fmt.Errorf("OpenAI server error: %w", err)
		default:
			return fmt.Errorf("OpenAI API error (%d): %w", apiErr.HTTPStatusCode, err)
		}
	}
	return err
}
