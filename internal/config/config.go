// Package config 处理应用程序配置的加载和管理。
//
// 该包实现多层次的配置加载机制:
// 1. 环境变量: 用于敏感信息 (API Keys) 和运行时配置
// 2. JSON 文件: 用于复杂配置 (LLM 提供商、嵌入模型、文件过滤器)
// 3. 默认值: 当配置文件不存在时使用内置默认配置
//
// 配置加载顺序: 环境变量 → JSON 文件 → 默认值
//
// 典型用法:
//
//	cfg, err := config.Load()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	modelConfig, _ := cfg.GetModelConfig("google", "gemini-2.0-flash")
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Config 持有应用程序的所有配置。
//
// 用途: 作为全局配置单例，在应用启动时加载，运行时只读。
//
// 配置分组:
//   - Server: 服务端口和基础 URL
//   - API Keys: 各 LLM 提供商的 API 密钥
//   - AWS: AWS 凭证 (用于 Bedrock)
//   - Auth: 认证模式配置
//   - Embedder: 向量化配置
//   - JSON Configs: 从文件加载的复杂配置
type Config struct {
	// Server 服务配置
	Port          string // HTTP 服务端口
	ServerBaseURL string // 服务基础 URL

	// API Keys LLM 提供商 API 密钥
	GoogleAPIKey     string // Google Gemini API Key
	OpenAIAPIKey     string // OpenAI API Key
	OpenRouterAPIKey string // OpenRouter API Key
	AzureAPIKey      string // Azure OpenAI API Key
	AzureEndpoint    string // Azure OpenAI 端点
	AzureVersion     string // Azure OpenAI API 版本
	OllamaHost       string // Ollama 服务地址

	// AWS AWS 凭证 (用于 Bedrock)
	AWSAccessKeyID     string // AWS 访问密钥 ID
	AWSSecretAccessKey string // AWS 秘密访问密钥
	AWSSessionToken    string // AWS 会话令牌 (临时凭证)
	AWSRegion          string // AWS 区域
	AWSRoleARN         string // AWS 角色 ARN (用于 AssumeRole)

	// Auth 认证配置
	AuthMode bool   // 是否启用认证模式
	AuthCode string // 认证码

	// Embedder 向量化配置
	EmbedderType string // 嵌入模型类型: openai, google, ollama, bedrock

	// JSONConfigs 从 JSON 文件加载的配置
	GeneratorConfig *GeneratorConfig      // LLM 提供商配置
	EmbedderConfig  *EmbedderConfigFile   // 嵌入模型配置
	RepoConfig      *RepoConfig           // 仓库处理配置
	LangConfig      *models.LangConfig    // 语言配置

	// LLMConfig 从 YAML 文件加载的 LLM 配置
	LLMConfig *LLMConfigFile // LLM 提供商配置（YAML 格式）
}

// GeneratorConfig 表示 generator.json 的配置结构。
//
// 用途: 定义可用的 LLM 提供商及其模型参数。
type GeneratorConfig struct {
	DefaultProvider string                       `json:"default_provider"` // 默认提供商 ID
	Providers       map[string]ProviderConfigDef `json:"providers"`        // 提供商配置映射
}

// ProviderConfigDef 表示单个 LLM 提供商的配置定义。
//
// 用途: 定义提供商的客户端类型、默认模型和支持的模型列表。
type ProviderConfigDef struct {
	ClientClass         string            `json:"client_class"`          // 客户端类名 (GoogleGenAIClient, OpenAIClient 等)
	DefaultModel        string            `json:"default_model"`         // 默认模型 ID
	Models              map[string]ModelDef `json:"models"`              // 支持的模型及其参数
	SupportsCustomModel bool              `json:"supports_custom_model,omitempty"` // 是否支持自定义模型名称
}

// ModelDef 表示单个模型的参数配置。
//
// 用途: 定义模型的生成参数，如温度和最大 Token 数。
type ModelDef struct {
	Temperature float32 `json:"temperature,omitempty"` // 生成温度 (0-1)
	TopP        float32 `json:"top_p,omitempty"`       // Top-p 采样
	MaxTokens   int     `json:"max_tokens,omitempty"`  // 最大生成 Token 数
}

// EmbedderConfigFile 表示 embedder.json 的配置结构。
//
// 用途: 定义多种嵌入模型配置和检索/分割参数。
type EmbedderConfigFile struct {
	Embedder        EmbedderDef    `json:"embedder"`                  // OpenAI 嵌入配置 (默认)
	EmbedderOllama  EmbedderDef    `json:"embedder_ollama,omitempty"` // Ollama 嵌入配置
	EmbedderGoogle  EmbedderDef    `json:"embedder_google,omitempty"` // Google 嵌入配置
	EmbedderBedrock EmbedderDef    `json:"embedder_bedrock,omitempty"` // Bedrock 嵌入配置
	Retriever       RetrieverDef   `json:"retriever"`                 // 检索器配置
	TextSplitter    TextSplitterDef `json:"text_splitter"`            // 文本分割器配置
}

// EmbedderDef 表示嵌入模型的配置。
//
// 用途: 定义嵌入模型类型和参数。
type EmbedderDef struct {
	ClientClass string                 `json:"client_class"`            // 客户端类名
	Model       string                 `json:"model"`                   // 模型名称
	BatchSize   int                    `json:"batch_size,omitempty"`    // 批量处理大小
	ModelKwargs map[string]interface{} `json:"model_kwargs,omitempty"`  // 额外模型参数
}

// RetrieverDef 表示检索器的配置。
//
// 用途: 定义向量检索时的返回结果数量。
type RetrieverDef struct {
	TopK int `json:"top_k"` // 返回的最相似文档数量
}

// TextSplitterDef 表示文本分割器的配置。
//
// 用途: 定义文档分块的大小和重叠参数。
type TextSplitterDef struct {
	ChunkSize    int `json:"chunk_size"`    // 单个分块的 Token 数
	ChunkOverlap int `json:"chunk_overlap"` // 相邻分块的重叠 Token 数
}

// RepoConfig 表示 repo.json 的配置结构。
//
// 用途: 定义仓库处理时的文件过滤规则。
type RepoConfig struct {
	FileFilters FileFilters `json:"file_filters"`       // 文件过滤器配置
	Repository  Repository  `json:"repository,omitempty"` // 仓库设置
}

// FileFilters 表示文件过滤配置。
//
// 用途: 定义要排除的目录和文件模式。
type FileFilters struct {
	ExcludedDirs  []string `json:"excluded_dirs"`  // 排除的目录列表
	ExcludedFiles []string `json:"excluded_files"` // 排除的文件模式列表
}

// Repository 表示仓库处理设置。
//
// 用途: 定义仓库处理的限制参数。
type Repository struct {
	MaxFileSize int64 `json:"max_file_size"` // 单文件最大大小 (字节)
}

// cfg 是全局配置实例。
// 在应用启动时通过 Load() 初始化，后续通过 Get() 访问。
var cfg *Config

// Load 从环境变量和 JSON 文件加载配置。
//
// 用途: 在应用启动时调用，初始化全局配置。
//
// 配置加载顺序:
//  1. 从环境变量加载 API Keys 和运行时配置
//  2. 从 configs/ 目录加载 JSON 配置文件
//  3. 如果 JSON 文件不存在，使用内置默认值
//
// 返回:
//   - *Config: 加载完成的配置实例
//   - error: 配置加载错误 (目前始终返回 nil)
//
// 调用链:
//   main() → config.Load() → 返回配置实例
func Load() (*Config, error) {
	cfg = &Config{
		// Server 从环境变量加载服务配置
		Port:          getEnv("PORT", "8001"),
		ServerBaseURL: getEnv("SERVER_BASE_URL", "http://localhost:8001"),

		// API Keys 从环境变量加载各提供商密钥
		GoogleAPIKey:     os.Getenv("GOOGLE_API_KEY"),
		OpenAIAPIKey:     os.Getenv("OPENAI_API_KEY"),
		OpenRouterAPIKey: os.Getenv("OPENROUTER_API_KEY"),
		AzureAPIKey:      os.Getenv("AZURE_OPENAI_API_KEY"),
		AzureEndpoint:    os.Getenv("AZURE_OPENAI_ENDPOINT"),
		AzureVersion:     os.Getenv("AZURE_OPENAI_VERSION"),
		OllamaHost:       getEnv("OLLAMA_HOST", "http://localhost:11434"),

		// AWS 从环境变量加载 AWS 凭证
		AWSAccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
		AWSSecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
		AWSSessionToken:    os.Getenv("AWS_SESSION_TOKEN"),
		AWSRegion:          getEnv("AWS_REGION", "us-east-1"),
		AWSRoleARN:         os.Getenv("AWS_ROLE_ARN"),

		// Auth 从环境变量加载认证配置
		AuthMode: os.Getenv("DEEPWIKI_AUTH_MODE") == "true" || os.Getenv("DEEPWIKI_AUTH_MODE") == "1",
		AuthCode: os.Getenv("DEEPWIKI_AUTH_CODE"),

		// Embedder 从环境变量加载嵌入模型类型
		EmbedderType: getEnv("DEEPWIKI_EMBEDDER_TYPE", "openai"),
	}

	// 确定配置文件目录，默认为 configs/
	configDir := os.Getenv("DEEPWIKI_CONFIG_DIR")
	if configDir == "" {
		configDir = "configs"
	}

	// 加载 generator.json - LLM 提供商配置
	if err := loadJSONConfig(filepath.Join(configDir, "generator.json"), &cfg.GeneratorConfig); err != nil {
		cfg.GeneratorConfig = GetDefaultGeneratorConfig()
	}

	// 加载 embedder.json - 嵌入模型配置
	if err := loadJSONConfig(filepath.Join(configDir, "embedder.json"), &cfg.EmbedderConfig); err != nil {
		cfg.EmbedderConfig = GetDefaultEmbedderConfig()
	}

	// 加载 repo.json - 仓库处理配置
	if err := loadJSONConfig(filepath.Join(configDir, "repo.json"), &cfg.RepoConfig); err != nil {
		cfg.RepoConfig = GetDefaultRepoConfig()
	}

	// 加载 lang.json - 语言配置
	if err := loadJSONConfig(filepath.Join(configDir, "lang.json"), &cfg.LangConfig); err != nil {
		cfg.LangConfig = GetDefaultLangConfig()
	}

	// 加载 llm.yaml - LLM 提供商配置（YAML 格式）
	if llmCfg, err := LoadLLMConfig(configDir); err == nil {
		cfg.LLMConfig = llmCfg
	}

	// 替换配置中的环境变量占位符
	replaceEnvPlaceholders(cfg)

	return cfg, nil
}

// Get 返回全局配置实例。
//
// 用途: 在应用任何地方获取配置，必须在 Load() 之后调用。
//
// 返回: 全局配置实例指针
//
// 注意: 如果 Load() 未调用，返回 nil
func Get() *Config {
	return cfg
}

// getEnv 获取环境变量，如果不存在则返回默认值。
//
// 参数:
//   - key: 环境变量名
//   - defaultValue: 默认值
//
// 返回: 环境变量值或默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loadJSONConfig 加载 JSON 配置文件到指定结构体。
//
// 用途: 读取并解析 JSON 格式的配置文件。
//
// 参数:
//   - path: 配置文件路径
//   - v: 目标结构体指针
//
// 返回:
//   - error: 文件不存在或 JSON 解析错误
func loadJSONConfig(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// replaceEnvPlaceholders 替换配置中的环境变量占位符。
//
// 用途: 将 ${ENV_VAR} 格式的占位符替换为实际环境变量值。
// 目前为简化实现，后续可扩展为递归遍历所有配置结构。
//
// 参数:
//   - cfg: 配置实例指针
func replaceEnvPlaceholders(cfg *Config) {
	// 简化版本 - 生产环境需要递归遍历配置结构并替换占位符
}

// GetDefaultGeneratorConfig 返回默认的 LLM 提供商配置。
//
// 用途: 当 generator.json 不存在时使用内置默认配置。
//
// 返回: 包含 Google、OpenAI、Ollama 提供商的默认配置
func GetDefaultGeneratorConfig() *GeneratorConfig {
	return &GeneratorConfig{
		DefaultProvider: "google",
		Providers: map[string]ProviderConfigDef{
			"google": {
				ClientClass:  "GoogleGenAIClient",
				DefaultModel: "gemini-2.0-flash",
				Models: map[string]ModelDef{
					"gemini-2.0-flash": {Temperature: 0.7},
				},
			},
			"openai": {
				ClientClass:  "OpenAIClient",
				DefaultModel: "gpt-4o-mini",
				Models: map[string]ModelDef{
					"gpt-4o-mini": {Temperature: 0.7},
					"gpt-4o":      {Temperature: 0.7},
				},
			},
			"ollama": {
				ClientClass:  "OllamaClient",
				DefaultModel: "llama3",
				Models: map[string]ModelDef{
					"llama3": {Temperature: 0.7},
				},
			},
		},
	}
}

// GetDefaultEmbedderConfig 返回默认的嵌入模型配置。
//
// 用途: 当 embedder.json 不存在时使用内置默认配置。
//
// 返回: 包含 OpenAI 嵌入模型和检索/分割参数的默认配置
func GetDefaultEmbedderConfig() *EmbedderConfigFile {
	return &EmbedderConfigFile{
		Embedder: EmbedderDef{
			ClientClass: "OpenAIClient",
			Model:       "text-embedding-3-small",
			BatchSize:   100,
		},
		Retriever: RetrieverDef{
			TopK: 5,
		},
		TextSplitter: TextSplitterDef{
			ChunkSize:    1000,
			ChunkOverlap: 200,
		},
	}
}

// GetDefaultRepoConfig 返回默认的仓库处理配置。
//
// 用途: 当 repo.json 不存在时使用内置默认配置。
//
// 返回: 包含常见排除目录和文件的默认配置
func GetDefaultRepoConfig() *RepoConfig {
	return &RepoConfig{
		FileFilters: FileFilters{
			ExcludedDirs: []string{
				".git", ".svn", ".hg",
				"node_modules", "venv", ".venv", "env",
				"__pycache__", ".pytest_cache",
				"dist", "build", "out", "target",
				".idea", ".vscode",
			},
			ExcludedFiles: []string{
				"package-lock.json", "yarn.lock", "pnpm-lock.yaml",
				".DS_Store", ".env",
			},
		},
	}
}

// GetDefaultLangConfig 返回默认的语言配置。
//
// 用途: 当 lang.json 不存在时使用内置默认配置。
//
// 返回: 包含 10 种语言的默认配置
func GetDefaultLangConfig() *models.LangConfig {
	return &models.LangConfig{
		SupportedLanguages: map[string]string{
			"en":    "English",
			"zh":    "中文",
			"zh-tw": "繁體中文",
			"ja":    "日本語",
			"es":    "Español",
			"kr":    "한국어",
			"vi":    "Tiếng Việt",
			"pt-br": "Português Brasileiro",
			"fr":    "Français",
			"ru":    "Русский",
		},
		Default: "en",
	}
}

// GetModelConfig 获取指定提供商和模型的配置。
//
// 用途: 在 LLM 调用前获取模型的完整配置参数。
//
// 参数:
//   - provider: 提供商标识 (google, openai, ollama 等)
//   - model: 模型名称，为空时使用提供商默认模型
//
// 返回:
//   - map[string]interface{}: 模型配置参数 (provider, model, temperature, top_p, max_tokens)
//   - error: 提供商不存在时返回错误
//
// 调用链:
//   LLM Provider → config.GetModelConfig() → 返回模型配置
func (c *Config) GetModelConfig(provider, model string) (map[string]interface{}, error) {
	providerConfig, ok := c.GeneratorConfig.Providers[provider]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", provider)
	}

	// 如果未指定模型，使用提供商默认模型
	if model == "" {
		model = providerConfig.DefaultModel
	}

	result := map[string]interface{}{
		"provider": provider,
		"model":    model,
	}

	// 合并模型特定参数
	if modelDef, ok := providerConfig.Models[model]; ok {
		result["temperature"] = modelDef.Temperature
		result["top_p"] = modelDef.TopP
		result["max_tokens"] = modelDef.MaxTokens
	}

	return result, nil
}

// GetEmbedderConfig 根据 EmbedderType 返回对应的嵌入模型配置。
//
// 用途: 在向量化时获取正确的嵌入模型配置。
//
// 返回: 当前 EmbedderType 对应的 EmbedderDef 配置
//
// 调用链:
//   RAG Engine → config.GetEmbedderConfig() → 返回嵌入配置
func (c *Config) GetEmbedderConfig() EmbedderDef {
	switch c.EmbedderType {
	case "ollama":
		return c.EmbedderConfig.EmbedderOllama
	case "google":
		return c.EmbedderConfig.EmbedderGoogle
	case "bedrock":
		return c.EmbedderConfig.EmbedderBedrock
	default:
		return c.EmbedderConfig.Embedder
	}
}

// envPlaceholderRegex 匹配 ${ENV_VAR} 格式的环境变量占位符。
var envPlaceholderRegex = regexp.MustCompile(`\$\{([A-Z0-9_]+)\}`)

// replaceEnvInString 替换字符串中的环境变量占位符。
//
// 用途: 将 ${ENV_VAR} 替换为实际环境变量值。
//
// 参数:
//   - s: 包含占位符的字符串
//
// 返回: 替换后的字符串，未找到的环境变量保持原占位符
func replaceEnvInString(s string) string {
	return envPlaceholderRegex.ReplaceAllStringFunc(s, func(match string) string {
		// 从 ${VAR} 中提取 VAR
		varName := match[2 : len(match)-1]
		if value := os.Getenv(varName); value != "" {
			return value
		}
		// 未找到环境变量时保持原占位符
		return match
	})
}

// IsProviderAvailable 检查提供商是否有必要的凭证。
//
// 用途: 在前端展示可用提供商列表时过滤不可用的提供商。
//
// 参数:
//   - provider: 提供商标识
//
// 返回:
//   - true: 提供商已配置必要凭证
//   - false: 提供商缺少必要凭证
func (c *Config) IsProviderAvailable(provider string) bool {
	switch provider {
	case "google":
		return c.GoogleAPIKey != ""
	case "openai":
		return c.OpenAIAPIKey != ""
	case "openrouter":
		return c.OpenRouterAPIKey != ""
	case "azure":
		return c.AzureAPIKey != "" && c.AzureEndpoint != ""
	case "bedrock":
		return c.AWSAccessKeyID != "" && c.AWSSecretAccessKey != ""
	case "ollama":
		return true // Ollama 始终可用 (如果服务在运行)
	default:
		return false
	}
}

// GetAvailableProviders 返回所有已配置凭证的提供商列表。
//
// 用途: 在前端展示可用的 LLM 提供商选项。
//
// 返回: 已配置凭证的提供商 ID 列表
//
// 调用链:
//   GET /models/config → GetAvailableProviders() → 返回可用提供商
func (c *Config) GetAvailableProviders() []string {
	providers := []string{}
	for provider := range c.GeneratorConfig.Providers {
		if c.IsProviderAvailable(provider) {
			providers = append(providers, provider)
		}
	}
	return providers
}