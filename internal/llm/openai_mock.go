//go:build mock

package llm

import (
	"context"
	"fmt"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// ProviderConfig OpenAI 提供商配置。
type ProviderConfig struct {
	APIKey       string // API 密钥
	BaseURL      string // 自定义 API 基础 URL（兼容 Ollama/OpenRouter）
	DefaultModel string // 默认模型名称
}

// OpenAIProvider OpenAI LLM 提供商 Mock 实现。
type OpenAIProvider struct {
	config ProviderConfig
}

// NewOpenAIProvider 创建 OpenAI Provider Mock 实例。
func NewOpenAIProvider(config ProviderConfig) (*OpenAIProvider, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("API key is required")
	}
	if config.DefaultModel == "" {
		config.DefaultModel = "gpt-4o-mini"
	}
	if config.BaseURL == "" {
		config.BaseURL = "https://api.openai.com/v1"
	}

	return &OpenAIProvider{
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

// Chat 实现非流式聊天完成（Mock 实现）。
func (p *OpenAIProvider) Chat(ctx context.Context, messages []models.ChatMessage, opts ...Option) (*models.ChatCompletionResponse, error) {
	options := ApplyOptions(opts...)

	// 检查上下文是否已取消
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// 构建模拟响应
	content := fmt.Sprintf("[Mock Response] Received %d messages. Model: %s, Temperature: %.1f",
		len(messages),
		options.Model,
		options.Temperature,
	)

	return &models.ChatCompletionResponse{
		ID:      "mock-chat-id",
		Created: time.Now().Unix(),
		Model:   options.Model,
		Choices: []models.ChatChoice{
			{
				Index: 0,
				Message: models.ChatMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: "stop",
			},
		},
		Usage: &models.ChatUsage{
			PromptTokens:     10,
			CompletionTokens: 20,
			TotalTokens:      30,
		},
	}, nil
}

// ChatStream 实现流式聊天（Mock 实现）。
func (p *OpenAIProvider) ChatStream(ctx context.Context, messages []models.ChatMessage, opts ...Option) (<-chan models.StreamChunk, error) {
	out := make(chan models.StreamChunk)
	options := ApplyOptions(opts...)

	go func() {
		defer close(out)

		// 发送初始消息
		chunk := models.StreamChunk{
			ID:      "mock-stream-id",
			Created: time.Now().Unix(),
			Model:   options.Model,
		}
		chunk.Choices = append(chunk.Choices, struct {
			Index int `json:"index"`
			Delta struct {
				Content string `json:"content,omitempty"`
				Role    string `json:"role,omitempty"`
			} `json:"delta"`
			FinishReason *string `json:"finish_reason"`
		}{
			Index: 0,
			Delta: struct {
				Content string `json:"content,omitempty"`
				Role    string `json:"role,omitempty"`
			}{
				Role: "assistant",
			},
		})
		out <- chunk

		// 模拟流式发送内容
		content := "This is a mock streaming response. "
		for i := 0; i < len(content); i += 5 {
			select {
			case <-ctx.Done():
				return
			default:
				end := min(i+5, len(content))

				streamChunk := models.StreamChunk{
					ID:      "mock-stream-id",
					Created: time.Now().Unix(),
					Model:   options.Model,
				}
				streamChunk.Choices = append(streamChunk.Choices, struct {
					Index int `json:"index"`
					Delta struct {
						Content string `json:"content,omitempty"`
						Role    string `json:"role,omitempty"`
					} `json:"delta"`
					FinishReason *string `json:"finish_reason"`
				}{
					Index: 0,
					Delta: struct {
						Content string `json:"content,omitempty"`
						Role    string `json:"role,omitempty"`
					}{
						Content: content[i:end],
					},
				})
				out <- streamChunk
			}
		}

		// 发送结束标记
		finishReason := "stop"
		finalChunk := models.StreamChunk{
			ID:      "mock-stream-id",
			Created: time.Now().Unix(),
			Model:   options.Model,
		}
		finalChunk.Choices = append(finalChunk.Choices, struct {
			Index int `json:"index"`
			Delta struct {
				Content string `json:"content,omitempty"`
				Role    string `json:"role,omitempty"`
			} `json:"delta"`
			FinishReason *string `json:"finish_reason"`
		}{
			Index: 0,
			Delta: struct {
				Content string `json:"content,omitempty"`
				Role    string `json:"role,omitempty"`
			}{},
			FinishReason: &finishReason,
		})
		out <- finalChunk
	}()

	return out, nil
}
