package handler

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/cache"
	"github.com/stretchr/testify/assert"
)

// mockEmbedder for testing
type mockEmbedder struct{}

func (m *mockEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{1.0, 0.0, 0.0}, nil
}

func (m *mockEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i := range texts {
		result[i] = []float32{1.0, 0.0, 0.0}
	}
	return result, nil
}

func (m *mockEmbedder) Dimension() int {
	return 3
}

func (m *mockEmbedder) Model() string {
	return "mock-model"
}

func (m *mockEmbedder) Type() string {
	return "mock"
}

func TestSearchHandler_MissingRepoURL(t *testing.T) {
	req := models.SearchRequest{Query: "test"}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "repo_url is required")
}

func TestSearchHandler_MissingQuery(t *testing.T) {
	req := models.SearchRequest{RepoURL: "https://github.com/test/repo"}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "query is required")
}

func TestSearchHandler_ValidRequest(t *testing.T) {
	req := models.SearchRequest{
		RepoURL: "https://github.com/test/repo",
		Query:   "test query",
		TopK:    3,
	}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	assert.NotEqual(t, http.StatusBadRequest, w.Code)
}

func TestSearchHandler_DefaultTopK(t *testing.T) {
	req := models.SearchRequest{
		RepoURL: "https://github.com/test/repo",
		Query:   "test",
	}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	assert.NotEqual(t, http.StatusBadRequest, w.Code)
}

func TestSearchHandler_InvalidJSON(t *testing.T) {
	c, w := testutil.CreateTestContext("POST", "/search", "invalid")

	SearchHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "invalid request")
}

func TestSearchHandler_EmptyStrings(t *testing.T) {
	req := models.SearchRequest{RepoURL: "", Query: ""}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "repo_url is required")
}

func TestSearchHandler_NegativeTopK(t *testing.T) {
	req := models.SearchRequest{
		RepoURL: "https://github.com/test/repo",
		Query:   "test",
		TopK:    -1,
	}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	assert.NotEqual(t, http.StatusBadRequest, w.Code)
}

func TestSearchHandler_WithVectorSearch(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 初始化搜索服务
	emb := &mockEmbedder{}
	indexCache, err := cache.NewIndexCache(cache.Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	config := rag.DefaultSearchConfig()
	service, err := rag.NewSearchService(emb, indexCache, config)
	if err != nil {
		t.Fatalf("NewSearchService failed: %v", err)
	}
	defer service.Cleanup()

	// 初始化 handler
	InitSearchService(service)
	defer func() {
		searchService = nil // 清理
	}()

	// 创建测试仓库
	testRepoPath := tmpDir + "/test_repo"
	if err := os.MkdirAll(testRepoPath, 0755); err != nil {
		t.Fatalf("failed to create test repo: %v", err)
	}

	testFile := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	if err := os.WriteFile(testRepoPath+"/main.go", []byte(testFile), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// 测试向量检索
	req := models.SearchRequest{
		RepoURL: testRepoPath,
		Query:   "main function",
		TopK:    5,
	}
	c, w := testutil.CreateTestContext("POST", "/search", req)

	SearchHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)

	// 验证响应
	var resp models.SearchResponse
	if err := testutil.ParseResponse(w, &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	assert.NotEmpty(t, resp.Chunks)
	assert.Equal(t, "main function", resp.Query)
}
