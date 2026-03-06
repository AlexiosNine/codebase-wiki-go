package retriever

import (
	"testing"
)

func TestFactory_AutoFallback(t *testing.T) {
	// 测试当 FAISS 不可用时自动降级到 Memory
	config := Config{
		Type:      "faiss",
		Dimension: 128,
		Metric:    "l2",
	}

	retriever, err := NewRetriever(config)
	if err != nil {
		t.Fatalf("NewRetriever() error = %v", err)
	}

	// 如果 FAISS 不可用，应该自动降级到 Memory
	if retriever.Type() == "memory" {
		t.Log("FAISS 不可用，已自动降级到 Memory Retriever")
	} else if retriever.Type() == "faiss" {
		t.Log("FAISS 可用，使用 FAISS Retriever")
	}

	// 无论哪种类型，都应该能正常工作
	if retriever.Dimension() != 128 {
		t.Errorf("Dimension() = %d, want 128", retriever.Dimension())
	}
}

func TestIsFAISSAvailable(t *testing.T) {
	available := IsFAISSAvailable()
	t.Logf("FAISS available: %v", available)

	// 这个测试不应该失败，只是记录状态
	if !available {
		t.Log("FAISS 不可用 - 这是正常的，如果未安装 FAISS C++ 库")
	}
}

func TestSupportedTypes(t *testing.T) {
	types := SupportedTypes()
	if len(types) == 0 {
		t.Error("SupportedTypes() returned empty list")
	}

	// Memory 应该总是支持的
	found := false
	for _, t := range types {
		if t == TypeMemory {
			found = true
			break
		}
	}
	if !found {
		t.Error("Memory retriever not in supported types")
	}
}

func TestIsTypeSupported(t *testing.T) {
	tests := []struct {
		name string
		typ  string
		want bool
	}{
		{
			name: "memory supported",
			typ:  "memory",
			want: true,
		},
		{
			name: "faiss registered",
			typ:  "faiss",
			want: true, // 已注册，但可能不可用
		},
		{
			name: "unknown not supported",
			typ:  "unknown",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTypeSupported(tt.typ); got != tt.want {
				t.Errorf("IsTypeSupported(%s) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}
