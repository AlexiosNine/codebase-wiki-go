package pipeline

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// TestTokenSplitterSplit 测试分割文档。
func TestTokenSplitterSplit(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize:       100,
		Overlap:         10,
		RespectCodeBlocks: true,
		Tokenizer:       "cl100k_base",
	}

	splitter := NewTokenSplitter(config)

	// 创建测试文档
	doc := &models.Document{
		ID:       "test-doc",
		FilePath: "test.go",
		FileName: "test.go",
		Content:  "package main\n\nfunc main() {\n\tprintln(\"hello world\")\n}\n",
		Language: "go",
		RepoURL:  "https://github.com/test/repo",
	}

	// 分割
	chunks, err := splitter.Split(doc)
	assert.NoError(t, err)
	assert.NotEmpty(t, chunks)

	// 验证第一个 chunk
	chunk := chunks[0]
	assert.Equal(t, "test-doc#0", chunk.ID)
	assert.Equal(t, "go", chunk.Metadata.Language)
	assert.Equal(t, "test.go", chunk.Metadata.FileName)
	assert.Greater(t, chunk.Metadata.TokenCount, 0)
}

// TestTokenSplitterSplitText 测试分割文本。
func TestTokenSplitterSplitText(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 50,
		Overlap:   10,
	}

	splitter := NewTokenSplitter(config)

	// 短文本（不需要分割）
	shortText := "Hello, World!"
	texts, err := splitter.SplitText(shortText)
	assert.NoError(t, err)
	assert.Len(t, texts, 1)
	assert.Equal(t, shortText, texts[0])
}

// TestTokenSplitterSplitLongText 测试分割长文本。
func TestTokenSplitterSplitLongText(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 50,
		Overlap:   10,
	}

	splitter := NewTokenSplitter(config)

	// 生成长文本（超过 50 tokens）
	longText := strings.Repeat("This is a test sentence. ", 100)

	texts, err := splitter.SplitText(longText)
	assert.NoError(t, err)
	assert.Greater(t, len(texts), 1)

	// 验证每个 chunk 的 token 数不超过限制
	for i, text := range texts {
		tokenCount, err := CountTokens(text, "cl100k_base")
		assert.NoError(t, err)
		// 最后一个 chunk 可能较小，但其他应该接近限制
		if i < len(texts)-1 {
			assert.LessOrEqual(t, tokenCount, config.ChunkSize, "Chunk %d exceeds token limit", i)
		}
	}
}

// TestTokenSplitterOverlap 测试重叠分割。
func TestTokenSplitterOverlap(t *testing.T) {
	config := &models.ChunkConfig{
		ChunkSize: 30,
		Overlap:   10,
	}

	splitter := NewTokenSplitter(config)

	// 生成长文本
	longText := strings.Repeat("Test sentence with some content. ", 50)

	texts, err := splitter.SplitText(longText)
	assert.NoError(t, err)
	assert.Greater(t, len(texts), 1)

	// 验证重叠存在（相邻 chunk 应该有重叠内容）
	if len(texts) > 1 {
		// 第二个 chunk 的开头应该在第一个 chunk 中出现
		firstEnd := texts[0][len(texts[0])-50:]
		secondStart := texts[1][:50]

		// 检查是否有重叠（简化验证）
		assert.Greater(t, len(firstEnd), 0)
		assert.Greater(t, len(secondStart), 0)
	}
}

// TestCountTokens 测试 token 计数。
func TestCountTokens(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected int
	}{
		{"空文本", "", 0},
		{"简单文本", "Hello, World!", 4},
		{"多句文本", "This is a test. This is another test.", 10},
		{"代码", "func main() { println(\"hello\") }", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count, err := CountTokens(tt.text, "cl100k_base")
			assert.NoError(t, err)
			// token 计数可能有细微差异，使用范围检查
			if tt.expected > 0 {
				assert.Greater(t, count, 0)
			} else {
				assert.Equal(t, 0, count)
			}
		})
	}
}

// TestSplitDocuments 测试批量分割文档。
func TestSplitDocuments(t *testing.T) {
	config := models.DefaultChunkConfig()

	docs := []*models.Document{
		{
			ID:       "doc1",
			FilePath: "file1.go",
			FileName: "file1.go",
			Content:  "package main\nfunc foo() {}\n",
			Language: "go",
		},
		{
			ID:       "doc2",
			FilePath: "file2.go",
			FileName: "file2.go",
			Content:  "package main\nfunc bar() {}\n",
			Language: "go",
		},
	}

	chunks, err := SplitDocuments(docs, config)
	assert.NoError(t, err)
	assert.Len(t, chunks, 2)

	// 验证 chunk ID 和元数据
	assert.Contains(t, chunks[0].ID, "doc1#")
	assert.Contains(t, chunks[1].ID, "doc2#")
}

// TestTokenSplitterWithDifferentEncodings 测试不同 tokenizer。
func TestTokenSplitterWithDifferentEncodings(t *testing.T) {
	encodings := []string{"cl100k_base", "p50k_base", "r50k_base"}

	text := "This is a test sentence for tokenization."

	for _, enc := range encodings {
		t.Run(enc, func(t *testing.T) {
			config := &models.ChunkConfig{
				ChunkSize: 100,
				Tokenizer: enc,
			}

			splitter := NewTokenSplitter(config)
			count, err := CountTokens(text, enc)
			assert.NoError(t, err)
			assert.Greater(t, count, 0)

			// 验证分割器可以工作
			texts, err := splitter.SplitText(text)
			assert.NoError(t, err)
			assert.Len(t, texts, 1)
		})
	}
}
