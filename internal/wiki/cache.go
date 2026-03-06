// Package wiki 提供 Wiki 生成和管理功能。
package wiki

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Cache 管理 Wiki 缓存。
type Cache struct {
	cacheDir string
}

// NewCache 创建 Wiki 缓存管理器。
func NewCache(cacheDir string) (*Cache, error) {
	if cacheDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("get home dir: %w", err)
		}
		cacheDir = filepath.Join(home, ".adalflow", "wikicache")
	}

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	return &Cache{cacheDir: cacheDir}, nil
}

// Save 保存 Wiki 到缓存。
func (c *Cache) Save(wiki *Wiki) error {
	path := filepath.Join(c.cacheDir, wiki.ID+".json")
	data, err := json.MarshalIndent(wiki, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal wiki: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

// Load 从缓存加载 Wiki。
func (c *Cache) Load(wikiID string) (*Wiki, error) {
	path := filepath.Join(c.cacheDir, wikiID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("wiki not found: %s", wikiID)
		}
		return nil, fmt.Errorf("read file: %w", err)
	}

	var wiki Wiki
	if err := json.Unmarshal(data, &wiki); err != nil {
		return nil, fmt.Errorf("unmarshal wiki: %w", err)
	}

	return &wiki, nil
}

// Delete 删除缓存的 Wiki。
func (c *Cache) Delete(wikiID string) error {
	path := filepath.Join(c.cacheDir, wikiID+".json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}

// List 列出所有缓存的 Wiki。
func (c *Cache) List() ([]Wiki, error) {
	entries, err := os.ReadDir(c.cacheDir)
	if err != nil {
		return nil, fmt.Errorf("read cache dir: %w", err)
	}

	wikis := make([]Wiki, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		wikiID := entry.Name()[:len(entry.Name())-5]
		wiki, err := c.Load(wikiID)
		if err != nil {
			continue
		}
		wikis = append(wikis, *wiki)
	}

	return wikis, nil
}
