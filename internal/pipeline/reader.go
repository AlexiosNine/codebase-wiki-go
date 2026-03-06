// Package pipeline 实现文档处理管道，包括 Git 克隆、文件读取、文本分割等功能。
package pipeline

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Reader 定义文件读取器接口。
//
// 用途：抽象文件读取操作，支持测试和扩展。
type Reader interface {
	ReadFile(path string) (*models.Document, error)
	ReadDir(path string, filter Filter) ([]*models.Document, error)
}

// FileReader 实现标准的文件读取器。
type FileReader struct {
	filter Filter
}

// NewFileReader 创建文件读取器实例。
//
// 参数：
//   - filter: 文件过滤器
//
// 返回：文件读取器实例
func NewFileReader(filter Filter) *FileReader {
	return &FileReader{filter: filter}
}

// ReadFile 读取单个文件。
//
// 参数：
//   - path: 文件路径
//
// 返回：
//   - *models.Document: 文档对象
//   - error: 读取错误
func (r *FileReader) ReadFile(path string) (*models.Document, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	// 检查是否是目录
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory: %s", path)
	}

	// 检查文件大小
	if !r.filter.ShouldInclude(path, info.Size(), false) {
		return nil, fmt.Errorf("file filtered out: %s", path)
	}

	// 检测是否为二进制文件
	isBinary, err := detectBinary(path)
	if err != nil {
		return nil, fmt.Errorf("failed to detect binary: %w", err)
	}

	// 如果是二进制文件，跳过
	if isBinary {
		return nil, fmt.Errorf("file is binary: %s", path)
	}

	// 读取文件内容
	content, err := readFileContent(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read content: %w", err)
	}

	// 检测语言/类型
	language := detectLanguage(path)

	// 检测编码（简化版本，默认 UTF-8）
	encoding := "utf-8"

	return &models.Document{
		ID:       generateDocID(path),
		FilePath: path,
		FileName: filepath.Base(path),
		Content:  content,
		Language: language,
		Size:     info.Size(),
		IsBinary: isBinary,
		Encoding: encoding,
	}, nil
}

// ReadDir 递归读取目录下所有文件。
//
// 参数：
//   - path: 目录路径
//   - filter: 文件过滤器（可选，为空则使用默认过滤器）
//
// 返回：
//   - []*models.Document: 文档列表
//   - error: 读取错误
func (r *FileReader) ReadDir(path string, filter Filter) ([]*models.Document, error) {
	var docs []*models.Document

	// 使用传入的过滤器或默认过滤器
	if filter == nil {
		filter = r.filter
	}

	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 获取相对路径
		relPath, err := filepath.Rel(path, filePath)
		if err != nil {
			return err
		}

		// 应用过滤器
		if !filter.ShouldInclude(relPath, info.Size(), false) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// 读取文件
		doc, err := r.ReadFile(filePath)
		if err != nil {
			// 跳过无法读取的文件
			return nil
		}

		// 设置相对路径
		doc.FilePath = relPath

		docs = append(docs, doc)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return docs, nil
}

// detectBinary 检测文件是否为二进制文件。
//
// 参数：
//   - path: 文件路径
//
// 返回：
//   - bool: 是否为二进制文件
//   - error: 检测错误
func detectBinary(path string) (bool, error) {
	// 打开文件读取前 512 字节
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return false, err
	}

	// 检查是否包含空字节（二进制文件的特征）
	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return true, nil
		}
	}

	// 检查文件扩展名
	ext := strings.ToLower(filepath.Ext(path))
	binaryExts := map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
		".bmp": true, ".ico": true, ".svg": true, ".webp": true,
		".pdf": true, ".zip": true, ".tar": true, ".gz": true,
		".rar": true, ".exe": true, ".dll": true, ".so": true,
		".dylib": true, ".bin": true, ".woff": true, ".woff2": true,
		".ttf": true, ".eot": true,
	}

	if binaryExts[ext] {
		return true, nil
	}

	return false, nil
}

// detectLanguage 根据文件扩展名检测编程语言。
//
// 参数：
//   - path: 文件路径
//
// 返回：检测到的语言名称
func detectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	languageMap := map[string]string{
		".go":    "go",
		".py":    "python",
		".js":    "javascript",
		".ts":    "typescript",
		".jsx":   "javascript",
		".tsx":   "typescript",
		".java":  "java",
		".c":     "c",
		".cpp":   "cpp",
		".h":     "c",
		".hpp":   "cpp",
		".rs":    "rust",
		".rb":    "ruby",
		".php":   "php",
		".swift": "swift",
		".kt":    "kotlin",
		".scala": "scala",
		".cs":    "csharp",
		".fs":    "fsharp",
		".vb":    "vb",
		".sh":    "shell",
		".bash":  "shell",
		".zsh":   "shell",
		".fish":  "shell",
		".ps1":   "powershell",
		".md":    "markdown",
		".txt":   "text",
		".json":  "json",
		".yaml":  "yaml",
		".yml":   "yaml",
		".toml":  "toml",
		".xml":   "xml",
		".html":  "html",
		".css":   "css",
		".scss":  "scss",
		".sass":  "sass",
		".less":  "less",
		".sql":   "sql",
		".graphql": "graphql",
		".vue":   "vue",
		".svelte": "svelte",
		".r":     "r",
		".R":     "r",
		".jl":    "julia",
		".lua":   "lua",
		".ex":    "elixir",
		".exs":   "elixir",
		".erl":   "erlang",
		".hs":    "haskell",
		".clj":   "clojure",
		".lisp":  "lisp",
		".ml":    "ocaml",
		".fsx":   "fsharp",
	}

	if lang, ok := languageMap[ext]; ok {
		return lang
	}

	return "unknown"
}

// readFileContent 读取文件内容，支持大文件。
//
// 参数：
//   - path: 文件路径
//
// 返回：
//   - string: 文件内容
//   - error: 读取错误
func readFileContent(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// 使用 bufio.Reader 高效读取
	reader := bufio.NewReader(f)
	content, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// generateDocID 生成文档唯一标识符。
func generateDocID(path string) string {
	// 简化实现：使用文件路径作为 ID
	// 生产环境可以使用 hash 函数
	return path
}

// ReadFilesFromDir 从目录读取所有文件的便捷函数。
//
// 参数：
//   - path: 目录路径
//   - config: 处理器配置
//
// 返回：
//   - []*models.Document: 文档列表
//   - error: 读取错误
func ReadFilesFromDir(path string, config *models.ProcessorConfig) ([]*models.Document, error) {
	filter := NewFilterFromConfig(config)
	reader := NewFileReader(filter)
	return reader.ReadDir(path, filter)
}
