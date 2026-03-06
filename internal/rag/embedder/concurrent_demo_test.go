package embedder

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

// TestConcurrentBatchProcessing_Demo 演示并发批处理的工作原理。
//
// 这个测试展示了:
//   1. 如何配置批次大小和并发数
//   2. 分批逻辑如何工作
//   3. 并发处理的性能优势
func TestConcurrentBatchProcessing_Demo(t *testing.T) {
	t.Log("=== Concurrent Batch Processing Demo ===")
	t.Log("")

	// 演示 1: 分批逻辑
	t.Run("Batching Logic", func(t *testing.T) {
		texts := make([]string, 350)
		for i := 0; i < 350; i++ {
			texts[i] = fmt.Sprintf("Document %d", i)
		}

		batchSize := 100
		batches := splitIntoBatches(texts, batchSize)

		t.Logf("Total texts: %d", len(texts))
		t.Logf("Batch size: %d", batchSize)
		t.Logf("Number of batches: %d", len(batches))
		t.Log("")

		for i, batch := range batches {
			t.Logf("Batch %d: %d texts", i+1, len(batch))
		}

		// 验证
		if len(batches) != 4 {
			t.Errorf("Expected 4 batches, got %d", len(batches))
		}
		if len(batches[0]) != 100 || len(batches[1]) != 100 || len(batches[2]) != 100 || len(batches[3]) != 50 {
			t.Error("Batch sizes are incorrect")
		}
	})

	// 演示 2: 配置参数
	t.Run("Configuration", func(t *testing.T) {
		t.Log("")
		t.Log("Configuration options:")
		t.Log("  - BatchSize: Number of texts per batch (default: 100)")
		t.Log("  - MaxConcurrency: Maximum concurrent API calls (default: 5)")
		t.Log("")
		t.Log("Example configurations:")
		t.Log("")

		configs := []struct {
			name           string
			batchSize      int
			maxConcurrency int
			totalTexts     int
		}{
			{"Small project", 100, 3, 200},
			{"Medium project", 100, 5, 500},
			{"Large project", 100, 5, 1000},
		}

		for _, cfg := range configs {
			batches := (cfg.totalTexts + cfg.batchSize - 1) / cfg.batchSize
			rounds := (batches + cfg.maxConcurrency - 1) / cfg.maxConcurrency
			t.Logf("%s:", cfg.name)
			t.Logf("  Total texts: %d", cfg.totalTexts)
			t.Logf("  Batch size: %d", cfg.batchSize)
			t.Logf("  Max concurrency: %d", cfg.maxConcurrency)
			t.Logf("  Number of batches: %d", batches)
			t.Logf("  Concurrent rounds: %d", rounds)
			t.Log("")
		}
	})

	// 演示 3: 性能预期
	t.Run("Performance Expectations", func(t *testing.T) {
		t.Log("")
		t.Log("Performance comparison (estimated):")
		t.Log("")

		scenarios := []struct {
			name           string
			texts          int
			batchSize      int
			maxConcurrency int
			apiTime        time.Duration
		}{
			{"Sequential (500 texts)", 500, 500, 1, 40 * time.Second},
			{"Concurrent (500 texts)", 500, 100, 5, 12 * time.Second},
			{"Sequential (1000 texts)", 1000, 1000, 1, 80 * time.Second},
			{"Concurrent (1000 texts)", 1000, 100, 5, 20 * time.Second},
		}

		for _, s := range scenarios {
			batches := (s.texts + s.batchSize - 1) / s.batchSize
			t.Logf("%s:", s.name)
			t.Logf("  Batches: %d", batches)
			t.Logf("  Estimated time: %v", s.apiTime)
			t.Log("")
		}

		t.Log("Expected speedup: 3-4x for large batches")
	})
}

// TestConcurrentBatchProcessing_RealAPI 使用真实 API 测试并发批处理。
//
// 需要设置环境变量:
//   - EMBEDDING_API_KEY
//   - EMBEDDING_BASE_URL (可选)
func TestConcurrentBatchProcessing_RealAPI(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set, skipping real API test")
	}

	t.Log("=== Real API Concurrent Batch Processing Test ===")
	t.Log("")

	// 生成 300 个测试文本
	texts := make([]string, 300)
	for i := 0; i < 300; i++ {
		texts[i] = fmt.Sprintf("Test document %d for concurrent batch processing.", i)
	}

	ctx := context.Background()

	// 测试 1: 串行处理
	t.Run("Sequential Processing", func(t *testing.T) {
		embedder, err := NewOpenAIEmbedder(Config{
			APIKey:         apiKey,
			Model:          "text-embedding-3-small",
			BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
			Dimension:      256,
			BatchSize:      300, // 一次性处理所有文本
			MaxConcurrency: 1,
		})
		if err != nil {
			t.Fatalf("Failed to create embedder: %v", err)
		}

		t.Log("Processing 300 texts sequentially (batch_size=300, concurrency=1)...")
		start := time.Now()
		embeddings, err := embedder.EmbedBatch(ctx, texts)
		duration := time.Since(start)

		if err != nil {
			t.Fatalf("EmbedBatch failed: %v", err)
		}

		t.Logf("✓ Completed in %v", duration)
		t.Logf("✓ Generated %d embeddings", len(embeddings))
		t.Logf("✓ Vector dimension: %d", len(embeddings[0]))
		t.Log("")
	})

	// 测试 2: 并发处理
	t.Run("Concurrent Processing", func(t *testing.T) {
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

		t.Log("Processing 300 texts concurrently (batch_size=100, concurrency=3)...")
		start := time.Now()
		embeddings, err := embedder.EmbedBatch(ctx, texts)
		duration := time.Since(start)

		if err != nil {
			t.Fatalf("EmbedBatch failed: %v", err)
		}

		t.Logf("✓ Completed in %v", duration)
		t.Logf("✓ Generated %d embeddings", len(embeddings))
		t.Logf("✓ Vector dimension: %d", len(embeddings[0]))
		t.Log("")
	})

	t.Log("=== Test Complete ===")
	t.Log("Compare the execution times above to see the performance improvement.")
}

// TestConcurrentBatchProcessing_Correctness 验证并发处理的正确性。
func TestConcurrentBatchProcessing_Correctness(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set, skipping correctness test")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      50,  // 小批次
		MaxConcurrency: 3,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 200 个测试文本
	texts := make([]string, 200)
	for i := 0; i < 200; i++ {
		texts[i] = fmt.Sprintf("Correctness test document %d", i)
	}

	ctx := context.Background()

	t.Log("Testing correctness with 200 texts (batch_size=50, concurrency=3)...")

	embeddings, err := embedder.EmbedBatch(ctx, texts)
	if err != nil {
		t.Fatalf("EmbedBatch failed: %v", err)
	}

	// 验证 1: 数量正确
	if len(embeddings) != len(texts) {
		t.Errorf("Expected %d embeddings, got %d", len(texts), len(embeddings))
	} else {
		t.Logf("✓ Correct number of embeddings: %d", len(embeddings))
	}

	// 验证 2: 维度正确
	expectedDim := embedder.Dimension()
	allCorrectDim := true
	for i, emb := range embeddings {
		if len(emb) != expectedDim {
			t.Errorf("Embedding %d has dimension %d, expected %d", i, len(emb), expectedDim)
			allCorrectDim = false
			break
		}
	}
	if allCorrectDim {
		t.Logf("✓ All embeddings have correct dimension: %d", expectedDim)
	}

	// 验证 3: 非零向量
	allNonZero := true
	for i, emb := range embeddings {
		isZero := true
		for _, val := range emb {
			if val != 0 {
				isZero = false
				break
			}
		}
		if isZero {
			t.Errorf("Embedding %d is a zero vector", i)
			allNonZero = false
			break
		}
	}
	if allNonZero {
		t.Log("✓ All embeddings are non-zero vectors")
	}

	t.Log("=== Correctness Test Passed ===")
}
