package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// LLMConfigFile 表示 llm.yaml 的配置结构。
//
// 用途：定义多 LLM 提供商的配置，支持运行时切换。
type LLMConfigFile struct {
	DefaultProvider string                 `yaml:"default_provider"` // 默认提供商
	Providers       map[string]LLMProvider `yaml:"providers"`        // 提供商配置映射
}

// LLMProvider 表示单个 LLM 提供商的配置。
//
// 用途：定义提供商的 API 密钥、基础 URL 和模型参数。
type LLMProvider struct {
	APIKey            string            `yaml:"api_key"`               // API 密钥
	BaseURL           string            `yaml:"base_url"`              // 自定义 API 基础 URL
	DefaultModel      string            `yaml:"default_model"`         // 默认模型名称
	Models            map[string]Model  `yaml:"models"`                // 模型参数配置
	SupportsCustomModel bool            `yaml:"supports_custom_model"` // 是否支持自定义模型
	// Azure 特有字段
	DeploymentName string `yaml:"deployment_name"`
	// AWS 特有字段
	AWSRegion string `yaml:"aws_region"`
}

// Model 表示单个模型的参数配置。
type Model struct {
	Temperature float32 `yaml:"temperature,omitempty"` // 生成温度
	MaxTokens   int     `yaml:"max_tokens,omitempty"`  // 最大 Token 数
	TopP        float32 `yaml:"top_p,omitempty"`       // Top-p 采样
}

// loadYAMLConfig 加载 YAML 配置文件到指定结构体。
//
// 用途：读取并解析 YAML 格式的配置文件。
//
// 参数:
//   - path: 配置文件路径
//   - v: 目标结构体指针
//
// 返回:
//   - error: 文件不存在或 YAML 解析错误
func loadYAMLConfig(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, v)
}

// LoadLLMConfig 从 YAML 文件加载 LLM 配置。
//
// 用途：在应用启动时加载 llm.yaml 配置文件。
//
// 参数:
//   - configDir: 配置文件目录
//
// 返回:
//   - *LLMConfigFile: 加载完成的 LLM 配置
//   - error: 文件不存在或 YAML 解析错误
func LoadLLMConfig(configDir string) (*LLMConfigFile, error) {
	var cfg LLMConfigFile
	path := configDir + "/llm.yaml"
	if err := loadYAMLConfig(path, &cfg); err != nil {
		return nil, err
	}

	// 替换配置中的环境变量占位符
	replaceEnvInLLMConfig(&cfg)

	return &cfg, nil
}

// replaceEnvInLLMConfig 替换 LLM 配置中的环境变量占位符。
func replaceEnvInLLMConfig(cfg *LLMConfigFile) {
	for providerID, provider := range cfg.Providers {
		// 替换 API Key
		if hasEnvPlaceholder(provider.APIKey) {
			provider.APIKey = replaceEnvInString(provider.APIKey)
		}
		// 替换 Base URL
		if hasEnvPlaceholder(provider.BaseURL) {
			provider.BaseURL = replaceEnvInString(provider.BaseURL)
		}
		// 写回 map
		cfg.Providers[providerID] = provider
	}
}

// hasEnvPlaceholder 检查字符串是否包含环境变量占位符。
func hasEnvPlaceholder(s string) bool {
	return envPlaceholderRegex.MatchString(s)
}

// GetEnvValue 从环境变量获取值，替换 ${VAR} 占位符。
//
// 用途：获取配置中环境变量占位符的实际值。
//
// 参数:
//   - placeholder: 包含 ${VAR} 的字符串
//
// 返回：替换后的值，如果环境变量不存在则返回原字符串
func GetEnvValue(placeholder string) string {
	return replaceEnvInString(placeholder)
}
