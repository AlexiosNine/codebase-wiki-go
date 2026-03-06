// Package rag 提供 RAG (Retrieval Augmented Generation) 引擎功能。
//
// RAG Engine 整合 Embedder、Retriever 和 LLM，实现基于检索的增强生成。
package rag

import (
	"context"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Engine RAG 引擎接口。
//
// 用途: 整合向量检索和 LLM 生成，实现智能问答。
type Engine interface {
	// Query 执行 RAG 查询（非流式）
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - query: 用户查询
	//   - opts: 可选配置
	//
	// 返回:
	//   - *QueryResponse: 查询响应
	//   - error: 查询失败时返回错误
	Query(ctx context.Context, query string, opts ...QueryOption) (*QueryResponse, error)

	// QueryStream 执行 RAG 查询（流式）
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - query: 用户查询
	//   - opts: 可选配置
	//
	// 返回:
	//   - <-chan StreamChunk: 流式响应通道
	//   - error: 启动失败时返回错误
	QueryStream(ctx context.Context, query string, opts ...QueryOption) (<-chan StreamChunk, error)

	// Index 索引文档
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - chunks: 文档块列表
	//
	// 返回:
	//   - error: 索引失败时返回错误
	Index(ctx context.Context, chunks []models.Chunk) error
}

// QueryResponse RAG 查询响应。
type QueryResponse struct {
	Answer      string               // 生成的答案
	Sources     []models.Chunk       // 引用的源文档
	TokensUsed  int                  // 使用的 token 数
	RetrievalMs int64                // 检索耗时（毫秒）
	GenerationMs int64               // 生成耗时（毫秒）
}

// StreamChunk 流式响应块。
type StreamChunk struct {
	Content string // 内容片段
	Done    bool   // 是否完成
	Error   error  // 错误信息
}

// QueryOption 查询选项函数。
type QueryOption func(*QueryOptions)

// QueryOptions 查询选项。
type QueryOptions struct {
	TopK           int     // 检索文档数量
	Temperature    float32 // LLM 温度
	MaxTokens      int     // 最大生成 token 数
	SystemPrompt   string  // 系统提示词
	ConversationID string  // 会话 ID（用于多轮对话）
}
