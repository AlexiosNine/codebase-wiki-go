// Package wiki 提供 Wiki 生成和管理功能。
package wiki

import "time"

// Wiki 表示生成的 Wiki 文档。
type Wiki struct {
	ID        string    `json:"id"`
	RepoURL   string    `json:"repo_url"`
	Title     string    `json:"title"`
	Sections  []Section `json:"sections"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Section 表示 Wiki 的一个章节。
type Section struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Order   int    `json:"order"`
}

// GenerateRequest 表示 Wiki 生成请求。
type GenerateRequest struct {
	RepoURL  string   `json:"repo_url" binding:"required"`
	Language string   `json:"language,omitempty"`
	Sections []string `json:"sections,omitempty"`
}

// GenerateResponse 表示 Wiki 生成响应。
type GenerateResponse struct {
	WikiID  string `json:"wiki_id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}
