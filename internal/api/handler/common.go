// Package handler 提供 HTTP 请求处理函数。
//
// 该包实现所有 API 端点的处理逻辑，包括健康检查、模型配置、
// 认证验证和 Wiki 缓存操作。每个处理函数负责解析请求、调用业务逻辑
// 并返回 JSON 响应。
//
// 典型用法:
//
//	router.GET("/health", handler.HealthHandler)
//	router.GET("/models/config", handler.GetModelConfigHandler)
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/alexioschen/deepwiki-open-go/internal/config"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// HealthHandler 处理健康检查端点。
//
// 用途: 返回服务健康状态，用于 Docker 健康检查和负载均衡探测。
//
// 参数:
//   - c: Gin 上下文，包含请求和响应写入器
//
// 返回: JSON 格式的健康状态响应
//
// 调用链:
//   GET /health → HealthHandler → 返回 HealthStatus
//
// 响应示例:
//
//	{
//	    "status": "healthy",
//	    "timestamp": "2024-03-04T12:00:00Z",
//	    "service": "deepwiki-api"
//	}
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, models.HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Service:   "deepwiki-api",
	})
}

// RootHandler 处理根路径端点。
//
// 用途: 返回 API 欢迎信息和可用端点列表，用于 API 发现。
//
// 参数:
//   - c: Gin 上下文
//
// 返回: JSON 格式的 API 信息和端点列表
//
// 调用链:
//   GET / → RootHandler → 返回端点列表
func RootHandler(c *gin.Context) {
	// 构建可用端点列表，按功能分组
	endpoints := map[string][]string{
		"Health":    {"GET /health"},
		"Models":    {"GET /models/config"},
		"Lang":      {"GET /lang/config"},
		"Auth":      {"GET /auth/status", "POST /auth/validate"},
		"Wiki":      {"GET /api/wiki_cache", "POST /api/wiki_cache", "DELETE /api/wiki_cache"},
		"Projects":  {"GET /api/processed_projects"},
		"Export":    {"POST /export/wiki"},
		"Local":     {"GET /local_repo/structure"},
		"Chat":      {"POST /chat/completions/stream"},
		"WebSocket": {"WS /ws/chat"},
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Welcome to DeepWiki Open Go API",
		"version":   "1.0.0",
		"endpoints": endpoints,
	})
}

// GetModelConfigHandler 处理获取模型配置端点。
//
// 用途: 返回所有可用的 LLM 提供商和模型列表，供前端选择。
//
// 参数:
//   - c: Gin 上下文
//
// 返回: JSON 格式的 ModelConfig 结构
//
// 调用链:
//   GET /models/config → GetModelConfigHandler → config.Get() → 返回提供商列表
//
// 响应示例:
//
//	{
//	    "providers": [
//	        {"id": "google", "name": "google", "models": [{"id": "gemini-2.0-flash", "name": "gemini-2.0-flash"}]}
//	    ],
//	    "defaultProvider": "google"
//	}
func GetModelConfigHandler(c *gin.Context) {
	cfg := config.Get()

	// 从配置构建提供商列表
	providers := make([]models.Provider, 0, len(cfg.GeneratorConfig.Providers))

	for providerID, providerDef := range cfg.GeneratorConfig.Providers {
		// 构建该提供商支持的模型列表
		modelsList := make([]models.Model, 0, len(providerDef.Models))
		for modelID := range providerDef.Models {
			modelsList = append(modelsList, models.Model{
				ID:   modelID,
				Name: modelID,
			})
		}

		providers = append(providers, models.Provider{
			ID:                  providerID,
			Name:                providerID,
			Models:              modelsList,
			SupportsCustomModel: providerDef.SupportsCustomModel,
		})
	}

	c.JSON(http.StatusOK, models.ModelConfig{
		Providers:       providers,
		DefaultProvider: cfg.GeneratorConfig.DefaultProvider,
	})
}

// GetLangConfigHandler 处理获取语言配置端点。
//
// 用途: 返回系统支持的语言列表，用于 Wiki 生成的语言选择。
//
// 参数:
//   - c: Gin 上下文
//
// 返回: JSON 格式的 LangConfig 结构
//
// 调用链:
//   GET /lang/config → GetLangConfigHandler → config.Get() → 返回语言列表
func GetLangConfigHandler(c *gin.Context) {
	cfg := config.Get()
	c.JSON(http.StatusOK, cfg.LangConfig)
}

// GetAuthStatusHandler 处理获取认证状态端点。
//
// 用途: 返回系统是否启用认证模式，供前端决定是否显示认证输入框。
//
// 参数:
//   - c: Gin 上下文
//
// 返回: JSON 格式的 AuthStatus 结构
//
// 调用链:
//   GET /auth/status → GetAuthStatusHandler → config.Get() → 返回认证状态
func GetAuthStatusHandler(c *gin.Context) {
	cfg := config.Get()
	c.JSON(http.StatusOK, models.AuthStatus{
		AuthRequired: cfg.AuthMode,
	})
}

// ValidateAuthHandler 处理认证验证端点。
//
// 用途: 验证用户提供的认证码是否正确。
//
// 参数:
//   - c: Gin 上下文，包含 JSON 请求体
//
// 请求体:
//
//	{"code": "your-auth-code"}
//
// 返回: JSON 格式的 AuthValidateResponse 结构
//
// 调用链:
//   POST /auth/validate → ValidateAuthHandler → config.Get() → 验证认证码
//
// 响应示例:
//
//	{"success": true}
func ValidateAuthHandler(c *gin.Context) {
	var req models.AuthValidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	cfg := config.Get()

	// 如果未启用认证模式，始终返回成功
	// 如果启用了认证模式，验证认证码是否匹配
	success := !cfg.AuthMode || cfg.AuthCode == req.Code

	c.JSON(http.StatusOK, models.AuthValidateResponse{
		Success: success,
	})
}
