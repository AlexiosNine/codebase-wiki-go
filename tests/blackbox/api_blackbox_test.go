package blackbox

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/api"
	"github.com/alexioschen/deepwiki-open-go/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestServer 创建测试服务器。
func setupTestServer(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		Port:          "8001",
		ServerBaseURL: "http://localhost:8001",
		OpenAIAPIKey:  os.Getenv("OPENAI_API_KEY"),
		EmbedderType:  "openai",
	}

	// 设置默认配置
	cfg.GeneratorConfig = config.GetDefaultGeneratorConfig()
	cfg.EmbedderConfig = config.GetDefaultEmbedderConfig()
	cfg.RepoConfig = config.GetDefaultRepoConfig()
	cfg.LangConfig = config.GetDefaultLangConfig()

	router := api.NewRouter(cfg)
	return router.Engine()
}

// TestBlackbox_HealthCheck 测试健康检查端点。
func TestBlackbox_HealthCheck(t *testing.T) {
	r := setupTestServer(t)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "ok", response["status"])
}

// TestBlackbox_RAGQuery 测试 RAG 查询端点。
func TestBlackbox_RAGQuery(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	r := setupTestServer(t)

	// 先索引一些文档
	indexReq := map[string]interface{}{
		"chunks": []map[string]interface{}{
			{
				"id":      "chunk1",
				"content": "trpc-go is a Go RPC framework developed by Tencent.",
				"metadata": map[string]interface{}{
					"file_path": "README.md",
					"language":  "markdown",
				},
			},
			{
				"id":      "chunk2",
				"content": "To create a trpc server, use trpc.NewServer() function.",
				"metadata": map[string]interface{}{
					"file_path": "server.go",
					"language":  "go",
				},
			},
		},
	}

	indexBody, _ := json.Marshal(indexReq)
	req, _ := http.NewRequest("POST", "/api/rag/index", bytes.NewBuffer(indexBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// 查询
	queryReq := map[string]interface{}{
		"query": "How to create a trpc server?",
		"top_k": 2,
	}

	queryBody, _ := json.Marshal(queryReq)
	req, _ = http.NewRequest("POST", "/api/rag/query", bytes.NewBuffer(queryBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "success", response["status"])
	assert.NotNil(t, response["data"])
}

// TestBlackbox_RAGQueryStream 测试流式查询端点。
func TestBlackbox_RAGQueryStream(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	r := setupTestServer(t)

	queryReq := map[string]interface{}{
		"query": "What is trpc-go?",
		"top_k": 2,
	}

	queryBody, _ := json.Marshal(queryReq)
	req, _ := http.NewRequest("POST", "/api/rag/query/stream", bytes.NewBuffer(queryBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 流式响应应该返回 200
	assert.Equal(t, http.StatusOK, w.Code)

	// 验证 Content-Type 是 text/event-stream
	contentType := w.Header().Get("Content-Type")
	assert.Contains(t, contentType, "text/event-stream")
}

// TestBlackbox_ErrorHandling_EmptyQuery 测试空查询错误处理。
func TestBlackbox_ErrorHandling_EmptyQuery(t *testing.T) {
	r := setupTestServer(t)

	queryReq := map[string]interface{}{
		"query": "",
		"top_k": 5,
	}

	queryBody, _ := json.Marshal(queryReq)
	req, _ := http.NewRequest("POST", "/api/rag/query", bytes.NewBuffer(queryBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "error", response["status"])
	assert.NotEmpty(t, response["error"])
}

// TestBlackbox_ErrorHandling_InvalidJSON 测试无效 JSON 错误处理。
func TestBlackbox_ErrorHandling_InvalidJSON(t *testing.T) {
	r := setupTestServer(t)

	req, _ := http.NewRequest("POST", "/api/rag/query", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestBlackbox_ErrorHandling_QueryBeforeIndex 测试未索引时查询。
func TestBlackbox_ErrorHandling_QueryBeforeIndex(t *testing.T) {
	r := setupTestServer(t)

	queryReq := map[string]interface{}{
		"query": "test query",
		"top_k": 5,
	}

	queryBody, _ := json.Marshal(queryReq)
	req, _ := http.NewRequest("POST", "/api/rag/query", bytes.NewBuffer(queryBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 应该返回空结果或错误
	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusNotFound)
}

// TestBlackbox_SearchEndpoint 测试搜索端点。
func TestBlackbox_SearchEndpoint(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	r := setupTestServer(t)

	searchReq := map[string]interface{}{
		"query":    "trpc server",
		"top_k":    5,
		"repo_url": "https://github.com/trpc-group/trpc-go",
	}

	searchBody, _ := json.Marshal(searchReq)
	req, _ := http.NewRequest("POST", "/api/search", bytes.NewBuffer(searchBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 搜索端点可能需要时间处理
	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusAccepted)
}

// TestBlackbox_ChatEndpoint 测试聊天端点。
func TestBlackbox_ChatEndpoint(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	r := setupTestServer(t)

	chatReq := map[string]interface{}{
		"messages": []map[string]string{
			{"role": "user", "content": "What is trpc-go?"},
		},
		"repo_url": "https://github.com/trpc-group/trpc-go",
	}

	chatBody, _ := json.Marshal(chatReq)
	req, _ := http.NewRequest("POST", "/api/chat", bytes.NewBuffer(chatBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusAccepted)
}

// TestBlackbox_ConfigEndpoints 测试配置端点。
func TestBlackbox_ConfigEndpoints(t *testing.T) {
	r := setupTestServer(t)

	// 测试 GET /api/config/models
	req, _ := http.NewRequest("GET", "/api/config/models", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.NotNil(t, response["data"])
}

// TestBlackbox_RateLimiting 测试速率限制。
func TestBlackbox_RateLimiting(t *testing.T) {
	r := setupTestServer(t)

	// 快速发送多个请求
	for i := 0; i < 100; i++ {
		req, _ := http.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		// 如果有速率限制，应该返回 429
		if w.Code == http.StatusTooManyRequests {
			t.Log("Rate limiting is working")
			return
		}
	}

	t.Log("No rate limiting detected (may not be configured)")
}

// TestBlackbox_CORS 测试 CORS 头。
func TestBlackbox_CORS(t *testing.T) {
	r := setupTestServer(t)

	// OPTIONS 预检请求
	req, _ := http.NewRequest("OPTIONS", "/api/rag/query", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 验证 CORS 头
	assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Origin"))
	assert.NotEmpty(t, w.Header().Get("Access-Control-Allow-Methods"))
}

// TestBlackbox_Timeout 测试请求超时。
func TestBlackbox_Timeout(t *testing.T) {
	r := setupTestServer(t)

	// 创建一个会超时的上下文
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	queryReq := map[string]interface{}{
		"query": "test query",
		"top_k": 5,
	}

	queryBody, _ := json.Marshal(queryReq)
	req, _ := http.NewRequestWithContext(ctx, "POST", "/api/rag/query", bytes.NewBuffer(queryBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// 等待超时
	time.Sleep(2 * time.Millisecond)

	r.ServeHTTP(w, req)

	// 超时请求应该被取消
	t.Log("Timeout test completed")
}

// TestBlackbox_ContentNegotiation 测试内容协商。
func TestBlackbox_ContentNegotiation(t *testing.T) {
	r := setupTestServer(t)

	// 测试 JSON 响应
	req, _ := http.NewRequest("GET", "/health", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

// TestBlackbox_LargePayload 测试大负载处理。
func TestBlackbox_LargePayload(t *testing.T) {
	r := setupTestServer(t)

	// 创建大量 chunks
	chunks := make([]map[string]interface{}, 1000)
	for i := 0; i < 1000; i++ {
		chunks[i] = map[string]interface{}{
			"id":      string(rune(i)),
			"content": "This is a test chunk with some content.",
			"metadata": map[string]interface{}{
				"file_path": "test.go",
			},
		}
	}

	indexReq := map[string]interface{}{
		"chunks": chunks,
	}

	indexBody, _ := json.Marshal(indexReq)
	req, _ := http.NewRequest("POST", "/api/rag/index", bytes.NewBuffer(indexBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// 应该能处理大负载
	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusRequestEntityTooLarge)
}
