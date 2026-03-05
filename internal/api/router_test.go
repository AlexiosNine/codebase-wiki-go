// Package api_test 测试 HTTP API 功能。
package api_test

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/alexioschen/deepwiki-open-go/internal/api"
	"github.com/alexioschen/deepwiki-open-go/internal/config"
)

// TestNewRouter 测试路由创建。
//
// 用途: 验证路由器正确初始化。
func TestNewRouter(t *testing.T) {
	// 初始化全局配置
	_, err := config.Load()
	assert.NoError(t, err)

	// 创建路由
	router := api.NewRouter(config.Get())

	// 验证路由器不为空
	assert.NotNil(t, router)

	// 验证引擎不为空
	assert.NotNil(t, router.Engine())
}

// TestRootEndpoint 测试根路径端点。
//
// 用途: 验证根路径返回 API 信息。
func TestRootEndpoint(t *testing.T) {
	// 初始化全局配置
	_, err := config.Load()
	assert.NoError(t, err)

	router := api.NewRouter(config.Get())

	// 创建测试请求
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.Engine().ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "Welcome")
}

// TestHealthEndpoint 测试健康检查端点。
//
// 用途: 验证健康检查返回正确状态。
func TestHealthEndpoint(t *testing.T) {
	// 初始化全局配置
	_, err := config.Load()
	assert.NoError(t, err)

	router := api.NewRouter(config.Get())

	// 创建测试请求
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.Engine().ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "healthy")
}

// TestModelsConfigEndpoint 测试模型配置端点。
//
// 用途: 验证模型配置返回提供商列表。
func TestModelsConfigEndpoint(t *testing.T) {
	// 初始化全局配置
	_, err := config.Load()
	assert.NoError(t, err)

	router := api.NewRouter(config.Get())

	// 创建测试请求
	req := httptest.NewRequest("GET", "/models/config", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.Engine().ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "providers")
}

// TestLangConfigEndpoint 测试语言配置端点。
//
// 用途: 验证语言配置返回支持的语言列表。
func TestLangConfigEndpoint(t *testing.T) {
	// 初始化全局配置
	_, err := config.Load()
	assert.NoError(t, err)

	router := api.NewRouter(config.Get())

	// 创建测试请求
	req := httptest.NewRequest("GET", "/lang/config", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.Engine().ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "supported_languages")
}

// TestAuthStatusEndpoint 测试认证状态端点。
//
// 用途: 验证认证状态返回正确。
func TestAuthStatusEndpoint(t *testing.T) {
	// 初始化全局配置
	_, err := config.Load()
	assert.NoError(t, err)

	router := api.NewRouter(config.Get())

	// 创建测试请求
	req := httptest.NewRequest("GET", "/auth/status", nil)
	w := httptest.NewRecorder()

	// 执行请求
	router.Engine().ServeHTTP(w, req)

	// 验证响应
	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), "auth_required")
}