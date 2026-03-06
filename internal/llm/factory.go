package llm

import (
	"fmt"
)

// ProviderType 定义提供商类型。
type ProviderType string

const (
	// ProviderOpenAI OpenAI 提供商
	ProviderOpenAI ProviderType = "openai"
	// ProviderGoogle Google Gemini 提供商
	ProviderGoogle ProviderType = "google"
	// ProviderOllama 本地 Ollama 提供商
	ProviderOllama ProviderType = "ollama"
	// ProviderAzure Azure OpenAI 提供商
	ProviderAzure ProviderType = "azure"
	// ProviderBedrock AWS Bedrock 提供商
	ProviderBedrock ProviderType = "bedrock"
	// ProviderOpenRouter OpenRouter 聚合提供商
	ProviderOpenRouter ProviderType = "openrouter"
)

// ProviderFactory 定义 Provider 工厂函数类型。
type ProviderFactory func(config ProviderConfig) (Provider, error)

// factories 注册 Provider 工厂函数。
var factories = map[ProviderType]ProviderFactory{
	ProviderOpenAI: func(config ProviderConfig) (Provider, error) {
		return NewOpenAIProvider(config)
	},
	// 其他 Provider 待后续实现
}

// NewProvider 根据类型创建 Provider 实例。
//
// 参数:
//   - providerType: 提供商类型（openai, google, ollama 等）
//   - config: 提供商配置
//
// 返回:
//   - Provider: Provider 实例
//   - error: 创建失败时返回错误
func NewProvider(providerType ProviderType, config ProviderConfig) (Provider, error) {
	factory, exists := factories[providerType]
	if !exists {
		return nil, fmt.Errorf("unsupported provider type: %s", providerType)
	}

	return factory(config)
}

// SupportedProviders 返回所有支持的提供商类型。
func SupportedProviders() []ProviderType {
	types := make([]ProviderType, 0, len(factories))
	for t := range factories {
		types = append(types, t)
	}
	return types
}

// IsProviderSupported 检查提供商是否受支持。
func IsProviderSupported(providerType string) bool {
	_, exists := factories[ProviderType(providerType)]
	return exists
}
