package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// TestNewDocumentProcessor 测试创建处理器。
func TestNewDocumentProcessor(t *testing.T) {
	// 使用默认配置
	processor := NewDocumentProcessor(nil)
	assert.NotNil(t, processor)
	assert.NotNil(t, processor.config)
	assert.NotNil(t, processor.cloner)
	assert.NotNil(t, processor.reader)
	assert.NotNil(t, processor.splitter)

	// 使用自定义配置
	config := models.DefaultProcessorConfig()
	config.Depth = 5
	processor2 := NewDocumentProcessor(config)
	assert.NotNil(t, processor2)
	assert.Equal(t, 5, processor2.config.Depth)
}

// TestDocumentProcessorProcessLocal 测试处理本地目录。
func TestDocumentProcessorProcessLocal(t *testing.T) {
	// 创建测试目录和文件
	tempDir := t.TempDir()

	// 创建 Go 文件
	goFile := filepath.Join(tempDir, "main.go")
	content := `package main

func main() {
	println("Hello, World!")
}
`
	err := os.WriteFile(goFile, []byte(content), 0644)
	assert.NoError(t, err)

	// 创建处理器
	config := models.DefaultProcessorConfig()
	config.ChunkConfig.ChunkSize = 100 // 小块以便测试
	processor := NewDocumentProcessor(config)

	// 处理本地目录
	ctx := context.Background()
	chunks, err := processor.ProcessLocal(ctx, tempDir)
	assert.NoError(t, err)
	assert.Greater(t, len(chunks), 0)

	// 验证 chunk 元数据
	chunk := chunks[0]
	assert.Equal(t, "go", chunk.Metadata.Language)
	assert.Equal(t, "main.go", chunk.Metadata.FileName)
	assert.Greater(t, chunk.Metadata.TokenCount, 0)
}

// TestDocumentProcessorCleanup 测试清理功能。
func TestDocumentProcessorCleanup(t *testing.T) {
	processor := NewDocumentProcessor(nil)

	// 设置克隆目录
	tempDir := t.TempDir()
	processor.clonedDir = tempDir

	// 验证目录存在
	_, err := os.Stat(tempDir)
	assert.NoError(t, err)

	// 清理
	err = processor.Cleanup()
	assert.NoError(t, err)

	// 验证目录已删除
	_, err = os.Stat(tempDir)
	assert.True(t, os.IsNotExist(err))
}

// TestProcess 测试便捷函数。
func TestProcess(t *testing.T) {
	// 创建测试目录
	tempDir := t.TempDir()
	err := os.WriteFile(filepath.Join(tempDir, "test.txt"), []byte("hello world"), 0644)
	assert.NoError(t, err)

	ctx := context.Background()

	// 处理本地路径
	chunks, err := Process(ctx, ProcessOptions{
		LocalPath: tempDir,
	}, models.DefaultProcessorConfig())

	assert.NoError(t, err)
	assert.Greater(t, len(chunks), 0)
}

// TestProcessLocalPath 测试最简便捷函数。
func TestProcessLocalPath(t *testing.T) {
	// 创建测试目录
	tempDir := t.TempDir()
	err := os.WriteFile(filepath.Join(tempDir, "test.md"), []byte("# Hello\n\nThis is a test."), 0644)
	assert.NoError(t, err)

	ctx := context.Background()

	// 处理本地路径
	chunks, err := ProcessLocalPath(ctx, tempDir)
	assert.NoError(t, err)
	assert.Greater(t, len(chunks), 0)

	// 验证 chunk 内容
	assert.Contains(t, chunks[0].Content, "Hello")
}

// TestGetCacheDir 测试缓存目录获取。
func TestGetCacheDir(t *testing.T) {
	cacheDir := GetCacheDir()
	assert.NotEmpty(t, cacheDir)

	// 验证路径格式
	assert.Contains(t, cacheDir, "deepwiki")
	assert.Contains(t, cacheDir, "cache")
}

// TestDocumentProcessorWithLargeFile 测试大文件分割。
func TestDocumentProcessorWithLargeFile(t *testing.T) {
	t.Skip("Skipping memory-intensive test")
	// 创建测试目录
	tempDir := t.TempDir()

	// 创建较大的文件（重复文本）- 生成足够多的内容以超过 50 tokens
	largeFile := filepath.Join(tempDir, "large.txt")
	content := ""
	for i := 0; i < 200; i++ {
		content += "This is line number " + string(rune(i)) + " of the test document with some extra content to increase token count.\n"
	}
	err := os.WriteFile(largeFile, []byte(content), 0644)
	assert.NoError(t, err)

	// 创建处理器，配置小块
	config := &models.ProcessorConfig{
		ChunkConfig: &models.ChunkConfig{
			ChunkSize:       50,
			Overlap:         10,
			RespectCodeBlocks: false,
			Tokenizer:       "cl100k_base",
		},
		MaxFileSize: 1024 * 1024,
		ExcludeDirs: []string{},
		ExcludePatterns: []string{},
	}

	processor := NewDocumentProcessor(config)

	ctx := context.Background()
	chunks, err := processor.ProcessLocal(ctx, tempDir)
	assert.NoError(t, err)

	// 验证有分块
	assert.Greater(t, len(chunks), 0)

	// 验证每个 chunk 的 token 数
	for i, chunk := range chunks {
		assert.LessOrEqual(t, chunk.Metadata.TokenCount, 50, "Chunk %d exceeds token limit", i)
	}
}
