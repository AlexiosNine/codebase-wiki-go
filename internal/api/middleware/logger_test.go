// Package middleware_test 测试 HTTP 中间件功能。
package middleware_test

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/alexioschen/deepwiki-open-go/internal/api/middleware"
)

// TestLoggerMiddleware 测试 Logger 中间件基本功能。
//
// 用途: 验证日志正确记录请求信息。
func TestLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建测试日志缓冲区
	var buf bytes.Buffer
	encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	core := zapcore.NewCore(encoder, zapcore.AddSync(&buf), zapcore.InfoLevel)
	logger := zap.New(core)

	// 创建测试路由
	router := gin.New()
	router.Use(middleware.Logger(logger))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/test?foo=bar", nil)
	req.Header.Set("User-Agent", "test-agent")
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 验证日志输出包含关键信息
	logOutput := buf.String()
	assert.Contains(t, logOutput, "GET")
	assert.Contains(t, logOutput, "/test")
	assert.Contains(t, logOutput, "200")
}

// TestLoggerMiddlewareWithNilLogger 测试 Logger 中间件空日志处理。
//
// 用途: 验证传入 nil 时使用默认日志。
func TestLoggerMiddlewareWithNilLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建测试路由，使用 nil logger
	router := gin.New()
	router.Use(middleware.Logger(nil))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// 执行请求，不应 panic
	router.ServeHTTP(w, req)

	// 验证响应正常
	assert.Equal(t, 200, w.Code)
}

// TestRecoveryMiddleware 测试 Recovery 中间件 panic 恢复。
//
// 用途: 验证 panic 被正确捕获并返回 500 错误。
func TestRecoveryMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建测试日志
	logger := zap.NewNop()

	// 创建测试路由，故意 panic
	router := gin.New()
	router.Use(middleware.Recovery(logger))
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()

	// 执行请求，不应崩溃
	router.ServeHTTP(w, req)

	// 验证返回 500 错误
	assert.Equal(t, 500, w.Code)
	assert.Contains(t, w.Body.String(), "error")
}

// TestRecoveryMiddlewareWithNilLogger 测试 Recovery 中间件空日志处理。
//
// 用途: 验证传入 nil 时使用默认日志。
func TestRecoveryMiddlewareWithNilLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建测试路由，使用 nil logger
	router := gin.New()
	router.Use(middleware.Recovery(nil))
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/panic", nil)
	w := httptest.NewRecorder()

	// 执行请求，不应崩溃
	router.ServeHTTP(w, req)

	// 验证返回 500 错误
	assert.Equal(t, 500, w.Code)
}

// TestLoggerRecordsLatency 测试 Logger 记录请求延迟。
//
// 用途: 验证日志中包含延迟信息。
func TestLoggerRecordsLatency(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建测试日志缓冲区
	var buf bytes.Buffer
	encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	core := zapcore.NewCore(encoder, zapcore.AddSync(&buf), zapcore.InfoLevel)
	logger := zap.New(core)

	// 创建测试路由
	router := gin.New()
	router.Use(middleware.Logger(logger))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 验证日志包含延迟信息 (latency 或 ms)
	logOutput := strings.ToLower(buf.String())
	assert.True(t, strings.Contains(logOutput, "latency") || strings.Contains(logOutput, "ms") || strings.Contains(logOutput, "µs"))
}