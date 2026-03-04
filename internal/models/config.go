package models

// Model represents an LLM model configuration.
type Model struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Provider represents an LLM provider configuration.
type Provider struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	Models              []Model `json:"models"`
	SupportsCustomModel bool    `json:"supportsCustomModel,omitempty"`
}

// ModelConfig represents the entire model configuration.
type ModelConfig struct {
	Providers       []Provider `json:"providers"`
	DefaultProvider string     `json:"defaultProvider"`
}

// LangConfig represents language configuration.
type LangConfig struct {
	SupportedLanguages map[string]string `json:"supported_languages"`
	Default            string            `json:"default"`
}

// AuthStatus represents authentication status.
type AuthStatus struct {
	AuthRequired bool `json:"auth_required"`
}

// AuthValidateRequest represents an auth validation request.
type AuthValidateRequest struct {
	Code string `json:"code"`
}

// AuthValidateResponse represents an auth validation response.
type AuthValidateResponse struct {
	Success bool `json:"success"`
}

// HealthStatus represents the health check response.
type HealthStatus struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Service   string `json:"service"`
}

// ErrorResponse represents an API error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}