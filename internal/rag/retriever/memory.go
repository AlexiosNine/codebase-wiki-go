package retriever

import (
	"container/heap"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// MemoryRetriever 实现基于内存的向量检索。
//
// 用途: 纯 Go 实现的向量检索器，无需外部依赖，适合作为 FAISS 的 fallback。
//
// 特点:
//   - 无 CGO 依赖
//   - 线程安全
//   - 支持持久化
//   - 适合小规模数据集（<10k 向量）
//
// 限制:
//   - O(n) 搜索复杂度
//   - 不适合大规模数据集
type MemoryRetriever struct {
	dimension  int
	chunks     []models.Chunk  // 存储文档块
	embeddings [][]float32     // 存储向量
	idToIndex  map[string]int  // ID 到索引的映射
	metric     DistanceMetric  // 距离度量
	distFunc   DistanceFunc    // 距离计算函数
	isSimilarity bool          // 是否为相似度（true）还是距离（false）
	mu         sync.RWMutex    // 并发保护
}

// NewMemoryRetriever 创建内存检索器实例。
//
// 参数:
//   - config: 检索器配置
//
// 返回:
//   - *MemoryRetriever: 检索器实例
//   - error: 创建失败时返回错误
func NewMemoryRetriever(config Config) (*MemoryRetriever, error) {
	if config.Dimension <= 0 {
		return nil, &RetrieverError{
			Code:    "invalid_dimension",
			Message: fmt.Sprintf("dimension must be positive, got %d", config.Dimension),
		}
	}

	metric := DistanceMetric(config.Metric)
	if metric == "" {
		metric = MetricL2 // 默认使用 L2 距离
	}

	distFunc, isSimilarity := GetDistanceFunc(metric)

	return &MemoryRetriever{
		dimension:    config.Dimension,
		chunks:       make([]models.Chunk, 0),
		embeddings:   make([][]float32, 0),
		idToIndex:    make(map[string]int),
		metric:       metric,
		distFunc:     distFunc,
		isSimilarity: isSimilarity,
	}, nil
}

// Add 添加文档及其向量到索引。
func (r *MemoryRetriever) Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	if len(chunks) != len(embeddings) {
		return &RetrieverError{
			Code:    "length_mismatch",
			Message: fmt.Sprintf("chunks length %d != embeddings length %d", len(chunks), len(embeddings)),
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for i, chunk := range chunks {
		embedding := embeddings[i]

		// 验证维度
		if len(embedding) != r.dimension {
			return &RetrieverError{
				Code:    "invalid_dimension",
				Message: fmt.Sprintf("embedding dimension %d != expected %d", len(embedding), r.dimension),
			}
		}

		// 检查是否已存在
		if existingIdx, exists := r.idToIndex[chunk.ID]; exists {
			// 更新现有文档
			r.chunks[existingIdx] = chunk
			r.embeddings[existingIdx] = embedding
		} else {
			// 添加新文档
			idx := len(r.chunks)
			r.chunks = append(r.chunks, chunk)
			r.embeddings = append(r.embeddings, embedding)
			r.idToIndex[chunk.ID] = idx
		}
	}

	return nil
}

// Search 执行 k-近邻搜索。
func (r *MemoryRetriever) Search(ctx context.Context, queryEmbedding []float32, k int) ([]SearchResult, error) {
	return r.SearchWithFilter(ctx, queryEmbedding, k, MetadataFilter{})
}

// SearchWithFilter 带元数据过滤的搜索。
func (r *MemoryRetriever) SearchWithFilter(ctx context.Context, queryEmbedding []float32, k int, filter MetadataFilter) ([]SearchResult, error) {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if k <= 0 {
		return nil, ErrInvalidK
	}

	if len(queryEmbedding) != r.dimension {
		return nil, &RetrieverError{
			Code:    "invalid_dimension",
			Message: fmt.Sprintf("query embedding dimension %d != expected %d", len(queryEmbedding), r.dimension),
		}
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.chunks) == 0 {
		return []SearchResult{}, nil
	}

	// 使用最小堆（距离）或最大堆（相似度）来维护 top-k
	h := &resultHeap{
		isSimilarity: r.isSimilarity,
		results:      make([]SearchResult, 0, k),
	}
	heap.Init(h)

	// 计算所有向量的距离/相似度
	for i, embedding := range r.embeddings {
		chunk := r.chunks[i]

		// 应用元数据过滤
		if !matchFilter(chunk, filter) {
			continue
		}

		score := r.distFunc(queryEmbedding, embedding)

		result := SearchResult{
			Chunk:    chunk,
			Score:    score,
			Distance: score,
		}

		if h.Len() < k {
			heap.Push(h, result)
		} else {
			// 如果当前结果比堆顶更好，替换堆顶
			if r.isSimilarity {
				// 相似度：当前 > 堆顶（最小值）
				if score > h.results[0].Score {
					heap.Pop(h)
					heap.Push(h, result)
				}
			} else {
				// 距离：当前 < 堆顶（最大值）
				if score < h.results[0].Score {
					heap.Pop(h)
					heap.Push(h, result)
				}
			}
		}
	}

	// 提取结果并排序
	results := make([]SearchResult, h.Len())
	for i := h.Len() - 1; i >= 0; i-- {
		results[i] = heap.Pop(h).(SearchResult)
	}

	return results, nil
}

// Delete 删除指定 ID 的文档。
func (r *MemoryRetriever) Delete(ctx context.Context, chunkIDs []string) error {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// 标记要删除的索引
	toDelete := make(map[int]bool)
	for _, id := range chunkIDs {
		if idx, exists := r.idToIndex[id]; exists {
			toDelete[idx] = true
			delete(r.idToIndex, id)
		}
	}

	if len(toDelete) == 0 {
		return nil
	}

	// 重建数组，跳过被删除的元素
	newChunks := make([]models.Chunk, 0, len(r.chunks)-len(toDelete))
	newEmbeddings := make([][]float32, 0, len(r.embeddings)-len(toDelete))
	newIDToIndex := make(map[string]int)

	for i, chunk := range r.chunks {
		if !toDelete[i] {
			newIdx := len(newChunks)
			newChunks = append(newChunks, chunk)
			newEmbeddings = append(newEmbeddings, r.embeddings[i])
			newIDToIndex[chunk.ID] = newIdx
		}
	}

	r.chunks = newChunks
	r.embeddings = newEmbeddings
	r.idToIndex = newIDToIndex

	return nil
}

// Save 持久化索引到磁盘。
func (r *MemoryRetriever) Save(path string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data := struct {
		Dimension  int              `json:"dimension"`
		Chunks     []models.Chunk   `json:"chunks"`
		Embeddings [][]float32      `json:"embeddings"`
		Metric     DistanceMetric   `json:"metric"`
	}{
		Dimension:  r.dimension,
		Chunks:     r.chunks,
		Embeddings: r.embeddings,
		Metric:     r.metric,
	}

	file, err := os.Create(path)
	if err != nil {
		return &RetrieverError{
			Code:    "save_failed",
			Message: "failed to create file",
			Err:     err,
		}
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if err := encoder.Encode(data); err != nil {
		return &RetrieverError{
			Code:    "save_failed",
			Message: "failed to encode data",
			Err:     err,
		}
	}

	return nil
}

// Load 从磁盘加载索引。
func (r *MemoryRetriever) Load(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	file, err := os.Open(path)
	if err != nil {
		return &RetrieverError{
			Code:    "load_failed",
			Message: "failed to open file",
			Err:     err,
		}
	}
	defer file.Close()

	var data struct {
		Dimension  int              `json:"dimension"`
		Chunks     []models.Chunk   `json:"chunks"`
		Embeddings [][]float32      `json:"embeddings"`
		Metric     DistanceMetric   `json:"metric"`
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return &RetrieverError{
			Code:    "load_failed",
			Message: "failed to decode data",
			Err:     err,
		}
	}

	// 验证维度
	if data.Dimension != r.dimension {
		return &RetrieverError{
			Code:    "dimension_mismatch",
			Message: fmt.Sprintf("loaded dimension %d != expected %d", data.Dimension, r.dimension),
		}
	}

	// 重建 ID 映射
	idToIndex := make(map[string]int)
	for i, chunk := range data.Chunks {
		idToIndex[chunk.ID] = i
	}

	r.chunks = data.Chunks
	r.embeddings = data.Embeddings
	r.idToIndex = idToIndex
	r.metric = data.Metric
	r.distFunc, r.isSimilarity = GetDistanceFunc(data.Metric)

	return nil
}

// Count 返回索引中的文档数量。
func (r *MemoryRetriever) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.chunks)
}

// Dimension 返回向量维度。
func (r *MemoryRetriever) Dimension() int {
	return r.dimension
}

// Type 返回检索器类型。
func (r *MemoryRetriever) Type() string {
	return "memory"
}

// Clear 清空索引。
func (r *MemoryRetriever) Clear() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.chunks = make([]models.Chunk, 0)
	r.embeddings = make([][]float32, 0)
	r.idToIndex = make(map[string]int)

	return nil
}

// matchFilter 检查文档块是否匹配过滤条件。
func matchFilter(chunk models.Chunk, filter MetadataFilter) bool {
	if filter.RepoURL != "" && chunk.Metadata.RepoURL != filter.RepoURL {
		return false
	}
	if filter.FilePath != "" && chunk.Metadata.FilePath != filter.FilePath {
		return false
	}
	if filter.Language != "" && chunk.Metadata.Language != filter.Language {
		return false
	}
	return true
}

// resultHeap 实现堆接口，用于维护 top-k 结果。
type resultHeap struct {
	isSimilarity bool
	results      []SearchResult
}

func (h resultHeap) Len() int { return len(h.results) }

func (h resultHeap) Less(i, j int) bool {
	if h.isSimilarity {
		// 相似度：最小堆（保留最大的 k 个）
		return h.results[i].Score < h.results[j].Score
	}
	// 距离：最大堆（保留最小的 k 个）
	return h.results[i].Score > h.results[j].Score
}

func (h resultHeap) Swap(i, j int) {
	h.results[i], h.results[j] = h.results[j], h.results[i]
}

func (h *resultHeap) Push(x interface{}) {
	h.results = append(h.results, x.(SearchResult))
}

func (h *resultHeap) Pop() interface{} {
	old := h.results
	n := len(old)
	x := old[n-1]
	h.results = old[0 : n-1]
	return x
}
