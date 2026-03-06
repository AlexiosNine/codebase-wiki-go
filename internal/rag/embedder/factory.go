package embedder

import "fmt"

// EmbedderType 定义 embedder 类型常量。
type EmbedderType string

const (
	// TypeOpenAI OpenAI Embeddings
	TypeOpenAI EmbedderType = "openai"
	// TypeGoogle Google AI Embeddings
	TypeGoogle EmbedderType = "google"
	// TypeOllama Ollama Embeddings
	TypeOllama EmbedderType = "ollama"
	// TypeBedrock AWS Bedrock Titan Embeddings
	TypeBedrock EmbedderType = "bedrock"
)

// EmbedderFactory 定义 Embedder 工厂函数类型。
type EmbedderFactory func(config Config) (Embedder, error)

// factories 注册 Embedder 工厂函数。
var factories = map[EmbedderType]EmbedderFactory{
	TypeOpenAI: func(config Config) (Embedder, error) {
		return NewOpenAIEmbedder(config)
	},
	// 其他 Embedder 待后续实现
	// TypeGoogle: func(config Config) (Embedder, error) {
	// 	return NewGoogleEmbedder(config)
	// },
	// TypeOllama: func(config Config) (Embedder, error) {
	// 	return NewOllamaEmbedder(config)
	// },
	// TypeBedrock: func(config Config) (Embedder, error) {
	// 	return NewBedrockEmbedder(config)
	// },
}

// NewEmbedder 根据类型创建 Embedder 实例。
//
// 参数:
//   - config: Embedder 配置
//
// 返回:
//   - Embedder: Embedder 实例
//   - error: 创建失败时返回错误
//
// 示例:
//
//	embedder, err := NewEmbedder(Config{
//	    Type:   "openai",
//	    Model:  "text-embedding-3-small",
//	    APIKey: os.Getenv("OPENAI_API_KEY"),
//	})
func NewEmbedder(config Config) (Embedder, error) {
	if config.Type == "" {
		return nil, &EmbedderError{
			Code:    "missing_type",
			Message: "embedder type is required",
		}
	}

	factory, exists := factories[EmbedderType(config.Type)]
	if !exists {
		return nil, &EmbedderError{
			Code:    "unsupported_type",
			Message: fmt.Sprintf("unsupported embedder type: %s", config.Type),
		}
	}

	return factory(config)
}

// SupportedTypes 返回所有支持的 embedder 类型。
func SupportedTypes() []EmbedderType {
	types := make([]EmbedderType, 0, len(factories))
	for t := range factories {
		types = append(types, t)
	}
	return types
}

// IsTypeSupported 检查 embedder 类型是否受支持。
func IsTypeSupported(embedderType string) bool {
	_, exists := factories[EmbedderType(embedderType)]
	return exists
}
