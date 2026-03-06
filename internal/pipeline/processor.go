// Package pipeline 实现文档处理管道，包括 Git 克隆、文件读取、文本分割等功能。
package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Processor 定义文档处理器接口。
//
// 用途：编排整个文档处理管道。
type Processor interface {
	ProcessRemote(ctx context.Context, repoURL string, token string) ([]models.Chunk, error)
	ProcessLocal(ctx context.Context, path string) ([]models.Chunk, error)
	Cleanup() error
}

// DocumentProcessor 实现完整的文档处理管道。
type DocumentProcessor struct {
	config  *models.ProcessorConfig
	cloner  *GitCloner
	reader  *FileReader
	splitter *TokenSplitter
	clonedDir string
}

// NewDocumentProcessor 创建文档处理器实例。
//
// 参数：
//   - config: 处理器配置
//
// 返回：文档处理器实例
func NewDocumentProcessor(config *models.ProcessorConfig) *DocumentProcessor {
	if config == nil {
		config = models.DefaultProcessorConfig()
	}

	filter := NewFilterFromConfig(config)

	return &DocumentProcessor{
		config:   config,
		cloner:   NewGitCloner(config.CacheDir),
		reader:   NewFileReader(filter),
		splitter: NewTokenSplitter(config.ChunkConfig),
	}
}

// ProcessRemote 处理远程仓库。
//
// 参数：
//   - ctx: 上下文
//   - repoURL: 仓库 URL
//   - token: 认证 token（可选）
//
// 返回：
//   - []models.Chunk: 分块列表
//   - error: 处理错误
func (p *DocumentProcessor) ProcessRemote(ctx context.Context, repoURL string, token string) ([]models.Chunk, error) {
	// 克隆仓库
	clonedDir, err := p.cloner.Clone(ctx, repoURL, "", p.config.Depth, token)
	if err != nil {
		return nil, fmt.Errorf("failed to clone repository: %w", err)
	}

	p.clonedDir = clonedDir

	// 读取文件
	docs, err := p.reader.ReadDir(clonedDir, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to read files: %w", err)
	}

	// 设置仓库 URL 到每个文档
	for _, doc := range docs {
		doc.RepoURL = repoURL
	}

	// 分割文档
	chunks, err := p.splitChunks(docs)
	if err != nil {
		return nil, fmt.Errorf("failed to split documents: %w", err)
	}

	return chunks, nil
}

// ProcessLocal 处理本地目录。
//
// 参数：
//   - ctx: 上下文
//   - path: 本地目录路径
//
// 返回：
//   - []models.Chunk: 分块列表
//   - error: 处理错误
func (p *DocumentProcessor) ProcessLocal(ctx context.Context, path string) ([]models.Chunk, error) {
	// 验证路径存在
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat path: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("path is not a directory: %s", path)
	}

	// 读取文件
	docs, err := p.reader.ReadDir(path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to read files: %w", err)
	}

	// 分割文档
	chunks, err := p.splitChunks(docs)
	if err != nil {
		return nil, fmt.Errorf("failed to split documents: %w", err)
	}

	return chunks, nil
}

// splitChunks 分割文档为 chunks。
func (p *DocumentProcessor) splitChunks(docs []*models.Document) ([]models.Chunk, error) {
	var allChunks []models.Chunk

	for _, doc := range docs {
		chunks, err := p.splitter.Split(doc)
		if err != nil {
			return nil, err
		}
		allChunks = append(allChunks, chunks...)
	}

	return allChunks, nil
}

// Cleanup 清理临时文件。
//
// 返回：
//   - error: 清理错误
func (p *DocumentProcessor) Cleanup() error {
	if p.clonedDir != "" {
		return p.cloner.Cleanup(p.clonedDir)
	}
	return nil
}

// ProcessOptions 处理选项。
type ProcessOptions struct {
	// 仓库相关
	RepoURL string
	Token   string
	LocalPath string

	// 处理选项
	Depth int
}

// Process 处理仓库的便捷函数。
//
// 参数：
//   - ctx: 上下文
//   - opts: 处理选项
//   - config: 处理器配置
//
// 返回：
//   - []models.Chunk: 分块列表
//   - error: 处理错误
func Process(ctx context.Context, opts ProcessOptions, config *models.ProcessorConfig) ([]models.Chunk, error) {
	processor := NewDocumentProcessor(config)
	defer processor.Cleanup()

	if opts.LocalPath != "" {
		return processor.ProcessLocal(ctx, opts.LocalPath)
	}

	return processor.ProcessRemote(ctx, opts.RepoURL, opts.Token)
}

// ProcessRepository 处理仓库的最简便捷函数。
//
// 参数：
//   - ctx: 上下文
//   - repoURL: 仓库 URL
//   - token: 认证 token
//
// 返回：
//   - []models.Chunk: 分块列表
//   - error: 处理错误
func ProcessRepository(ctx context.Context, repoURL, token string) ([]models.Chunk, error) {
	return Process(ctx, ProcessOptions{
		RepoURL: repoURL,
		Token:   token,
		Depth:   1,
	}, models.DefaultProcessorConfig())
}

// ProcessLocalPath 处理本地路径的最简便捷函数。
//
// 参数：
//   - ctx: 上下文
//   - path: 本地路径
//
// 返回：
//   - []models.Chunk: 分块列表
//   - error: 处理错误
func ProcessLocalPath(ctx context.Context, path string) ([]models.Chunk, error) {
	return Process(ctx, ProcessOptions{
		LocalPath: path,
	}, models.DefaultProcessorConfig())
}

// GetCacheDir 返回缓存目录路径。
func GetCacheDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "deepwiki", "cache")
	}
	return filepath.Join(homeDir, ".deepwiki", "cache", "repos")
}
