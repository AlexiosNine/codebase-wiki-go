package whitebox

import (
	"context"
	"os"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEmbedder_SingleText 测试单个文本向量化。
func TestEmbedder_SingleText(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)
	require.NotNil(t, emb)

	text := "This is a test sentence for embedding."
	embedding, err := emb.Embed(ctx, text)
	require.NoError(t, err)
	require.NotEmpty(t, embedding)

	// 验证向量维度
	assert.Equal(t, emb.Dimension(), len(embedding))
	assert.Equal(t, 1536, len(embedding), "text-embedding-3-small should have 1536 dimensions")

	// 验证向量值在合理范围内
	for _, val := range embedding {
		assert.True(t, val >= -1.0 && val <= 1.0, "Embedding values should be normalized")
	}
}

// TestEmbedder_Batch 测试批量向量化。
func TestEmbedder_Batch(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	texts := []string{
		"First test sentence.",
		"Second test sentence.",
		"Third test sentence.",
	}

	embeddings, err := emb.EmbedBatch(ctx, texts)
	require.NoError(t, err)
	require.Len(t, embeddings, len(texts))

	// 验证每个向量
	for i, embedding := range embeddings {
		assert.Equal(t, emb.Dimension(), len(embedding), "Embedding %d should have correct dimension", i)
	}

	// 验证不同文本的向量不同
	assert.NotEqual(t, embeddings[0], embeddings[1], "Different texts should have different embeddings")
}

// TestEmbedder_EmptyText 测试空文本。
func TestEmbedder_EmptyText(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	_, err = emb.Embed(ctx, "")
	assert.Error(t, err, "Empty text should return error")
}

// TestEmbedder_LongText 测试长文本。
func TestEmbedder_LongText(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	// 创建一个长文本（但不超过 token 限制）
	longText := ""
	for i := 0; i < 100; i++ {
		longText += "This is a test sentence. "
	}

	embedding, err := emb.Embed(ctx, longText)
	require.NoError(t, err)
	require.NotEmpty(t, embedding)
	assert.Equal(t, emb.Dimension(), len(embedding))
}

// TestEmbedder_Dimension 测试向量维度。
func TestEmbedder_Dimension(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	assert.Equal(t, 1536, emb.Dimension())
	assert.Equal(t, "openai", emb.Type())
	assert.Equal(t, "text-embedding-3-small", emb.Model())
}

// TestEmbedder_InvalidAPIKey 测试无效 API Key。
func TestEmbedder_InvalidAPIKey(t *testing.T) {
	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: "invalid-api-key",
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err) // 创建时不会报错

	// 调用 API 时应该报错
	_, err = emb.Embed(ctx, "test")
	assert.Error(t, err, "Invalid API key should cause error")
}

// TestEmbedder_ContextCancellation 测试上下文取消。
func TestEmbedder_ContextCancellation(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	_, err = emb.Embed(ctx, "test")
	assert.Error(t, err, "Cancelled context should cause error")
}

// TestEmbedder_SimilarTexts 测试相似文本的向量相似度。
func TestEmbedder_SimilarTexts(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	// 相似的文本
	text1 := "The cat sits on the mat."
	text2 := "A cat is sitting on a mat."
	text3 := "The weather is sunny today."

	emb1, err := emb.Embed(ctx, text1)
	require.NoError(t, err)
	emb2, err := emb.Embed(ctx, text2)
	require.NoError(t, err)
	emb3, err := emb.Embed(ctx, text3)
	require.NoError(t, err)

	// 计算余弦相似度
	sim12 := cosineSimilarity(emb1, emb2)
	sim13 := cosineSimilarity(emb1, emb3)

	// 相似文本的相似度应该更高
	assert.Greater(t, sim12, sim13, "Similar texts should have higher similarity")
	t.Logf("Similarity(text1, text2): %.4f", sim12)
	t.Logf("Similarity(text1, text3): %.4f", sim13)
}

// TestEmbedder_BatchSizeLimit 测试批量大小限制。
func TestEmbedder_BatchSizeLimit(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	// 创建大批量文本
	texts := make([]string, 100)
	for i := 0; i < 100; i++ {
		texts[i] = "Test sentence number " + string(rune(i))
	}

	embeddings, err := emb.EmbedBatch(ctx, texts)
	require.NoError(t, err)
	require.Len(t, embeddings, 100)
}

// TestEmbedder_UnicodeText 测试 Unicode 文本。
func TestEmbedder_UnicodeText(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	ctx := context.Background()
	config := embedder.Config{
		Type:   "openai",
		Model:  "text-embedding-3-small",
		APIKey: apiKey,
	}

	emb, err := embedder.NewEmbedder(config)
	require.NoError(t, err)

	unicodeTexts := []string{
		"你好世界",
		"こんにちは世界",
		"Привет мир",
		"مرحبا بالعالم",
		"Hello 🌍",
	}

	for _, text := range unicodeTexts {
		embedding, err := emb.Embed(ctx, text)
		require.NoError(t, err, "Should embed unicode text: %s", text)
		assert.Equal(t, emb.Dimension(), len(embedding))
	}
}

// cosineSimilarity 计算两个向量的余弦相似度。
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (sqrt(normA) * sqrt(normB))
}

// sqrt 计算平方根。
func sqrt(x float64) float64 {
	if x == 0 {
		return 0
	}
	z := x
	for i := 0; i < 10; i++ {
		z = z - (z*z-x)/(2*z)
	}
	return z
}
