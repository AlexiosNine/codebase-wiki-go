// Package handler 提供 RAG API 处理器。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag"
)

// RAGHandler RAG API 处理器。
type RAGHandler struct {
	engine rag.Engine
}

// NewRAGHandler 创建 RAG 处理器实例。
func NewRAGHandler(engine rag.Engine) *RAGHandler {
	return &RAGHandler{engine: engine}
}

// QueryRequest RAG 查询请求。
type QueryRequest struct {
	Query          string `json:"query" binding:"required"`
	TopK           int    `json:"top_k"`
	Temperature    float32 `json:"temperature"`
	MaxTokens      int    `json:"max_tokens"`
	ConversationID string `json:"conversation_id"`
}

// Query 处理 RAG 查询请求（非流式）。
//
// POST /rag/query
func (h *RAGHandler) Query(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	opts := []rag.QueryOption{}
	if req.TopK > 0 {
		opts = append(opts, rag.WithTopK(req.TopK))
	}
	if req.Temperature > 0 {
		opts = append(opts, rag.WithTemperature(req.Temperature))
	}
	if req.MaxTokens > 0 {
		opts = append(opts, rag.WithMaxTokens(req.MaxTokens))
	}

	resp, err := h.engine.Query(c.Request.Context(), req.Query, opts...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   resp,
	})
}
// QueryStream 处理 RAG 流式查询请求。
//
// POST /rag/query/stream
func (h *RAGHandler) QueryStream(c *gin.Context) {
	var req QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	opts := []rag.QueryOption{}
	if req.TopK > 0 {
		opts = append(opts, rag.WithTopK(req.TopK))
	}
	if req.Temperature > 0 {
		opts = append(opts, rag.WithTemperature(req.Temperature))
	}
	if req.MaxTokens > 0 {
		opts = append(opts, rag.WithMaxTokens(req.MaxTokens))
	}

	stream, err := h.engine.QueryStream(c.Request.Context(), req.Query, opts...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	for chunk := range stream {
		if chunk.Error != nil {
			c.SSEvent("error", chunk.Error.Error())
			return
		}
		if chunk.Done {
			c.SSEvent("done", "")
			return
		}
		c.SSEvent("message", chunk.Content)
		c.Writer.Flush()
	}
}

// IndexRequest RAG 索引请求。
type IndexRequest struct {
	Chunks []models.Chunk `json:"chunks" binding:"required"`
}

// Index 处理文档索引请求。
//
// POST /rag/index
func (h *RAGHandler) Index(c *gin.Context) {
	var req IndexRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.engine.Index(c.Request.Context(), req.Chunks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Documents indexed successfully",
		"count":   len(req.Chunks),
	})
}
// 全局 RAG 处理器实例
var defaultRAGHandler *RAGHandler

// InitRAGHandler 初始化全局 RAG 处理器。
func InitRAGHandler(engine rag.Engine) {
	defaultRAGHandler = NewRAGHandler(engine)
}

// RAGQueryHandler 包装器函数。
func RAGQueryHandler(c *gin.Context) {
	if defaultRAGHandler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "RAG engine not initialized"})
		return
	}
	defaultRAGHandler.Query(c)
}

// RAGQueryStreamHandler 包装器函数。
func RAGQueryStreamHandler(c *gin.Context) {
	if defaultRAGHandler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "RAG engine not initialized"})
		return
	}
	defaultRAGHandler.QueryStream(c)
}

// RAGIndexHandler 包装器函数。
func RAGIndexHandler(c *gin.Context) {
	if defaultRAGHandler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "RAG engine not initialized"})
		return
	}
	defaultRAGHandler.Index(c)
}
