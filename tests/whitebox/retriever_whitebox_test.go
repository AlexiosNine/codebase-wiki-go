package whitebox

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRetriever_Add 测试添加向量。
func TestRetriever_Add(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)
	require.NotNil(t, ret)

	// 创建测试数据
	chunks := []models.Chunk{
		{
			ID:      "chunk1",
			Content: "Test content 1",
			Metadata: models.ChunkMetadata{
				FilePath: "test1.go",
				Language: "go",
			},
		},
		{
			ID:      "chunk2",
			Content: "Test content 2",
			Metadata: models.ChunkMetadata{
				FilePath: "test2.go",
				Language: "go",
			},
		},
	}

	embeddings := [][]float32{
		make([]float32, 128),
		make([]float32, 128),
	}

	// 初始化向量
	for i := 0; i < 128; i++ {
		embeddings[0][i] = float32(i) / 128.0
		embeddings[1][i] = float32(127-i) / 128.0
	}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)

	assert.Equal(t, 2, ret.Count())
}

// TestRetriever_Search 测试 k-近邻搜索。
func TestRetriever_Search(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加测试数据
	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Content about servers"},
		{ID: "chunk2", Content: "Content about databases"},
		{ID: "chunk3", Content: "Content about networks"},
	}

	embeddings := [][]float32{
		make([]float32, 128),
		make([]float32, 128),
		make([]float32, 128),
	}

	// 创建不同的向量
	for i := 0; i < 128; i++ {
		embeddings[0][i] = float32(i) / 128.0
		embeddings[1][i] = float32(i) / 256.0
		embeddings[2][i] = float32(127-i) / 128.0
	}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)

	// 搜索
	queryEmbedding := make([]float32, 128)
	for i := 0; i < 128; i++ {
		queryEmbedding[i] = float32(i) / 128.0
	}

	results, err := ret.Search(ctx, queryEmbedding, 2)
	require.NoError(t, err)
	require.Len(t, results, 2)

	// 验证结果
	assert.Equal(t, "chunk1", results[0].Chunk.ID, "Most similar should be chunk1")
	assert.Greater(t, results[0].Score, results[1].Score, "First result should have higher score")
}

// TestRetriever_SearchWithFilter 测试带过滤的搜索。
func TestRetriever_SearchWithFilter(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加不同语言的文档
	chunks := []models.Chunk{
		{
			ID:      "go1",
			Content: "Go content",
			Metadata: models.ChunkMetadata{
				FilePath: "test.go",
				Language: "go",
			},
		},
		{
			ID:      "py1",
			Content: "Python content",
			Metadata: models.ChunkMetadata{
				FilePath: "test.py",
				Language: "python",
			},
		},
		{
			ID:      "go2",
			Content: "More Go content",
			Metadata: models.ChunkMetadata{
				FilePath: "main.go",
				Language: "go",
			},
		},
	}

	embeddings := make([][]float32, 3)
	for i := 0; i < 3; i++ {
		embeddings[i] = make([]float32, 128)
		for j := 0; j < 128; j++ {
			embeddings[i][j] = float32(i*j) / 128.0
		}
	}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)

	// 搜索只返回 Go 文件
	queryEmbedding := make([]float32, 128)
	filter := retriever.MetadataFilter{
		Language: "go",
	}

	results, err := ret.SearchWithFilter(ctx, queryEmbedding, 5, filter)
	require.NoError(t, err)

	// 验证只返回 Go 文件
	for _, result := range results {
		assert.Equal(t, "go", result.Chunk.Metadata.Language)
	}
}

// TestRetriever_Delete 测试删除文档。
func TestRetriever_Delete(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加数据
	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Content 1"},
		{ID: "chunk2", Content: "Content 2"},
		{ID: "chunk3", Content: "Content 3"},
	}

	embeddings := make([][]float32, 3)
	for i := 0; i < 3; i++ {
		embeddings[i] = make([]float32, 128)
	}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)
	assert.Equal(t, 3, ret.Count())

	// 删除一个文档
	err = ret.Delete(ctx, []string{"chunk2"})
	require.NoError(t, err)
	assert.Equal(t, 2, ret.Count())

	// 删除多个文档
	err = ret.Delete(ctx, []string{"chunk1", "chunk3"})
	require.NoError(t, err)
	assert.Equal(t, 0, ret.Count())
}

// TestRetriever_SaveLoad 测试持久化和加载。
func TestRetriever_SaveLoad(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-retriever-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	indexPath := filepath.Join(tmpDir, "test_index.json")

	// 创建并保存
	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret1, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Test content 1"},
		{ID: "chunk2", Content: "Test content 2"},
	}

	embeddings := make([][]float32, 2)
	for i := 0; i < 2; i++ {
		embeddings[i] = make([]float32, 128)
		for j := 0; j < 128; j++ {
			embeddings[i][j] = float32(i*j) / 128.0
		}
	}

	err = ret1.Add(ctx, chunks, embeddings)
	require.NoError(t, err)

	err = ret1.Save(indexPath)
	require.NoError(t, err)
	assert.FileExists(t, indexPath)

	// 加载
	ret2, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	err = ret2.Load(indexPath)
	require.NoError(t, err)
	assert.Equal(t, ret1.Count(), ret2.Count())

	// 验证搜索结果一致
	queryEmbedding := make([]float32, 128)
	results1, err := ret1.Search(ctx, queryEmbedding, 2)
	require.NoError(t, err)

	results2, err := ret2.Search(ctx, queryEmbedding, 2)
	require.NoError(t, err)

	assert.Equal(t, len(results1), len(results2))
	for i := range results1 {
		assert.Equal(t, results1[i].Chunk.ID, results2[i].Chunk.ID)
	}
}

// TestRetriever_Clear 测试清空索引。
func TestRetriever_Clear(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加数据
	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Content 1"},
	}
	embeddings := [][]float32{make([]float32, 128)}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)
	assert.Equal(t, 1, ret.Count())

	// 清空
	err = ret.Clear()
	require.NoError(t, err)
	assert.Equal(t, 0, ret.Count())
}

// TestRetriever_InvalidDimension 测试维度不匹配。
func TestRetriever_InvalidDimension(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 尝试添加错误维度的向量
	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Content 1"},
	}
	embeddings := [][]float32{make([]float32, 64)} // 错误维度

	err = ret.Add(ctx, chunks, embeddings)
	assert.Error(t, err, "Should reject wrong dimension")
}

// TestRetriever_EmptySearch 测试空索引搜索。
func TestRetriever_EmptySearch(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	queryEmbedding := make([]float32, 128)
	results, err := ret.Search(ctx, queryEmbedding, 5)
	require.NoError(t, err)
	assert.Empty(t, results, "Empty index should return empty results")
}

// TestRetriever_LargeK 测试大 k 值。
func TestRetriever_LargeK(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加 5 个文档
	chunks := make([]models.Chunk, 5)
	embeddings := make([][]float32, 5)
	for i := 0; i < 5; i++ {
		chunks[i] = models.Chunk{
			ID:      string(rune('a' + i)),
			Content: "Content " + string(rune('a'+i)),
		}
		embeddings[i] = make([]float32, 128)
	}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)

	// 请求 k=100，但只有 5 个文档
	queryEmbedding := make([]float32, 128)
	results, err := ret.Search(ctx, queryEmbedding, 100)
	require.NoError(t, err)
	assert.Len(t, results, 5, "Should return all available documents")
}

// TestRetriever_DifferentMetrics 测试不同距离度量。
func TestRetriever_DifferentMetrics(t *testing.T) {
	ctx := context.Background()

	metrics := []string{"cosine", "l2", "ip"}

	for _, metric := range metrics {
		t.Run(metric, func(t *testing.T) {
			config := retriever.Config{
				Type:      "memory",
				Dimension: 128,
				Metric:    metric,
			}

			ret, err := retriever.NewRetriever(config)
			require.NoError(t, err)

			chunks := []models.Chunk{
				{ID: "chunk1", Content: "Content 1"},
			}
			embeddings := [][]float32{make([]float32, 128)}

			err = ret.Add(ctx, chunks, embeddings)
			require.NoError(t, err)

			queryEmbedding := make([]float32, 128)
			results, err := ret.Search(ctx, queryEmbedding, 1)
			require.NoError(t, err)
			assert.Len(t, results, 1)
		})
	}
}

// TestRetriever_ConcurrentAccess 测试并发访问。
func TestRetriever_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加初始数据
	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Content 1"},
	}
	embeddings := [][]float32{make([]float32, 128)}
	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)

	// 并发搜索
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			queryEmbedding := make([]float32, 128)
			_, err := ret.Search(ctx, queryEmbedding, 1)
			assert.NoError(t, err)
			done <- true
		}()
	}

	// 等待所有 goroutine 完成
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestRetriever_UpdateExisting 测试更新已存在的文档。
func TestRetriever_UpdateExisting(t *testing.T) {
	ctx := context.Background()

	config := retriever.Config{
		Type:      "memory",
		Dimension: 128,
		Metric:    "cosine",
	}

	ret, err := retriever.NewRetriever(config)
	require.NoError(t, err)

	// 添加文档
	chunks := []models.Chunk{
		{ID: "chunk1", Content: "Original content"},
	}
	embeddings := [][]float32{make([]float32, 128)}

	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)
	assert.Equal(t, 1, ret.Count())

	// 更新同一个文档
	chunks[0].Content = "Updated content"
	err = ret.Add(ctx, chunks, embeddings)
	require.NoError(t, err)
	assert.Equal(t, 1, ret.Count(), "Should still have 1 document after update")
}
