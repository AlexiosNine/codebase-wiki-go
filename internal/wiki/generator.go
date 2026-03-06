// Package wiki 提供 Wiki 生成和管理功能。
package wiki

import (
	"context"
	"fmt"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/google/uuid"
)

// Generator 负责生成 Wiki 文档。
type Generator struct {
	llmProvider llm.Provider
}

// NewGenerator 创建 Wiki 生成器。
func NewGenerator(provider llm.Provider) *Generator {
	return &Generator{
		llmProvider: provider,
	}
}

// Generate 生成 Wiki 文档。
func (g *Generator) Generate(ctx context.Context, req *GenerateRequest) (*Wiki, error) {
	wikiID := uuid.New().String()

	sections := req.Sections
	if len(sections) == 0 {
		sections = []string{"Overview", "Architecture", "Getting Started"}
	}

	wiki := &Wiki{
		ID:        wikiID,
		RepoURL:   req.RepoURL,
		Title:     fmt.Sprintf("Wiki for %s", req.RepoURL),
		Sections:  make([]Section, 0, len(sections)),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	for i, title := range sections {
		content, err := g.generateSection(ctx, req.RepoURL, title)
		if err != nil {
			return nil, fmt.Errorf("generate section %s: %w", title, err)
		}

		wiki.Sections = append(wiki.Sections, Section{
			Title:   title,
			Content: content,
			Order:   i,
		})
	}

	return wiki, nil
}

// generateSection 生成单个章节内容。
func (g *Generator) generateSection(ctx context.Context, repoURL, title string) (string, error) {
	prompt := fmt.Sprintf(`Generate a wiki section titled "%s" for the repository: %s

Write a clear, well-structured section.`, title, repoURL)

	messages := []models.ChatMessage{
		{Role: "user", Content: prompt},
	}

	resp, err := g.llmProvider.Chat(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("llm chat: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return resp.Choices[0].Message.Content, nil
}
