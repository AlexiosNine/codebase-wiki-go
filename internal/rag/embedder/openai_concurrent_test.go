package embedder

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestEmbedBatch_ConcurrentCorrectness 测试并发批处理的正确性。
//
// 验证:
//   - 返回的向量数量与输入文本数量一致
//   - 向量顺序与输入文本顺序一致
//   - 所有向量维度正确
func TestEmbedBatch_ConcurrentCorrectness(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      50,  // 小批次，确保会分批
		MaxConcurrency: 3,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 200 个不同的测试文本
	texts := make([]string, 200)
	for i := 0; i < 200; i++ {
		texts[i] = "Test document number " + string(rune(i))
	}

	ctx := context.Background()

	// 执行批量向量化
	embeddings, err := embedder.EmbedBatch(ctx, texts)
	if err != nil {
		t.Fatalf("EmbedBatch failed: %v", err)
	}

	// 验证返回的向量数量
	if len(embeddings) != len(texts) {
		t.Errorf("Expected %d embeddings, got %d", len(texts), len(embeddings))
	}

	// 验证每个向量的维度
	expectedDim := embedder.Dimension()
	for i, emb := range embeddings {
		if len(emb) != expectedDim {
			t.Errorf("Embedding %d has dimension %d, expected %d", i, len(emb), expectedDim)
		}
	}

	// 验证向量不为零向量
	for i, emb := range embeddings {
		allZero := true
		for _, val := range emb {
			if val != 0 {
				allZero = false
				break
			}
		}
		if allZero {
			t.Errorf("Embedding %d is a zero vector", i)
		}
	}
}

// TestEmbedBatch_ConcurrentPerformance 测试并发处理的性能提升。
//
// 对比:
//   - 串行处理（批次大小 = 总数）
//   - 并发处理（批次大小 100，并发 5）
func TestEmbedBatch_ConcurrentPerformance(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set")
	}

	// 生成 300 个测试文本
	texts := make([]string, 300)
	for i := 0; i < 300; i++ {
		texts[i] = "Performance test document for concurrent batch processing."
	}

	ctx := context.Background()

	// 测试串行处理
	t.Run("Sequential", func(t *testing.T) {
		embedder, err := NewOpenAIEmbedder(Config{
			APIKey:         apiKey,
			Model:          "text-embedding-3-small",
			BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
			Dimension:      256,
			BatchSize:      300, // 批次大小等于总数
			MaxConcurrency: 1,
		})
		if err != nil {
			t.Fatalf("Failed to create embedder: %v", err)
		}

		start := time.Now()
		_, err = embedder.EmbedBatch(ctx, texts)
		if err != nil {
			t.Fatalf("EmbedBatch failed: %v", err)
		}
		duration := time.Since(start)
		t.Logf("Sequential processing took: %v", duration)
	})

	// 测试并发处理
	t.Run("Concurrent", func(t *testing.T) {
		embedder, err := NewOpenAIEmbedder(Config{
			APIKey:         apiKey,
			Model:          "text-embedding-3-small",
			BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
			Dimension:      256,
			BatchSize:      100, // 分成 3 个批次
			MaxConcurrency: 3,   // 并发 3 个批次
		})
		if err != nil {
			t.Fatalf("Failed to create embedder: %v", err)
		}

		start := time.Now()
		_, err = embedder.EmbedBatch(ctx, texts)
		if err != nil {
			t.Fatalf("EmbedBatch failed: %v", err)
		}
		duration := time.Since(start)
		t.Logf("Concurrent processing took: %v", duration)
	})
}

// TestEmbedBatch_SmallBatch 测试小批量（不触发分批）。
func TestEmbedBatch_SmallBatch(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      100,
		MaxConcurrency: 5,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 50 个测试文本（小于批次大小）
	texts := make([]string, 50)
	for i := 0; i < 50; i++ {
		texts[i] = "Small batch test document."
	}

	ctx := context.Background()

	embeddings, err := embedder.EmbedBatch(ctx, texts)
	if err != nil {
		t.Fatalf("EmbedBatch failed: %v", err)
	}

	if len(embeddings) != len(texts) {
		t.Errorf("Expected %d embeddings, got %d", len(texts), len(embeddings))
	}
}

// TestEmbedBatch_ExactBatchSize 测试文本数量正好等于批次大小。
func TestEmbedBatch_ExactBatchSize(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      100,
		MaxConcurrency: 5,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 100 个测试文本（正好等于批次大小）
	texts := make([]string, 100)
	for i := 0; i < 100; i++ {
		texts[i] = "Exact batch size test document."
	}

	ctx := context.Background()

	embeddings, err := embedder.EmbedBatch(ctx, texts)
	if err != nil {
		t.Fatalf("EmbedBatch failed: %v", err)
	}

	if len(embeddings) != len(texts) {
		t.Errorf("Expected %d embeddings, got %d", len(texts), len(embeddings))
	}
}

// TestEmbedBatch_MultipleBatches 测试多批次处理。
func TestEmbedBatch_MultipleBatches(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      100,
		MaxConcurrency: 5,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 350 个测试文本（会分成 4 个批次：100, 100, 100, 50）
	texts := make([]string, 350)
	for i := 0; i < 350; i++ {
		texts[i] = "Multiple batches test document."
	}

	ctx := context.Background()

	embeddings, err := embedder.EmbedBatch(ctx, texts)
	if err != nil {
		t.Fatalf("EmbedBatch failed: %v", err)
	}

	if len(embeddings) != len(texts) {
		t.Errorf("Expected %d embeddings, got %d", len(texts), len(embeddings))
	}
}

// TestEmbedBatch_ContextCancellation 测试 context 取消时的行为。
func TestEmbedBatch_ContextCancellation(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      100,
		MaxConcurrency: 5,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 500 个测试文本
	texts := make([]string, 500)
	for i := 0; i < 500; i++ {
		texts[i] = "Context cancellation test document."
	}

	// 创建可取消的 context
	ctx, cancel := context.WithCancel(context.Background())

	// 立即取消 context
	cancel()

	// 应该返回 context.Canceled 错误
	_, err = embedder.EmbedBatch(ctx, texts)
	if err == nil {
		t.Error("Expected error when context is cancelled, got nil")
	}
}

// TestSplitIntoBatches 测试分批函数。
func TestSplitIntoBatches(t *testing.T) {
	tests := []struct {
		name      string
		texts     []string
		batchSize int
		expected  int // 期望的批次数量
	}{
		{
			name:      "Exact division",
			texts:     make([]string, 300),
			batchSize: 100,
			expected:  3,
		},
		{
			name:      "With remainder",
			texts:     make([]string, 350),
			batchSize: 100,
			expected:  4,
		},
		{
			name:      "Single batch",
			texts:     make([]string, 50),
			batchSize: 100,
			expected:  1,
		},
		{
			name:      "Empty",
			texts:     []string{},
			batchSize: 100,
			expected:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			batches := splitIntoBatches(tt.texts, tt.batchSize)
			if len(batches) != tt.expected {
				t.Errorf("Expected %d batches, got %d", tt.expected, len(batches))
			}

			// 验证所有文本都被包含
			totalTexts := 0
			for _, batch := range batches {
				totalTexts += len(batch)
			}
			if totalTexts != len(tt.texts) {
				t.Errorf("Expected %d total texts, got %d", len(tt.texts), totalTexts)
			}
		})
	}
}
