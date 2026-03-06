package embedder

import (
	"context"
	"testing"
)

func TestNewOpenAIEmbedder(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config with default model",
			config: Config{
				Type:   "openai",
				APIKey: "test-key",
			},
			wantErr: false,
		},
		{
			name: "valid config with custom model",
			config: Config{
				Type:      "openai",
				APIKey:    "test-key",
				Model:     "text-embedding-3-large",
				Dimension: 3072,
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			config: Config{
				Type: "openai",
			},
			wantErr: true,
		},
		{
			name: "custom base URL",
			config: Config{
				Type:    "openai",
				APIKey:  "test-key",
				BaseURL: "https://custom.api.com/v1",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			embedder, err := NewOpenAIEmbedder(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewOpenAIEmbedder() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if embedder == nil {
					t.Error("NewOpenAIEmbedder() returned nil embedder")
				}
				if embedder.Type() != "openai" {
					t.Errorf("Type() = %v, want openai", embedder.Type())
				}
				if embedder.Dimension() == 0 {
					t.Error("Dimension() returned 0")
				}
			}
		})
	}
}

func TestOpenAIEmbedder_Type(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	if got := embedder.Type(); got != "openai" {
		t.Errorf("Type() = %v, want openai", got)
	}
}

func TestOpenAIEmbedder_Model(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	if got := embedder.Model(); got != "text-embedding-3-small" {
		t.Errorf("Model() = %v, want text-embedding-3-small", got)
	}
}

func TestOpenAIEmbedder_Dimension(t *testing.T) {
	tests := []struct {
		name      string
		dimension int
	}{
		{"small model", 1536},
		{"large model", 3072},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			embedder := &OpenAIEmbedder{
				dimension: tt.dimension,
			}
			if got := embedder.Dimension(); got != tt.dimension {
				t.Errorf("Dimension() = %v, want %v", got, tt.dimension)
			}
		})
	}
}

func TestOpenAIEmbedder_Embed_EmptyText(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	ctx := context.Background()
	_, err := embedder.Embed(ctx, "")
	if err != ErrEmptyText {
		t.Errorf("Embed() with empty text should return ErrEmptyText, got %v", err)
	}
}

func TestOpenAIEmbedder_EmbedBatch_EmptyTexts(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	ctx := context.Background()
	_, err := embedder.EmbedBatch(ctx, []string{})
	if err != ErrEmptyText {
		t.Errorf("EmbedBatch() with empty texts should return ErrEmptyText, got %v", err)
	}
}

func TestOpenAIEmbedder_EmbedBatch_ExceedsLimit(t *testing.T) {
	embedder := &OpenAIEmbedder{
		model:     "text-embedding-3-small",
		dimension: 1536,
	}

	// 创建超过 2048 个文本
	texts := make([]string, 2049)
	for i := range texts {
		texts[i] = "test"
	}

	ctx := context.Background()
	_, err := embedder.EmbedBatch(ctx, texts)
	if err == nil {
		t.Error("EmbedBatch() with >2048 texts should return error")
	}

	embedErr, ok := err.(*EmbedderError)
	if !ok {
		t.Errorf("Expected EmbedderError, got %T", err)
	}
	if embedErr.Code != "batch_limit_exceeded" {
		t.Errorf("Expected error code 'batch_limit_exceeded', got %s", embedErr.Code)
	}
}

func TestNewEmbedder(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "openai embedder",
			config: Config{
				Type:   "openai",
				APIKey: "test-key",
			},
			wantErr: false,
		},
		{
			name: "missing type",
			config: Config{
				APIKey: "test-key",
			},
			wantErr: true,
		},
		{
			name: "unsupported type",
			config: Config{
				Type:   "unsupported",
				APIKey: "test-key",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			embedder, err := NewEmbedder(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewEmbedder() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && embedder == nil {
				t.Error("NewEmbedder() returned nil embedder")
			}
		})
	}
}

func TestSupportedTypes(t *testing.T) {
	types := SupportedTypes()
	if len(types) == 0 {
		t.Error("SupportedTypes() returned empty list")
	}

	// 检查是否包含 openai
	found := false
	for _, t := range types {
		if t == TypeOpenAI {
			found = true
			break
		}
	}
	if !found {
		t.Error("SupportedTypes() should include TypeOpenAI")
	}
}

func TestIsTypeSupported(t *testing.T) {
	tests := []struct {
		name         string
		embedderType string
		want         bool
	}{
		{"openai supported", "openai", true},
		{"unsupported type", "unsupported", false},
		{"empty type", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTypeSupported(tt.embedderType); got != tt.want {
				t.Errorf("IsTypeSupported() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEmbedderError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *EmbedderError
		want string
	}{
		{
			name: "error without wrapped error",
			err: &EmbedderError{
				Code:    "test_error",
				Message: "test message",
			},
			want: "test message",
		},
		{
			name: "error with wrapped error",
			err: &EmbedderError{
				Code:    "test_error",
				Message: "test message",
				Err:     context.Canceled,
			},
			want: "test message: context canceled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %v, want %v", got, tt.want)
			}
		})
	}
}
