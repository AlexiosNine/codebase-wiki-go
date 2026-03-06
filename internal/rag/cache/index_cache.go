// Package cache 提供向量索引缓存管理功能。
//
// 该包实现了两层缓存机制：
//   - L1 内存缓存：使用 LRU 策略，快速访问（<0.01s）
//   - L2 磁盘缓存：持久化存储，加载时间（0.1-0.3s）
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
)

// IndexCache 管理向量索引的内存和磁盘缓存。
//
// 用途: 缓存已构建的向量索引，避免重复处理仓库和生成 embeddings。
//
// 缓存层级:
//   - L1 内存缓存: LRU 策略，最多缓存 maxMemorySize 个索引
//   - L2 磁盘缓存: 持久化所有索引到 diskPath
//
// 缓存失效:
//   - 时间过期: TTL 默认 7 天
//   - 仓库更新: 检测 Git commit hash 变化
//   - 手动清理: 调用 Invalidate()
type IndexCache struct {
	// 内存缓存 (L1) - 使用 LRU
	memCache *lru.Cache[string, *CachedIndex]

	// 磁盘缓存路径 (L2)
	diskPath string // ~/.adalflow/databases/

	// 配置
	maxMemorySize int           // 最大内存缓存数量（默认 100）
	ttl           time.Duration // 缓存过期时间（默认 7 天）

	mu sync.RWMutex
}

// CachedIndex 表示缓存的向量索引。
//
// 用途: 存储索引的完整信息，包括 Retriever 和元数据。
type CachedIndex struct {
	RepoURL       string              // 仓库 URL
	CommitHash    string              // Git commit hash（用于检测更新）
	Chunks        []models.Chunk      // 文档块
	Retriever     retriever.Retriever // Memory 或 FAISS
	RetrieverType string              // "memory" 或 "faiss"
	CreatedAt     time.Time           // 创建时间
	ExpiresAt     time.Time           // 过期时间
}

// Config 索引缓存配置。
type Config struct {
	MaxMemorySize int           // 最大内存缓存数量（默认 100）
	TTL           time.Duration // 缓存过期时间（默认 7 天）
	DiskPath      string        // 磁盘缓存路径（默认 ~/.adalflow/databases/）
}

// DefaultConfig 返回默认配置。
func DefaultConfig() Config {
	homeDir, _ := os.UserHomeDir()
	return Config{
		MaxMemorySize: 100,
		TTL:           7 * 24 * time.Hour, // 7 天
		DiskPath:      filepath.Join(homeDir, ".adalflow", "databases"),
	}
}

// NewIndexCache 创建索引缓存管理器。
//
// 参数:
//   - config: 缓存配置
//
// 返回:
//   - *IndexCache: 缓存管理器实例
//   - error: 创建失败时返回错误
func NewIndexCache(config Config) (*IndexCache, error) {
	// 使用默认值
	if config.MaxMemorySize <= 0 {
		config.MaxMemorySize = 100
	}
	if config.TTL <= 0 {
		config.TTL = 7 * 24 * time.Hour
	}
	if config.DiskPath == "" {
		homeDir, _ := os.UserHomeDir()
		config.DiskPath = filepath.Join(homeDir, ".adalflow", "databases")
	}

	// 创建磁盘缓存目录
	if err := os.MkdirAll(config.DiskPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create disk cache directory: %w", err)
	}

	// 创建 LRU 缓存
	memCache, err := lru.New[string, *CachedIndex](config.MaxMemorySize)
	if err != nil {
		return nil, fmt.Errorf("failed to create LRU cache: %w", err)
	}

	return &IndexCache{
		memCache:      memCache,
		diskPath:      config.DiskPath,
		maxMemorySize: config.MaxMemorySize,
		ttl:           config.TTL,
	}, nil
}

// Get 获取缓存的索引（先查内存，再查磁盘）。
//
// 参数:
//   - repoURL: 仓库 URL
//
// 返回:
//   - *CachedIndex: 缓存的索引，未找到时返回 nil
//   - error: 加载错误
func (c *IndexCache) Get(repoURL string) (*CachedIndex, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 1. 尝试从内存缓存获取
	if val, ok := c.memCache.Get(repoURL); ok {
		// 检查是否过期
		if time.Now().Before(val.ExpiresAt) {
			return val, nil
		}
		// 过期，从缓存移除
		c.memCache.Remove(repoURL)
	}

	// 2. 尝试从磁盘加载
	return c.loadFromDisk(repoURL)
}

// Set 设置缓存索引（同时写入内存和磁盘）。
//
// 参数:
//   - repoURL: 仓库 URL
//   - index: 索引数据
//
// 返回:
//   - error: 保存失败时返回错误
func (c *IndexCache) Set(repoURL string, index *CachedIndex) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 设置过期时间
	if index.ExpiresAt.IsZero() {
		index.ExpiresAt = time.Now().Add(c.ttl)
	}

	// 1. 写入内存缓存（LRU 自动淘汰）
	c.memCache.Add(repoURL, index)

	// 2. 持久化到磁盘
	return c.saveToDisk(repoURL, index)
}

// loadFromDisk 从磁盘加载索引。
func (c *IndexCache) loadFromDisk(repoURL string) (*CachedIndex, error) {
	hash := hashRepoURL(repoURL)
	basePath := filepath.Join(c.diskPath, hash)

	// 1. 加载元数据
	metaPath := basePath + ".meta.json"
	metaData, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("metadata not found: %w", err)
	}

	var meta struct {
		RepoURL       string    `json:"repo_url"`
		CommitHash    string    `json:"commit_hash"`
		RetrieverType string    `json:"retriever_type"`
		CreatedAt     time.Time `json:"created_at"`
		ExpiresAt     time.Time `json:"expires_at"`
		Dimension     int       `json:"dimension"`
		Metric        string    `json:"metric"`
	}
	if err := json.Unmarshal(metaData, &meta); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	// 2. 检查是否过期
	if time.Now().After(meta.ExpiresAt) {
		return nil, fmt.Errorf("cache expired")
	}

	// 3. 加载 Retriever
	var ret retriever.Retriever
	if meta.RetrieverType == "faiss" {
		ret, err = retriever.NewFaissRetriever(retriever.Config{
			Dimension: meta.Dimension,
			Metric:    meta.Metric,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create FAISS retriever: %w", err)
		}
		err = ret.Load(basePath)
	} else {
		// Memory retriever
		ret, err = retriever.NewMemoryRetriever(retriever.Config{
			Dimension: meta.Dimension,
			Metric:    meta.Metric,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create memory retriever: %w", err)
		}
		err = ret.Load(basePath + ".json")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load retriever: %w", err)
	}

	// 4. 构建 CachedIndex
	index := &CachedIndex{
		RepoURL:       meta.RepoURL,
		CommitHash:    meta.CommitHash,
		Retriever:     ret,
		RetrieverType: meta.RetrieverType,
		CreatedAt:     meta.CreatedAt,
		ExpiresAt:     meta.ExpiresAt,
	}

	// 5. 加入内存缓存
	c.memCache.Add(repoURL, index)

	return index, nil
}

// saveToDisk 保存索引到磁盘。
func (c *IndexCache) saveToDisk(repoURL string, index *CachedIndex) error {
	hash := hashRepoURL(repoURL)
	basePath := filepath.Join(c.diskPath, hash)

	// 1. 保存 Retriever
	var err error
	if index.RetrieverType == "faiss" {
		// FAISS: 保存为 .index + .meta.json
		err = index.Retriever.Save(basePath)
	} else {
		// Memory: 保存为 .json
		err = index.Retriever.Save(basePath + ".json")
	}
	if err != nil {
		return fmt.Errorf("failed to save retriever: %w", err)
	}

	// 2. 保存元数据
	meta := map[string]interface{}{
		"repo_url":       index.RepoURL,
		"commit_hash":    index.CommitHash,
		"retriever_type": index.RetrieverType,
		"created_at":     index.CreatedAt,
		"expires_at":     index.ExpiresAt,
		"dimension":      index.Retriever.Dimension(),
		"metric":         "cosine", // 默认使用 cosine
	}
	metaData, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	metaPath := basePath + ".meta.json"
	if err := os.WriteFile(metaPath, metaData, 0644); err != nil {
		return fmt.Errorf("failed to write metadata: %w", err)
	}

	return nil
}

// Invalidate 使缓存失效。
//
// 参数:
//   - repoURL: 仓库 URL
//
// 返回:
//   - error: 删除失败时返回错误
func (c *IndexCache) Invalidate(repoURL string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 1. 从内存移除
	c.memCache.Remove(repoURL)

	// 2. 删除磁盘文件
	hash := hashRepoURL(repoURL)
	basePath := filepath.Join(c.diskPath, hash)

	// 删除所有相关文件（忽略错误）
	os.Remove(basePath + ".json")
	os.Remove(basePath + ".index")
	os.Remove(basePath + ".meta.json")

	return nil
}

// CleanupExpired 清理过期的磁盘缓存。
//
// 用途: 定期清理过期的缓存文件，释放磁盘空间。
//
// 返回:
//   - error: 清理失败时返回错误
func (c *IndexCache) CleanupExpired() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	files, err := os.ReadDir(c.diskPath)
	if err != nil {
		return fmt.Errorf("failed to read disk cache directory: %w", err)
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".meta.json") {
			continue
		}

		metaPath := filepath.Join(c.diskPath, file.Name())
		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}

		var meta struct {
			ExpiresAt time.Time `json:"expires_at"`
		}
		if err := json.Unmarshal(data, &meta); err != nil {
			continue
		}

		// 如果过期，删除相关文件
		if time.Now().After(meta.ExpiresAt) {
			baseName := strings.TrimSuffix(file.Name(), ".meta.json")
			basePath := filepath.Join(c.diskPath, baseName)

			os.Remove(basePath + ".json")
			os.Remove(basePath + ".index")
			os.Remove(metaPath)
		}
	}

	return nil
}

// Count 返回内存缓存中的索引数量。
func (c *IndexCache) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.memCache.Len()
}

// Clear 清空所有缓存（内存 + 磁盘）。
//
// 警告: 此操作不可逆，会删除所有缓存数据。
func (c *IndexCache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 1. 清空内存缓存
	c.memCache.Purge()

	// 2. 删除磁盘缓存目录
	if err := os.RemoveAll(c.diskPath); err != nil {
		return fmt.Errorf("failed to remove disk cache: %w", err)
	}

	// 3. 重新创建目录
	if err := os.MkdirAll(c.diskPath, 0755); err != nil {
		return fmt.Errorf("failed to recreate disk cache directory: %w", err)
	}

	return nil
}

// hashRepoURL 生成仓库 URL 的哈希值。
//
// 用途: 将 URL 转换为文件名安全的哈希字符串。
//
// 参数:
//   - repoURL: 仓库 URL
//
// 返回:
//   - string: 16 字符的哈希值
func hashRepoURL(repoURL string) string {
	h := sha256.Sum256([]byte(repoURL))
	return hex.EncodeToString(h[:])[:16]
}
