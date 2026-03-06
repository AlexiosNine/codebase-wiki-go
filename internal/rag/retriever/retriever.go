// Package retriever 提供向量检索功能。
//
// 该包实现了向量数据库的检索接口，支持 FAISS 和内存两种实现方式。
// 用于存储文档向量并执行相似度搜索。
package retriever

import (
	"context"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Retriever 定义向量检索接口。
//
// 用途: 存储文档向量并执行 k-近邻搜索，用于 RAG 系统的检索阶段。
//
// 实现者:
//   - FAISSRetriever: 使用 FAISS 库的高性能实现
//   - MemoryRetriever: 纯 Go 内存实现（fallback）
type Retriever interface {
	// Add 添加文档及其向量到索引
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - chunks: 文档块列表
	//   - embeddings: 对应的向量列表（长度必须与 chunks 相同）
	//
	// 返回:
	//   - error: 添加失败时返回错误
	Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error

	// Search 执行 k-近邻搜索
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - queryEmbedding: 查询向量
	//   - k: 返回的最近邻数量
	//
	// 返回:
	//   - []SearchResult: 搜索结果列表，按相似度排序
	//   - error: 搜索失败时返回错误
	Search(ctx context.Context, queryEmbedding []float32, k int) ([]SearchResult, error)

	// SearchWithFilter 带元数据过滤的搜索
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - queryEmbedding: 查询向量
	//   - k: 返回的最近邻数量
	//   - filter: 元数据过滤条件
	//
	// 返回:
	//   - []SearchResult: 过滤后的搜索结果
	//   - error: 搜索失败时返回错误
	SearchWithFilter(ctx context.Context, queryEmbedding []float32, k int, filter MetadataFilter) ([]SearchResult, error)

	// Delete 删除指定 ID 的文档
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - chunkIDs: 要删除的文档块 ID 列表
	//
	// 返回:
	//   - error: 删除失败时返回错误
	Delete(ctx context.Context, chunkIDs []string) error

	// Save 持久化索引到磁盘
	//
	// 参数:
	//   - path: 保存路径
	//
	// 返回:
	//   - error: 保存失败时返回错误
	Save(path string) error

	// Load 从磁盘加载索引
	//
	// 参数:
	//   - path: 加载路径
	//
	// 返回:
	//   - error: 加载失败时返回错误
	Load(path string) error

	// Count 返回索引中的文档数量
	Count() int

	// Dimension 返回向量维度
	Dimension() int

	// Type 返回检索器类型
	Type() string

	// Clear 清空索引
	Clear() error
}

// SearchResult 检索结果。
//
// 用途: 表示单个搜索结果，包含文档块和相似度分数。
type SearchResult struct {
	Chunk    models.Chunk // 文档块
	Score    float32      // 相似度分数（越高越相似）
	Distance float32      // 原始距离值（L2 距离或内积）
}

// MetadataFilter 元数据过滤器。
//
// 用途: 根据元数据过滤搜索结果。
//
// 字段说明:
//   - RepoURL: 仓库 URL 过滤（精确匹配）
//   - FilePath: 文件路径过滤（前缀匹配）
//   - Language: 编程语言过滤（精确匹配）
type MetadataFilter struct {
	RepoURL  string // 仓库 URL 过滤
	FilePath string // 文件路径过滤
	Language string // 编程语言过滤
}

// Match 检查元数据是否匹配过滤条件
func (f MetadataFilter) Match(meta models.ChunkMetadata) bool {
	if f.RepoURL != "" && meta.RepoURL != f.RepoURL {
		return false
	}
	if f.FilePath != "" && meta.FilePath != f.FilePath {
		return false
	}
	if f.Language != "" && meta.Language != f.Language {
		return false
	}
	return true
}

// Config 检索器配置。
//
// 用途: 创建 Retriever 实例时传递配置参数。
type Config struct {
	Type      string // faiss, memory
	Dimension int    // 向量维度
	IndexType string // flat, ivf, hnsw
	Metric    string // l2, ip (inner product), cosine
	CacheDir  string // 索引缓存目录

	// FAISS IVF 参数
	NClusters int // IVF 聚类数量
	NProbe    int // IVF 搜索时探测的聚类数

	// FAISS HNSW 参数
	M               int // HNSW 每层的连接数
	EfConstruction  int // HNSW 构建时的搜索深度
	EfSearch        int // HNSW 搜索时的深度
}

// IndexMetadata 索引元数据。
//
// 用途: 存储索引的元信息，用于验证和版本控制。
type IndexMetadata struct {
	Dimension int       // 向量维度
	Count     int       // 文档数量
	IndexType string    // 索引类型
	Metric    string    // 距离度量
	CreatedAt time.Time // 创建时间
	UpdatedAt time.Time // 更新时间
	Version   string    // 索引版本
}

// 常见错误定义
var (
	// ErrNotFound 文档未找到错误
	ErrNotFound = &RetrieverError{Code: "not_found", Message: "document not found"}

	// ErrInvalidDimension 维度不匹配错误
	ErrInvalidDimension = &RetrieverError{Code: "invalid_dimension", Message: "vector dimension mismatch"}

	// ErrIndexNotLoaded 索引未加载错误
	ErrIndexNotLoaded = &RetrieverError{Code: "index_not_loaded", Message: "index not loaded"}

	// ErrEmptyIndex 空索引错误
	ErrEmptyIndex = &RetrieverError{Code: "empty_index", Message: "index is empty"}

	// ErrInvalidK k 值无效错误
	ErrInvalidK = &RetrieverError{Code: "invalid_k", Message: "k must be positive"}

	// ErrUnsupportedType 不支持的类型错误
	ErrUnsupportedType = &RetrieverError{Code: "unsupported_type", Message: "unsupported retriever type"}
)

// RetrieverError 定义检索器错误类型。
type RetrieverError struct {
	Code    string // 错误代码
	Message string // 错误信息
	Err     error  // 原始错误
}

// Error 实现 error 接口。
func (e *RetrieverError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap 返回原始错误。
func (e *RetrieverError) Unwrap() error {
	return e.Err
}
