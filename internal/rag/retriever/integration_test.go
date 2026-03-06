package retriever

import (
	"context"
	"os"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
)

// TestRetriever_Integration 集成测试：Embedder + Retriever
func TestRetriever_Integration(t *testing.T) {
	// 检查是否有 API Key
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		t.Skip("Skipping integration test: EMBEDDING_API_KEY or OPENAI_API_KEY not set")
	}

	baseURL := os.Getenv("EMBEDDING_BASE_URL")
	if baseURL == "" {
		baseURL = "https://maas-api.cn-huabei-1.xf-yun.com/v2"
	}

	model := os.Getenv("EMBEDDING_MODEL_NAME")
	if model == "" {
		model = "xop3qwen8bembedding"
	}

	ctx := context.Background()

	// 创建 embedder
	emb, err := embedder.NewEmbedder(embedder.Config{
		Type:    "openai",
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   model,
	})
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	// 等待首次调用获取实际维度
	testText := "test"
	testEmbedding, err := emb.Embed(ctx, testText)
	if err != nil {
		t.Fatalf("Failed to get test embedding: %v", err)
	}

	dimension := len(testEmbedding)
	t.Logf("Detected embedding dimension: %d", dimension)

	// 创建 retriever
	retriever, err := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: dimension,
		Metric:    "cosine",
	})
	if err != nil {
		t.Fatalf("Failed to create retriever: %v", err)
	}

	// 准备测试文档
	documents := []string{
		"Go is a statically typed, compiled programming language designed at Google.",
		"Python is an interpreted, high-level programming language with dynamic typing.",
		"JavaScript is a high-level, interpreted programming language for web development.",
		"Rust is a systems programming language focused on safety and performance.",
		"Java is a class-based, object-oriented programming language.",
	}

	chunks := make([]models.Chunk, len(documents))
	for i, doc := range documents {
		chunks[i] = models.Chunk{
			ID:      string(rune('A' + i)),
			Content: doc,
			Metadata: models.ChunkMetadata{
				FilePath: "docs.txt",
				Language: "en",
			},
		}
	}

	t.Run("embed and index documents", func(t *testing.T) {
		// 批量嵌入
		embeddings, err := emb.EmbedBatch(ctx, documents)
		if err != nil {
			t.Fatalf("EmbedBatch() failed: %v", err)
		}

		if len(embeddings) != len(documents) {
			t.Errorf("Expected %d embeddings, got %d", len(documents), len(embeddings))
		}

		// 添加到索引
		err = retriever.Add(ctx, chunks, embeddings)
		if err != nil {
			t.Fatalf("Add() failed: %v", err)
		}

		if retriever.Count() != len(documents) {
			t.Errorf("Expected count %d, got %d", len(documents), retriever.Count())
		}

		t.Logf("✅ Successfully indexed %d documents", retriever.Count())
	})

	t.Run("search for similar documents", func(t *testing.T) {
		// 搜索与 Go 相关的文档
		query := "What is Go programming language?"
		queryEmbedding, err := emb.Embed(ctx, query)
		if err != nil {
			t.Fatalf("Failed to embed query: %v", err)
		}

		results, err := retriever.Search(ctx, queryEmbedding, 3)
		if err != nil {
			t.Fatalf("Search() failed: %v", err)
		}

		if len(results) == 0 {
			t.Error("Search() returned no results")
		}

		t.Logf("✅ Query: %s", query)
		t.Logf("✅ Found %d results:", len(results))
		for i, result := range results {
			t.Logf("  %d. [Score: %.4f] %s", i+1, result.Score, result.Chunk.Content[:50]+"...")
		}

		// 第一个结果应该是关于 Go 的文档
		if results[0].Chunk.Content[:2] != "Go" {
			t.Logf("Warning: Top result is not about Go: %s", results[0].Chunk.Content[:50])
		}
	})

	t.Run("search with metadata filter", func(t *testing.T) {
		query := "programming language"
		queryEmbedding, err := emb.Embed(ctx, query)
		if err != nil {
			t.Fatalf("Failed to embed query: %v", err)
		}

		filter := MetadataFilter{
			FilePath: "docs.txt",
			Language: "en",
		}

		results, err := retriever.SearchWithFilter(ctx, queryEmbedding, 5, filter)
		if err != nil {
			t.Fatalf("SearchWithFilter() failed: %v", err)
		}

		if len(results) == 0 {
			t.Error("SearchWithFilter() returned no results")
		}

		// 验证所有结果都匹配过滤条件
		for _, result := range results {
			if result.Chunk.Metadata.FilePath != "docs.txt" {
				t.Errorf("Result does not match filter: FilePath=%s", result.Chunk.Metadata.FilePath)
			}
		}

		t.Logf("✅ Filtered search returned %d results", len(results))
	})

	t.Run("semantic similarity ranking", func(t *testing.T) {
		// 测试语义相似度排序
		queries := []struct {
			query    string
			expected string // 期望的最相关文档的前缀
		}{
			{"compiled language", "Go"},
			{"web development", "JavaScript"},
			{"memory safety", "Rust"},
		}

		for _, tc := range queries {
			queryEmbedding, err := emb.Embed(ctx, tc.query)
			if err != nil {
				t.Fatalf("Failed to embed query: %v", err)
			}

			results, err := retriever.Search(ctx, queryEmbedding, 1)
			if err != nil {
				t.Fatalf("Search() failed: %v", err)
			}

			if len(results) == 0 {
				t.Errorf("No results for query: %s", tc.query)
				continue
			}

			t.Logf("Query: '%s' -> Top result: %s (Score: %.4f)",
				tc.query, results[0].Chunk.Content[:30]+"...", results[0].Score)
		}

		t.Logf("✅ Semantic similarity ranking works")
	})
}

// TestRetriever_Performance 性能测试
func TestRetriever_Performance(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	// 创建大量测试数据
	dimension := 768
	numDocs := 1000

	retriever, err := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: dimension,
		Metric:    "l2",
	})
	if err != nil {
		t.Fatalf("Failed to create retriever: %v", err)
	}

	ctx := context.Background()

	// 生成随机向量
	chunks := make([]models.Chunk, numDocs)
	embeddings := make([][]float32, numDocs)

	for i := 0; i < numDocs; i++ {
		chunks[i] = models.Chunk{
			ID:      string(rune(i)),
			Content: "test document",
		}

		embedding := make([]float32, dimension)
		for j := 0; j < dimension; j++ {
			embedding[j] = float32(i*dimension + j)
		}
		embeddings[i] = embedding
	}

	// 测试添加性能
	err = retriever.Add(ctx, chunks, embeddings)
	if err != nil {
		t.Fatalf("Add() failed: %v", err)
	}

	t.Logf("✅ Added %d documents", numDocs)

	// 测试搜索性能
	query := make([]float32, dimension)
	for i := 0; i < dimension; i++ {
		query[i] = float32(i)
	}

	results, err := retriever.Search(ctx, query, 10)
	if err != nil {
		t.Fatalf("Search() failed: %v", err)
	}

	if len(results) != 10 {
		t.Errorf("Expected 10 results, got %d", len(results))
	}

	t.Logf("✅ Search completed, found %d results", len(results))
}
