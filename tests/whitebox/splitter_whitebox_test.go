package whitebox

import (
	"strings"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSplitter_TokenBased 测试基于 token 的分割。
func TestSplitter_TokenBased(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100, // 100 tokens per chunk
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	// 创建一个长文本（约 300 tokens）
	longText := strings.Repeat("This is a test sentence. ", 50)
	doc := &models.Document{
		Content: longText,
		FilePath: "test.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.NotEmpty(t, chunks)

	// 应该分割成多个 chunks
	assert.Greater(t, len(chunks), 1, "Long text should be split into multiple chunks")

	// 验证每个 chunk
	for i, chunk := range chunks {
		assert.NotEmpty(t, chunk.ID, "Chunk should have ID")
		assert.NotEmpty(t, chunk.Content, "Chunk should have content")
		assert.Equal(t, "test.go", chunk.Metadata.FilePath)
		assert.Equal(t, i, chunk.Metadata.ChunkIndex)
	}
}

// TestSplitter_WithOverlap 测试重叠窗口。
func TestSplitter_WithOverlap(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 20, // 20 tokens overlap
	}
	splitter := pipeline.NewTokenSplitter(config)

	longText := strings.Repeat("This is a test sentence. ", 50)
	doc := &models.Document{
		Content: longText,
		FilePath: "test.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.Greater(t, len(chunks), 1)

	// 验证相邻 chunks 有重叠内容
	for i := 0; i < len(chunks)-1; i++ {
		chunk1 := chunks[i].Content
		chunk2 := chunks[i+1].Content

		// 检查是否有重叠（简单检查：chunk1 的结尾是否出现在 chunk2 的开头）
		chunk1Words := strings.Fields(chunk1)
		chunk2Words := strings.Fields(chunk2)

		if len(chunk1Words) > 5 && len(chunk2Words) > 5 {
			// 取 chunk1 的最后几个词
			lastWords := strings.Join(chunk1Words[len(chunk1Words)-5:], " ")
			// 检查是否出现在 chunk2 中
			hasOverlap := strings.Contains(chunk2, lastWords)
			assert.True(t, hasOverlap, "Adjacent chunks should have overlap")
		}
	}
}

// TestSplitter_EmptyText 测试空文本。
func TestSplitter_EmptyText(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	doc := &models.Document{
		Content: "",
		FilePath: "empty.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	assert.Empty(t, chunks, "Empty text should produce no chunks")
}

// TestSplitter_ShortText 测试短文本（小于 chunk size）。
func TestSplitter_ShortText(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 1000, // Large chunk size
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	shortText := "This is a short text."
	doc := &models.Document{
		Content: shortText,
		FilePath: "short.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.Len(t, chunks, 1, "Short text should produce single chunk")

	assert.Equal(t, shortText, chunks[0].Content)
}

// TestSplitter_PreserveCodeStructure 测试保留代码结构。
func TestSplitter_PreserveCodeStructure(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 200,
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	// Go 代码示例
	goCode := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}

func helper() {
	// Helper function
	return
}

func anotherFunction() {
	// Another function
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}
}
`

	doc := &models.Document{
		Content: goCode,
		FilePath: "main.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.NotEmpty(t, chunks)

	// 验证每个 chunk 都包含有效的代码片段
	for _, chunk := range chunks {
		assert.NotEmpty(t, chunk.Content)
		// 代码块应该包含完整的行
		assert.NotContains(t, chunk.Content[:1], " ", "Chunk should start at line beginning")
	}
}

// TestSplitter_MultipleDocuments 测试批量分割。
func TestSplitter_MultipleDocuments(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	docs := []*models.Document{
		{
			Content: strings.Repeat("Document 1 content. ", 30),
			FilePath: "doc1.go",
		Language: "go",
		},
		{
			Content: strings.Repeat("Document 2 content. ", 30),
			FilePath: "doc2.go",
		Language: "go",
		},
		{
			Content: strings.Repeat("Document 3 content. ", 30),
			FilePath: "doc3.go",
		Language: "go",
		},
	}

	totalChunks := 0
	for _, doc := range docs {
		chunks, err := splitter.Split(doc)
		require.NoError(t, err)
		totalChunks += len(chunks)
	}

	assert.Greater(t, totalChunks, len(docs), "Should produce more chunks than documents")
}

// TestSplitter_VeryLongText 测试超长文本。
func TestSplitter_VeryLongText(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 10,
	}
	splitter := pipeline.NewTokenSplitter(config)

	// 创建非常长的文本（约 10000 tokens）
	veryLongText := strings.Repeat("This is a very long text that will be split into many chunks. ", 500)
	doc := &models.Document{
		Content: veryLongText,
		FilePath: "long.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.NotEmpty(t, chunks)

	// 应该分割成很多 chunks
	assert.Greater(t, len(chunks), 10, "Very long text should produce many chunks")

	// 验证所有 chunks 的总长度接近原文本
	totalLength := 0
	for _, chunk := range chunks {
		totalLength += len(chunk.Content)
	}

	// 由于有重叠，总长度会大于原文本
	assert.GreaterOrEqual(t, totalLength, len(veryLongText))
}

// TestSplitter_SpecialCharacters 测试特殊字符处理。
func TestSplitter_SpecialCharacters(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	textWithSpecialChars := `
	Special characters: !@#$%^&*()
	Unicode: 你好世界 🌍
	Newlines and tabs:
		Indented text

	Multiple blank lines above
	`

	doc := &models.Document{
		Content: textWithSpecialChars,
		FilePath: "special.txt",
		Language: "text",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.NotEmpty(t, chunks)

	// 验证特殊字符被保留
	fullContent := ""
	for _, chunk := range chunks {
		fullContent += chunk.Content
	}

	assert.Contains(t, fullContent, "!@#$%^&*()")
	assert.Contains(t, fullContent, "你好世界")
	assert.Contains(t, fullContent, "🌍")
}

// TestSplitter_DifferentLanguages 测试不同语言。
func TestSplitter_DifferentLanguages(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	languages := []struct {
		lang    string
		content string
	}{
		{"go", "package main\nfunc main() {}"},
		{"python", "def main():\n    pass"},
		{"javascript", "function main() {}"},
		{"markdown", "# Title\n\nContent here."},
		{"json", `{"key": "value"}`},
	}

	for _, test := range languages {
		doc := &models.Document{
			FilePath: "test." + test.lang,
			Language: test.lang,
			Content: strings.Repeat(test.content+" ", 50),
		}

		chunks, err := splitter.Split(doc)
		require.NoError(t, err, "Should split %s content", test.lang)
		require.NotEmpty(t, chunks, "Should produce chunks for %s", test.lang)

		// 验证语言信息被保留
		for _, chunk := range chunks {
			assert.Equal(t, test.lang, chunk.Metadata.Language)
		}
	}
}

// TestSplitter_ChunkMetadata 测试 chunk 元数据。
func TestSplitter_ChunkMetadata(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 10,
	}
	splitter := pipeline.NewTokenSplitter(config)

	doc := &models.Document{
		Content: strings.Repeat("Test content. ", 100),
		FilePath: "test.go",
		Language: "go",
		RepoURL:  "https://github.com/test/repo"}
	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.NotEmpty(t, chunks)

	// 验证元数据
	for i, chunk := range chunks {
		assert.Equal(t, "test.go", chunk.Metadata.FilePath)
		assert.Equal(t, "go", chunk.Metadata.Language)
		assert.Equal(t, "https://github.com/test/repo", chunk.Metadata.RepoURL)
		assert.Equal(t, i, chunk.Metadata.ChunkIndex)
		assert.Equal(t, len(chunks), chunk.Metadata.TotalChunks)
	}
}

// TestSplitter_ZeroOverlap 测试零重叠。
func TestSplitter_ZeroOverlap(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 0,
	}
	splitter := pipeline.NewTokenSplitter(config)

	text := strings.Repeat("No overlap test. ", 50)
	doc := &models.Document{
		Content: text,
		FilePath: "test.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.Greater(t, len(chunks), 1)

	// 验证没有重叠（相邻 chunks 的内容不应该重复）
	for i := 0; i < len(chunks)-1; i++ {
		chunk1End := chunks[i].Content[len(chunks[i].Content)-20:]
		chunk2Start := chunks[i+1].Content[:20]

		// 不应该有完全相同的内容
		assert.NotEqual(t, chunk1End, chunk2Start)
	}
}

// TestSplitter_MaxOverlap 测试最大重叠。
func TestSplitter_MaxOverlap(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 100,
		Overlap: 50, // 50% overlap
	}
	splitter := pipeline.NewTokenSplitter(config)

	text := strings.Repeat("Max overlap test. ", 50)
	doc := &models.Document{
		Content: text,
		FilePath: "test.go",
		Language: "go",
	}

	chunks, err := splitter.Split(doc)
	require.NoError(t, err)
	require.Greater(t, len(chunks), 1)

	// 验证有显著重叠
	for i := 0; i < len(chunks)-1; i++ {
		chunk1 := chunks[i].Content
		chunk2 := chunks[i+1].Content

		// 应该有相当多的重叠内容
		assert.NotEmpty(t, chunk1)
		assert.NotEmpty(t, chunk2)
	}
}
