// Package models 定义 deepwiki-open-go 应用的核心数据结构。
package models

// Chunk 表示文档分割后的文本块。
//
// 用途：RAG 系统中向量化和检索的基本单位。
//
// 字段说明:
//   - ID: 唯一标识符
//   - Content: 文本内容
//   - Metadata: 元数据（文件路径、仓库信息等）
type Chunk struct {
	ID       string        `json:"id"`
	Content  string        `json:"content"`
	Metadata ChunkMetadata `json:"metadata"`
}

// ChunkMetadata 表示 Chunk 的元数据。
//
// 用途：记录文本块的来源和位置信息，用于引用和追溯。
type ChunkMetadata struct {
	// 来源信息
	RepoURL   string `json:"repoUrl,omitempty"`   // 仓库 URL
	FilePath  string `json:"filePath,omitempty"`  // 文件路径
	FileName  string `json:"fileName,omitempty"`  // 文件名
	Language  string `json:"language,omitempty"`  // 编程语言/文件类型

	// 位置信息
	StartLine int `json:"startLine,omitempty"` // 起始行号
	EndLine   int `json:"endLine,omitempty"`   // 结束行号

	// 分块信息
	ChunkIndex int `json:"chunkIndex,omitempty"` // 在文件中的块索引
	TotalChunks int `json:"totalChunks,omitempty"` // 文件总块数

	// Token 信息
	TokenCount int `json:"tokenCount,omitempty"` // 块中 token 数量
}

// Document 表示从仓库中读取的完整文档。
//
// 用途：文档处理管道的中间产物，包含原始文件内容。
type Document struct {
	// 基本信息
	ID        string `json:"id"`
	FilePath  string `json:"filePath"`  // 相对路径
	FileName  string `json:"fileName"`  // 文件名
	Content   string `json:"content"`   // 文件内容
	Language  string `json:"language"`  // 检测的语言/类型

	// 仓库信息
	RepoURL   string `json:"repoUrl"`   // 来源仓库 URL
	Commit    string `json:"commit"`    // Git commit SHA

	// 文件属性
	Size      int64  `json:"size"`      // 文件大小（字节）
	IsBinary  bool   `json:"isBinary"`  // 是否为二进制文件
	Encoding  string `json:"encoding"`  // 文件编码
}

// ChunkConfig 配置文本分割参数。
//
// 用途：控制文档分块的行为。
type ChunkConfig struct {
	// 分块大小
	ChunkSize int `json:"chunkSize"` // 每个块的最大 token 数，默认 512
	Overlap   int `json:"overlap"`   // 块间重叠 token 数，默认 50

	// 分块策略
	 RespectCodeBlocks bool `json:"respectCodeBlocks"` // 是否保持代码块完整

	// Tokenizer 配置
	Tokenizer string `json:"tokenizer"` // tokenizer 类型，默认 "cl100k_base"
}

// DefaultChunkConfig 返回默认的 ChunkConfig。
//
// 用途：提供合理的默认分块配置。
//
// 返回：默认配置（ChunkSize=512, Overlap=50, RespectCodeBlocks=true）
func DefaultChunkConfig() *ChunkConfig {
	return &ChunkConfig{
		ChunkSize:       512,
		Overlap:         50,
		RespectCodeBlocks: true,
		Tokenizer:       "cl100k_base",
	}
}

// ProcessorConfig 配置文档处理器。
//
// 用途：控制整个文档处理管道的行为。
type ProcessorConfig struct {
	// 克隆配置
	Depth       int    `json:"depth"`        // Git 浅克隆深度，0 表示完整克隆
	CacheDir    string `json:"cacheDir"`     // 克隆缓存目录

	// 过滤配置
	MaxFileSize int64    `json:"maxFileSize"` // 最大文件大小（字节）
	ExcludeDirs []string `json:"excludeDirs"` // 排除的目录
	ExcludePatterns []string `json:"excludePatterns"` // 排除的文件模式

	// 分块配置
	ChunkConfig *ChunkConfig `json:"chunkConfig"`
}

// DefaultProcessorConfig 返回默认的 ProcessorConfig。
//
// 用途：提供合理的默认处理器配置。
//
// 返回：默认配置
func DefaultProcessorConfig() *ProcessorConfig {
	return &ProcessorConfig{
		Depth:       1, // 浅克隆
		CacheDir:    "~/.deepwiki/cache/repos",
		MaxFileSize: 1024 * 1024, // 1MB
		ExcludeDirs: []string{
			"node_modules", ".git", ".svn", ".hg",
			"venv", ".venv", "venv3", "__pycache__",
			".idea", ".vscode", ".vs",
			"dist", "build", "out", "target",
			"vendor", "third_party",
		},
		ExcludePatterns: []string{
			"*.min.js", "*.min.css", "*.map",
			"*.lock", "*.bin", "*.exe", "*.dll", "*.so", "*.dylib",
			"*.png", "*.jpg", "*.jpeg", "*.gif", "*.svg", "*.ico",
			"*.pdf", "*.zip", "*.tar", "*.gz", "*.rar",
			"*.woff", "*.woff2", "*.ttf", "*.eot",
		},
		ChunkConfig: DefaultChunkConfig(),
	}
}
