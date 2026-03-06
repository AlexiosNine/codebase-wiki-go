package rag

import (
	"context"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
)

// Mock Embedder
type mockEmbedder struct{}

func (m *mockEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{1.0, 0.0, 0.0}, nil
}

func (m *mockEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i := range texts {
		result[i] = []float32{1.0, 0.0, 0.0}
	}
	return result, nil
}

func (m *mockEmbedder) Dimension() int {
	return 3
}

func (m *mockEmbedder) Model() string {
	return "mock-model"
}

func (m *mockEmbedder) Type() string {
	return "mock"
}

// Mock Retriever
type mockRetriever struct {
	chunks []models.Chunk
}

func (m *mockRetriever) Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error {
	m.chunks = append(m.chunks, chunks...)
	return nil
}

func (m *mockRetriever) Search(ctx context.Context, queryEmbedding []float32, k int) ([]retriever.SearchResult, error) {
	results := make([]retriever.SearchResult, 0, k)
	for i := 0; i < k && i < len(m.chunks); i++ {
		results = append(results, retriever.SearchResult{
			Chunk: m.chunks[i],
			Score: 0.9,
		})
	}
	return results, nil
}

func (m *mockRetriever) SearchWithFilter(ctx context.Context, queryEmbedding []float32, k int, filter retriever.MetadataFilter) ([]retriever.SearchResult, error) {
	return m.Search(ctx, queryEmbedding, k)
}

func (m *mockRetriever) Delete(ctx context.Context, chunkIDs []string) error {
	return nil
}

func (m *mockRetriever) Save(path string) error {
	return nil
}

func (m *mockRetriever) Load(path string) error {
	return nil
}

func (m *mockRetriever) Count() int {
	return len(m.chunks)
}

func (m *mockRetriever) Dimension() int {
	return 3
}

func (m *mockRetriever) Type() string {
	return "mock"
}

func (m *mockRetriever) Clear() error {
	m.chunks = nil
	return nil
}

// Mock LLM
type mockLLM struct{}

func (m *mockLLM) Name() string {
	return "mock"
}

func (m *mockLLM) Models() []string {
	return []string{"mock-model"}
}

func (m *mockLLM) Chat(ctx context.Context, messages []models.ChatMessage, opts ...llm.Option) (*models.ChatCompletionResponse, error) {
	return &models.ChatCompletionResponse{
		Choices: []models.ChatChoice{
			{
				Message: models.ChatMessage{
					Content: "This is a mock answer",
				},
			},
		},
		Usage: &models.ChatUsage{
			TotalTokens: 100,
		},
	}, nil
}

func (m *mockLLM) ChatStream(ctx context.Context, messages []models.ChatMessage, opts ...llm.Option) (<-chan models.StreamChunk, error) {
	out := make(chan models.StreamChunk)
	go func() {
		defer close(out)
		out <- models.StreamChunk{
			Choices: []struct {
				Index int `json:"index"`
				Delta struct {
					Content string `json:"content,omitempty"`
					Role    string `json:"role,omitempty"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			}{
				{
					Delta: struct {
						Content string `json:"content,omitempty"`
						Role    string `json:"role,omitempty"`
					}{Content: "Mock "},
				},
			},
		}
	}()
	return out, nil
}

func TestNewEngine(t *testing.T) {
	emb := &mockEmbedder{}
	ret := &mockRetriever{}
	llmProvider := &mockLLM{}

	engine := NewEngine(emb, ret, llmProvider, EngineConfig{})

	if engine == nil {
		t.Fatal("NewEngine returned nil")
	}
}

func TestEngine_Index(t *testing.T) {
	emb := &mockEmbedder{}
	ret := &mockRetriever{}
	llmProvider := &mockLLM{}

	engine := NewEngine(emb, ret, llmProvider, EngineConfig{})

	chunks := []models.Chunk{
		{ID: "1", Content: "Test content"},
	}

	err := engine.Index(context.Background(), chunks)
	if err != nil {
		t.Fatalf("Index failed: %v", err)
	}

	if ret.Count() != 1 {
		t.Errorf("Expected 1 chunk, got %d", ret.Count())
	}
}

func TestEngine_Query(t *testing.T) {
	emb := &mockEmbedder{}
	ret := &mockRetriever{
		chunks: []models.Chunk{
			{ID: "1", Content: "Test content"},
		},
	}
	llmProvider := &mockLLM{}

	engine := NewEngine(emb, ret, llmProvider, EngineConfig{})

	resp, err := engine.Query(context.Background(), "test query")
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if resp.Answer == "" {
		t.Error("Expected non-empty answer")
	}

	if len(resp.Sources) == 0 {
		t.Error("Expected sources")
	}
}
