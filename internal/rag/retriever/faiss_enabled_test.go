// +build faiss

package retriever

import (
	"context"
	"os"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

func TestNewFaissRetriever(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid flat config",
			config: Config{
				Type:      "faiss",
				Dimension: 128,
				IndexType: "flat",
				Metric:    "l2",
			},
			wantErr: false,
		},
		{
			name: "valid ivf config",
			config: Config{
				Type:      "faiss",
				Dimension: 128,
				IndexType: "ivf",
				Metric:    "l2",
				NClusters: 10,
			},
			wantErr: false,
		},
		{
			name: "valid hnsw config",
			config: Config{
				Type:      "faiss",
				Dimension: 128,
				IndexType: "hnsw",
				Metric:    "l2",
				M:         16,
			},
			wantErr: false,
		},
		{
			name: "invalid dimension",
			config: Config{
				Type:      "faiss",
				Dimension: 0,
				IndexType: "flat",
			},
			wantErr: true,
		},
		{
			name: "unsupported index type",
			config: Config{
				Type:      "faiss",
				Dimension: 128,
				IndexType: "unknown",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retriever, err := NewFaissRetriever(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewFaissRetriever() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && retriever == nil {
				t.Error("NewFaissRetriever() returned nil retriever")
			}
			if retriever != nil {
				_ = retriever.Clear()
			}
		})
	}
}

func TestFaissRetriever_AddAndSearch(t *testing.T) {
	config := Config{
		Type:      "faiss",
		Dimension: 3,
		IndexType: "flat",
		Metric:    "l2",
	}

	retriever, err := NewFaissRetriever(config)
	if err != nil {
		t.Fatalf("NewFaissRetriever() error = %v", err)
	}
	defer retriever.Clear()

	ctx := context.Background()

	chunks := []models.Chunk{
		{
			ID:      "1",
			Content: "Go programming",
			Metadata: models.ChunkMetadata{
				FilePath: "go.txt",
				Language: "go",
			},
		},
		{
			ID:      "2",
			Content: "Python programming",
			Metadata: models.ChunkMetadata{
				FilePath: "python.txt",
				Language: "python",
			},
		},
		{
			ID:      "3",
			Content: "JavaScript programming",
			Metadata: models.ChunkMetadata{
				FilePath: "js.txt",
				Language: "javascript",
			},
		},
	}

	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
		{0.0, 1.0, 0.0},
		{0.0, 0.0, 1.0},
	}

	if err := retriever.Add(ctx, chunks, embeddings); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	if count := retriever.Count(); count != 3 {
		t.Errorf("Count() = %d, want 3", count)
	}

	queryEmbedding := []float32{0.9, 0.1, 0.0}
	results, err := retriever.Search(ctx, queryEmbedding, 2)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Search() returned %d results, want 2", len(results))
	}

	if results[0].Chunk.ID != "1" {
		t.Errorf("Search() first result ID = %s, want 1", results[0].Chunk.ID)
	}
}

func TestFaissRetriever_SaveLoad(t *testing.T) {
	config := Config{
		Type:      "faiss",
		Dimension: 3,
		IndexType: "flat",
		Metric:    "l2",
	}

	retriever, err := NewFaissRetriever(config)
	if err != nil {
		t.Fatalf("NewFaissRetriever() error = %v", err)
	}
	defer retriever.Clear()

	ctx := context.Background()

	chunks := []models.Chunk{
		{
			ID:      "1",
			Content: "Test content",
			Metadata: models.ChunkMetadata{
				FilePath: "test.txt",
			},
		},
	}

	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
	}

	if err := retriever.Add(ctx, chunks, embeddings); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	tmpPath := "/tmp/test_faiss_index"
	defer func() {
		os.Remove(tmpPath + ".index")
		os.Remove(tmpPath + ".meta.json")
	}()

	if err := retriever.Save(tmpPath); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	newRetriever, err := NewFaissRetriever(config)
	if err != nil {
		t.Fatalf("NewFaissRetriever() error = %v", err)
	}
	defer newRetriever.Clear()

	if err := newRetriever.Load(tmpPath); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if count := newRetriever.Count(); count != 1 {
		t.Errorf("Count() after Load() = %d, want 1", count)
	}

	results, err := newRetriever.Search(ctx, []float32{1.0, 0.0, 0.0}, 1)
	if err != nil {
		t.Fatalf("Search() after Load() error = %v", err)
	}

	if len(results) != 1 || results[0].Chunk.ID != "1" {
		t.Error("Search() after Load() returned incorrect results")
	}
}

func TestFaissRetriever_SearchWithFilter(t *testing.T) {
	config := Config{
		Type:      "faiss",
		Dimension: 3,
		IndexType: "flat",
		Metric:    "l2",
	}

	retriever, err := NewFaissRetriever(config)
	if err != nil {
		t.Fatalf("NewFaissRetriever() error = %v", err)
	}
	defer retriever.Clear()

	ctx := context.Background()

	chunks := []models.Chunk{
		{
			ID:      "1",
			Content: "Go code",
			Metadata: models.ChunkMetadata{
				Language: "go",
			},
		},
		{
			ID:      "2",
			Content: "Python code",
			Metadata: models.ChunkMetadata{
				Language: "python",
			},
		},
	}

	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
		{0.9, 0.1, 0.0},
	}

	if err := retriever.Add(ctx, chunks, embeddings); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	filter := MetadataFilter{
		Language: "go",
	}

	results, err := retriever.SearchWithFilter(ctx, []float32{1.0, 0.0, 0.0}, 2, filter)
	if err != nil {
		t.Fatalf("SearchWithFilter() error = %v", err)
	}

	if len(results) != 1 {
		t.Errorf("SearchWithFilter() returned %d results, want 1", len(results))
	}

	if results[0].Chunk.Metadata.Language != "go" {
		t.Errorf("SearchWithFilter() returned wrong language: %s", results[0].Chunk.Metadata.Language)
	}
}

func TestFaissRetriever_Clear(t *testing.T) {
	config := Config{
		Type:      "faiss",
		Dimension: 3,
		IndexType: "flat",
		Metric:    "l2",
	}

	retriever, err := NewFaissRetriever(config)
	if err != nil {
		t.Fatalf("NewFaissRetriever() error = %v", err)
	}

	ctx := context.Background()

	chunks := []models.Chunk{
		{ID: "1", Content: "Test"},
	}
	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
	}

	if err := retriever.Add(ctx, chunks, embeddings); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	if err := retriever.Clear(); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}

	if count := retriever.Count(); count != 0 {
		t.Errorf("Count() after Clear() = %d, want 0", count)
	}
}
