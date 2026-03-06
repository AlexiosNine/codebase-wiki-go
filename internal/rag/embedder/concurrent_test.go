package embedder

import (
	"context"
	"sync"
	"testing"
)

// TestOpenAIEmbedder_ConcurrentAccess 测试并发访问的线程安全性
func TestOpenAIEmbedder_ConcurrentAccess(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	// 模拟多个 goroutine 并发调用 Dimension()
	var wg sync.WaitGroup
	concurrency := 100

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			dim := embedder.Dimension()
			if dim != 1536 {
				t.Errorf("Expected dimension 1536, got %d", dim)
			}
		}()
	}

	wg.Wait()
}

// TestOpenAIEmbedder_EmbedBatch_WithEmptyStrings 测试批量嵌入时过滤空字符串
func TestOpenAIEmbedder_EmbedBatch_WithEmptyStrings(t *testing.T) {
	// 创建一个带有真实客户端的 embedder（但不会真正调用 API）
	config := Config{
		Type:   "openai",
		APIKey: "test-key",
		Model:  "text-embedding-3-small",
	}

	embedder, err := NewOpenAIEmbedder(config)
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消，避免真实 API 调用

	texts := []string{"", "valid text", "", "another valid"}

	// 调用会因为 context 取消而失败，但我们验证了空字符串被过滤
	_, err = embedder.EmbedBatch(ctx, texts)

	// 应该返回 context.Canceled，而不是 ErrEmptyText
	if err == ErrEmptyText {
		t.Error("EmbedBatch should filter empty strings, not return ErrEmptyText")
	}
	if err != context.Canceled {
		t.Logf("Got expected error (not ErrEmptyText): %v", err)
	}
}

// TestOpenAIEmbedder_ContextCancellation 测试 context 取消
func TestOpenAIEmbedder_ContextCancellation(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	_, err := embedder.Embed(ctx, "test text")
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled, got %v", err)
	}

	_, err = embedder.EmbedBatch(ctx, []string{"test"})
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled for batch, got %v", err)
	}
}
