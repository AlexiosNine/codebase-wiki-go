// Package main 是 deepwiki-open-go 服务器的入口点。
//
// 该程序启动 HTTP 服务器，提供 Wiki 生成、RAG 检索等 API 端点。
//
// 使用方法：
//
//	# 设置环境变量
//	export PORT=8001
//	export OPENAI_API_KEY=your-api-key
//
//	# 运行服务器
//	go run ./cmd/server
//
//	# 或者构建后运行
//	go build -o bin/deepwiki ./cmd/server
//	./bin/deepwiki
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/alexioschen/deepwiki-open-go/internal/api"
	"github.com/alexioschen/deepwiki-open-go/internal/api/handler"
	"github.com/alexioschen/deepwiki-open-go/internal/config"
	"github.com/alexioschen/deepwiki-open-go/internal/rag"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/cache"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Printf("Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting deepwiki-open-go",
		zap.String("version", "1.0.0"),
		zap.String("port", cfg.Port))

	// 初始化 Embedder（用于向量检索）
	var emb embedder.Embedder
	if cfg.OpenAIAPIKey != "" {
		logger.Info("Initializing OpenAI embedder")
		embConfig := embedder.Config{
			Type:           "openai",
			Model:          "text-embedding-3-small",
			APIKey:         cfg.OpenAIAPIKey,
			Dimension:      1536,
			BatchSize:      100,
			MaxConcurrency: 5,
		}
		emb, err = embedder.NewOpenAIEmbedder(embConfig)
		if err != nil {
			logger.Warn("Failed to create OpenAI embedder, search service will be disabled",
				zap.Error(err))
		}
	} else {
		logger.Warn("OpenAI API key not configured, search service will be disabled")
	}

	// 初始化索引缓存和搜索服务
	var searchService *rag.SearchService
	if emb != nil {
		logger.Info("Initializing search service with vector retrieval")

		homeDir, _ := os.UserHomeDir()
		cacheConfig := cache.Config{
			MaxMemorySize: 100,
			TTL:           7 * 24 * time.Hour, // 7 天
			DiskPath:      homeDir + "/.adalflow/databases",
		}

		indexCache, err := cache.NewIndexCache(cacheConfig)
		if err != nil {
			logger.Error("Failed to create index cache", zap.Error(err))
			os.Exit(1)
		}

		// 创建搜索服务
		searchConfig := rag.DefaultSearchConfig()
		searchService, err = rag.NewSearchService(emb, indexCache, searchConfig)
		if err != nil {
			logger.Error("Failed to create search service", zap.Error(err))
			os.Exit(1)
		}
		defer searchService.Cleanup()

		// 初始化 handler
		handler.InitSearchService(searchService)

		logger.Info("Search service initialized successfully",
			zap.Int("cache_max_size", cacheConfig.MaxMemorySize),
			zap.Duration("cache_ttl", cacheConfig.TTL))

		// 启动后台清理任务
		go func() {
			ticker := time.NewTicker(24 * time.Hour)
			defer ticker.Stop()
			for range ticker.C {
				logger.Info("Running cache cleanup")
				if err := indexCache.CleanupExpired(); err != nil {
					logger.Error("Cache cleanup failed", zap.Error(err))
				}
			}
		}()
	}

	// 创建路由
	router := api.NewRouter(cfg)

	// 创建服务器
	addr := ":" + cfg.Port
	server := api.NewServer(addr, router, logger)

	// 设置信号处理
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 在单独 goroutine 中等待信号
	go func() {
		sig := <-sigChan
		logger.Info("Received signal", zap.String("signal", sig.String()))
		cancel()
	}()

	// 启动服务器
	logger.Info("Server listening", zap.String("addr", addr))
	if err := server.Start(ctx); err != nil {
		logger.Error("Server error", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("Server stopped")
}
