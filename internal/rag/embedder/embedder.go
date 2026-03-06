// Package embedder 提供文本向量化功能。
//
// 该包实现了多提供商的 Embedding 接口，支持 OpenAI、Google、Ollama、Bedrock 等。
// 所有 Embedder 都支持单个文本和批量文本的向量化操作。
package embedder

import "context"

// Embedder 定义文本向量化接口。
//
// 用途: 将文本转换为向量表示，用于语义搜索和相似度计算。
//
// 实现者:
//   - OpenAIEmbedder: 使用 OpenAI Embeddings API
//   - GoogleEmbedder: 使用 Google AI Embeddings
//   - OllamaEmbedder: 使用本地 Ollama 服务
//   - BedrockEmbedder: 使用 AWS Bedrock Titan
type Embedder interface {
	// Embed 对单个文本进行向量化。
	//
	// 参数:
	//   - ctx: 请求上下文，用于取消操作和超时控制
	//   - text: 要向量化的文本
	//
	// 返回:
	//   - []float32: 文本的向量表示
	//   - error: 可能的错误类型:
	//     - ErrEmptyText: 文本为空
	//     - ErrTokenLimitExceeded: 文本超过 token 限制
	//     - 网络错误或 API 错误
	Embed(ctx context.Context, text string) ([]float32, error)

	// EmbedBatch 批量向量化多个文本。
	//
	// 参数:
	//   - ctx: 请求上下文
	//   - texts: 要向量化的文本列表
	//
	// 返回:
	//   - [][]float32: 每个文本的向量表示
	//   - error: 批量处理错误
	//
	// 注意: 批量处理可能有数量限制（如 OpenAI 限制 2048 个）
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)

	// Dimension 返回向量维度。
	//
	// 返回:
	//   - int: 向量维度（如 OpenAI text-embedding-3-small 为 1536）
	Dimension() int

	// Type 返回 embedder 类型。
	//
	// 返回:
	//   - string: 类型标识符 (openai, google, ollama, bedrock)
	Type() string

	// Model 返回使用的模型名称。
	//
	// 返回:
	//   - string: 模型名称（如 text-embedding-3-small）
	Model() string
}

// Config 定义 Embedder 配置。
//
// 用途: 创建 Embedder 实例时传递配置参数。
//
// 字段说明:
//   - Type: embedder 类型 (openai, google, ollama, bedrock)
//   - Model: 模型名称
//   - APIKey: API 密钥（OpenAI、Google 需要）
//   - BaseURL: 自定义 API 端点（可选）
//   - Dimension: 向量维度
//   - Region: AWS 区域（Bedrock 需要）
//   - BatchSize: 每批处理数量（用于并发优化）
//   - MaxConcurrency: 最大并发数（用于并发优化）
type Config struct {
	Type           string // openai, google, ollama, bedrock
	Model          string // 模型名称
	APIKey         string // API 密钥
	BaseURL        string // 自定义端点（可选）
	Dimension      int    // 向量维度
	Region         string // AWS 区域（Bedrock）
	BatchSize      int    // 每批处理数量（默认 100）
	MaxConcurrency int    // 最大并发数（默认 5）
}

// 常见错误定义
var (
	// ErrEmptyText 文本为空错误
	ErrEmptyText = &EmbedderError{Code: "empty_text", Message: "text cannot be empty"}

	// ErrTokenLimitExceeded token 限制超出错误
	ErrTokenLimitExceeded = &EmbedderError{Code: "token_limit_exceeded", Message: "text exceeds token limit"}

	// ErrUnsupportedType 不支持的 embedder 类型
	ErrUnsupportedType = &EmbedderError{Code: "unsupported_type", Message: "unsupported embedder type"}

	// ErrInvalidConfig 配置无效错误
	ErrInvalidConfig = &EmbedderError{Code: "invalid_config", Message: "invalid embedder configuration"}
)

// EmbedderError 定义 embedder 错误类型。
type EmbedderError struct {
	Code    string // 错误代码
	Message string // 错误信息
	Err     error  // 原始错误
}

// Error 实现 error 接口。
func (e *EmbedderError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap 返回原始错误。
func (e *EmbedderError) Unwrap() error {
	return e.Err
}
