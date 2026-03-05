// Package middleware_test 测试 HTTP 中间件功能。
package middleware_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/alexioschen/deepwiki-open-go/internal/api/middleware"
)

// TestDefaultCORSConfig 测试默认 CORS 配置。
//
// 用途: 验证默认配置的值符合预期。
func TestDefaultCORSConfig(t *testing.T) {
	config := middleware.DefaultCORSConfig()

	// 验证默认允许所有来源
	assert.Equal(t, []string{"*"}, config.AllowOrigins)

	// 验证允许常见 HTTP 方法
	assert.Contains(t, config.AllowMethods, "GET")
	assert.Contains(t, config.AllowMethods, "POST")
	assert.Contains(t, config.AllowMethods, "DELETE")

	// 验证允许凭证
	assert.True(t, config.AllowCredentials)

	// 验证预检缓存时间
	assert.Equal(t, 12*3600, config.MaxAge)
}

// TestCORSMiddleware 测试 CORS 中间件基本功能。
//
// 用途: 验证 CORS 响应头正确设置。
func TestCORSMiddleware(t *testing.T) {
	// 设置 Gin 为测试模式
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		config         middleware.CORSConfig
		requestOrigin  string
		expectedOrigin string
	}{
		{
			name:           "默认配置允许所有来源",
			config:         middleware.DefaultCORSConfig(),
			requestOrigin:  "http://localhost:3000",
			expectedOrigin: "http://localhost:3000",
		},
		{
			name:           "无 Origin 头时使用星号",
			config:         middleware.DefaultCORSConfig(),
			requestOrigin:  "",
			expectedOrigin: "*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建测试路由
			router := gin.New()
			router.Use(middleware.CORS(tt.config))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(200, gin.H{"status": "ok"})
			})

			// 创建测试请求
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.requestOrigin != "" {
				req.Header.Set("Origin", tt.requestOrigin)
			}
			w := httptest.NewRecorder()

			// 执行请求
			router.ServeHTTP(w, req)

			// 验证响应头
			assert.Equal(t, tt.expectedOrigin, w.Header().Get("Access-Control-Allow-Origin"))
			assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Methods"))
			assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Headers"))
		})
	}
}

// TestCORSPreflight 测试 CORS 预检请求处理。
//
// 用途: 验证 OPTIONS 请求返回 204 并设置正确的响应头。
func TestCORSPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 创建测试路由
	router := gin.New()
	router.Use(middleware.CORS(middleware.DefaultCORSConfig()))
	router.POST("/api/data", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 创建预检请求
	req := httptest.NewRequest("OPTIONS", "/api/data", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 验证响应状态码
	assert.Equal(t, 204, w.Code)

	// 验证 CORS 响应头
	assert.Equal(t, "http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
	assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Methods"))
}

// TestCORSWithCustomConfig 测试自定义 CORS 配置。
//
// 用途: 验证自定义配置正确应用。
func TestCORSWithCustomConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)

	customConfig := middleware.CORSConfig{
		AllowOrigins:     []string{"http://example.com"},
		AllowMethods:     []string{"GET", "POST"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: false,
		MaxAge:           3600,
	}

	// 创建测试路由
	router := gin.New()
	router.Use(middleware.CORS(customConfig))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 创建测试请求
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()

	// 执行请求
	router.ServeHTTP(w, req)

	// 验证响应头
	assert.Equal(t, "http://example.com", w.Header().Get("Access-Control-Allow-Origin"))
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "GET")
	assert.Contains(t, w.Header().Get("Access-Control-Allow-Methods"), "POST")
}