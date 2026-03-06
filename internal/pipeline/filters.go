// Package pipeline 实现文档处理管道，包括 Git 克隆、文件读取、文本分割等功能。
package pipeline

import (
	"path/filepath"
	"strings"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// Filter 定义文件过滤器接口。
//
// 用途：判断文件是否应该被处理。
type Filter interface {
	ShouldInclude(path string, size int64, isBinary bool) bool
}

// CompositeFilter 组合多个过滤器。
//
// 用途：将所有过滤器组合成一个，只有所有过滤器都通过时才包含文件。
type CompositeFilter struct {
	filters []Filter
}

// NewCompositeFilter 创建组合过滤器。
//
// 参数：
//   - filters: 过滤器列表
//
// 返回：组合后的过滤器
func NewCompositeFilter(filters []Filter) *CompositeFilter {
	return &CompositeFilter{filters: filters}
}

// ShouldInclude 检查是否应该包含文件。
//
// 参数：
//   - path: 文件路径
//   - size: 文件大小
//   - isBinary: 是否为二进制文件
//
// 返回：
//   - true: 所有过滤器都通过，应该包含
//   - false: 任一过滤器拒绝，排除
func (f *CompositeFilter) ShouldInclude(path string, size int64, isBinary bool) bool {
	for _, filter := range f.filters {
		if !filter.ShouldInclude(path, size, isBinary) {
			return false
		}
	}
	return true
}

// DirExclusionFilter 排除特定目录的过滤器。
type DirExclusionFilter struct {
	excludedDirs []string
}

// NewDirExclusionFilter 创建目录排除过滤器。
//
// 参数：
//   - excludedDirs: 要排除的目录列表
//
// 返回：目录排除过滤器
func NewDirExclusionFilter(excludedDirs []string) *DirExclusionFilter {
	return &DirExclusionFilter{excludedDirs: excludedDirs}
}

// ShouldInclude 检查文件是否不在排除目录中。
func (f *DirExclusionFilter) ShouldInclude(path string, size int64, isBinary bool) bool {
	// 检查路径的任何部分是否是排除的目录
	parts := strings.Split(path, string(filepath.Separator))
	for _, part := range parts {
		for _, excluded := range f.excludedDirs {
			if part == excluded {
				return false
			}
		}
	}
	return true
}

// PatternExclusionFilter 排除特定文件模式的过滤器。
type PatternExclusionFilter struct {
	patterns []string
}

// NewPatternExclusionFilter 创建文件模式排除过滤器。
//
// 参数：
//   - patterns: 要排除的文件模式列表（支持通配符）
//
// 返回：文件模式排除过滤器
func NewPatternExclusionFilter(patterns []string) *PatternExclusionFilter {
	return &PatternExclusionFilter{patterns: patterns}
}

// ShouldInclude 检查文件是否不匹配任何排除模式。
func (f *PatternExclusionFilter) ShouldInclude(path string, size int64, isBinary bool) bool {
	baseName := filepath.Base(path)

	for _, pattern := range f.patterns {
		matched, err := filepath.Match(pattern, baseName)
		if err == nil && matched {
			return false
		}
	}
	return true
}

// SizeFilter 限制文件大小的过滤器。
type SizeFilter struct {
	maxSize int64
}

// NewSizeFilter 创建大小限制过滤器。
//
// 参数：
//   - maxSize: 最大文件大小（字节）
//
// 返回：大小限制过滤器
func NewSizeFilter(maxSize int64) *SizeFilter {
	return &SizeFilter{maxSize: maxSize}
}

// ShouldInclude 检查文件是否在大小限制内。
func (f *SizeFilter) ShouldInclude(path string, size int64, isBinary bool) bool {
	return size <= f.maxSize
}

// BinaryFilter 过滤二进制文件的过滤器。
type BinaryFilter struct {
	excludeBinary bool
}

// NewBinaryFilter 创建二进制文件过滤器。
//
// 参数：
//   - excludeBinary: 是否排除二进制文件
//
// 返回：二进制文件过滤器
func NewBinaryFilter(excludeBinary bool) *BinaryFilter {
	return &BinaryFilter{excludeBinary: excludeBinary}
}

// ShouldInclude 根据配置决定是否包含二进制文件。
func (f *BinaryFilter) ShouldInclude(path string, size int64, isBinary bool) bool {
	if f.excludeBinary && isBinary {
		return false
	}
	return true
}

// NewFilterFromConfig 从配置创建默认过滤器组合。
//
// 参数：
//   - config: 处理器配置
//
// 返回：组合过滤器
func NewFilterFromConfig(config *models.ProcessorConfig) *CompositeFilter {
	filters := []Filter{
		NewDirExclusionFilter(config.ExcludeDirs),
		NewPatternExclusionFilter(config.ExcludePatterns),
		NewSizeFilter(config.MaxFileSize),
		NewBinaryFilter(true), // 默认排除二进制文件
	}
	return NewCompositeFilter(filters)
}
