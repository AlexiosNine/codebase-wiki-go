package retriever

import "math"

// DistanceMetric 定义距离度量类型。
type DistanceMetric string

const (
	// MetricL2 欧几里得距离（L2）
	MetricL2 DistanceMetric = "l2"
	// MetricIP 内积（Inner Product）
	MetricIP DistanceMetric = "ip"
	// MetricCosine 余弦相似度
	MetricCosine DistanceMetric = "cosine"
)

// L2Distance 计算两个向量的欧几里得距离（L2）。
//
// 公式: sqrt(sum((a[i] - b[i])^2))
//
// 参数:
//   - a: 向量 a
//   - b: 向量 b
//
// 返回:
//   - float32: L2 距离（越小越相似）
func L2Distance(a, b []float32) float32 {
	if len(a) != len(b) {
		return math.MaxFloat32
	}

	var sum float32
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return float32(math.Sqrt(float64(sum)))
}

// InnerProduct 计算两个向量的内积。
//
// 公式: sum(a[i] * b[i])
//
// 参数:
//   - a: 向量 a
//   - b: 向量 b
//
// 返回:
//   - float32: 内积值（越大越相似）
func InnerProduct(a, b []float32) float32 {
	if len(a) != len(b) {
		return -math.MaxFloat32
	}

	var sum float32
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

// CosineSimilarity 计算两个向量的余弦相似度。
//
// 公式: (a · b) / (||a|| * ||b||)
//
// 参数:
//   - a: 向量 a
//   - b: 向量 b
//
// 返回:
//   - float32: 余弦相似度（-1 到 1，越大越相似）
func CosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return -1.0
	}

	var dotProduct, normA, normB float32
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}

// CosineDistance 计算余弦距离（1 - 余弦相似度）。
//
// 参数:
//   - a: 向量 a
//   - b: 向量 b
//
// 返回:
//   - float32: 余弦距离（0 到 2，越小越相似）
func CosineDistance(a, b []float32) float32 {
	return 1.0 - CosineSimilarity(a, b)
}

// DistanceFunc 距离计算函数类型。
type DistanceFunc func(a, b []float32) float32

// GetDistanceFunc 根据度量类型返回对应的距离函数。
//
// 参数:
//   - metric: 距离度量类型
//
// 返回:
//   - DistanceFunc: 距离计算函数
//   - bool: 是否为相似度（true）还是距离（false）
func GetDistanceFunc(metric DistanceMetric) (DistanceFunc, bool) {
	switch metric {
	case MetricL2:
		return L2Distance, false // 距离，越小越好
	case MetricIP:
		return InnerProduct, true // 相似度，越大越好
	case MetricCosine:
		return CosineSimilarity, true // 相似度，越大越好
	default:
		return L2Distance, false
	}
}
