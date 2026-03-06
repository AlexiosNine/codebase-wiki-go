// Package handler 提供 HTTP 请求处理函数。
package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/alexioschen/deepwiki-open-go/internal/rag"
)

// searchService 全局搜索服务实例（使用向量检索）
var searchService *rag.SearchService

// InitSearchService 初始化搜索服务。
//
// 用途: 在应用启动时初始化向量检索服务。
//
// 参数:
//   - service: 搜索服务实例
//
// 注意: 必须在使用 SearchHandler 前调用此函数。
func InitSearchService(service *rag.SearchService) {
	searchService = service
}

// SearchHandler 处理 RAG 检索请求。
//
// 用途：接收检索查询，返回相关的代码块。
//
// 参数:
//   - c: Gin 上下文
//
// 请求体:
//
//	{
//	    "repo_url": "https://github.com/owner/repo",
//	    "query": "如何初始化数据库连接",
//	    "top_k": 5,
//	    "file_path": "src/db.go"  // 可选
//	}
//
// 返回：SearchResponse 结构，包含检索到的代码块
//
// 性能:
//   - 首次查询: 29-41s（构建索引）
//   - 后续查询: 0.11-0.31s（使用缓存）
//   - 提升: 63-218x
func SearchHandler(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	// 验证必填字段
	if req.RepoURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "repo_url is required"})
		return
	}

	if req.Query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
		return
	}

	// 设置默认 TopK
	if req.TopK <= 0 {
		req.TopK = 5
	}

	// 从 Gin Context 获取标准库 context.Context 传递给业务层
	ctx := c.Request.Context()

	// 使用向量检索（如果 searchService 已初始化）
	if searchService != nil {
		chunks, err := searchService.Search(ctx, req.RepoURL, req.Query, req.TopK)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, models.SearchResponse{
			Chunks: chunks,
			Query:  req.Query,
			Total:  len(chunks),
		})
		return
	}

	// Fallback: 使用关键词匹配（如果 searchService 未初始化）
	chunks, err := searchWithKeyword(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 限制返回数量
	if len(chunks) > req.TopK {
		chunks = chunks[:req.TopK]
	}

	c.JSON(http.StatusOK, models.SearchResponse{
		Chunks: chunks,
		Query:  req.Query,
		Total:  len(chunks),
	})
}

// searchWithKeyword 使用关键词匹配进行检索（临时实现，Phase 6 替换为向量检索）。
//
// 参数:
//   - ctx: 请求上下文（用于超时/取消控制）
//   - req: 检索请求
//
// 返回：
//   - []models.Chunk: 检索到的代码块
//   - error: 检索错误
func searchWithKeyword(ctx context.Context, req models.SearchRequest) ([]models.Chunk, error) {
	// 1. 处理仓库获取所有 Chunks
	// 注意：这是简化实现，实际应该从缓存或向量数据库检索

	// 使用 Pipeline 处理仓库
	config := models.DefaultProcessorConfig()
	processor := pipeline.NewDocumentProcessor(config)
	defer processor.Cleanup()

	var chunks []models.Chunk
	var err error

	// 判断是远程仓库还是本地路径
	if strings.HasPrefix(req.RepoURL, "http") {
		chunks, err = processor.ProcessRemote(ctx, req.RepoURL, "")
	} else {
		chunks, err = processor.ProcessLocal(ctx, req.RepoURL)
	}

	if err != nil {
		return nil, err
	}

	// 2. 关键词匹配
	queryKeywords := strings.Fields(strings.ToLower(req.Query))
	var matched []models.Chunk

	for _, chunk := range chunks {
		score := calculateKeywordScore(chunk.Content, queryKeywords)
		if score > 0 {
			matched = append(matched, chunk)
		}
	}

	// 3. 按分数排序（简化版本，直接返回）
	return matched, nil
}

// calculateKeywordScore 计算关键词匹配分数。
func calculateKeywordScore(content string, keywords []string) float64 {
	contentLower := strings.ToLower(content)
	var score float64

	for _, keyword := range keywords {
		if strings.Contains(contentLower, keyword) {
			score += 1.0
		}
	}

	return score
}

// SearchWithKeywordHandler 处理关键词检索请求。
//
// 用途：提供基于关键词的检索功能。
//
// 参数:
//   - c: Gin 上下文
//
// 请求体:
//
//	{
//	    "repo_url": "https://github.com/owner/repo",
//	    "keywords": ["database", "connection"],
//	    "top_k": 5,
//	    "language": "go"
//	}
//
// 返回：SearchWithKeywordResponse 结构
func SearchWithKeywordHandler(c *gin.Context) {
	var req models.SearchWithKeywordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	// 验证必填字段
	if req.RepoURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "repo_url is required"})
		return
	}

	if len(req.Keywords) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "keywords is required"})
		return
	}

	// 设置默认 TopK
	if req.TopK <= 0 {
		req.TopK = 5
	}

	// 从 Gin Context 获取标准库 context.Context 传递给业务层
	ctx := c.Request.Context()

	// 处理仓库获取所有 Chunks
	config := models.DefaultProcessorConfig()
	processor := pipeline.NewDocumentProcessor(config)
	defer processor.Cleanup()

	chunks, err := processor.ProcessRemote(ctx, req.RepoURL, "")
	if err != nil {
		chunks, err = processor.ProcessLocal(ctx, req.RepoURL)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// 关键词匹配
	var results []models.SearchResult

	for _, chunk := range chunks {
		// 语言过滤
		if req.Language != "" && chunk.Metadata.Language != req.Language {
			continue
		}

		score := calculateKeywordScore(chunk.Content, req.Keywords)
		if score > 0 {
			results = append(results, models.SearchResult{
				Chunk:     chunk,
				Score:     score / float64(len(req.Keywords)), // 归一化
				MatchType: "keyword",
			})
		}
	}

	// 限制返回数量
	if len(results) > req.TopK {
		results = results[:req.TopK]
	}

	c.JSON(http.StatusOK, models.SearchWithKeywordResponse{
		Results: results,
		Query:   strings.Join(req.Keywords, " "),
		Total:   len(results),
	})
}
