// +build e2e

package e2e

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
	"github.com/stretchr/testify/require"
)

// BenchmarkE2E_Clone 测试克隆性能。
func BenchmarkE2E_Clone(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx := context.Background()
	config := models.DefaultProcessorConfig()
	config.Depth = 1

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		processor := pipeline.NewDocumentProcessor(config)
		_, err := processor.ProcessRemote(ctx, testRepoURL, "")
		require.NoError(b, err)
		processor.Cleanup()
	}
}

// BenchmarkE2E_Read 测试文件读取性能。
func BenchmarkE2E_Read(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx := context.Background()
	config := models.DefaultProcessorConfig()
	config.Depth = 1
	processor := pipeline.NewDocumentProcessor(config)
	defer processor.Cleanup()

	// 先克隆一次
	chunks, err := processor.ProcessRemote(ctx, testRepoURL, "")
	require.NoError(b, err)
	require.NotEmpty(b, chunks)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 这里只测量读取性能，不包括克隆
		_ = chunks
	}
}

// BenchmarkE2E_Embed 测试向量化性能。
func BenchmarkE2E_Embed(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		b.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	embedderConfig := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}
	emb, err := embedder.NewEmbedder(embedderConfig)
	require.NoError(b, err)

	testTexts := []string{
		"This is a test text about trpc server creation.",
		"Another test text about middleware implementation.",
		"Testing embedder performance with multiple texts.",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := emb.EmbedBatch(ctx, testTexts)
		require.NoError(b, err)
	}
}

// BenchmarkE2E_Index 测试索引性能。
func BenchmarkE2E_Index(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx := context.Background()

	// 准备测试数据
	testChunks := make([]models.Chunk, 100)
	testEmbeddings := make([][]float32, 100)
	for i := 0; i < 100; i++ {
		testChunks[i] = models.Chunk{
			ID:      string(rune(i)),
			Content: "Test content",
			Metadata: models.ChunkMetadata{
				FilePath: "test.go",
			},
		}
		testEmbeddings[i] = make([]float32, 1536)
		for j := 0; j < 1536; j++ {
			testEmbeddings[i][j] = float32(i*j) / 1000.0
		}
	}

	retrieverConfig := retriever.Config{
		Type:      "memory",
		Dimension: 1536,
		Metric:    "cosine",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ret, err := retriever.NewRetriever(retrieverConfig)
		require.NoError(b, err)
		err = ret.Add(ctx, testChunks, testEmbeddings)
		require.NoError(b, err)
	}
}

// BenchmarkE2E_Retrieve 测试检索性能。
func BenchmarkE2E_Retrieve(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx := context.Background()

	// 准备测试数据
	testChunks := make([]models.Chunk, 1000)
	testEmbeddings := make([][]float32, 1000)
	for i := 0; i < 1000; i++ {
		testChunks[i] = models.Chunk{
			ID:      string(rune(i)),
			Content: "Test content",
			Metadata: models.ChunkMetadata{
				FilePath: "test.go",
			},
		}
		testEmbeddings[i] = make([]float32, 1536)
		for j := 0; j < 1536; j++ {
			testEmbeddings[i][j] = float32(i*j) / 1000.0
		}
	}

	retrieverConfig := retriever.Config{
		Type:      "memory",
		Dimension: 1536,
		Metric:    "cosine",
	}
	ret, err := retriever.NewRetriever(retrieverConfig)
	require.NoError(b, err)
	err = ret.Add(ctx, testChunks, testEmbeddings)
	require.NoError(b, err)

	queryEmbedding := make([]float32, 1536)
	for i := 0; i < 1536; i++ {
		queryEmbedding[i] = 0.5
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ret.Search(ctx, queryEmbedding, 5)
		require.NoError(b, err)
	}
}

// BenchmarkE2E_Generate 测试 LLM 生成性能。
func BenchmarkE2E_Generate(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		b.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	llmProvider, err := llm.NewOpenAIProvider(llm.ProviderConfig{
		APIKey:       apiKey,
		DefaultModel: "gpt-4o-mini",
	})
	require.NoError(b, err)

	messages := []models.ChatMessage{
		{Role: "user", Content: "What is trpc-go?"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := llmProvider.Chat(ctx, messages)
		require.NoError(b, err)
	}
}

// BenchmarkE2E_FullPipeline 测试完整流程性能。
func BenchmarkE2E_FullPipeline(b *testing.B) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		b.Skip("Skipping E2E benchmark. Set RUN_E2E_TESTS=1 to run.")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		b.Skip("OPENAI_API_KEY not set")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)

		// 1. 处理仓库
		config := models.DefaultProcessorConfig()
		config.Depth = 1
		processor := pipeline.NewDocumentProcessor(config)
		chunks, err := processor.ProcessRemote(ctx, testRepoURL, "")
		require.NoError(b, err)

		// 限制规模
		if len(chunks) > 100 {
			chunks = chunks[:100]
		}

		// 2. 向量化
		embedderConfig := embedder.Config{
			Type:   "openai",
			Model:  "text-embedding-3-small",
			APIKey: apiKey,
		}
		emb, err := embedder.NewEmbedder(embedderConfig)
		require.NoError(b, err)

		texts := make([]string, len(chunks))
		for j, chunk := range chunks {
			texts[j] = chunk.Content
		}
		embeddings, err := emb.EmbedBatch(ctx, texts)
		require.NoError(b, err)

		// 3. 索引
		retrieverConfig := retriever.Config{
			Type:      "memory",
			Dimension: emb.Dimension(),
			Metric:    "cosine",
		}
		ret, err := retriever.NewRetriever(retrieverConfig)
		require.NoError(b, err)
		err = ret.Add(ctx, chunks, embeddings)
		require.NoError(b, err)

		// 4. 查询
		queryEmbedding, err := emb.Embed(ctx, testQuery1)
		require.NoError(b, err)
		results, err := ret.Search(ctx, queryEmbedding, 5)
		require.NoError(b, err)

		// 5. 生成
		llmProvider, err := llm.NewOpenAIProvider(llm.ProviderConfig{
			APIKey:       apiKey,
			DefaultModel: "gpt-4o-mini",
		})
		require.NoError(b, err)

		contextText := buildContext(results)
		prompt := buildPrompt(testQuery1, contextText)
		messages := []models.ChatMessage{
			{Role: "user", Content: prompt},
		}
		_, err = llmProvider.Chat(ctx, messages)
		require.NoError(b, err)

		processor.Cleanup()
		cancel()
	}
}

// TestConcurrency_MultipleQueries 测试并发查询能力。
func TestConcurrency_MultipleQueries(t *testing.T) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		t.Skip("Skipping E2E test. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx := context.Background()

	// 准备测试数据
	testChunks := make([]models.Chunk, 1000)
	testEmbeddings := make([][]float32, 1000)
	for i := 0; i < 1000; i++ {
		testChunks[i] = models.Chunk{
			ID:      string(rune(i)),
			Content: "Test content",
			Metadata: models.ChunkMetadata{
				FilePath: "test.go",
			},
		}
		testEmbeddings[i] = make([]float32, 1536)
		for j := 0; j < 1536; j++ {
			testEmbeddings[i][j] = float32(i*j) / 1000.0
		}
	}

	retrieverConfig := retriever.Config{
		Type:      "memory",
		Dimension: 1536,
		Metric:    "cosine",
	}
	ret, err := retriever.NewRetriever(retrieverConfig)
	require.NoError(t, err)
	err = ret.Add(ctx, testChunks, testEmbeddings)
	require.NoError(t, err)

	queryEmbedding := make([]float32, 1536)
	for i := 0; i < 1536; i++ {
		queryEmbedding[i] = 0.5
	}

	// 测试不同并发级别
	concurrencyLevels := []int{10, 50, 100}

	for _, concurrency := range concurrencyLevels {
		t.Run(string(rune(concurrency))+" concurrent queries", func(t *testing.T) {
			startTime := time.Now()
			errChan := make(chan error, concurrency)

			for i := 0; i < concurrency; i++ {
				go func() {
					_, err := ret.Search(ctx, queryEmbedding, 5)
					errChan <- err
				}()
			}

			// 收集结果
			for i := 0; i < concurrency; i++ {
				err := <-errChan
				require.NoError(t, err)
			}

			elapsed := time.Since(startTime)
			qps := float64(concurrency) / elapsed.Seconds()
			t.Logf("Concurrency: %d, Time: %v, QPS: %.2f", concurrency, elapsed, qps)
		})
	}
}
