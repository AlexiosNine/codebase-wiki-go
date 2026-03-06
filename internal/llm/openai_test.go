//go:build !integration

package llm

import (
	"testing"

	"github.com/sashabaranov/go-openai"
)

func TestNewOpenAIProvider(t *testing.T) {
	tests := []struct {
		name    string
		config  ProviderConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: ProviderConfig{
				APIKey:       "sk-test-key",
				BaseURL:      "https://api.openai.com/v1",
				DefaultModel: "gpt-4o-mini",
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			config: ProviderConfig{
				APIKey:       "",
				DefaultModel: "gpt-4o-mini",
			},
			wantErr: true,
		},
		{
			name: "empty default model",
			config: ProviderConfig{
				APIKey: "sk-test-key",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewOpenAIProvider(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewOpenAIProvider() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && provider == nil {
				t.Error("NewOpenAIProvider() returned nil provider")
			}
			// 验证客户端已初始化
			if tt.wantErr == false && provider.client == nil {
				t.Error("OpenAI client should be initialized")
			}
		})
	}
}

func TestOpenAIProvider_Name(t *testing.T) {
	provider, _ := NewOpenAIProvider(ProviderConfig{
		APIKey: "sk-test-key",
	})

	name := provider.Name()
	if name != "openai" {
		t.Errorf("Name() = %s, want 'openai'", name)
	}
}

func TestOpenAIProvider_Models(t *testing.T) {
	provider, _ := NewOpenAIProvider(ProviderConfig{
		APIKey: "sk-test-key",
	})

	models := provider.Models()
	expectedModels := []string{
		"gpt-4o-mini",
		"gpt-4o",
		"gpt-4-turbo",
		"gpt-3.5-turbo",
	}

	if len(models) != len(expectedModels) {
		t.Errorf("Models() returned %d models, want %d", len(models), len(expectedModels))
	}
}

func TestApplyOptions(t *testing.T) {
	opts := ApplyOptions(
		WithTemperature(0.9),
		WithMaxTokens(4096),
		WithTopP(0.8),
		WithModel("gpt-4o"),
		WithStream(true),
	)

	if opts.Temperature != 0.9 {
		t.Errorf("Temperature = %f, want 0.9", opts.Temperature)
	}
	if opts.MaxTokens != 4096 {
		t.Errorf("MaxTokens = %d, want 4096", opts.MaxTokens)
	}
	if opts.TopP != 0.8 {
		t.Errorf("TopP = %f, want 0.8", opts.TopP)
	}
	if opts.Model != "gpt-4o" {
		t.Errorf("Model = %s, want 'gpt-4o'", opts.Model)
	}
	if opts.Stream != true {
		t.Errorf("Stream = %v, want true", opts.Stream)
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()

	if opts.Temperature != 0.7 {
		t.Errorf("Temperature = %f, want 0.7", opts.Temperature)
	}
	if opts.MaxTokens != 2048 {
		t.Errorf("MaxTokens = %d, want 2048", opts.MaxTokens)
	}
	if opts.TopP != 1.0 {
		t.Errorf("TopP = %f, want 1.0", opts.TopP)
	}
	if opts.Stream != false {
		t.Errorf("Stream = %v, want false", opts.Stream)
	}
}

// TestGetModel 测试 getModel 方法
func TestGetModel(t *testing.T) {
	provider, _ := NewOpenAIProvider(ProviderConfig{
		APIKey:       "sk-test-key",
		DefaultModel: "gpt-4o-mini",
	})

	// 测试使用默认模型
	model := provider.getModel("")
	if model != "gpt-4o-mini" {
		t.Errorf("getModel('') = %s, want 'gpt-4o-mini'", model)
	}

	// 测试使用自定义模型
	model = provider.getModel("gpt-4o")
	if model != "gpt-4o" {
		t.Errorf("getModel('gpt-4o') = %s, want 'gpt-4o'", model)
	}
}

// TestConvertResponse 测试响应转换函数
func TestConvertResponse(t *testing.T) {
	provider, _ := NewOpenAIProvider(ProviderConfig{
		APIKey: "sk-test-key",
	})

	// 创建模拟的 openai 响应
	openaiResp := openai.ChatCompletionResponse{
		ID:      "test-id",
		Created: 1234567890,
		Model:   "gpt-4o",
		Choices: []openai.ChatCompletionChoice{
			{
				Index: 0,
				Message: openai.ChatCompletionMessage{
					Role:    "assistant",
					Content: "Hello, world!",
				},
				FinishReason: "stop",
			},
		},
		Usage: openai.Usage{
			PromptTokens:     10,
			CompletionTokens: 20,
			TotalTokens:      30,
		},
	}

	resp := provider.convertResponse(openaiResp)

	if resp.ID != "test-id" {
		t.Errorf("convertResponse() ID = %s, want 'test-id'", resp.ID)
	}
	if resp.Model != "gpt-4o" {
		t.Errorf("convertResponse() Model = %s, want 'gpt-4o'", resp.Model)
	}
	if len(resp.Choices) != 1 {
		t.Errorf("convertResponse() Choices = %d, want 1", len(resp.Choices))
	}
	if resp.Choices[0].Message.Role != "assistant" {
		t.Errorf("convertResponse() Role = %s, want 'assistant'", resp.Choices[0].Message.Role)
	}
	if resp.Choices[0].Message.Content != "Hello, world!" {
		t.Errorf("convertResponse() Content = %s, want 'Hello, world!'", resp.Choices[0].Message.Content)
	}
	if resp.Usage == nil {
		t.Error("convertResponse() Usage should not be nil")
	}
	if resp.Usage.TotalTokens != 30 {
		t.Errorf("convertResponse() TotalTokens = %d, want 30", resp.Usage.TotalTokens)
	}
}
