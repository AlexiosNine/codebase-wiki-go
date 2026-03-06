// Package api 提供 HTTP 服务器的路由和启动功能。
//
// 该包实现 API 路由注册、中间件配置和服务器生命周期管理。
// 所有 API 端点都在此包中集中定义和管理。
//
// 典型用法:
//
//	cfg, _ := config.Load()
//	server := api.NewServer(cfg)
//	server.Start() // 阻塞运行
package api

import (
	"github.com/gin-gonic/gin"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler"
	"github.com/alexioschen/deepwiki-open-go/internal/api/middleware"
	"github.com/alexioschen/deepwiki-open-go/internal/config"
)

// Router 定义 API 路由接口。
type Router struct {
	engine *gin.Engine
	config *config.Config
}

// NewRouter 创建新的路由实例。
//
// 用途: 初始化 Gin 引擎并注册所有路由和中间件。
//
// 参数:
//   - cfg: 应用配置实例
//
// 返回: 配置完成的 Router 实例
//
// 调用链:
//   main() → NewServer() → NewRouter() → 返回路由实例
func NewRouter(cfg *config.Config) *Router {
	// 设置 Gin 模式
	if cfg.Port == "8001" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	// 注册全局中间件
	engine.Use(middleware.Recovery(nil)) // panic 恢复
	engine.Use(middleware.Logger(nil))    // 请求日志
	engine.Use(middleware.CORS(middleware.DefaultCORSConfig())) // CORS 跨域

	router := &Router{
		engine: engine,
		config: cfg,
	}

	// 注册所有路由
	router.registerRoutes()

	return router
}

// registerRoutes 注册所有 API 路由。
//
// 用途: 集中管理所有端点的路由定义。
func (r *Router) registerRoutes() {
	// 根路径 - API 信息
	r.engine.GET("/", handler.RootHandler)

	// 健康检查
	r.engine.GET("/health", handler.HealthHandler)

	// 模型和语言配置
	r.engine.GET("/models/config", handler.GetModelsConfigHandler)
	r.engine.GET("/lang/config", handler.GetLangConfigHandler)

	// 认证相关
	auth := r.engine.Group("/auth")
	{
		auth.GET("/status", handler.GetAuthStatusHandler)
		auth.POST("/validate", handler.ValidateAuthHandler)
	}

	// RAG 检索
	r.engine.POST("/search", handler.SearchHandler)

	// RAG 引擎
	rag := r.engine.Group("/rag")
	{
		rag.POST("/query", handler.RAGQueryHandler)
		rag.POST("/query/stream", handler.RAGQueryStreamHandler)
		rag.POST("/index", handler.RAGIndexHandler)
	}

	// 聊天相关
	r.engine.POST("/chat/completions", handler.ChatCompletionsHandler)
	r.engine.POST("/chat/completions/stream", handler.ChatCompletionsStreamHandler)

	// Wiki 管理
	wiki := r.engine.Group("/wiki")
	{
		wiki.POST("/generate", handler.WikiGenerateHandler)
		wiki.GET("", handler.WikiListHandler)
		wiki.GET("/:id", handler.WikiGetHandler)
		wiki.DELETE("/:id", handler.WikiDeleteHandler)
	}

	// 导出 - 后续实现
	// r.engine.POST("/export/wiki", handler.ExportWikiHandler)

	// 本地仓库 - 后续实现
	// r.engine.GET("/local_repo/structure", handler.GetLocalRepoStructureHandler)

	// 聊天完成 - 后续实现
	// r.engine.POST("/chat/completions/stream", handler.ChatCompletionsStreamHandler)

	// WebSocket - 后续实现
	// r.engine.GET("/ws/chat", handler.WebSocketHandler)
}

// Engine 返回底层 Gin 引擎。
//
// 用途: 供测试或其他需要直接访问引擎的场景使用。
//
// 返回: Gin Engine 实例
func (r *Router) Engine() *gin.Engine {
	return r.engine
}