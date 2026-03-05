// Package main 是 deepwiki-open-go 服务器的入口点。
//
// 该程序启动 HTTP 服务器，提供 Wiki 生成、RAG 检索等 API 端点。
//
// 使用方法：
//
//	# 设置环境变量
//	export PORT=8001
//	export GOOGLE_API_KEY=your-api-key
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

	"go.uber.org/zap"

	"github.com/alexioschen/deepwiki-open-go/internal/api"
	"github.com/alexioschen/deepwiki-open-go/internal/config"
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