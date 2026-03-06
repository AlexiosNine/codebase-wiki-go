// Package llm 提供 LLM 提供商抽象层。
//
// 该包定义了统一的 Provider 接口，支持多种 LLM 提供商（OpenAI、Google、Ollama 等）。
// 通过接口抽象，上层业务逻辑可以无缝切换不同的 LLM 提供商。
package llm

import (
	"context"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Options 定义 Chat 请求的配置选项。
type Options struct {
	Temperature float32 // 温度，控制随机性 (0-2)
	MaxTokens   int     // 最大生成 Token 数
	TopP        float32 // 核采样参数 (0-1)
	Model       string  // 模型名称
	Stream      bool    // 是否流式响应
}

// Option 是配置 Options 的函数选项类型。
//
// 使用函数选项模式 (Functional Options Pattern) 提供灵活的配置方式。
type Option func(*Options)

// Provider 是 LLM 提供商的统一接口。
//
// 所有 LLM 提供商（OpenAI、Google、Ollama 等）都必须实现此接口。
// 接口方法接收 context.Context 而非 *gin.Context，符合业务层规范。
type Provider interface {
	// Name 返回提供商名称
	Name() string

	// Models 返回支持的模型列表
	Models() []string

	// Chat 实现非流式聊天完成
	Chat(ctx context.Context, messages []models.ChatMessage, opts ...Option) (*models.ChatCompletionResponse, error)

	// ChatStream 实现流式聊天
	// 返回一个 channel，调用者从 channel 读取 StreamChunk
	ChatStream(ctx context.Context, messages []models.ChatMessage, opts ...Option) (<-chan models.StreamChunk, error)
}
