package rag

import (
	"context"
	"fmt"
	"time"

	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/embedder"
	"github.com/alexioschen/deepwiki-open-go/internal/rag/retriever"
)

// DefaultEngine RAG 引擎默认实现
type DefaultEngine struct {
	embedder  embedder.Embedder
	retriever retriever.Retriever
	llm       llm.Provider
	config    EngineConfig
}

// EngineConfig RAG 引擎配置
type EngineConfig struct {
	DefaultTopK      int
	DefaultMaxTokens int
	SystemPrompt     string
}

// NewEngine 创建 RAG 引擎实例
func NewEngine(emb embedder.Embedder, ret retriever.Retriever, llmProvider llm.Provider, config EngineConfig) *DefaultEngine {
	if config.DefaultTopK == 0 {
		config.DefaultTopK = 5
	}
	if config.DefaultMaxTokens == 0 {
		config.DefaultMaxTokens = 2048
	}

	return &DefaultEngine{
		embedder:  emb,
		retriever: ret,
		llm:       llmProvider,
		config:    config,
	}
}

// Query 执行 RAG 查询（非流式）
func (e *DefaultEngine) Query(ctx context.Context, query string, opts ...QueryOption) (*QueryResponse, error) {
	options := e.applyOptions(opts...)

	startRetrieval := time.Now()
	queryEmb, err := e.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	results, err := e.retriever.Search(ctx, queryEmb, options.TopK)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	retrievalMs := time.Since(startRetrieval).Milliseconds()

	contextText := e.buildContext(results)
	prompt := e.buildPrompt(options.SystemPrompt, contextText, query)

	startGeneration := time.Now()
	messages := []models.ChatMessage{
		{Role: "user", Content: prompt},
	}

	resp, err := e.llm.Chat(ctx, messages, llm.WithMaxTokens(options.MaxTokens), llm.WithTemperature(options.Temperature))
	if err != nil {
		return nil, fmt.Errorf("llm chat: %w", err)
	}
	generationMs := time.Since(startGeneration).Milliseconds()

	sources := make([]models.Chunk, len(results))
	for i, r := range results {
		sources[i] = r.Chunk
	}

	return &QueryResponse{
		Answer:       resp.Choices[0].Message.Content,
		Sources:      sources,
		TokensUsed:   resp.Usage.TotalTokens,
		RetrievalMs:  retrievalMs,
		GenerationMs: generationMs,
	}, nil
}

// QueryStream 执行 RAG 查询（流式）
func (e *DefaultEngine) QueryStream(ctx context.Context, query string, opts ...QueryOption) (<-chan StreamChunk, error) {
	options := e.applyOptions(opts...)

	queryEmb, err := e.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	results, err := e.retriever.Search(ctx, queryEmb, options.TopK)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}

	contextText := e.buildContext(results)
	prompt := e.buildPrompt(options.SystemPrompt, contextText, query)

	messages := []models.ChatMessage{
		{Role: "user", Content: prompt},
	}

	llmStream, err := e.llm.ChatStream(ctx, messages, llm.WithMaxTokens(options.MaxTokens), llm.WithTemperature(options.Temperature))
	if err != nil {
		return nil, fmt.Errorf("llm chat stream: %w", err)
	}

	out := make(chan StreamChunk)
	go func() {
		defer close(out)
		for chunk := range llmStream {
			if len(chunk.Choices) > 0 {
				out <- StreamChunk{Content: chunk.Choices[0].Delta.Content}
			}
		}
		out <- StreamChunk{Done: true}
	}()

	return out, nil
}

// Index 索引文档
func (e *DefaultEngine) Index(ctx context.Context, chunks []models.Chunk) error {
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}

	embeddings, err := e.embedder.EmbedBatch(ctx, texts)
	if err != nil {
		return fmt.Errorf("embed batch: %w", err)
	}

	if err := e.retriever.Add(ctx, chunks, embeddings); err != nil {
		return fmt.Errorf("add to retriever: %w", err)
	}

	return nil
}

func (e *DefaultEngine) applyOptions(opts ...QueryOption) QueryOptions {
	options := QueryOptions{
		TopK:        e.config.DefaultTopK,
		MaxTokens:   e.config.DefaultMaxTokens,
		Temperature: 0.7,
	}
	for _, opt := range opts {
		opt(&options)
	}
	return options
}

func (e *DefaultEngine) buildContext(results []retriever.SearchResult) string {
	var context string
	for i, r := range results {
		context += fmt.Sprintf("Document %d:\n%s\n\n", i+1, r.Chunk.Content)
	}
	return context
}

func (e *DefaultEngine) buildPrompt(systemPrompt, context, query string) string {
	if systemPrompt == "" {
		systemPrompt = "You are a helpful assistant. Answer the question based on the provided context."
	}
	return fmt.Sprintf("%s\n\nContext:\n%s\n\nQuestion: %s\n\nAnswer:", systemPrompt, context, query)
}

// WithTopK 设置检索文档数量
func WithTopK(k int) QueryOption {
	return func(o *QueryOptions) {
		o.TopK = k
	}
}

// WithTemperature 设置 LLM 温度
func WithTemperature(temp float32) QueryOption {
	return func(o *QueryOptions) {
		o.Temperature = temp
	}
}

// WithMaxTokens 设置最大生成 token 数
func WithMaxTokens(tokens int) QueryOption {
	return func(o *QueryOptions) {
		o.MaxTokens = tokens
	}
}

// WithSystemPrompt 设置系统提示词
func WithSystemPrompt(prompt string) QueryOption {
	return func(o *QueryOptions) {
		o.SystemPrompt = prompt
	}
}
