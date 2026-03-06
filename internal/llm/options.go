package llm

// WithTemperature 设置温度参数。
//
// 参数:
//   - temp: 温度值，范围 0-2，越高越随机
func WithTemperature(temp float32) Option {
	return func(o *Options) {
		o.Temperature = temp
	}
}

// WithMaxTokens 设置最大生成 Token 数。
//
// 参数:
//   - tokens: 最大 Token 数量
func WithMaxTokens(tokens int) Option {
	return func(o *Options) {
		o.MaxTokens = tokens
	}
}

// WithTopP 设置核采样参数。
//
// 参数:
//   - topP: 核采样值，范围 0-1
func WithTopP(topP float32) Option {
	return func(o *Options) {
		o.TopP = topP
	}
}

// WithModel 设置模型名称。
//
// 参数:
//   - model: 模型标识符
func WithModel(model string) Option {
	return func(o *Options) {
		o.Model = model
	}
}

// WithStream 设置是否启用流式响应。
//
// 参数:
//   - stream: true 启用流式，false 非流式
func WithStream(stream bool) Option {
	return func(o *Options) {
		o.Stream = stream
	}
}

// DefaultOptions 创建默认配置。
//
// 默认值:
//   - Temperature: 0.7
//   - MaxTokens: 2048
//   - TopP: 1.0
//   - Model: 空字符串 (使用提供商默认)
//   - Stream: false
func DefaultOptions() *Options {
	return &Options{
		Temperature: 0.7,
		MaxTokens:   2048,
		TopP:        1.0,
		Model:       "",
		Stream:      false,
	}
}

// ApplyOptions 应用多个选项到配置。
//
// 参数:
//   - opts: 选项列表
//
// 返回：应用后的配置
func ApplyOptions(opts ...Option) *Options {
	o := DefaultOptions()
	for _, opt := range opts {
		opt(o)
	}
	return o
}
