package whitebox

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestDir 创建测试目录结构。
func setupTestDir(t *testing.T) string {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-reader-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)

	// 创建测试文件
	testFiles := map[string]string{
		"main.go":              "package main\n\nfunc main() {}\n",
		"README.md":            "# Test Project\n\nThis is a test.\n",
		"src/handler.go":       "package handler\n\nfunc Handle() {}\n",
		"src/utils.go":         "package utils\n\nfunc Util() {}\n",
		"test/test.go":         "package test\n\nfunc TestFunc() {}\n",
		"node_modules/lib.js":  "// Should be excluded\n",
		".git/config":          "# Git config\n",
		"vendor/dep.go":        "// Vendor dependency\n",
		"docs/guide.md":        "# Guide\n\nDocumentation.\n",
		"scripts/build.sh":     "#!/bin/bash\necho 'build'\n",
	}

	for path, content := range testFiles {
		fullPath := filepath.Join(tmpDir, path)
		dir := filepath.Dir(fullPath)
		err := os.MkdirAll(dir, 0755)
		require.NoError(t, err)
		err = os.WriteFile(fullPath, []byte(content), 0644)
		require.NoError(t, err)
	}

	return tmpDir
}

// TestReader_ReadGoFiles 测试读取 Go 文件。
func TestReader_ReadGoFiles(t *testing.T) {
	tmpDir := setupTestDir(t)
	defer os.RemoveAll(tmpDir)

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)
	require.NotEmpty(t, docs)

	// 统计 Go 文件数量
	goFileCount := 0
	for _, doc := range docs {
		if filepath.Ext(doc.FilePath) == ".go" {
			goFileCount++
		}
	}

	// 应该读取到 main.go, handler.go, utils.go, test.go
	// 但不包括 vendor/dep.go
	assert.GreaterOrEqual(t, goFileCount, 3, "Should read at least 3 Go files")

	// 验证文档内容
	for _, doc := range docs {
		assert.NotEmpty(t, doc.Content, "Document content should not be empty")
		assert.NotEmpty(t, doc.FilePath, "File path should not be empty")
		assert.NotEmpty(t, doc.Language, "Language should be detected")
	}
}

// TestReader_FilterExcludedDirs 测试过滤排除目录。
func TestReader_FilterExcludedDirs(t *testing.T) {
	tmpDir := setupTestDir(t)
	defer os.RemoveAll(tmpDir)

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)

	// 验证排除的目录中的文件没有被读取
	for _, doc := range docs {
		path := doc.FilePath
		assert.NotContains(t, path, "node_modules", "Should exclude node_modules")
		assert.NotContains(t, path, ".git", "Should exclude .git")
		assert.NotContains(t, path, "vendor", "Should exclude vendor")
	}
}

// TestReader_ReadMarkdownFiles 测试读取 Markdown 文件。
func TestReader_ReadMarkdownFiles(t *testing.T) {
	tmpDir := setupTestDir(t)
	defer os.RemoveAll(tmpDir)

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)

	// 统计 Markdown 文件
	mdFileCount := 0
	for _, doc := range docs {
		if filepath.Ext(doc.FilePath) == ".md" {
			mdFileCount++
		}
	}

	assert.GreaterOrEqual(t, mdFileCount, 2, "Should read at least 2 Markdown files")
}

// TestReader_EmptyDirectory 测试空目录。
func TestReader_EmptyDirectory(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-empty-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)
	assert.Empty(t, docs, "Empty directory should return no documents")
}

// TestReader_NonExistentDirectory 测试不存在的目录。
func TestReader_NonExistentDirectory(t *testing.T) {
	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	_, err := reader.ReadDir("/nonexistent/path/12345", nil)
	assert.Error(t, err, "Should return error for non-existent directory")
}

// TestReader_LargeFile 测试大文件处理。
func TestReader_LargeFile(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-large-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建一个大文件（1MB）
	largeContent := make([]byte, 1024*1024)
	for i := range largeContent {
		largeContent[i] = 'a'
	}

	largeFilePath := filepath.Join(tmpDir, "large.go")
	err = os.WriteFile(largeFilePath, largeContent, 0644)
	require.NoError(t, err)

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)
	require.Len(t, docs, 1)

	// 验证大文件被正确读取
	assert.Equal(t, len(largeContent), len(docs[0].Content))
}

// TestReader_BinaryFile 测试二进制文件跳过。
func TestReader_BinaryFile(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-binary-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建二进制文件
	binaryContent := []byte{0x00, 0x01, 0x02, 0xFF, 0xFE}
	binaryFilePath := filepath.Join(tmpDir, "binary.bin")
	err = os.WriteFile(binaryFilePath, binaryContent, 0644)
	require.NoError(t, err)

	// 创建文本文件
	textFilePath := filepath.Join(tmpDir, "text.go")
	err = os.WriteFile(textFilePath, []byte("package main"), 0644)
	require.NoError(t, err)

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)

	// 应该只读取文本文件
	assert.Len(t, docs, 1)
	assert.Contains(t, docs[0].FilePath, "text.go")
}

// TestReader_SymbolicLink 测试符号链接处理。
func TestReader_SymbolicLink(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-symlink-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建原始文件
	originalPath := filepath.Join(tmpDir, "original.go")
	err = os.WriteFile(originalPath, []byte("package main"), 0644)
	require.NoError(t, err)

	// 创建符号链接
	linkPath := filepath.Join(tmpDir, "link.go")
	err = os.Symlink(originalPath, linkPath)
	if err != nil {
		t.Skip("Cannot create symlink on this system")
	}

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)

	// 应该读取原始文件和/或符号链接
	assert.GreaterOrEqual(t, len(docs), 1)
}

// TestReader_NestedDirectories 测试嵌套目录。
func TestReader_NestedDirectories(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-nested-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建深层嵌套结构
	nestedPath := filepath.Join(tmpDir, "a", "b", "c", "d", "e")
	err = os.MkdirAll(nestedPath, 0755)
	require.NoError(t, err)

	// 在每层创建文件
	paths := []string{
		filepath.Join(tmpDir, "level0.go"),
		filepath.Join(tmpDir, "a", "level1.go"),
		filepath.Join(tmpDir, "a", "b", "level2.go"),
		filepath.Join(tmpDir, "a", "b", "c", "level3.go"),
		filepath.Join(tmpDir, "a", "b", "c", "d", "level4.go"),
		filepath.Join(tmpDir, "a", "b", "c", "d", "e", "level5.go"),
	}

	for _, path := range paths {
		err = os.WriteFile(path, []byte("package test"), 0644)
		require.NoError(t, err)
	}

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)

	// 应该读取所有层级的文件
	assert.Len(t, docs, 6)
}

// TestReader_SpecialCharactersInFilename 测试文件名中的特殊字符。
func TestReader_SpecialCharactersInFilename(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-special-test")
	err := os.MkdirAll(tmpDir, 0755)
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建带特殊字符的文件名
	specialFiles := []string{
		"file with spaces.go",
		"file-with-dashes.go",
		"file_with_underscores.go",
		"file.multiple.dots.go",
	}

	for _, filename := range specialFiles {
		path := filepath.Join(tmpDir, filename)
		err = os.WriteFile(path, []byte("package test"), 0644)
		require.NoError(t, err)
	}

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	docs, err := reader.ReadDir(tmpDir, nil)
	require.NoError(t, err)

	// 应该读取所有文件
	assert.Len(t, docs, len(specialFiles))
}

// TestReader_ContextCancellation 测试上下文取消。
func TestReader_ContextCancellation(t *testing.T) {
	tmpDir := setupTestDir(t)
	defer os.RemoveAll(tmpDir)

	_, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	config := models.DefaultProcessorConfig()
	filter := pipeline.NewFilterFromConfig(config)
	reader := pipeline.NewFileReader(filter)

	// ReadDir 目前不支持 context，但这是未来可能的改进
	docs, err := reader.ReadDir(tmpDir, nil)
	// 当前实现可能不会返回错误
	_ = docs
	_ = err
}
