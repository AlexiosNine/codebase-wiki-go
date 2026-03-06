package embedder

import (
	"context"
	"fmt"
	"sync"

	"github.com/sashabaranov/go-openai"
)

// OpenAIEmbedder 实现基于 OpenAI API 的文本向量化。
//
// 用途: 使用 OpenAI Embeddings API 将文本转换为向量。
//
// 支持的模型:
//   - text-embedding-3-small (1536 维)
//   - text-embedding-3-large (3072 维)
//   - text-embedding-ada-002 (1536 维)
//   - xop3qwen8bembedding (768 维，讯飞星火)
//
// 限制:
//   - 单个文本最大 8191 tokens
//   - 批量处理最多 2048 个文本
//
// 性能优化:
//   - 自动分批处理大量文本
//   - 并发调用 API 加速处理
//   - 可配置批次大小和并发数
//
// 线程安全: 所有方法都是并发安全的
type OpenAIEmbedder struct {
	client          *openai.Client
	model           string
	dimension       int
	actualDimension int // 实际返回的维度（首次调用后设置）
	dimOnce         sync.Once
	mu              sync.RWMutex
	batchSize       int // 每批处理数量（默认 100）
	maxConcurrency  int // 最大并发数（默认 5）
}

// NewOpenAIEmbedder 创建 OpenAI Embedder 实例。
//
// 参数:
//   - config: Embedder 配置
//
// 返回:
//   - *OpenAIEmbedder: Embedder 实例
//   - error: 配置错误
func NewOpenAIEmbedder(config Config) (*OpenAIEmbedder, error) {
	if config.APIKey == "" {
		return nil, &EmbedderError{
			Code:    "missing_api_key",
			Message: "OpenAI API key is required",
		}
	}

	if config.Model == "" {
		config.Model = string(openai.SmallEmbedding3) // 默认使用 text-embedding-3-small
	}

	// 根据模型设置默认维度
	if config.Dimension == 0 {
		switch config.Model {
		case string(openai.SmallEmbedding3):
			config.Dimension = 1536
		case string(openai.LargeEmbedding3):
			config.Dimension = 3072
		case string(openai.AdaEmbeddingV2):
			config.Dimension = 1536
		default:
			config.Dimension = 1536
		}
	}

	clientConfig := openai.DefaultConfig(config.APIKey)
	if config.BaseURL != "" {
		clientConfig.BaseURL = config.BaseURL
	}

	client := openai.NewClientWithConfig(clientConfig)

	// 设置批处理参数，使用配置值或默认值
	batchSize := 100
	maxConcurrency := 5
	if config.BatchSize > 0 {
		batchSize = config.BatchSize
	}
	if config.MaxConcurrency > 0 {
		maxConcurrency = config.MaxConcurrency
	}

	return &OpenAIEmbedder{
		client:          client,
		model:           config.Model,
		dimension:       config.Dimension,
		actualDimension: 0, // 首次调用后自动设置
		batchSize:       batchSize,
		maxConcurrency:  maxConcurrency,
	}, nil
}

// Embed 对单个文本进行向量化。
func (e *OpenAIEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if text == "" {
		return nil, ErrEmptyText
	}

	resp, err := e.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Input: []string{text},
		Model: openai.EmbeddingModel(e.model),
	})
	if err != nil {
		return nil, &EmbedderError{
			Code:    "api_error",
			Message: "failed to create embedding",
			Err:     err,
		}
	}

	if len(resp.Data) == 0 {
		return nil, &EmbedderError{
			Code:    "empty_response",
			Message: "no embedding returned from API",
		}
	}

	// 首次调用时自动检测实际维度（线程安全）
	e.dimOnce.Do(func() {
		e.mu.Lock()
		e.actualDimension = len(resp.Data[0].Embedding)
		e.mu.Unlock()
	})

	return resp.Data[0].Embedding, nil
}

// EmbedBatch 批量向量化多个文本。
//
// 性能优化:
//   - 自动将大批量文本分成小批次
//   - 并发处理多个批次
//   - 可配置批次大小和并发数
//
// 参数:
//   - ctx: 请求上下文，用于取消操作和超时控制
//   - texts: 要向量化的文本列表
//
// 返回:
//   - [][]float32: 每个文本的向量表示
//   - error: 批量处理错误
func (e *OpenAIEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	// 检查 context 是否已取消
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	if len(texts) == 0 {
		return nil, ErrEmptyText
	}

	// 过滤空字符串
	validTexts := make([]string, 0, len(texts))
	for _, text := range texts {
		if text != "" {
			validTexts = append(validTexts, text)
		}
	}

	if len(validTexts) == 0 {
		return nil, ErrEmptyText
	}

	// OpenAI 批量限制为 2048
	if len(validTexts) > 2048 {
		return nil, &EmbedderError{
			Code:    "batch_limit_exceeded",
			Message: fmt.Sprintf("batch size %d exceeds OpenAI limit of 2048", len(validTexts)),
		}
	}

	// 如果文本数量小于等于批次大小，直接调用 API
	if len(validTexts) <= e.batchSize {
		return e.embedBatchInternal(ctx, validTexts)
	}

	// 分批处理：将文本分成多个小批次
	batches := splitIntoBatches(validTexts, e.batchSize)

	// 并发处理多个批次
	return e.embedBatchesConcurrently(ctx, batches)
}

// Dimension 返回向量维度。
func (e *OpenAIEmbedder) Dimension() int {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// 如果已经检测到实际维度，返回实际维度
	if e.actualDimension > 0 {
		return e.actualDimension
	}
	// 否则返回配置的维度
	return e.dimension
}

// Type 返回 embedder 类型。
func (e *OpenAIEmbedder) Type() string {
	return "openai"
}

// Model 返回使用的模型名称。
func (e *OpenAIEmbedder) Model() string {
	return e.model
}

// embedBatchInternal 内部方法：调用 OpenAI API 处理单个批次。
//
// 用途: 实际的 API 调用逻辑，被 EmbedBatch 和并发处理函数调用。
//
// 参数:
//   - ctx: 请求上下文
//   - texts: 要向量化的文本列表（已过滤空字符串）
//
// 返回:
//   - [][]float32: 每个文本的向量表示
//   - error: API 调用错误
func (e *OpenAIEmbedder) embedBatchInternal(ctx context.Context, texts []string) ([][]float32, error) {
	resp, err := e.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Input: texts,
		Model: openai.EmbeddingModel(e.model),
	})
	if err != nil {
		return nil, &EmbedderError{
			Code:    "api_error",
			Message: "failed to create batch embeddings",
			Err:     err,
		}
	}

	if len(resp.Data) != len(texts) {
		return nil, &EmbedderError{
			Code:    "response_mismatch",
			Message: fmt.Sprintf("expected %d embeddings, got %d", len(texts), len(resp.Data)),
		}
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, data := range resp.Data {
		embeddings[i] = data.Embedding
	}

	return embeddings, nil
}

// embedBatchesConcurrently 并发处理多个批次。
//
// 用途: 使用 goroutine 并发调用 API，提升处理速度。
//
// 参数:
//   - ctx: 请求上下文
//   - batches: 分批后的文本列表
//
// 返回:
//   - [][]float32: 所有文本的向量表示（按原始顺序）
//   - error: 任何批次失败时返回错误
func (e *OpenAIEmbedder) embedBatchesConcurrently(ctx context.Context, batches [][]string) ([][]float32, error) {
	// 计算总文本数量
	totalTexts := 0
	for _, batch := range batches {
		totalTexts += len(batch)
	}

	// 预分配结果切片
	results := make([][]float32, totalTexts)

	// 用于同步的 WaitGroup
	var wg sync.WaitGroup

	// 错误通道（缓冲大小为批次数量）
	errChan := make(chan error, len(batches))

	// 信号量：限制并发数
	sem := make(chan struct{}, e.maxConcurrency)

	// 并发处理每个批次
	offset := 0
	for batchIdx, batch := range batches {
		wg.Add(1)

		// 捕获循环变量
		currentBatch := batch
		currentOffset := offset
		currentBatchIdx := batchIdx

		go func() {
			defer wg.Done()

			// 获取信号量（限制并发）
			sem <- struct{}{}
			defer func() { <-sem }()

			// 检查 context 是否已取消
			select {
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			default:
			}

			// 调用 API 处理当前批次
			embeddings, err := e.embedBatchInternal(ctx, currentBatch)
			if err != nil {
				errChan <- fmt.Errorf("batch %d failed: %w", currentBatchIdx, err)
				return
			}

			// 将结果写入对应位置
			copy(results[currentOffset:currentOffset+len(currentBatch)], embeddings)
		}()

		offset += len(batch)
	}

	// 等待所有 goroutine 完成
	wg.Wait()
	close(errChan)

	// 检查是否有错误
	if err := <-errChan; err != nil {
		return nil, err
	}

	return results, nil
}

// splitIntoBatches 将文本列表分成多个批次。
//
// 用途: 将大批量文本分成小批次，便于并发处理。
//
// 参数:
//   - texts: 要分批的文本列表
//   - batchSize: 每批的大小
//
// 返回: 分批后的文本列表
func splitIntoBatches(texts []string, batchSize int) [][]string {
	var batches [][]string
	for i := 0; i < len(texts); i += batchSize {
		end := i + batchSize
		if end > len(texts) {
			end = len(texts)
		}
		batches = append(batches, texts[i:end])
	}
	return batches
}
