// Package api 提供 HTTP 服务器的路由和启动功能。
//
// 该包实现 API 路由注册、中间件配置和服务器生命周期管理。
// 所有 API 端点都在此包中集中定义和管理。
package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// Server 表示 HTTP 服务器实例。
//
// 用途：封装 Gin 引擎和 HTTP 服务器，提供启动和停止方法。
type Server struct {
	router *Router
	server *http.Server
	logger *zap.Logger
}

// NewServer 创建新的服务器实例。
//
// 用途：初始化 HTTP 服务器，配置监听地址和超时参数。
//
// 参数：
//   - addr: 监听地址（如 ":8001"）
//   - router: 路由实例
//   - logger: 日志实例，为空时使用默认日志
//
// 返回：配置完成的 Server 实例
func NewServer(addr string, router *Router, logger *zap.Logger) *Server {
	if logger == nil {
		logger, _ = zap.NewProduction()
	}

	s := &Server{
		router: router,
		logger: logger,
	}

	// 创建 HTTP 服务器，配置超时参数
	s.server = &http.Server{
		Addr:         addr,
		Handler:      router.Engine(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s
}

// Start 启动 HTTP 服务器。
//
// 用途：开始监听端口并处理请求。
//
// 参数：
//   - ctx: 用于控制服务器生命周期的上下文
//
// 返回：
//   - error: 服务器启动或运行错误
//
// 行为说明：
//   1. 在单独 goroutine 中启动 HTTP 服务
//   2. 监听 ctx.Done() 信号以支持优雅关闭
//   3. 收到关闭信号后，等待现有请求完成（最长 10 秒）
func (s *Server) Start(ctx context.Context) error {
	// 在单独 goroutine 中启动服务器
	go func() {
		s.logger.Info("Starting HTTP server",
			zap.String("addr", s.server.Addr))

		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("Failed to start HTTP server", zap.Error(err))
		}
	}()

	// 等待关闭信号
	<-ctx.Done()

	// 收到关闭信号，执行优雅关闭
	s.logger.Info("Shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}

	s.logger.Info("HTTP server stopped")
	return nil
}

// Address 返回服务器监听地址。
//
// 用途：获取服务器当前监听的地址。
//
// 返回：监听地址字符串
func (s *Server) Address() string {
	return s.server.Addr
}