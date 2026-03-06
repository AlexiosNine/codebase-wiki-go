// Package handler 提供 HTTP 请求处理函数。
package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/alexioschen/deepwiki-open-go/internal/config"
	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// ChatCompletionsHandler 处理聊天完成请求。
//
// 用途：接收对话消息，返回 LLM 生成的回复。
//
// 请求头:
//   - X-Provider-Type: 可选，指定 LLM 提供商（默认 openai）
//
// 请求体:
//
//	{
//	    "messages": [
//	        {"role": "user", "content": "Hello"}
//	    ],
//	    "model": "gpt-4o-mini",  // 可选
//	    "stream": false          // 可选
//	}
//
// 返回：ChatCompletionResponse 结构
func ChatCompletionsHandler(c *gin.Context) {
	var req models.ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	// 验证必填字段
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "messages is required"})
		return
	}

	// 从 Header 获取 Provider 类型，默认为 openai
	providerType := c.GetHeader("X-Provider-Type")
	if providerType == "" {
		providerType = "openai"
	}

	// 从 Header 获取 API Key（可选，优先使用配置文件中的）
	apiKey := c.GetHeader("X-API-Key")

	// 加载配置
	cfg := config.Get()
	if cfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "config not loaded"})
		return
	}

	// 获取 LLM 配置
	llmCfg := cfg.LLMConfig
	if llmCfg == nil {
		// 使用旧的 generator.json 配置
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LLM config not loaded"})
		return
	}

	// 获取提供商配置
	providerCfg, exists := llmCfg.Providers[providerType]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider: " + providerType})
		return
	}

	// 如果 Header 提供了 API Key，覆盖配置中的
	if apiKey != "" {
		providerCfg.APIKey = apiKey
	}

	// 如果配置中使用环境变量占位符，替换
	if strings.HasPrefix(providerCfg.APIKey, "${") {
		providerCfg.APIKey = config.GetEnvValue(providerCfg.APIKey)
	}

	// 创建 Provider
	provider, err := llm.NewProvider(llm.ProviderType(providerType), llm.ProviderConfig{
		APIKey:       providerCfg.APIKey,
		BaseURL:      providerCfg.BaseURL,
		DefaultModel: providerCfg.DefaultModel,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create provider: " + err.Error()})
		return
	}

	// 从 Gin Context 获取标准库 context.Context
	ctx := c.Request.Context()

	// 构建选项
	opts := []llm.Option{}
	if req.Model != "" {
		opts = append(opts, llm.WithModel(req.Model))
	}

	// 调用 Provider
	resp, err := provider.Chat(ctx, req.Messages, opts...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "chat error: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// ChatCompletionsStreamHandler 处理流式聊天完成请求。
//
// 用途：接收对话消息，使用 SSE 流式返回 LLM 生成的回复。
//
// 请求头:
//   - X-Provider-Type: 可选，指定 LLM 提供商（默认 openai）
//
// 请求体:
//
//	{
//	    "messages": [
//	        {"role": "user", "content": "Hello"}
//	    ],
//	    "model": "gpt-4o-mini"  // 可选
//	}
//
// 返回：SSE 流，格式为 text/event-stream
func ChatCompletionsStreamHandler(c *gin.Context) {
	var req models.ChatCompletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	// 验证必填字段
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "messages is required"})
		return
	}

	// 从 Header 获取 Provider 类型，默认为 openai
	providerType := c.GetHeader("X-Provider-Type")
	if providerType == "" {
		providerType = "openai"
	}

	// 从 Header 获取 API Key（可选）
	apiKey := c.GetHeader("X-API-Key")

	// 加载配置
	cfg := config.Get()
	if cfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "config not loaded"})
		return
	}

	// 获取 LLM 配置
	llmCfg := cfg.LLMConfig
	if llmCfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "LLM config not loaded"})
		return
	}

	// 获取提供商配置
	providerCfg, exists := llmCfg.Providers[providerType]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported provider: " + providerType})
		return
	}

	// 如果 Header 提供了 API Key，覆盖配置中的
	if apiKey != "" {
		providerCfg.APIKey = apiKey
	}

	// 创建 Provider
	provider, err := llm.NewProvider(llm.ProviderType(providerType), llm.ProviderConfig{
		APIKey:       providerCfg.APIKey,
		BaseURL:      providerCfg.BaseURL,
		DefaultModel: providerCfg.DefaultModel,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create provider: " + err.Error()})
		return
	}

	// 从 Gin Context 获取标准库 context.Context
	ctx := c.Request.Context()

	// 构建选项
	opts := []llm.Option{}
	if req.Model != "" {
		opts = append(opts, llm.WithModel(req.Model))
	}

	// 设置 SSE 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // 禁用 Nginx 缓冲

	// 创建流
	stream, err := provider.ChatStream(ctx, req.Messages, opts...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "stream error: " + err.Error()})
		return
	}

	// 推送流式数据
	for chunk := range stream {
		c.SSEvent("message", chunk)
		c.Writer.Flush()
	}
}

// GetModelsConfigHandler 获取可用的 LLM 提供商和模型配置。
//
// 用途：前端获取支持的 LLM 提供商列表和模型参数。
//
// 返回：包含提供商和模型信息的 JSON 响应
func GetModelsConfigHandler(c *gin.Context) {
	cfg := config.Get()
	if cfg == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "config not loaded"})
		return
	}

	llmCfg := cfg.LLMConfig
	if llmCfg == nil {
		c.JSON(http.StatusOK, gin.H{
			"providers":       []string{},
			"default_provider": "",
		})
		return
	}

	// 构建响应
	type ProviderInfo struct {
		ID                string         `json:"id"`
		Name              string         `json:"name"`
		DefaultModel      string         `json:"default_model"`
		Models            []string       `json:"models"`
		SupportsCustomModel bool         `json:"supports_custom_model"`
		IsAvailable       bool           `json:"is_available"`
	}

	var providers []ProviderInfo
	for id, provider := range llmCfg.Providers {
		models := make([]string, 0, len(provider.Models))
		for modelID := range provider.Models {
			models = append(models, modelID)
		}

		// 检查提供商是否可用（有 API Key 或不需要）
		isAvailable := provider.APIKey != "" || id == "ollama"

		providers = append(providers, ProviderInfo{
			ID:                id,
			Name:              strings.ToUpper(string(id[0])) + id[1:],
			DefaultModel:      provider.DefaultModel,
			Models:            models,
			SupportsCustomModel: provider.SupportsCustomModel,
			IsAvailable:       isAvailable,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"providers":        providers,
		"default_provider": llmCfg.DefaultProvider,
	})
}
