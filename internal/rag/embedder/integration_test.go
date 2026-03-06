package embedder

import (
	"context"
	"os"
	"testing"
)

// TestOpenAIEmbedder_Integration 集成测试（需要真实 API Key）
func TestOpenAIEmbedder_Integration(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if apiKey == "" {
		t.Skip("Skipping integration test: EMBEDDING_API_KEY or OPENAI_API_KEY not set")
	}

	baseURL := os.Getenv("EMBEDDING_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	model := os.Getenv("EMBEDDING_MODEL_NAME")
	if model == "" {
		model = "text-embedding-3-small"
	}

	config := Config{
		Type:    "openai",
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   model,
	}

	embedder, err := NewOpenAIEmbedder(config)
	if err != nil {
		t.Fatalf("Failed to create embedder: %v", err)
	}

	t.Run("single text embedding", func(t *testing.T) {
		ctx := context.Background()
		text := "Hello, this is a test sentence for embedding."

		embedding, err := embedder.Embed(ctx, text)
		if err != nil {
			t.Fatalf("Embed() failed: %v", err)
		}

		if len(embedding) == 0 {
			t.Error("Embed() returned empty embedding")
		}

		// 获取实际维度（首次调用后自动检测）
		actualDim := embedder.Dimension()
		if len(embedding) != actualDim {
			t.Errorf("Embedding dimension = %d, want %d", len(embedding), actualDim)
		}

		t.Logf("✅ Successfully embedded text, dimension: %d", len(embedding))
		t.Logf("First 5 values: %v", embedding[:5])
	})

	t.Run("batch embedding", func(t *testing.T) {
		ctx := context.Background()
		texts := []string{
			"First test sentence.",
			"Second test sentence.",
			"Third test sentence.",
		}

		embeddings, err := embedder.EmbedBatch(ctx, texts)
		if err != nil {
			t.Fatalf("EmbedBatch() failed: %v", err)
		}

		if len(embeddings) != len(texts) {
			t.Errorf("EmbedBatch() returned %d embeddings, want %d", len(embeddings), len(texts))
		}

		// 使用实际维度验证
		actualDim := embedder.Dimension()
		for i, emb := range embeddings {
			if len(emb) != actualDim {
				t.Errorf("Embedding[%d] dimension = %d, want %d", i, len(emb), actualDim)
			}
		}

		t.Logf("✅ Successfully embedded %d texts, dimension: %d", len(texts), actualDim)
	})

	t.Run("context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // 立即取消

		text := "This should be cancelled."
		_, err := embedder.Embed(ctx, text)
		if err == nil {
			t.Error("Embed() should fail with cancelled context")
		}

		t.Logf("✅ Context cancellation handled correctly: %v", err)
	})
}
