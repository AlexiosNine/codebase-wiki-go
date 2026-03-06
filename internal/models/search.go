// Package models 定义 deepwiki-open-go 应用的核心数据结构。
package models

// SearchRequest 表示 RAG 检索请求。
//
// 用途：接收前端的检索请求，查询相关的代码块。
//
// 字段说明:
//   - RepoURL: 要检索的仓库 URL
//   - Query: 检索查询文本
//   - TopK: 返回的最相似结果数量，默认 5
//   - FilePath: 可选，限定在特定文件中检索
type SearchRequest struct {
	RepoURL  string `json:"repo_url"`  // 仓库 URL
	Query    string `json:"query"`     // 检索查询
	TopK     int    `json:"top_k"`     // 返回结果数量，默认 5
	FilePath string `json:"file_path,omitempty"` // 可选：限定文件
}

// SearchResponse 表示 RAG 检索响应。
//
// 用途：返回检索到的相关代码块。
//
// 字段说明:
//   - Chunks: 检索到的代码块列表
//   - Query: 原始查询文本
//   - Total: 结果总数
type SearchResponse struct {
	Chunks []Chunk `json:"chunks"`  // 检索到的代码块
	Query  string  `json:"query"`   // 原始查询
	Total  int     `json:"total"`   // 结果总数
}

// SearchWithKeywordRequest 关键词检索请求（简化版本，Phase 6 前使用）。
//
// 用途：在不使用向量检索的情况下，提供基于关键词的检索功能。
type SearchWithKeywordRequest struct {
	RepoURL  string   `json:"repo_url"`   // 仓库 URL
	Keywords []string `json:"keywords"`   // 关键词列表
	TopK     int      `json:"top_k"`      // 返回结果数量
	Language string   `json:"language"`   // 编程语言过滤
}

// SearchResult 表示单个检索结果。
//
// 用途：返回检索结果及其元数据和相似度分数。
type SearchResult struct {
	Chunk      Chunk   `json:"chunk"`       // 代码块
	Score      float64 `json:"score"`       // 相似度分数（0-1）
	MatchType  string  `json:"match_type"`  // 匹配类型：exact, partial, semantic
}

// SearchWithKeywordResponse 关键词检索响应。
//
// 用途：返回带分数和匹配类型的检索结果。
type SearchWithKeywordResponse struct {
	Results []SearchResult `json:"results"` // 检索结果列表
	Query   string         `json:"query"`   // 原始查询
	Total   int            `json:"total"`   // 结果总数
}
