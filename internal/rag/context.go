// Package rag 提供上下文管理功能。
package rag

import (
	"fmt"
	"strings"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// ContextBuilder 上下文构建器。
type ContextBuilder struct {
	maxTokens int
}

// NewContextBuilder 创建上下文构建器。
func NewContextBuilder(maxTokens int) *ContextBuilder {
	return &ContextBuilder{
		maxTokens: maxTokens,
	}
}

// BuildContext 构建 RAG 上下文。
//
// 参数:
//   - query: 用户查询
//   - chunks: 检索到的文档块
//   - history: 会话历史
//
// 返回:
//   - string: 构建的上下文文本
func (b *ContextBuilder) BuildContext(query string, chunks []models.Chunk, history []Message) string {
	var sb strings.Builder

	// 添加会话历史
	if len(history) > 0 {
		sb.WriteString("## 对话历史\n\n")
		for _, msg := range history {
			sb.WriteString(fmt.Sprintf("%s: %s\n\n", msg.Role, msg.Content))
		}
	}

	// 添加检索到的文档
	if len(chunks) > 0 {
		sb.WriteString("## 相关文档\n\n")
		for i, chunk := range chunks {
			sb.WriteString(fmt.Sprintf("### 文档 %d\n", i+1))
			sb.WriteString(fmt.Sprintf("文件: %s\n", chunk.Metadata.FilePath))
			sb.WriteString(fmt.Sprintf("内容:\n```\n%s\n```\n\n", chunk.Content))
		}
	}

	// 添加用户查询
	sb.WriteString(fmt.Sprintf("## 用户问题\n\n%s\n", query))

	return b.truncate(sb.String())
}

// truncate 截断上下文到最大 token 数。
func (b *ContextBuilder) truncate(text string) string {
	// 简化实现：按字符数估算（1 token ≈ 4 字符）
	maxChars := b.maxTokens * 4
	if len(text) <= maxChars {
		return text
	}
	return text[:maxChars] + "\n\n[内容已截断...]"
}

// CountTokens 估算文本的 token 数。
func (b *ContextBuilder) CountTokens(text string) int {
	// 简化实现：1 token ≈ 4 字符
	return len(text) / 4
}
