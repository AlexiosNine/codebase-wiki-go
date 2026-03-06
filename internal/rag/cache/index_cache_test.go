package cache

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
)

func TestNewIndexCache(t *testing.T) {
	// 使用临时目录
	tmpDir := t.TempDir()

	config := Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	}

	cache, err := NewIndexCache(config)
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	if cache.maxMemorySize != 10 {
		t.Errorf("expected maxMemorySize=10, got %d", cache.maxMemorySize)
	}

	if cache.ttl != 1*time.Hour {
		t.Errorf("expected ttl=1h, got %v", cache.ttl)
	}

	// 验证目录已创建
	if _, err := os.Stat(tmpDir); os.IsNotExist(err) {
		t.Errorf("disk cache directory not created")
	}
}

func TestIndexCache_SetAndGet(t *testing.T) {
	tmpDir := t.TempDir()

	cache, err := NewIndexCache(Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	// 创建测试索引
	ret, err := retriever.NewMemoryRetriever(retriever.Config{
		Dimension: 256,
		Metric:    "cosine",
	})
	if err != nil {
		t.Fatalf("NewMemoryRetriever failed: %v", err)
	}

	// 添加测试数据
	chunks := []models.Chunk{
		{
			ID:      "chunk1",
			Content: "test content 1",
			Metadata: models.ChunkMetadata{
				RepoURL:  "https://github.com/test/repo",
				FilePath: "test.go",
			},
		},
	}
	embeddings := [][]float32{
		make([]float32, 256),
	}

	ctx := context.Background()
	if err := ret.Add(ctx, chunks, embeddings); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	index := &CachedIndex{
		RepoURL:       "https://github.com/test/repo",
		CommitHash:    "abc123",
		Chunks:        chunks,
		Retriever:     ret,
		RetrieverType: "memory",
		CreatedAt:     time.Now(),
	}

	// 测试 Set
	if err := cache.Set("https://github.com/test/repo", index); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// 测试 Get（从内存）
	cached, err := cache.Get("https://github.com/test/repo")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if cached.RepoURL != index.RepoURL {
		t.Errorf("expected RepoURL=%s, got %s", index.RepoURL, cached.RepoURL)
	}

	if cached.CommitHash != index.CommitHash {
		t.Errorf("expected CommitHash=%s, got %s", index.CommitHash, cached.CommitHash)
	}

	if cached.Retriever.Count() != 1 {
		t.Errorf("expected retriever count=1, got %d", cached.Retriever.Count())
	}
}

func TestIndexCache_LoadFromDisk(t *testing.T) {
	tmpDir := t.TempDir()

	cache, err := NewIndexCache(Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	// 创建并保存索引
	ret, err := retriever.NewMemoryRetriever(retriever.Config{
		Dimension: 256,
		Metric:    "cosine",
	})
	if err != nil {
		t.Fatalf("NewMemoryRetriever failed: %v", err)
	}

	chunks := []models.Chunk{
		{
			ID:      "chunk1",
			Content: "test content",
			Metadata: models.ChunkMetadata{
				RepoURL: "https://github.com/test/repo",
			},
		},
	}
	embeddings := [][]float32{make([]float32, 256)}

	ctx := context.Background()
	ret.Add(ctx, chunks, embeddings)

	index := &CachedIndex{
		RepoURL:       "https://github.com/test/repo",
		CommitHash:    "abc123",
		Chunks:        chunks,
		Retriever:     ret,
		RetrieverType: "memory",
		CreatedAt:     time.Now(),
	}

	if err := cache.Set("https://github.com/test/repo", index); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// 清空内存缓存
	cache.memCache.Purge()

	// 从磁盘加载
	cached, err := cache.Get("https://github.com/test/repo")
	if err != nil {
		t.Fatalf("Get (from disk) failed: %v", err)
	}

	if cached.RepoURL != index.RepoURL {
		t.Errorf("expected RepoURL=%s, got %s", index.RepoURL, cached.RepoURL)
	}

	if cached.Retriever.Count() != 1 {
		t.Errorf("expected retriever count=1, got %d", cached.Retriever.Count())
	}
}

func TestIndexCache_Invalidate(t *testing.T) {
	tmpDir := t.TempDir()

	cache, err := NewIndexCache(Config{
		MaxMemorySize: 10,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	// 创建并保存索引
	ret, _ := retriever.NewMemoryRetriever(retriever.Config{
		Dimension: 256,
		Metric:    "cosine",
	})

	index := &CachedIndex{
		RepoURL:       "https://github.com/test/repo",
		CommitHash:    "abc123",
		Retriever:     ret,
		RetrieverType: "memory",
		CreatedAt:     time.Now(),
	}

	cache.Set("https://github.com/test/repo", index)

	// 验证缓存存在
	if _, err := cache.Get("https://github.com/test/repo"); err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	// 使缓存失效
	if err := cache.Invalidate("https://github.com/test/repo"); err != nil {
		t.Fatalf("Invalidate failed: %v", err)
	}

	// 验证缓存已删除
	if _, err := cache.Get("https://github.com/test/repo"); err == nil {
		t.Errorf("expected cache to be invalidated")
	}
}

func TestIndexCache_Expiration(t *testing.T) {
	tmpDir := t.TempDir()

	cache, err := NewIndexCache(Config{
		MaxMemorySize: 10,
		TTL:           100 * time.Millisecond, // 短 TTL 用于测试
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	ret, _ := retriever.NewMemoryRetriever(retriever.Config{
		Dimension: 256,
		Metric:    "cosine",
	})

	index := &CachedIndex{
		RepoURL:       "https://github.com/test/repo",
		CommitHash:    "abc123",
		Retriever:     ret,
		RetrieverType: "memory",
		CreatedAt:     time.Now(),
	}

	cache.Set("https://github.com/test/repo", index)

	// 等待过期
	time.Sleep(200 * time.Millisecond)

	// 验证缓存已过期
	if _, err := cache.Get("https://github.com/test/repo"); err == nil {
		t.Errorf("expected cache to be expired")
	}
}

func TestIndexCache_CleanupExpired(t *testing.T) {
	tmpDir := t.TempDir()

	cache, err := NewIndexCache(Config{
		MaxMemorySize: 10,
		TTL:           100 * time.Millisecond,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	ret, _ := retriever.NewMemoryRetriever(retriever.Config{
		Dimension: 256,
		Metric:    "cosine",
	})

	index := &CachedIndex{
		RepoURL:       "https://github.com/test/repo",
		CommitHash:    "abc123",
		Retriever:     ret,
		RetrieverType: "memory",
		CreatedAt:     time.Now(),
	}

	cache.Set("https://github.com/test/repo", index)

	// 验证文件存在
	hash := hashRepoURL("https://github.com/test/repo")
	metaPath := filepath.Join(tmpDir, hash+".meta.json")
	if _, err := os.Stat(metaPath); os.IsNotExist(err) {
		t.Fatalf("metadata file not created")
	}

	// 等待过期
	time.Sleep(200 * time.Millisecond)

	// 清理过期缓存
	if err := cache.CleanupExpired(); err != nil {
		t.Fatalf("CleanupExpired failed: %v", err)
	}

	// 验证文件已删除
	if _, err := os.Stat(metaPath); !os.IsNotExist(err) {
		t.Errorf("expected metadata file to be deleted")
	}
}

func TestIndexCache_LRUEviction(t *testing.T) {
	tmpDir := t.TempDir()

	// 创建只能缓存 2 个索引的缓存
	cache, err := NewIndexCache(Config{
		MaxMemorySize: 2,
		TTL:           1 * time.Hour,
		DiskPath:      tmpDir,
	})
	if err != nil {
		t.Fatalf("NewIndexCache failed: %v", err)
	}

	// 添加 3 个索引
	for i := 1; i <= 3; i++ {
		ret, _ := retriever.NewMemoryRetriever(retriever.Config{
			Dimension: 256,
			Metric:    "cosine",
		})

		repoURL := fmt.Sprintf("https://github.com/test/repo%d", i)
		index := &CachedIndex{
			RepoURL:       repoURL,
			CommitHash:    "abc123",
			Retriever:     ret,
			RetrieverType: "memory",
			CreatedAt:     time.Now(),
		}

		cache.Set(repoURL, index)
	}

	// 验证内存缓存只有 2 个
	if cache.Count() != 2 {
		t.Errorf("expected memory cache count=2, got %d", cache.Count())
	}

	// 验证第一个索引被淘汰（但磁盘上仍存在）
	_, err = cache.Get("https://github.com/test/repo1")
	if err != nil {
		t.Errorf("expected to load from disk, got error: %v", err)
	}
}

func TestHashRepoURL(t *testing.T) {
	url1 := "https://github.com/test/repo"
	url2 := "https://github.com/test/repo"
	url3 := "https://github.com/test/other"

	hash1 := hashRepoURL(url1)
	hash2 := hashRepoURL(url2)
	hash3 := hashRepoURL(url3)

	// 相同 URL 应该产生相同哈希
	if hash1 != hash2 {
		t.Errorf("expected same hash for same URL")
	}

	// 不同 URL 应该产生不同哈希
	if hash1 == hash3 {
		t.Errorf("expected different hash for different URL")
	}

	// 哈希长度应该是 16
	if len(hash1) != 16 {
		t.Errorf("expected hash length=16, got %d", len(hash1))
	}
}
