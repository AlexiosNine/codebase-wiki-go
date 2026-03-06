package retriever

import "fmt"

// RetrieverType 定义检索器类型常量。
type RetrieverType string

const (
	// TypeFAISS FAISS 向量数据库
	TypeFAISS RetrieverType = "faiss"
	// TypeMemory 内存向量数据库
	TypeMemory RetrieverType = "memory"
)

// RetrieverFactory 定义 Retriever 工厂函数类型。
type RetrieverFactory func(config Config) (Retriever, error)

// factories 注册 Retriever 工厂函数。
var factories = map[RetrieverType]RetrieverFactory{
	TypeMemory: func(config Config) (Retriever, error) {
		return NewMemoryRetriever(config)
	},
	TypeFAISS: func(config Config) (Retriever, error) {
		return NewFaissRetriever(config)
	},
}

// NewRetriever 根据类型创建 Retriever 实例。
//
// 参数:
//   - config: 检索器配置
//
// 返回:
//   - Retriever: 检索器实例
//   - error: 创建失败时返回错误
//
// 示例:
//
//	retriever, err := NewRetriever(Config{
//	    Type:      "memory",
//	    Dimension: 768,
//	    Metric:    "l2",
//	})
func NewRetriever(config Config) (Retriever, error) {
	if config.Type == "" {
		config.Type = string(TypeMemory) // 默认使用内存检索器
	}

	retrieverType := RetrieverType(config.Type)

	// 如果请求 FAISS 但不可用，自动降级到 Memory
	if retrieverType == TypeFAISS && !IsFAISSAvailable() {
		retrieverType = TypeMemory
	}

	factory, exists := factories[retrieverType]
	if !exists {
		return nil, &RetrieverError{
			Code:    "unsupported_type",
			Message: fmt.Sprintf("unsupported retriever type: %s", config.Type),
		}
	}

	return factory(config)
}

// SupportedTypes 返回所有支持的检索器类型。
func SupportedTypes() []RetrieverType {
	types := make([]RetrieverType, 0, len(factories))
	for t := range factories {
		types = append(types, t)
	}
	return types
}

// IsTypeSupported 检查检索器类型是否受支持。
func IsTypeSupported(retrieverType string) bool {
	_, exists := factories[RetrieverType(retrieverType)]
	return exists
}

// IsFAISSAvailable 检查 FAISS 是否可用。
//
// 返回:
//   - bool: FAISS 是否可用
func IsFAISSAvailable() bool {
	defer func() {
		if r := recover(); r != nil {
			// FAISS 不可用时可能会 panic
		}
	}()

	testIndex, err := NewFaissRetriever(Config{
		Type:      "faiss",
		Dimension: 128,
		IndexType: "flat",
		Metric:    string(MetricL2),
	})
	if err != nil {
		return false
	}

	if testIndex != nil {
		_ = testIndex.Clear()
	}
	return true
}
