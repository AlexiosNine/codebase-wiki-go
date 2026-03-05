// Package models 定义 deepwiki-open-go 应用的核心数据结构。
//
// 该包包含 Wiki 文档、聊天消息、仓库信息和配置相关的数据模型。
// 所有模型都支持 JSON 序列化，用于 API 请求/响应和缓存存储。
package models

// ChatMessage 表示聊天对话中的单条消息。
//
// 用途: 在聊天 API 中传递对话内容，支持系统提示、用户问题和助手回复。
//
// 字段说明:
//   - Role: 消息角色 (system, user, assistant)
//   - Content: 消息文本内容
type ChatMessage struct {
	Role    string `json:"role"`    // system, user, assistant
	Content string `json:"content"` // 消息内容
}

// ChatCompletionRequest 表示聊天完成请求。
//
// 用途: 接收前端的聊天请求，支持流式响应和多轮对话。
//
// 参数说明:
//   - RepoURL: 要查询的仓库 URL
//   - Messages: 对话历史，包含上下文
//   - FilePath: 可选，指定要关注的文件路径
//   - Token: 私有仓库的访问令牌
//   - Type: 仓库类型 (github, gitlab, bitbucket)
//   - Model: 要使用的模型名称
//   - Provider: LLM 提供商标识
//   - Stream: 是否启用流式响应
//   - Language: 响应语言
type ChatCompletionRequest struct {
	RepoURL  string        `json:"repo_url"`
	Messages []ChatMessage `json:"messages"`
	FilePath string        `json:"filePath,omitempty"`
	Token    string        `json:"token,omitempty"`
	Type     string        `json:"type,omitempty"`     // github, gitlab, bitbucket
	Model    string        `json:"model,omitempty"`
	Provider string        `json:"provider,omitempty"`
	Stream   bool          `json:"stream,omitempty"`
	Language string        `json:"language,omitempty"`
}

// ChatCompletionResponse 表示聊天完成响应。
//
// 用途: 返回 LLM 生成的回复内容，支持非流式场景。
//
// 字段说明:
//   - ID: 响应唯一标识符
//   - Created: 创建时间戳
//   - Model: 使用的模型名称
//   - Choices: 生成选项列表
//   - Usage: Token 使用统计 (可选)
type ChatCompletionResponse struct {
	ID      string       `json:"id"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []ChatChoice `json:"choices"`
	Usage   *ChatUsage   `json:"usage,omitempty"`
}

// ChatChoice 表示聊天响应中的单个选项。
//
// 用途: 包含生成的消息内容和完成状态。
//
// 字段说明:
//   - Index: 选项索引
//   - Message: 完整消息 (非流式)
//   - Delta: 增量消息 (流式)
//   - FinishReason: 完成原因 (stop, length, error)
type ChatChoice struct {
	Index        int          `json:"index"`
	Message      ChatMessage  `json:"message"`
	Delta        *ChatMessage `json:"delta,omitempty"`
	FinishReason string       `json:"finish_reason"`
}

// ChatUsage 表示 Token 使用统计。
//
// 用途: 返回本次请求消耗的 Token 数量，用于成本估算。
//
// 字段说明:
//   - PromptTokens: 提示词 Token 数
//   - CompletionTokens: 生成内容 Token 数
//   - TotalTokens: 总 Token 数
type ChatUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// StreamChunk 表示流式响应的单个数据块。
//
// 用途: 在 SSE 流式传输中发送增量内容。
//
// 字段说明:
//   - ID: 响应 ID
//   - Created: 创建时间戳
//   - Model: 模型名称
//   - Choices: 包含增量内容的选项列表
type StreamChunk struct {
	ID      string `json:"id"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Content string `json:"content,omitempty"`
			Role    string `json:"role,omitempty"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}