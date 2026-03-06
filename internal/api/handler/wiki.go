// Package handler 提供 HTTP 请求处理函数。
package handler

import (
	"net/http"

	"github.com/alexioschen/deepwiki-open-go/internal/wiki"
	"github.com/gin-gonic/gin"
)

// WikiGenerateHandler 处理 POST /wiki/generate 请求。
func WikiGenerateHandler(c *gin.Context) {
	var req wiki.GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 初始化 generator 和 cache
	c.JSON(http.StatusNotImplemented, gin.H{
		"status": "error",
		"error":  "wiki generation not yet implemented",
	})
}

// WikiGetHandler 处理 GET /wiki/:id 请求。
func WikiGetHandler(c *gin.Context) {
	wikiID := c.Param("id")

	// TODO: 从缓存加载
	c.JSON(http.StatusNotFound, gin.H{
		"status": "error",
		"error":  "wiki not found: " + wikiID,
	})
}

// WikiDeleteHandler 处理 DELETE /wiki/:id 请求。
func WikiDeleteHandler(c *gin.Context) {
	wikiID := c.Param("id")

	// TODO: 删除缓存
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "wiki deleted: " + wikiID,
	})
}

// WikiListHandler 处理 GET /wiki 请求。
func WikiListHandler(c *gin.Context) {
	// TODO: 列出所有缓存的 wiki
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   []wiki.Wiki{},
	})
}
