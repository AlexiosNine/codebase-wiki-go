package testutil

import (
	"context"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// MockLLMProvider Mock LLM Provider for testing
type MockLLMProvider struct {
	ChatFunc       func(ctx context.Context, messages []models.ChatMessage, opts ...interface{}) (*models.ChatCompletionResponse, error)
	ChatStreamFunc func(ctx context.Context, messages []models.ChatMessage, opts ...interface{}) (<-chan models.StreamChunk, error)
	NameFunc       func() string
	ModelsFunc     func() []string
}

func (m *MockLLMProvider) Name() string {
	if m.NameFunc != nil {
		return m.NameFunc()
	}
	return "mock"
}

func (m *MockLLMProvider) Models() []string {
	if m.ModelsFunc != nil {
		return m.ModelsFunc()
	}
	return []string{"mock-model"}
}

func (m *MockLLMProvider) Chat(ctx context.Context, messages []models.ChatMessage, opts ...interface{}) (*models.ChatCompletionResponse, error) {
	if m.ChatFunc != nil {
		return m.ChatFunc(ctx, messages, opts...)
	}
	return &models.ChatCompletionResponse{
		ID:      "mock-id",
		Created: time.Now().Unix(),
		Model:   "mock-model",
		Choices: []models.ChatChoice{
			{
				Index:        0,
				Message:      models.ChatMessage{Role: "assistant", Content: "Mock response"},
				FinishReason: "stop",
			},
		},
	}, nil
}

func (m *MockLLMProvider) ChatStream(ctx context.Context, messages []models.ChatMessage, opts ...interface{}) (<-chan models.StreamChunk, error) {
	if m.ChatStreamFunc != nil {
		return m.ChatStreamFunc(ctx, messages, opts...)
	}
	ch := make(chan models.StreamChunk, 2)
	go func() {
		defer close(ch)
		ch <- models.StreamChunk{
			ID:      "mock-id",
			Created: time.Now().Unix(),
			Model:   "mock-model",
			Choices: []struct {
				Index int `json:"index"`
				Delta struct {
					Content string `json:"content,omitempty"`
					Role    string `json:"role,omitempty"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			}{
				{Index: 0, Delta: struct {
					Content string `json:"content,omitempty"`
					Role    string `json:"role,omitempty"`
				}{Content: "Mock stream"}},
			},
		}
	}()
	return ch, nil
}
