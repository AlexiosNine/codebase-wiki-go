// Package models 定义 deepwiki-open-go 应用的核心数据结构。
package models

// Model 表示单个 LLM 模型配置。
//
// 用途: 在模型列表 API 中返回可用的模型信息。
//
// 字段说明:
//   - ID: 模型标识符，用于 API 请求
//   - Name: 模型显示名称，用于前端展示
type Model struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Provider 表示 LLM 提供商配置。
//
// 用途: 定义单个 LLM 提供商及其可用模型列表。
//
// 字段说明:
//   - ID: 提供商标识符 (google, openai, ollama 等)
//   - Name: 提供商显示名称
//   - Models: 该提供商支持的模型列表
//   - SupportsCustomModel: 是否支持自定义模型名称
type Provider struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Models              []Model  `json:"models"`
	SupportsCustomModel bool     `json:"supportsCustomModel,omitempty"`
}

// ModelConfig 表示完整的模型配置响应。
//
// 用途: 作为 /models/config 端点的响应结构。
// 返回所有可用的提供商和模型信息供前端选择。
//
// 字段说明:
//   - Providers: 所有可用的提供商列表
//   - DefaultProvider: 默认提供商 ID
type ModelConfig struct {
	Providers       []Provider `json:"providers"`
	DefaultProvider string     `json:"defaultProvider"`
}

// LangConfig 表示语言配置。
//
// 用途: 定义系统支持的语言列表，用于 Wiki 生成的语言选择。
//
// 字段说明:
//   - SupportedLanguages: 语言代码到语言名称的映射
//   - Default: 默认语言代码
type LangConfig struct {
	SupportedLanguages map[string]string `json:"supported_languages"`
	Default            string            `json:"default"`
}

// AuthStatus 表示认证状态响应。
//
// 用途: 返回系统是否启用认证模式，供前端决定是否显示认证输入框。
//
// 字段说明:
//   - AuthRequired: 是否需要认证才能生成 Wiki
type AuthStatus struct {
	AuthRequired bool `json:"auth_required"`
}

// AuthValidateRequest 表示认证验证请求。
//
// 用途: 验证用户提供的认证码是否正确。
//
// 参数说明:
//   - Code: 用户输入的认证码
type AuthValidateRequest struct {
	Code string `json:"code"`
}

// AuthValidateResponse 表示认证验证响应。
//
// 用途: 返回认证码验证结果。
//
// 字段说明:
//   - Success: 认证码是否正确
type AuthValidateResponse struct {
	Success bool `json:"success"`
}

// HealthStatus 表示健康检查响应。
//
// 用途: 作为 /health 端点的响应，用于监控和负载均衡检查。
//
// 字段说明:
//   - Status: 服务状态 (healthy, unhealthy)
//   - Timestamp: 响应时间戳
//   - Service: 服务名称
type HealthStatus struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
	Service   string `json:"service"`
}

// ErrorResponse 表示 API 错误响应。
//
// 用途: 统一的错误响应格式，用于返回错误信息给客户端。
//
// 字段说明:
//   - Error: 错误类型代码
//   - Message: 详细错误信息 (可选)
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}