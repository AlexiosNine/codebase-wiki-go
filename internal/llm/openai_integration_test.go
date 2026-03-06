//go:build integration

package llm

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// TestOpenAIProvider_Chat_Integration 测试真实的 OpenAI API 调用
func TestOpenAIProvider_Chat_Integration(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	provider, err := NewOpenAIProvider(ProviderConfig{
		APIKey:       apiKey,
		BaseURL:      "",
		DefaultModel: "gpt-4o-mini",
	})
	if err != nil {
		t.Fatalf("Failed to create provider: %v", err)
	}

	messages := []models.ChatMessage{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Say hello in one sentence."},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := provider.Chat(ctx, messages)
	if err != nil {
		t.Fatalf("Chat() error = %v", err)
	}

	if resp == nil {
		t.Fatal("Chat() returned nil response")
	}

	if len(resp.Choices) == 0 {
		t.Fatal("Chat() returned no choices")
	}

	if resp.Choices[0].Message.Content == "" {
		t.Error("Chat() returned empty content")
	}

	t.Logf("Response: %s", resp.Choices[0].Message.Content)
}

// TestOpenAIProvider_ChatStream_Integration 测试真实的 OpenAI 流式 API
func TestOpenAIProvider_ChatStream_Integration(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	provider, err := NewOpenAIProvider(ProviderConfig{
		APIKey:       apiKey,
		BaseURL:      "",
		DefaultModel: "gpt-4o-mini",
	})
	if err != nil {
		t.Fatalf("Failed to create provider: %v", err)
	}

	messages := []models.ChatMessage{
		{Role: "user", Content: "Count from 1 to 5."},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stream, err := provider.ChatStream(ctx, messages)
	if err != nil {
		t.Fatalf("ChatStream() error = %v", err)
	}

	var chunks []models.StreamChunk
	for chunk := range stream {
		chunks = append(chunks, chunk)
	}

	if len(chunks) == 0 {
		t.Fatal("ChatStream() returned no chunks")
	}

	// 验证至少有一个 chunk 包含内容
	hasContent := false
	for _, chunk := range chunks {
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				hasContent = true
				break
			}
		}
	}

	if !hasContent {
		t.Error("ChatStream() returned no content")
	}

	t.Logf("Received %d chunks", len(chunks))
}

// TestOpenAIProvider_InvalidAPIKey 测试无效 API Key 的错误处理
func TestOpenAIProvider_InvalidAPIKey(t *testing.T) {
	provider, err := NewOpenAIProvider(ProviderConfig{
		APIKey:       "sk-invalid-key",
		DefaultModel: "gpt-4o-mini",
	})
	if err != nil {
		t.Fatalf("Failed to create provider: %v", err)
	}

	messages := []models.ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	_, err = provider.Chat(ctx, messages)
	if err == nil {
		t.Error("Chat() should return error with invalid API key")
	}

	t.Logf("Expected error: %v", err)
}
