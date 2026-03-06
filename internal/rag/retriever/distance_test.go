package retriever

import (
	"math"
	"testing"
)

func TestL2Distance(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float32
	}{
		{
			name:     "identical vectors",
			a:        []float32{1.0, 2.0, 3.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: 0.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1.0, 0.0, 0.0},
			b:        []float32{0.0, 1.0, 0.0},
			expected: 1.414, // sqrt(2)
		},
		{
			name:     "simple distance",
			a:        []float32{0.0, 0.0, 0.0},
			b:        []float32{3.0, 4.0, 0.0},
			expected: 5.0, // 3-4-5 triangle
		},
		{
			name:     "different length",
			a:        []float32{1.0, 2.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: math.MaxFloat32,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := L2Distance(tt.a, tt.b)
			if math.Abs(float64(result-tt.expected)) > 0.01 {
				t.Errorf("L2Distance() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestInnerProduct(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float32
	}{
		{
			name:     "orthogonal vectors",
			a:        []float32{1.0, 0.0, 0.0},
			b:        []float32{0.0, 1.0, 0.0},
			expected: 0.0,
		},
		{
			name:     "parallel vectors",
			a:        []float32{1.0, 2.0, 3.0},
			b:        []float32{2.0, 4.0, 6.0},
			expected: 28.0, // 1*2 + 2*4 + 3*6 = 2 + 8 + 18 = 28
		},
		{
			name:     "simple dot product",
			a:        []float32{1.0, 2.0, 3.0},
			b:        []float32{4.0, 5.0, 6.0},
			expected: 32.0, // 1*4 + 2*5 + 3*6 = 4 + 10 + 18 = 32
		},
		{
			name:     "different length",
			a:        []float32{1.0, 2.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: -math.MaxFloat32,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := InnerProduct(tt.a, tt.b)
			if math.Abs(float64(result-tt.expected)) > 0.01 {
				t.Errorf("InnerProduct() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float32
	}{
		{
			name:     "identical vectors",
			a:        []float32{1.0, 2.0, 3.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: 1.0,
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1.0, 0.0, 0.0},
			b:        []float32{0.0, 1.0, 0.0},
			expected: 0.0,
		},
		{
			name:     "opposite vectors",
			a:        []float32{1.0, 0.0, 0.0},
			b:        []float32{-1.0, 0.0, 0.0},
			expected: -1.0,
		},
		{
			name:     "parallel vectors different magnitude",
			a:        []float32{1.0, 2.0, 3.0},
			b:        []float32{2.0, 4.0, 6.0},
			expected: 1.0,
		},
		{
			name:     "45 degree angle",
			a:        []float32{1.0, 0.0},
			b:        []float32{1.0, 1.0},
			expected: 0.707, // cos(45°) ≈ 0.707
		},
		{
			name:     "zero vector",
			a:        []float32{0.0, 0.0, 0.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: 0.0,
		},
		{
			name:     "different length",
			a:        []float32{1.0, 2.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: -1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineSimilarity(tt.a, tt.b)
			if math.Abs(float64(result-tt.expected)) > 0.01 {
				t.Errorf("CosineSimilarity() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCosineDistance(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float32
	}{
		{
			name:     "identical vectors",
			a:        []float32{1.0, 2.0, 3.0},
			b:        []float32{1.0, 2.0, 3.0},
			expected: 0.0, // 1 - 1 = 0
		},
		{
			name:     "orthogonal vectors",
			a:        []float32{1.0, 0.0, 0.0},
			b:        []float32{0.0, 1.0, 0.0},
			expected: 1.0, // 1 - 0 = 1
		},
		{
			name:     "opposite vectors",
			a:        []float32{1.0, 0.0, 0.0},
			b:        []float32{-1.0, 0.0, 0.0},
			expected: 2.0, // 1 - (-1) = 2
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CosineDistance(tt.a, tt.b)
			if math.Abs(float64(result-tt.expected)) > 0.01 {
				t.Errorf("CosineDistance() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestGetDistanceFunc(t *testing.T) {
	tests := []struct {
		name           string
		metric         DistanceMetric
		wantSimilarity bool
	}{
		{
			name:           "L2 metric",
			metric:         MetricL2,
			wantSimilarity: false, // 距离，越小越好
		},
		{
			name:           "Inner Product metric",
			metric:         MetricIP,
			wantSimilarity: true, // 相似度，越大越好
		},
		{
			name:           "Cosine metric",
			metric:         MetricCosine,
			wantSimilarity: true, // 相似度，越大越好
		},
		{
			name:           "Unknown metric defaults to L2",
			metric:         "unknown",
			wantSimilarity: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn, isSimilarity := GetDistanceFunc(tt.metric)
			if fn == nil {
				t.Error("GetDistanceFunc() returned nil function")
			}
			if isSimilarity != tt.wantSimilarity {
				t.Errorf("GetDistanceFunc() isSimilarity = %v, want %v", isSimilarity, tt.wantSimilarity)
			}

			// 测试函数是否可调用
			a := []float32{1.0, 2.0, 3.0}
			b := []float32{4.0, 5.0, 6.0}
			result := fn(a, b)
			if result == 0 && tt.metric != MetricL2 {
				// 这些向量不应该产生 0 结果（除非是 L2 且向量相同）
				t.Logf("Distance function returned: %v", result)
			}
		})
	}
}

// BenchmarkL2Distance 性能测试
func BenchmarkL2Distance(b *testing.B) {
	a := make([]float32, 768)
	vec := make([]float32, 768)
	for i := range a {
		a[i] = float32(i)
		vec[i] = float32(i + 1)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		L2Distance(a, vec)
	}
}

// BenchmarkInnerProduct 性能测试
func BenchmarkInnerProduct(b *testing.B) {
	a := make([]float32, 768)
	vec := make([]float32, 768)
	for i := range a {
		a[i] = float32(i)
		vec[i] = float32(i + 1)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		InnerProduct(a, vec)
	}
}

// BenchmarkCosineSimilarity 性能测试
func BenchmarkCosineSimilarity(b *testing.B) {
	a := make([]float32, 768)
	vec := make([]float32, 768)
	for i := range a {
		a[i] = float32(i)
		vec[i] = float32(i + 1)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CosineSimilarity(a, vec)
	}
}
