// Package pipeline 实现文档处理管道，包括 Git 克隆、文件读取、文本分割等功能。
package pipeline

import (
	"fmt"
	"strings"

	"github.com/pkoukk/tiktoken-go"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Splitter 定义文本分割器接口。
//
// 用途：抽象文本分块操作，支持不同的 tokenizer。
type Splitter interface {
	Split(doc *models.Document) ([]models.Chunk, error)
	SplitText(text string) ([]string, error)
}

// TokenSplitter 实现基于 token 的文本分割器。
type TokenSplitter struct {
	config *models.ChunkConfig
	tke    *tiktoken.Tiktoken
}

// NewTokenSplitter 创建 token 分割器实例。
//
// 参数：
//   - config: 分块配置
//
// 返回：token 分割器实例
func NewTokenSplitter(config *models.ChunkConfig) *TokenSplitter {
	if config == nil {
		config = models.DefaultChunkConfig()
	}

	// 加载 tokenizer
	tke, err := tiktoken.GetEncoding(config.Tokenizer)
	if err != nil {
		// 使用默认 tokenizer
		tke, _ = tiktoken.GetEncoding("cl100k_base")
	}

	return &TokenSplitter{
		config: config,
		tke:    tke,
	}
}

// Split 将文档分割成多个 Chunk。
//
// 参数：
//   - doc: 要分割的文档
//
// 返回：
//   - []models.Chunk: 分块列表
//   - error: 分割错误
func (s *TokenSplitter) Split(doc *models.Document) ([]models.Chunk, error) {
	// 先分割文本
	texts, err := s.SplitText(doc.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to split text: %w", err)
	}

	// 创建 Chunk
	chunks := make([]models.Chunk, len(texts))
	for i, text := range texts {
		// 计算 token 数量
		tokens := s.tke.Encode(text, nil, nil)

		chunks[i] = models.Chunk{
			ID:      fmt.Sprintf("%s#%d", doc.ID, i),
			Content: text,
			Metadata: models.ChunkMetadata{
				RepoURL:     doc.RepoURL,
				FilePath:    doc.FilePath,
				FileName:    doc.FileName,
				Language:    doc.Language,
				ChunkIndex:  i,
				TotalChunks: len(texts),
				TokenCount:  len(tokens),
			},
		}
	}

	return chunks, nil
}

// SplitText 将文本分割成多个段落。
//
// 参数：
//   - text: 要分割的文本
//
// 返回：
//   - []string: 文本段落列表
//   - error: 分割错误
func (s *TokenSplitter) SplitText(text string) ([]string, error) {
	// 编码文本获取 tokens
	tokens := s.tke.Encode(text, nil, nil)

	if len(tokens) <= s.config.ChunkSize {
		// 文本长度小于限制，直接返回
		return []string{text}, nil
	}

	var chunks []string

	// 按 chunk size + overlap 滑动窗口分割
	step := s.config.ChunkSize - s.config.Overlap
	if step <= 0 {
		step = s.config.ChunkSize / 2
	}

	for i := 0; i < len(tokens); i += step {
		end := i + s.config.ChunkSize
		if end > len(tokens) {
			end = len(tokens)
		}

		// 解码 token 回文本
		chunkText := s.tke.Decode(tokens[i:end])

		// 如果尊重代码块，尝试在完整行处切断
		if s.config.RespectCodeBlocks {
			chunkText = s.cutAtCompleteLine(chunkText, text)
		}

		chunks = append(chunks, chunkText)

		// 检查是否到达末尾
		if end >= len(tokens) {
			break
		}
	}

	return chunks, nil
}

// cutAtCompleteLine 尝试在完整的行处切断文本。
func (s *TokenSplitter) cutAtCompleteLine(chunkText, originalText string) string {
	// 查找最后一个换行符
	lastNewline := strings.LastIndex(chunkText, "\n")
	if lastNewline > len(chunkText)/2 {
		// 如果后半部分有换行符，在此处切断
		return chunkText[:lastNewline+1]
	}
	return chunkText
}

// SplitDocuments 批量分割多个文档。
//
// 参数：
//   - docs: 文档列表
//   - config: 分块配置
//
// 返回：
//   - []models.Chunk: 所有分块
//   - error: 分割错误
func SplitDocuments(docs []*models.Document, config *models.ChunkConfig) ([]models.Chunk, error) {
	splitter := NewTokenSplitter(config)

	var allChunks []models.Chunk
	for _, doc := range docs {
		chunks, err := splitter.Split(doc)
		if err != nil {
			return nil, fmt.Errorf("failed to split document %s: %w", doc.FileName, err)
		}
		allChunks = append(allChunks, chunks...)
	}

	return allChunks, nil
}

// CountTokens 计算文本的 token 数量。
//
// 参数：
//   - text: 输入文本
//   - encoding: tokenizer 名称（可选，默认 cl100k_base）
//
// 返回：
//   - int: token 数量
//   - error: 计算错误
func CountTokens(text string, encoding string) (int, error) {
	if encoding == "" {
		encoding = "cl100k_base"
	}

	tke, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		return 0, fmt.Errorf("failed to get encoding: %w", err)
	}

	tokens := tke.Encode(text, nil, nil)
	return len(tokens), nil
}
