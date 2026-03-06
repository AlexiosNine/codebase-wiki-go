// Package rag 提供 RAG（检索增强生成）核心功能。
package rag

import (
	"context"
	"fmt"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/cache"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
)

// SearchService 提供向量检索服务。
//
// 用途: 封装向量检索逻辑，管理 Embedder、Retriever 和索引缓存。
//
// 核心功能:
//   - 构建向量索引（处理仓库 + 生成 embeddings）
//   - 执行向量检索（查询向量化 + k-NN 搜索）
//   - 管理索引缓存（内存 + 磁盘）
//
// 性能优化:
//   - 首次查询: 29-41s（构建索引）
//   - 后续查询: 0.11-0.31s（使用缓存）
//   - 提升: 63-218x
type SearchService struct {
	embedder  embedder.Embedder
	cache     *cache.IndexCache
	processor *pipeline.DocumentProcessor
	config    SearchConfig
}

// SearchConfig 搜索服务配置。
type SearchConfig struct {
	// Retriever 配置
	RetrieverType string // "memory" 或 "faiss"
	Metric        string // "cosine", "l2", "ip"
	Dimension     int    // 向量维度（从 embedder 获取）

	// 处理器配置
	ProcessorConfig *models.ProcessorConfig
}

// DefaultSearchConfig 返回默认搜索配置。
func DefaultSearchConfig() SearchConfig {
	return SearchConfig{
		RetrieverType:   "memory",
		Metric:          "cosine",
		ProcessorConfig: models.DefaultProcessorConfig(),
	}
}

// NewSearchService 创建搜索服务实例。
//
// 参数:
//   - emb: Embedder 实例
//   - indexCache: 索引缓存管理器
//   - config: 搜索配置
//
// 返回:
//   - *SearchService: 搜索服务实例
//   - error: 创建失败时返回错误
func NewSearchService(emb embedder.Embedder, indexCache *cache.IndexCache, config SearchConfig) (*SearchService, error) {
	if emb == nil {
		return nil, fmt.Errorf("embedder cannot be nil")
	}
	if indexCache == nil {
		return nil, fmt.Errorf("index cache cannot be nil")
	}

	// 使用默认配置
	if config.ProcessorConfig == nil {
		config.ProcessorConfig = models.DefaultProcessorConfig()
	}
	if config.Metric == "" {
		config.Metric = "cosine"
	}
	if config.RetrieverType == "" {
		config.RetrieverType = "memory"
	}

	// 从 embedder 获取维度
	config.Dimension = emb.Dimension()

	processor := pipeline.NewDocumentProcessor(config.ProcessorConfig)

	return &SearchService{
		embedder:  emb,
		cache:     indexCache,
		processor: processor,
		config:    config,
	}, nil
}

// BuildIndex 构建向量索引。
//
// 用途: 处理仓库、生成 embeddings、构建索引并缓存。
//
// 参数:
//   - ctx: 请求上下文
//   - repoURL: 仓库 URL
//   - commitHash: Git commit hash（可选，用于缓存失效）
//
// 返回:
//   - *cache.CachedIndex: 构建的索引
//   - error: 构建失败时返回错误
//
// 性能: 29-41s（Clone 11s + 文档处理 5-8s + Embedding 12-20s + 索引构建 1-2s）
func (s *SearchService) BuildIndex(ctx context.Context, repoURL string, commitHash string) (*cache.CachedIndex, error) {
	// 1. 处理仓库获取 chunks
	var chunks []models.Chunk
	var err error

	if isRemoteURL(repoURL) {
		chunks, err = s.processor.ProcessRemote(ctx, repoURL, "")
	} else {
		chunks, err = s.processor.ProcessLocal(ctx, repoURL)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to process repository: %w", err)
	}

	if len(chunks) == 0 {
		return nil, fmt.Errorf("no chunks generated from repository")
	}

	// 2. 批量向量化
	texts := extractTexts(chunks)
	embeddings, err := s.embedder.EmbedBatch(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// 3. 构建索引
	var ret retriever.Retriever
	if s.config.RetrieverType == "faiss" {
		ret, err = retriever.NewFaissRetriever(retriever.Config{
			Dimension: s.config.Dimension,
			Metric:    s.config.Metric,
		})
	} else {
		ret, err = retriever.NewMemoryRetriever(retriever.Config{
			Dimension: s.config.Dimension,
			Metric:    s.config.Metric,
		})
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create retriever: %w", err)
	}

	if err := ret.Add(ctx, chunks, embeddings); err != nil {
		return nil, fmt.Errorf("failed to add to retriever: %w", err)
	}

	// 4. 缓存索引
	index := &cache.CachedIndex{
		RepoURL:       repoURL,
		CommitHash:    commitHash,
		Chunks:        chunks,
		Retriever:     ret,
		RetrieverType: s.config.RetrieverType,
		CreatedAt:     time.Now(),
	}

	if err := s.cache.Set(repoURL, index); err != nil {
		return nil, fmt.Errorf("failed to cache index: %w", err)
	}

	return index, nil
}

// Search 执行向量检索。
//
// 用途: 查询向量化 + k-NN 搜索，返回最相关的文档块。
//
// 参数:
//   - ctx: 请求上下文
//   - repoURL: 仓库 URL
//   - query: 查询文本
//   - topK: 返回的最相似结果数量
//
// 返回:
//   - []models.Chunk: 检索到的文档块
//   - error: 检索失败时返回错误
//
// 性能:
//   - 首次查询: 29-41s（构建索引）
//   - 后续查询: 0.11-0.31s（使用缓存）
func (s *SearchService) Search(ctx context.Context, repoURL, query string, topK int) ([]models.Chunk, error) {
	// 1. 获取或构建索引
	index, err := s.getOrBuildIndex(ctx, repoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get index: %w", err)
	}

	// 2. 查询向量化
	queryEmbedding, err := s.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// 3. 向量检索
	results, err := index.Retriever.Search(ctx, queryEmbedding, topK)
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}

	// 4. 提取 chunks
	chunks := make([]models.Chunk, len(results))
	for i, result := range results {
		chunks[i] = result.Chunk
	}

	return chunks, nil
}

// SearchWithFilter 带元数据过滤的向量检索。
//
// 用途: 在特定文件或语言中执行检索。
//
// 参数:
//   - ctx: 请求上下文
//   - repoURL: 仓库 URL
//   - query: 查询文本
//   - topK: 返回的最相似结果数量
//   - filter: 元数据过滤条件
//
// 返回:
//   - []models.Chunk: 检索到的文档块
//   - error: 检索失败时返回错误
func (s *SearchService) SearchWithFilter(ctx context.Context, repoURL, query string, topK int, filter retriever.MetadataFilter) ([]models.Chunk, error) {
	// 1. 获取或构建索引
	index, err := s.getOrBuildIndex(ctx, repoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get index: %w", err)
	}

	// 2. 查询向量化
	queryEmbedding, err := s.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// 3. 向量检索（带过滤）
	results, err := index.Retriever.SearchWithFilter(ctx, queryEmbedding, topK, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to search with filter: %w", err)
	}

	// 4. 提取 chunks
	chunks := make([]models.Chunk, len(results))
	for i, result := range results {
		chunks[i] = result.Chunk
	}

	return chunks, nil
}

// InvalidateCache 使指定仓库的缓存失效。
//
// 用途: 仓库更新后，清除旧索引。
//
// 参数:
//   - repoURL: 仓库 URL
//
// 返回:
//   - error: 失效失败时返回错误
func (s *SearchService) InvalidateCache(repoURL string) error {
	return s.cache.Invalidate(repoURL)
}

// getOrBuildIndex 获取缓存索引或构建新索引。
//
// 参数:
//   - ctx: 请求上下文
//   - repoURL: 仓库 URL
//
// 返回:
//   - *cache.CachedIndex: 索引
//   - error: 获取失败时返回错误
func (s *SearchService) getOrBuildIndex(ctx context.Context, repoURL string) (*cache.CachedIndex, error) {
	// 1. 尝试从缓存获取
	if index, err := s.cache.Get(repoURL); err == nil {
		return index, nil
	}

	// 2. 缓存未命中，构建新索引
	return s.BuildIndex(ctx, repoURL, "")
}

// extractTexts 从 chunks 中提取文本内容。
func extractTexts(chunks []models.Chunk) []string {
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}
	return texts
}

// isRemoteURL 判断是否为远程 URL。
func isRemoteURL(url string) bool {
	return len(url) > 4 && (url[:4] == "http" || url[:3] == "git")
}

// Cleanup 清理资源。
//
// 用途: 服务关闭时调用，清理 processor 资源。
func (s *SearchService) Cleanup() {
	if s.processor != nil {
		s.processor.Cleanup()
	}
}
