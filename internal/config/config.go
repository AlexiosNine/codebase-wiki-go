// Package config handles application configuration loading and management.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Config holds all application configuration.
type Config struct {
	// Server configuration
	Port           string
	ServerBaseURL  string

	// API Keys
	GoogleAPIKey     string
	OpenAIAPIKey     string
	OpenRouterAPIKey string
	AzureAPIKey      string
	AzureEndpoint    string
	AzureVersion     string
	OllamaHost       string

	// AWS credentials
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	AWSSessionToken    string
	AWSRegion          string
	AWSRoleARN         string

	// Auth configuration
	AuthMode bool
	AuthCode string

	// Embedder configuration
	EmbedderType string

	// Loaded configurations from JSON files
	GeneratorConfig *GeneratorConfig
	EmbedderConfig  *EmbedderConfigFile
	RepoConfig      *RepoConfig
	LangConfig      *models.LangConfig
}

// GeneratorConfig represents the generator.json configuration.
type GeneratorConfig struct {
	DefaultProvider string                       `json:"default_provider"`
	Providers       map[string]ProviderConfigDef `json:"providers"`
}

// ProviderConfigDef represents a provider definition in generator.json.
type ProviderConfigDef struct {
	ClientClass        string             `json:"client_class"`
	DefaultModel       string             `json:"default_model"`
	Models             map[string]ModelDef `json:"models"`
	SupportsCustomModel bool              `json:"supports_custom_model,omitempty"`
}

// ModelDef represents model parameters.
type ModelDef struct {
	Temperature float32 `json:"temperature,omitempty"`
	TopP        float32 `json:"top_p,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
}

// EmbedderConfigFile represents the embedder.json configuration.
type EmbedderConfigFile struct {
	Embedder        EmbedderDef `json:"embedder"`
	EmbedderOllama  EmbedderDef `json:"embedder_ollama,omitempty"`
	EmbedderGoogle  EmbedderDef `json:"embedder_google,omitempty"`
	EmbedderBedrock EmbedderDef `json:"embedder_bedrock,omitempty"`
	Retriever       RetrieverDef `json:"retriever"`
	TextSplitter    TextSplitterDef `json:"text_splitter"`
}

// EmbedderDef represents embedder configuration.
type EmbedderDef struct {
	ClientClass string                 `json:"client_class"`
	Model       string                 `json:"model"`
	BatchSize   int                    `json:"batch_size,omitempty"`
	ModelKwargs map[string]interface{} `json:"model_kwargs,omitempty"`
}

// RetrieverDef represents retriever configuration.
type RetrieverDef struct {
	TopK int `json:"top_k"`
}

// TextSplitterDef represents text splitter configuration.
type TextSplitterDef struct {
	ChunkSize    int `json:"chunk_size"`
	ChunkOverlap int `json:"chunk_overlap"`
}

// RepoConfig represents the repo.json configuration.
type RepoConfig struct {
	FileFilters FileFilters `json:"file_filters"`
	Repository  Repository  `json:"repository,omitempty"`
}

// FileFilters represents file filtering configuration.
type FileFilters struct {
	ExcludedDirs  []string `json:"excluded_dirs"`
	ExcludedFiles []string `json:"excluded_files"`
}

// Repository represents repository settings.
type Repository struct {
	MaxFileSize int64 `json:"max_file_size"`
}

// Global config instance.
var cfg *Config

// Load loads configuration from environment variables and JSON files.
func Load() (*Config, error) {
	cfg = &Config{
		// Server
		Port:          getEnv("PORT", "8001"),
		ServerBaseURL: getEnv("SERVER_BASE_URL", "http://localhost:8001"),

		// API Keys
		GoogleAPIKey:     os.Getenv("GOOGLE_API_KEY"),
		OpenAIAPIKey:     os.Getenv("OPENAI_API_KEY"),
		OpenRouterAPIKey: os.Getenv("OPENROUTER_API_KEY"),
		AzureAPIKey:      os.Getenv("AZURE_OPENAI_API_KEY"),
		AzureEndpoint:    os.Getenv("AZURE_OPENAI_ENDPOINT"),
		AzureVersion:     os.Getenv("AZURE_OPENAI_VERSION"),
		OllamaHost:       getEnv("OLLAMA_HOST", "http://localhost:11434"),

		// AWS
		AWSAccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
		AWSSecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
		AWSSessionToken:    os.Getenv("AWS_SESSION_TOKEN"),
		AWSRegion:          getEnv("AWS_REGION", "us-east-1"),
		AWSRoleARN:         os.Getenv("AWS_ROLE_ARN"),

		// Auth
		AuthMode: os.Getenv("DEEPWIKI_AUTH_MODE") == "true" || os.Getenv("DEEPWIKI_AUTH_MODE") == "1",
		AuthCode: os.Getenv("DEEPWIKI_AUTH_CODE"),

		// Embedder
		EmbedderType: getEnv("DEEPWIKI_EMBEDDER_TYPE", "openai"),
	}

	// Load JSON configuration files
	configDir := os.Getenv("DEEPWIKI_CONFIG_DIR")
	if configDir == "" {
		configDir = "configs"
	}

	// Load generator.json
	if err := loadJSONConfig(filepath.Join(configDir, "generator.json"), &cfg.GeneratorConfig); err != nil {
		// Use defaults if file not found
		cfg.GeneratorConfig = getDefaultGeneratorConfig()
	}

	// Load embedder.json
	if err := loadJSONConfig(filepath.Join(configDir, "embedder.json"), &cfg.EmbedderConfig); err != nil {
		cfg.EmbedderConfig = getDefaultEmbedderConfig()
	}

	// Load repo.json
	if err := loadJSONConfig(filepath.Join(configDir, "repo.json"), &cfg.RepoConfig); err != nil {
		cfg.RepoConfig = getDefaultRepoConfig()
	}

	// Load lang.json
	if err := loadJSONConfig(filepath.Join(configDir, "lang.json"), &cfg.LangConfig); err != nil {
		cfg.LangConfig = getDefaultLangConfig()
	}

	// Replace environment variable placeholders
	replaceEnvPlaceholders(cfg)

	return cfg, nil
}

// Get returns the global config instance.
func Get() *Config {
	return cfg
}

// getEnv gets an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loadJSONConfig loads a JSON configuration file.
func loadJSONConfig(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// replaceEnvPlaceholders replaces ${ENV_VAR} placeholders with environment variable values.
func replaceEnvPlaceholders(cfg *Config) {
	// This is a simplified version - in production, you'd want to recursively
	// walk the config structures and replace placeholders
}

// getDefaultGeneratorConfig returns default generator configuration.
func getDefaultGeneratorConfig() *GeneratorConfig {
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

// getDefaultEmbedderConfig returns default embedder configuration.
func getDefaultEmbedderConfig() *EmbedderConfigFile {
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

// getDefaultRepoConfig returns default repository configuration.
func getDefaultRepoConfig() *RepoConfig {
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

// getDefaultLangConfig returns default language configuration.
func getDefaultLangConfig() *models.LangConfig {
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

// GetModelConfig returns configuration for a specific provider and model.
func (c *Config) GetModelConfig(provider, model string) (map[string]interface{}, error) {
	providerConfig, ok := c.GeneratorConfig.Providers[provider]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", provider)
	}

	if model == "" {
		model = providerConfig.DefaultModel
	}

	result := map[string]interface{}{
		"provider": provider,
		"model":    model,
	}

	if modelDef, ok := providerConfig.Models[model]; ok {
		result["temperature"] = modelDef.Temperature
		result["top_p"] = modelDef.TopP
		result["max_tokens"] = modelDef.MaxTokens
	}

	return result, nil
}

// GetEmbedderConfig returns the embedder configuration based on type.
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

// envPlaceholderRegex matches ${ENV_VAR} patterns.
var envPlaceholderRegex = regexp.MustCompile(`\$\{([A-Z0-9_]+)\}`)

// replaceEnvInString replaces ${ENV_VAR} placeholders in a string.
func replaceEnvInString(s string) string {
	return envPlaceholderRegex.ReplaceAllStringFunc(s, func(match string) string {
		varName := match[2 : len(match)-1] // Extract VAR from ${VAR}
		if value := os.Getenv(varName); value != "" {
			return value
		}
		return match // Keep placeholder if env var not found
	})
}

// IsProviderAvailable checks if a provider has the necessary credentials.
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
		return true // Ollama is always available if running
	default:
		return false
	}
}

// GetAvailableProviders returns a list of available providers.
func (c *Config) GetAvailableProviders() []string {
	providers := []string{}
	for provider := range c.GeneratorConfig.Providers {
		if c.IsProviderAvailable(provider) {
			providers = append(providers, provider)
		}
	}
	return providers
}