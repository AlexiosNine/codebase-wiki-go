// +build e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// 测试仓库 URL
	testRepoURL = "https://github.com/trpc-group/trpc-go"

	// 测试查询
	testQuery1 = "How to create a trpc server?"
	testQuery2 = "What is the difference between trpc and grpc?"
	testQuery3 = "How to implement middleware in trpc?"
)

// TestE2E_FullPipeline_TrpcGo 测试完整的 RAG 流程。
//
// 流程:
//   1. Clone trpc-go 仓库
//   2. 读取并过滤文件
//   3. 分割文本
//   4. 向量化
//   5. 索引
//   6. 查询："How to create a trpc server?"
//   7. 验证答案包含相关内容
func TestE2E_FullPipeline_TrpcGo(t *testing.T) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		t.Skip("Skipping E2E test. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// 获取 API Key
	apiKey := os.Getenv("OPENAI_API_KEY")
	require.NotEmpty(t, apiKey, "OPENAI_API_KEY must be set")

	// Step 1: 创建文档处理器
	t.Log("Step 1: Creating document processor...")
	config := models.DefaultProcessorConfig()
	config.Depth = 1 // 浅克隆
	processor := pipeline.NewDocumentProcessor(config)
	defer processor.Cleanup()

	// Step 2: 克隆并处理仓库
	t.Log("Step 2: Cloning and processing repository...")
	startTime := time.Now()
	chunks, err := processor.ProcessRemote(ctx, testRepoURL, "")
	require.NoError(t, err)
	cloneAndProcessTime := time.Since(startTime)
	t.Logf("Clone and process took: %v", cloneAndProcessTime)

	// 验证 chunks
	require.NotEmpty(t, chunks, "Should have chunks")
	t.Logf("Generated %d chunks", len(chunks))
	assert.GreaterOrEqual(t, len(chunks), 100, "Should have at least 100 chunks")
	assert.LessOrEqual(t, len(chunks), 5000, "Should have less than 5000 chunks")

	// 验证 chunk 内容
	firstChunk := chunks[0]
	assert.NotEmpty(t, firstChunk.ID, "Chunk should have ID")
	assert.NotEmpty(t, firstChunk.Content, "Chunk should have content")
	assert.NotEmpty(t, firstChunk.Metadata.FilePath, "Chunk should have file path")

	// Step 3: 创建 Embedder
	t.Log("Step 3: Creating embedder...")
	embedderConfig := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}
	emb, err := embedder.NewEmbedder(embedderConfig)
	require.NoError(t, err)
	require.NotNil(t, emb)

	// Step 4: 向量化（批量处理）
	t.Log("Step 4: Embedding chunks...")
	startTime = time.Now()

	// 限制测试规模，只处理前 200 个 chunks
	testChunks := chunks
	if len(chunks) > 200 {
		testChunks = chunks[:200]
		t.Logf("Limiting to first 200 chunks for testing")
	}

	texts := make([]string, len(testChunks))
	for i, chunk := range testChunks {
		texts[i] = chunk.Content
	}

	embeddings, err := emb.EmbedBatch(ctx, texts)
	require.NoError(t, err)
	embeddingTime := time.Since(startTime)
	t.Logf("Embedding took: %v", embeddingTime)

	// 验证向量
	require.Equal(t, len(testChunks), len(embeddings), "Should have same number of embeddings")
	assert.Equal(t, emb.Dimension(), len(embeddings[0]), "Embedding dimension should match")
	t.Logf("Embedding dimension: %d", emb.Dimension())

	// Step 5: 创建检索器并索引
	t.Log("Step 5: Creating retriever and indexing...")
	retrieverConfig := retriever.Config{
		Type:      "memory",
		Dimension: emb.Dimension(),
		Metric:    "cosine",
	}
	ret, err := retriever.NewRetriever(retrieverConfig)
	require.NoError(t, err)
	require.NotNil(t, ret)

	startTime = time.Now()
	err = ret.Add(ctx, testChunks, embeddings)
	require.NoError(t, err)
	indexTime := time.Since(startTime)
	t.Logf("Indexing took: %v", indexTime)

	assert.Equal(t, len(testChunks), ret.Count(), "Retriever should have all chunks")

	// Step 6: 查询向量化
	t.Log("Step 6: Embedding query...")
	queryEmbedding, err := emb.Embed(ctx, testQuery1)
	require.NoError(t, err)
	require.Equal(t, emb.Dimension(), len(queryEmbedding), "Query embedding dimension should match")

	// Step 7: 检索相关文档
	t.Log("Step 7: Retrieving relevant documents...")
	startTime = time.Now()
	results, err := ret.Search(ctx, queryEmbedding, 5)
	require.NoError(t, err)
	retrieveTime := time.Since(startTime)
	t.Logf("Retrieval took: %v", retrieveTime)

	require.NotEmpty(t, results, "Should have search results")
	assert.LessOrEqual(t, len(results), 5, "Should return at most 5 results")

	// 验证检索结果
	t.Log("Top 5 results:")
	for i, result := range results {
		t.Logf("  [%d] Score: %.4f, File: %s", i+1, result.Score, result.Chunk.Metadata.FilePath)
		assert.NotEmpty(t, result.Chunk.Content, "Result should have content")
		assert.GreaterOrEqual(t, result.Score, 0.0, "Score should be non-negative")
	}

	// Step 8: LLM 生成答案
	t.Log("Step 8: Generating answer with LLM...")
	llmProvider, err := llm.NewOpenAIProvider(llm.ProviderConfig{
		APIKey:       apiKey,
		DefaultModel: "gpt-4o-mini",
	})
	require.NoError(t, err)

	// 构建上下文
	contextText := buildContext(results)
	prompt := buildPrompt(testQuery1, contextText)

	messages := []models.ChatMessage{
		{Role: "user", Content: prompt},
	}

	startTime = time.Now()
	response, err := llmProvider.Chat(ctx, messages)
	require.NoError(t, err)
	generateTime := time.Since(startTime)
	t.Logf("Generation took: %v", generateTime)

	require.NotEmpty(t, response.Choices, "Should have response choices")
	answer := response.Choices[0].Message.Content
	t.Logf("Answer: %s", answer)

	// 验证答案包含关键词
	assert.NotEmpty(t, answer, "Answer should not be empty")
	// 答案应该提到 server 或 trpc
	containsRelevant := strings.Contains(strings.ToLower(answer), "server") ||
		strings.Contains(strings.ToLower(answer), "trpc")
	assert.True(t, containsRelevant, "Answer should contain relevant keywords")

	// 性能总结
	t.Log("\n=== Performance Summary ===")
	t.Logf("Clone & Process: %v", cloneAndProcessTime)
	t.Logf("Embedding:       %v", embeddingTime)
	t.Logf("Indexing:        %v", indexTime)
	t.Logf("Retrieval:       %v", retrieveTime)
	t.Logf("Generation:      %v", generateTime)
	totalTime := cloneAndProcessTime + embeddingTime + indexTime + retrieveTime + generateTime
	t.Logf("Total:           %v", totalTime)
}

// TestE2E_MultiTurnConversation 测试多轮对话。
func TestE2E_MultiTurnConversation(t *testing.T) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		t.Skip("Skipping E2E test. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	apiKey := os.Getenv("OPENAI_API_KEY")
	require.NotEmpty(t, apiKey, "OPENAI_API_KEY must be set")

	// 使用缓存的测试数据（假设已经运行过完整流程测试）
	// 这里简化测试，只测试 LLM 多轮对话能力
	llmProvider, err := llm.NewOpenAIProvider(llm.ProviderConfig{
		APIKey:       apiKey,
		DefaultModel: "gpt-4o-mini",
	})
	require.NoError(t, err)

	// 第一轮对话
	messages := []models.ChatMessage{
		{Role: "user", Content: "What is trpc-go?"},
	}

	response1, err := llmProvider.Chat(ctx, messages)
	require.NoError(t, err)
	require.NotEmpty(t, response1.Choices)
	answer1 := response1.Choices[0].Message.Content
	t.Logf("Round 1 Answer: %s", answer1)

	// 第二轮对话（基于上下文追问）
	messages = append(messages, models.ChatMessage{
		Role:    "assistant",
		Content: answer1,
	})
	messages = append(messages, models.ChatMessage{
		Role:    "user",
		Content: "Can you give me an example?",
	})

	response2, err := llmProvider.Chat(ctx, messages)
	require.NoError(t, err)
	require.NotEmpty(t, response2.Choices)
	answer2 := response2.Choices[0].Message.Content
	t.Logf("Round 2 Answer: %s", answer2)

	// 验证上下文保持
	assert.NotEmpty(t, answer2, "Second answer should not be empty")
}

// TestE2E_StreamingResponse 测试流式响应。
func TestE2E_StreamingResponse(t *testing.T) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		t.Skip("Skipping E2E test. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiKey := os.Getenv("OPENAI_API_KEY")
	require.NotEmpty(t, apiKey, "OPENAI_API_KEY must be set")

	llmProvider, err := llm.NewOpenAIProvider(llm.ProviderConfig{
		APIKey:       apiKey,
		DefaultModel: "gpt-4o-mini",
	})
	require.NoError(t, err)

	messages := []models.ChatMessage{
		{Role: "user", Content: "Explain what trpc-go is in one sentence."},
	}

	stream, err := llmProvider.ChatStream(ctx, messages)
	require.NoError(t, err)
	require.NotNil(t, stream)

	var fullResponse strings.Builder
	chunkCount := 0

	for chunk := range stream {
		chunkCount++
		if len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			fullResponse.WriteString(content)
			t.Logf("Chunk %d: %s", chunkCount, content)
		}
	}

	t.Logf("Received %d chunks", chunkCount)
	t.Logf("Full response: %s", fullResponse.String())

	assert.Greater(t, chunkCount, 0, "Should receive at least one chunk")
	assert.NotEmpty(t, fullResponse.String(), "Full response should not be empty")
}

// TestE2E_PersistenceAndLoad 测试持久化和加载。
func TestE2E_PersistenceAndLoad(t *testing.T) {
	if os.Getenv("RUN_E2E_TESTS") != "1" {
		t.Skip("Skipping E2E test. Set RUN_E2E_TESTS=1 to run.")
	}

	ctx := context.Background()

	// 创建临时目录
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-e2e-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	indexPath := filepath.Join(tmpDir, "test_index.json")

	// 创建测试数据
	testChunks := []models.Chunk{
		{
			ID:      "chunk1",
			Content: "This is a test chunk about trpc server creation.",
			Metadata: models.ChunkMetadata{
				FilePath: "test.go",
				Language: "go",
			},
		},
		{
			ID:      "chunk2",
			Content: "This is another test chunk about middleware.",
			Metadata: models.ChunkMetadata{
				FilePath: "middleware.go",
				Language: "go",
			},
		},
	}

	testEmbeddings := [][]float32{
		{0.1, 0.2, 0.3},
		{0.4, 0.5, 0.6},
	}

	// 创建检索器并添加数据
	retrieverConfig := retriever.Config{
		Type:      "memory",
		Dimension: 3,
		Metric:    "cosine",
	}
	ret1, err := retriever.NewRetriever(retrieverConfig)
	require.NoError(t, err)

	err = ret1.Add(ctx, testChunks, testEmbeddings)
	require.NoError(t, err)
	assert.Equal(t, 2, ret1.Count())

	// 保存到磁盘
	err = ret1.Save(indexPath)
	require.NoError(t, err)
	assert.FileExists(t, indexPath)

	// 创建新的检索器并加载
	ret2, err := retriever.NewRetriever(retrieverConfig)
	require.NoError(t, err)

	err = ret2.Load(indexPath)
	require.NoError(t, err)
	assert.Equal(t, 2, ret2.Count())

	// 验证数据一致性
	queryEmbedding := []float32{0.2, 0.3, 0.4}
	results, err := ret2.Search(ctx, queryEmbedding, 2)
	require.NoError(t, err)
	assert.Len(t, results, 2)
	assert.Equal(t, "chunk1", results[0].Chunk.ID)
}

// buildContext 构建检索上下文。
func buildContext(results []retriever.SearchResult) string {
	var sb strings.Builder
	for i, result := range results {
		sb.WriteString(fmt.Sprintf("Document %d (from %s):\n", i+1, result.Chunk.Metadata.FilePath))
		sb.WriteString(result.Chunk.Content)
		sb.WriteString("\n\n")
	}
	return sb.String()
}

// buildPrompt 构建 RAG 提示词。
func buildPrompt(query, context string) string {
	return fmt.Sprintf(`You are a helpful assistant that answers questions based on the provided context.

Context:
%s

Question: %s

Please provide a clear and concise answer based on the context above. If the context doesn't contain enough information, say so.`, context, query)
}
