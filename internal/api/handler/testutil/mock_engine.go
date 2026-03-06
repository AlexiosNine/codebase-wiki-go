package testutil

import (
	"context"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag"
)

// MockRAGEngine Mock RAG Engine for testing
type MockRAGEngine struct {
	IndexFunc       func(ctx context.Context, chunks []models.Chunk) error
	QueryFunc       func(ctx context.Context, query string, opts ...rag.QueryOption) (*rag.QueryResponse, error)
	QueryStreamFunc func(ctx context.Context, query string, opts ...rag.QueryOption) (<-chan rag.StreamChunk, error)
}

func (m *MockRAGEngine) Index(ctx context.Context, chunks []models.Chunk) error {
	if m.IndexFunc != nil {
		return m.IndexFunc(ctx, chunks)
	}
	return nil
}

func (m *MockRAGEngine) Query(ctx context.Context, query string, opts ...rag.QueryOption) (*rag.QueryResponse, error) {
	if m.QueryFunc != nil {
		return m.QueryFunc(ctx, query, opts...)
	}
	return &rag.QueryResponse{
		Answer: "Mock answer",
		Sources: []models.Chunk{
			{Content: "Mock source", Metadata: models.ChunkMetadata{FilePath: "test.go"}},
		},
	}, nil
}

func (m *MockRAGEngine) QueryStream(ctx context.Context, query string, opts ...rag.QueryOption) (<-chan rag.StreamChunk, error) {
	if m.QueryStreamFunc != nil {
		return m.QueryStreamFunc(ctx, query, opts...)
	}
	ch := make(chan rag.StreamChunk, 2)
	go func() {
		defer close(ch)
		ch <- rag.StreamChunk{Content: "Mock ", Done: false}
		ch <- rag.StreamChunk{Content: "stream", Done: true}
	}()
	return ch, nil
}
