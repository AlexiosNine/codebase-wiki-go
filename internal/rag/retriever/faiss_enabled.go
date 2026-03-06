// +build faiss

package retriever

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/DataIntelligenceCrew/go-faiss"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// IndexType FAISS 索引类型
type IndexType string

const (
	IndexTypeFlat IndexType = "Flat"
	IndexTypeIVF  IndexType = "IVF"
	IndexTypeHNSW IndexType = "HNSW"
)

// getMetricType 将字符串度量转换为 FAISS 度量类型
func getMetricType(metric DistanceMetric) int {
	if metric == MetricIP {
		return faiss.MetricInnerProduct
	}
	return faiss.MetricL2
}

// FaissRetriever FAISS 向量检索器
type FaissRetriever struct {
	dimension int
	indexType IndexType
	index     faiss.Index
	chunks    []models.Chunk
	idToIndex map[string]int
	metric    DistanceMetric
	mu        sync.RWMutex
}

// NewFaissRetriever 创建 FAISS 检索器
func NewFaissRetriever(config Config) (Retriever, error) {
	if config.Dimension <= 0 {
		return nil, fmt.Errorf("invalid dimension: %d", config.Dimension)
	}

	indexType := IndexType(config.IndexType)
	if indexType == "" {
		indexType = IndexTypeFlat
	}

	metric := getMetricType(DistanceMetric(config.Metric))

	var index faiss.Index
	var err error

	switch indexType {
	case IndexTypeFlat:
		if DistanceMetric(config.Metric) == MetricIP {
			index, err = faiss.NewIndexFlatIP(config.Dimension)
		} else {
			index, err = faiss.NewIndexFlatL2(config.Dimension)
		}
	case IndexTypeIVF, IndexTypeHNSW:
		description := string(indexType)
		index, err = faiss.IndexFactory(config.Dimension, description, metric)
	default:
		return nil, fmt.Errorf("unsupported index type: %s", indexType)
	}

	if err != nil {
		return nil, fmt.Errorf("create FAISS index: %w", err)
	}

	return &FaissRetriever{
		dimension: config.Dimension,
		indexType: indexType,
		index:     index,
		chunks:    make([]models.Chunk, 0),
		idToIndex: make(map[string]int),
		metric:    DistanceMetric(config.Metric),
	}, nil
}

// Add 添加向量到索引
func (r *FaissRetriever) Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if len(chunks) != len(embeddings) {
		return fmt.Errorf("chunks and embeddings length mismatch")
	}

	vectors := make([]float32, 0, len(embeddings)*r.dimension)
	for i, emb := range embeddings {
		if len(emb) != r.dimension {
			return fmt.Errorf("embedding[%d] dimension mismatch", i)
		}
		vectors = append(vectors, emb...)
	}

	if err := r.index.Add(vectors); err != nil {
		return fmt.Errorf("add to FAISS index: %w", err)
	}

	startIdx := len(r.chunks)
	for i, chunk := range chunks {
		r.chunks = append(r.chunks, chunk)
		r.idToIndex[chunk.ID] = startIdx + i
	}

	return nil
}

// Search 搜索最相似的向量
func (r *FaissRetriever) Search(ctx context.Context, queryEmbedding []float32, k int) ([]SearchResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if len(queryEmbedding) != r.dimension {
		return nil, fmt.Errorf("query embedding dimension mismatch")
	}

	if k > len(r.chunks) {
		k = len(r.chunks)
	}

	distances, indices, err := r.index.Search(queryEmbedding, int64(k))
	if err != nil {
		return nil, fmt.Errorf("FAISS search: %w", err)
	}

	results := make([]SearchResult, 0, k)
	for i := 0; i < k; i++ {
		idx := indices[i]
		if idx < 0 || int(idx) >= len(r.chunks) {
			continue
		}

		score := distances[i]
		if r.metric == MetricCosine {
			score = 1.0 - score
		}

		results = append(results, SearchResult{
			Chunk: r.chunks[idx],
			Score: score,
		})
	}

	return results, nil
}

// SearchWithFilter 带过滤条件的搜索
func (r *FaissRetriever) SearchWithFilter(ctx context.Context, queryEmbedding []float32, k int, filter MetadataFilter) ([]SearchResult, error) {
	allResults, err := r.Search(ctx, queryEmbedding, len(r.chunks))
	if err != nil {
		return nil, err
	}

	filtered := make([]SearchResult, 0, k)
	for _, result := range allResults {
		if filter.Match(result.Chunk.Metadata) {
			filtered = append(filtered, result)
			if len(filtered) >= k {
				break
			}
		}
	}

	return filtered, nil
}

// Delete 删除指定 ID 的向量
func (r *FaissRetriever) Delete(ctx context.Context, chunkIDs []string) error {
	return fmt.Errorf("FAISS does not support deletion")
}

// Save 保存索引到文件
func (r *FaissRetriever) Save(path string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if err := faiss.WriteIndex(r.index, path+".index"); err != nil {
		return fmt.Errorf("save FAISS index: %w", err)
	}

	data, err := json.Marshal(r.chunks)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	if err := os.WriteFile(path+".meta.json", data, 0644); err != nil {
		return fmt.Errorf("write metadata: %w", err)
	}

	return nil
}

// Load 从文件加载索引
func (r *FaissRetriever) Load(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	index, err := faiss.ReadIndex(path+".index", faiss.IOFlagMmap)
	if err != nil {
		return fmt.Errorf("load FAISS index: %w", err)
	}
	r.index = index

	data, err := os.ReadFile(path + ".meta.json")
	if err != nil {
		return fmt.Errorf("read metadata: %w", err)
	}

	if err := json.Unmarshal(data, &r.chunks); err != nil {
		return fmt.Errorf("unmarshal metadata: %w", err)
	}

	r.idToIndex = make(map[string]int)
	for i, chunk := range r.chunks {
		r.idToIndex[chunk.ID] = i
	}

	return nil
}

// Count 返回索引中的向量数量
func (r *FaissRetriever) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.chunks)
}

// Dimension 返回向量维度
func (r *FaissRetriever) Dimension() int {
	return r.dimension
}

// Type 返回检索器类型
func (r *FaissRetriever) Type() string {
	return "faiss"
}

// Clear 清空索引
func (r *FaissRetriever) Clear() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.index.Reset()
	r.chunks = make([]models.Chunk, 0)
	r.idToIndex = make(map[string]int)

	return nil
}
