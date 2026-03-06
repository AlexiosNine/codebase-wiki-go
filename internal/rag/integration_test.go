package rag

import (
	"context"
	"os"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
)

func TestRAGEngine_Integration(t *testing.T) {
	apiKey := os.Getenv("EMBEDDING_API_KEY")
	if apiKey == "" {
		t.Skip("EMBEDDING_API_KEY not set, skipping integration test")
	}

	ctx := context.Background()

	emb, err := embedder.NewEmbedder(embedder.Config{
		Type:    "openai",
		APIKey:  apiKey,
		BaseURL: os.Getenv("EMBEDDING_BASE_URL"),
		Model:   os.Getenv("EMBEDDING_MODEL_NAME"),
	})
	if err != nil {
		t.Fatalf("Create embedder: %v", err)
	}

	ret, err := retriever.NewRetriever(retriever.Config{
		Type:      "memory",
		Dimension: emb.Dimension(),
		Metric:    "cosine",
	})
	if err != nil {
		t.Fatalf("Create retriever: %v", err)
	}

	llmProvider := &mockLLM{}

	engine := NewEngine(emb, ret, llmProvider, EngineConfig{})

	chunks := []models.Chunk{
		{
			ID:      "1",
			Content: "Go is a statically typed, compiled programming language designed at Google.",
			Metadata: models.ChunkMetadata{
				FilePath: "go.txt",
				Language: "text",
			},
		},
		{
			ID:      "2",
			Content: "Python is an interpreted, high-level programming language.",
			Metadata: models.ChunkMetadata{
				FilePath: "python.txt",
				Language: "text",
			},
		},
	}

	if err := engine.Index(ctx, chunks); err != nil {
		t.Fatalf("Index: %v", err)
	}

	resp, err := engine.Query(ctx, "What is Go?")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}

	if resp.Answer == "" {
		t.Error("Expected non-empty answer")
	}

	if len(resp.Sources) == 0 {
		t.Error("Expected sources")
	}

	t.Logf("Answer: %s", resp.Answer)
	t.Logf("Sources: %d", len(resp.Sources))
	t.Logf("Tokens: %d", resp.TokensUsed)
}
