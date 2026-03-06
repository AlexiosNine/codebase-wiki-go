package retriever

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

func TestNewMemoryRetriever(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config with L2",
			config: Config{
				Type:      "memory",
				Dimension: 768,
				Metric:    "l2",
			},
			wantErr: false,
		},
		{
			name: "valid config with cosine",
			config: Config{
				Type:      "memory",
				Dimension: 1536,
				Metric:    "cosine",
			},
			wantErr: false,
		},
		{
			name: "invalid dimension",
			config: Config{
				Type:      "memory",
				Dimension: 0,
			},
			wantErr: true,
		},
		{
			name: "negative dimension",
			config: Config{
				Type:      "memory",
				Dimension: -1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			retriever, err := NewMemoryRetriever(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewMemoryRetriever() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if retriever == nil {
					t.Error("NewMemoryRetriever() returned nil retriever")
				}
				if retriever.Type() != "memory" {
					t.Errorf("Type() = %v, want memory", retriever.Type())
				}
				if retriever.Dimension() != tt.config.Dimension {
					t.Errorf("Dimension() = %v, want %v", retriever.Dimension(), tt.config.Dimension)
				}
			}
		})
	}
}

func TestMemoryRetriever_Add(t *testing.T) {
	retriever, err := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
		Metric:    "l2",
	})
	if err != nil {
		t.Fatalf("Failed to create retriever: %v", err)
	}

	ctx := context.Background()

	chunks := []models.Chunk{
		{ID: "1", Content: "test1", Metadata: models.ChunkMetadata{FilePath: "file1.go"}},
		{ID: "2", Content: "test2", Metadata: models.ChunkMetadata{FilePath: "file2.go"}},
	}

	embeddings := [][]float32{
		{1.0, 2.0, 3.0},
		{4.0, 5.0, 6.0},
	}

	err = retriever.Add(ctx, chunks, embeddings)
	if err != nil {
		t.Errorf("Add() error = %v", err)
	}

	if retriever.Count() != 2 {
		t.Errorf("Count() = %v, want 2", retriever.Count())
	}
}

func TestMemoryRetriever_Add_DimensionMismatch(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
	})

	ctx := context.Background()
	chunks := []models.Chunk{{ID: "1", Content: "test"}}
	embeddings := [][]float32{{1.0, 2.0}} // 维度不匹配

	err := retriever.Add(ctx, chunks, embeddings)
	if err == nil {
		t.Error("Add() should return error for dimension mismatch")
	}
}

func TestMemoryRetriever_Add_LengthMismatch(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
	})

	ctx := context.Background()
	chunks := []models.Chunk{{ID: "1"}, {ID: "2"}}
	embeddings := [][]float32{{1.0, 2.0, 3.0}} // 长度不匹配

	err := retriever.Add(ctx, chunks, embeddings)
	if err == nil {
		t.Error("Add() should return error for length mismatch")
	}
}

func TestMemoryRetriever_Search(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
		Metric:    "l2",
	})

	ctx := context.Background()

	// 添加测试数据
	chunks := []models.Chunk{
		{ID: "1", Content: "apple", Metadata: models.ChunkMetadata{FilePath: "fruits.txt"}},
		{ID: "2", Content: "banana", Metadata: models.ChunkMetadata{FilePath: "fruits.txt"}},
		{ID: "3", Content: "car", Metadata: models.ChunkMetadata{FilePath: "vehicles.txt"}},
	}

	embeddings := [][]float32{
		{1.0, 0.0, 0.0}, // apple
		{0.9, 0.1, 0.0}, // banana (similar to apple)
		{0.0, 0.0, 1.0}, // car (different)
	}

	retriever.Add(ctx, chunks, embeddings)

	// 搜索与 apple 相似的文档
	query := []float32{1.0, 0.0, 0.0}
	results, err := retriever.Search(ctx, query, 2)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Search() returned %d results, want 2", len(results))
	}

	// 第一个结果应该是 apple（距离最小）
	if results[0].Chunk.ID != "1" {
		t.Errorf("First result ID = %v, want 1", results[0].Chunk.ID)
	}
}

func TestMemoryRetriever_SearchWithFilter(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
		Metric:    "l2",
	})

	ctx := context.Background()

	chunks := []models.Chunk{
		{ID: "1", Content: "apple", Metadata: models.ChunkMetadata{FilePath: "fruits.txt", Language: "en"}},
		{ID: "2", Content: "banana", Metadata: models.ChunkMetadata{FilePath: "fruits.txt", Language: "en"}},
		{ID: "3", Content: "car", Metadata: models.ChunkMetadata{FilePath: "vehicles.txt", Language: "en"}},
	}

	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
		{0.9, 0.1, 0.0},
		{0.0, 0.0, 1.0},
	}

	retriever.Add(ctx, chunks, embeddings)

	// 只搜索 fruits.txt 文件
	query := []float32{1.0, 0.0, 0.0}
	filter := MetadataFilter{FilePath: "fruits.txt"}
	results, err := retriever.SearchWithFilter(ctx, query, 3, filter)
	if err != nil {
		t.Fatalf("SearchWithFilter() error = %v", err)
	}

	if len(results) != 2 {
		t.Errorf("SearchWithFilter() returned %d results, want 2", len(results))
	}

	// 所有结果都应该来自 fruits.txt
	for _, result := range results {
		if result.Chunk.Metadata.FilePath != "fruits.txt" {
			t.Errorf("Result FilePath = %v, want fruits.txt", result.Chunk.Metadata.FilePath)
		}
	}
}

func TestMemoryRetriever_Delete(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
	})

	ctx := context.Background()

	chunks := []models.Chunk{
		{ID: "1", Content: "test1"},
		{ID: "2", Content: "test2"},
		{ID: "3", Content: "test3"},
	}

	embeddings := [][]float32{
		{1.0, 0.0, 0.0},
		{0.0, 1.0, 0.0},
		{0.0, 0.0, 1.0},
	}

	retriever.Add(ctx, chunks, embeddings)

	// 删除 ID 2
	err := retriever.Delete(ctx, []string{"2"})
	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}

	if retriever.Count() != 2 {
		t.Errorf("Count() after delete = %v, want 2", retriever.Count())
	}

	// 搜索应该不包含已删除的文档
	results, _ := retriever.Search(ctx, []float32{0.0, 1.0, 0.0}, 3)
	for _, result := range results {
		if result.Chunk.ID == "2" {
			t.Error("Search() returned deleted document")
		}
	}
}

func TestMemoryRetriever_SaveLoad(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	indexPath := filepath.Join(tmpDir, "test_index.json")

	// 创建并填充检索器
	retriever1, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
		Metric:    "l2",
	})

	ctx := context.Background()
	chunks := []models.Chunk{
		{ID: "1", Content: "test1"},
		{ID: "2", Content: "test2"},
	}
	embeddings := [][]float32{
		{1.0, 2.0, 3.0},
		{4.0, 5.0, 6.0},
	}
	retriever1.Add(ctx, chunks, embeddings)

	// 保存
	err := retriever1.Save(indexPath)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// 验证文件存在
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		t.Error("Save() did not create file")
	}

	// 创建新检索器并加载
	retriever2, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
		Metric:    "l2",
	})

	err = retriever2.Load(indexPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// 验证数据一致
	if retriever2.Count() != retriever1.Count() {
		t.Errorf("Loaded count = %v, want %v", retriever2.Count(), retriever1.Count())
	}

	// 验证搜索结果一致
	query := []float32{1.0, 2.0, 3.0}
	results1, _ := retriever1.Search(ctx, query, 2)
	results2, _ := retriever2.Search(ctx, query, 2)

	if len(results1) != len(results2) {
		t.Errorf("Search results length mismatch: %d vs %d", len(results1), len(results2))
	}
}

func TestMemoryRetriever_Clear(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
	})

	ctx := context.Background()
	chunks := []models.Chunk{{ID: "1", Content: "test"}}
	embeddings := [][]float32{{1.0, 2.0, 3.0}}
	retriever.Add(ctx, chunks, embeddings)

	err := retriever.Clear()
	if err != nil {
		t.Errorf("Clear() error = %v", err)
	}

	if retriever.Count() != 0 {
		t.Errorf("Count() after clear = %v, want 0", retriever.Count())
	}
}

func TestMemoryRetriever_ContextCancellation(t *testing.T) {
	retriever, _ := NewMemoryRetriever(Config{
		Type:      "memory",
		Dimension: 3,
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	chunks := []models.Chunk{{ID: "1", Content: "test"}}
	embeddings := [][]float32{{1.0, 2.0, 3.0}}

	err := retriever.Add(ctx, chunks, embeddings)
	if err != context.Canceled {
		t.Errorf("Add() with cancelled context should return context.Canceled, got %v", err)
	}

	_, err = retriever.Search(ctx, []float32{1.0, 2.0, 3.0}, 1)
	if err != context.Canceled {
		t.Errorf("Search() with cancelled context should return context.Canceled, got %v", err)
	}
}
