package embedder

import (
	"context"
	"os"
	"testing"
)

// BenchmarkEmbedBatch_Small 测试小批量（100 个文本）的性能。
func BenchmarkEmbedBatch_Small(b *testing.B) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		b.Skip("EMBEDDING_API_KEY not set")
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
		b.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 100 个测试文本
	texts := make([]string, 100)
	for i := 0; i < 100; i++ {
		texts[i] = "This is a test document for benchmarking embedding performance."
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := embedder.EmbedBatch(ctx, texts)
		if err != nil {
			b.Fatalf("EmbedBatch failed: %v", err)
		}
	}
}

// BenchmarkEmbedBatch_Medium 测试中等批量（500 个文本）的性能。
func BenchmarkEmbedBatch_Medium(b *testing.B) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		b.Skip("EMBEDDING_API_KEY not set")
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
		b.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 500 个测试文本
	texts := make([]string, 500)
	for i := 0; i < 500; i++ {
		texts[i] = "This is a test document for benchmarking embedding performance with medium batch size."
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := embedder.EmbedBatch(ctx, texts)
		if err != nil {
			b.Fatalf("EmbedBatch failed: %v", err)
		}
	}
}

// BenchmarkEmbedBatch_Large 测试大批量（1000 个文本）的性能。
func BenchmarkEmbedBatch_Large(b *testing.B) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		b.Skip("EMBEDDING_API_KEY not set")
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
		b.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 1000 个测试文本
	texts := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		texts[i] = "This is a test document for benchmarking embedding performance with large batch size."
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := embedder.EmbedBatch(ctx, texts)
		if err != nil {
			b.Fatalf("EmbedBatch failed: %v", err)
		}
	}
}

// BenchmarkEmbedBatch_Sequential 测试串行处理（批次大小 = 总数）。
func BenchmarkEmbedBatch_Sequential(b *testing.B) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		b.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      500, // 批次大小等于总数，相当于串行
		MaxConcurrency: 1,
	})
	if err != nil {
		b.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 500 个测试文本
	texts := make([]string, 500)
	for i := 0; i < 500; i++ {
		texts[i] = "This is a test document for benchmarking sequential embedding performance."
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := embedder.EmbedBatch(ctx, texts)
		if err != nil {
			b.Fatalf("EmbedBatch failed: %v", err)
		}
	}
}

// BenchmarkEmbedBatch_Concurrent 测试并发处理（批次大小 100，并发 5）。
func BenchmarkEmbedBatch_Concurrent(b *testing.B) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		b.Skip("EMBEDDING_API_KEY not set")
	}

	embedder, err := NewOpenAIEmbedder(Config{
		APIKey:         apiKey,
		Model:          "text-embedding-3-small",
		BaseURL:        os.Getenv("EMBEDDING_BASE_URL"),
		Dimension:      256,
		BatchSize:      100, // 分成多个小批次
		MaxConcurrency: 5,   // 并发 5 个批次
	})
	if err != nil {
		b.Fatalf("Failed to create embedder: %v", err)
	}

	// 生成 500 个测试文本
	texts := make([]string, 500)
	for i := 0; i < 500; i++ {
		texts[i] = "This is a test document for benchmarking concurrent embedding performance."
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := embedder.EmbedBatch(ctx, texts)
		if err != nil {
			b.Fatalf("EmbedBatch failed: %v", err)
		}
	}
}
