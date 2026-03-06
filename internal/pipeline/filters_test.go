package pipeline

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// TestDirExclusionFilter 测试目录排除过滤器。
func TestDirExclusionFilter(t *testing.T) {
	filter := NewDirExclusionFilter([]string{"node_modules", ".git", "vendor"})

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{"正常文件", "src/main.go", true},
		{"node_modules 中的文件", "node_modules/package/index.js", false},
		{"深层 node_modules", "frontend/node_modules/lib/util.js", false},
		{".git 中的文件", ".git/config", false},
		{"vendor 中的文件", "vendor/github.com/pkg/errors.go", false},
		{"包含排除词但不是目录", "src/node_utils.go", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filter.ShouldInclude(tt.path, 100, false)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestPatternExclusionFilter 测试文件模式排除过滤器。
func TestPatternExclusionFilter(t *testing.T) {
	filter := NewPatternExclusionFilter([]string{"*.min.js", "*.map", "*.lock"})

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{"正常 JS 文件", "src/app.js", true},
		{"压缩 JS 文件", "lib/jquery.min.js", false},
		{"Source map", "bundle.js.map", false},
		{"Lock 文件", "package-lock.lock", false},
		{"正常 CSS", "styles/main.css", true},
		{"压缩 CSS", "styles/bootstrap.min.css", true}, // 不在模式列表中
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filter.ShouldInclude(tt.path, 100, false)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestSizeFilter 测试文件大小过滤器。
func TestSizeFilter(t *testing.T) {
	filter := NewSizeFilter(1024 * 1024) // 1MB

	tests := []struct {
		name     string
		size     int64
		expected bool
	}{
		{"小文件", 1024, true},                     // 1KB
		{"中等文件", 512 * 1024, true},            // 512KB
		{"边界值", 1024 * 1024, true},             // 正好 1MB
		{"超大文件", 2 * 1024 * 1024, false},      // 2MB
		{"极大文件", 100 * 1024 * 1024, false},    // 100MB
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filter.ShouldInclude("test.txt", tt.size, false)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestBinaryFilter 测试二进制文件过滤器。
func TestBinaryFilter(t *testing.T) {
	// 测试排除二进制文件
	excludeFilter := NewBinaryFilter(true)

	assert.Equal(t, true, excludeFilter.ShouldInclude("src/main.go", 100, false), "应该包含文本文件")
	assert.Equal(t, false, excludeFilter.ShouldInclude("image.png", 100, true), "应该排除二进制文件")

	// 测试包含二进制文件
	includeFilter := NewBinaryFilter(false)

	assert.Equal(t, true, includeFilter.ShouldInclude("src/main.go", 100, false), "应该包含文本文件")
	assert.Equal(t, true, includeFilter.ShouldInclude("image.png", 100, true), "应该包含二进制文件")
}

// TestCompositeFilter 测试组合过滤器。
func TestCompositeFilter(t *testing.T) {
	filters := []Filter{
		NewDirExclusionFilter([]string{"node_modules", ".git"}),
		NewPatternExclusionFilter([]string{"*.min.js"}),
		NewSizeFilter(1024 * 1024),
		NewBinaryFilter(true),
	}

	composite := NewCompositeFilter(filters)

	tests := []struct {
		name     string
		path     string
		size     int64
		isBinary bool
		expected bool
	}{
		{"正常文件", "src/main.go", 1024, false, true},
		{"node_modules 中的文件", "node_modules/lib.js", 1024, false, false},
		{"压缩文件", "lib/jquery.min.js", 1024, false, false},
		{"超大文件", "src/large.txt", 2*1024*1024, false, false},
		{"二进制文件", "image.png", 1024, true, false},
		{"所有条件都满足", "src/utils.go", 512*1024, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := composite.ShouldInclude(tt.path, tt.size, tt.isBinary)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestNewFilterFromConfig 测试从配置创建过滤器。
func TestNewFilterFromConfig(t *testing.T) {
	config := &models.ProcessorConfig{
		ExcludeDirs:     []string{"node_modules", ".git"},
		ExcludePatterns: []string{"*.min.js", "*.map"},
		MaxFileSize:     512 * 1024,
	}

	filter := NewFilterFromConfig(config)

	// 测试默认配置的所有过滤器都被应用
	assert.False(t, filter.ShouldInclude("node_modules/lib.js", 100, false), "应该排除 node_modules")
	assert.False(t, filter.ShouldInclude("bundle.min.js", 100, false), "应该排除*.min.js")
	assert.False(t, filter.ShouldInclude("large.txt", 1024*1024, false), "应该排除大文件")
	assert.False(t, filter.ShouldInclude("image.png", 100, true), "应该排除二进制文件")
	assert.True(t, filter.ShouldInclude("src/main.go", 1024, false), "应该包含正常文件")
}

// TestCompositeFilterEmpty 测试空过滤器列表。
func TestCompositeFilterEmpty(t *testing.T) {
	composite := NewCompositeFilter([]Filter{})

	// 空组合应该包含所有文件
	assert.True(t, composite.ShouldInclude("any/file.txt", 999999, true), "空过滤器应该包含所有文件")
}
