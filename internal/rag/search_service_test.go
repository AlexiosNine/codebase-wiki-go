package rag

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/cache"
)

func TestNewSearchService(t *testing.T) {
	tmpDir := t.TempDir()

	emb := &mockEmbedder{}
	indexCache, err := cache.NewIndexCache(cache.Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	config := DefaultSearchConfig()
	service, err := NewSearchService(emb, indexCache, config)
	if err != nil {
		t.Fatalf("NewSearchService failed: %v", err)
	}

	if service.embedder == nil {
		t.Error("embedder should not be nil")
	}

	if service.cache == nil {
		t.Error("cache should not be nil")
	}

	if service.processor == nil {
		t.Error("processor should not be nil")
	}

	if service.config.Dimension != 3 {
		t.Errorf("expected dimension=3, got %d", service.config.Dimension)
	}
}

func TestSearchService_BuildIndex(t *testing.T) {
	tmpDir := t.TempDir()

	emb := &mockEmbedder{}
	indexCache, err := cache.NewIndexCache(cache.Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	config := DefaultSearchConfig()
	service, err := NewSearchService(emb, indexCache, config)
	if err != nil {
		t.Fatalf("NewSearchService failed: %v", err)
	}
	defer service.Cleanup()

	ctx := context.Background()

	// 使用本地测试目录（需要存在）
	// 注意: 这个测试需要真实的仓库，跳过如果不存在
	testRepoPath := tmpDir + "/test_repo"
	if err := createTestRepo(testRepoPath); err != nil {
		t.Skip("skipping test: cannot create test repo")
	}

	index, err := service.BuildIndex(ctx, testRepoPath, "test-commit")
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	if index.RepoURL != testRepoPath {
		t.Errorf("expected RepoURL=%s, got %s", testRepoPath, index.RepoURL)
	}

	if index.CommitHash != "test-commit" {
		t.Errorf("expected CommitHash=test-commit, got %s", index.CommitHash)
	}

	if index.Retriever == nil {
		t.Error("retriever should not be nil")
	}

	if index.Retriever.Count() == 0 {
		t.Error("retriever should contain chunks")
	}
}

func TestSearchService_Search(t *testing.T) {
	tmpDir := t.TempDir()

	emb := &mockEmbedder{}
	indexCache, err := cache.NewIndexCache(cache.Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	config := DefaultSearchConfig()
	service, err := NewSearchService(emb, indexCache, config)
	if err != nil {
		t.Fatalf("NewSearchService failed: %v", err)
	}
	defer service.Cleanup()

	ctx := context.Background()

	// 创建测试仓库
	testRepoPath := tmpDir + "/test_repo"
	if err := createTestRepo(testRepoPath); err != nil {
		t.Skip("skipping test: cannot create test repo")
	}

	// 首次查询（构建索引）
	start := time.Now()
	chunks1, err := service.Search(ctx, testRepoPath, "test query", 5)
	duration1 := time.Since(start)

	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(chunks1) == 0 {
		t.Error("expected non-empty chunks")
	}

	t.Logf("First query: %v", duration1)

	// 后续查询（使用缓存）
	start = time.Now()
	chunks2, err := service.Search(ctx, testRepoPath, "another query", 5)
	duration2 := time.Since(start)

	if err != nil {
		t.Fatalf("Search (cached) failed: %v", err)
	}

	if len(chunks2) == 0 {
		t.Error("expected non-empty chunks")
	}

	t.Logf("Cached query: %v", duration2)

	// 验证缓存加速
	if duration2 >= duration1 {
		t.Logf("Warning: cached query not faster (first=%v, cached=%v)", duration1, duration2)
	}
}

func TestSearchService_InvalidateCache(t *testing.T) {
	tmpDir := t.TempDir()

	emb := &mockEmbedder{}
	indexCache, err := cache.NewIndexCache(cache.Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	config := DefaultSearchConfig()
	service, err := NewSearchService(emb, indexCache, config)
	if err != nil {
		t.Fatalf("NewSearchService failed: %v", err)
	}
	defer service.Cleanup()

	ctx := context.Background()

	testRepoPath := tmpDir + "/test_repo"
	if err := createTestRepo(testRepoPath); err != nil {
		t.Skip("skipping test: cannot create test repo")
	}

	// 构建索引
	_, err = service.BuildIndex(ctx, testRepoPath, "commit1")
	if err != nil {
		t.Fatalf("BuildIndex failed: %v", err)
	}

	// 验证缓存存在
	if _, err := indexCache.Get(testRepoPath); err != nil {
		t.Fatalf("cache should exist")
	}

	// 使缓存失效
	if err := service.InvalidateCache(testRepoPath); err != nil {
		t.Fatalf("InvalidateCache failed: %v", err)
	}

	// 验证缓存已删除
	if _, err := indexCache.Get(testRepoPath); err == nil {
		t.Error("cache should be invalidated")
	}
}

func TestExtractTexts(t *testing.T) {
	chunks := []models.Chunk{
		{ID: "1", Content: "content 1"},
		{ID: "2", Content: "content 2"},
		{ID: "3", Content: "content 3"},
	}

	texts := extractTexts(chunks)

	if len(texts) != 3 {
		t.Errorf("expected 3 texts, got %d", len(texts))
	}

	if texts[0] != "content 1" {
		t.Errorf("expected 'content 1', got '%s'", texts[0])
	}
}

func TestIsRemoteURL(t *testing.T) {
	tests := []struct {
		url      string
		expected bool
	}{
		{"https://github.com/test/repo", true},
		{"http://gitlab.com/test/repo", true},
		{"git@github.com:test/repo.git", true},
		{"/local/path", false},
		{"./relative/path", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isRemoteURL(tt.url)
		if result != tt.expected {
			t.Errorf("isRemoteURL(%s) = %v, expected %v", tt.url, result, tt.expected)
		}
	}
}

// createTestRepo 创建测试仓库。
func createTestRepo(path string) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}

	// 创建测试文件
	testFile := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	return os.WriteFile(path+"/main.go", []byte(testFile), 0644)
}
