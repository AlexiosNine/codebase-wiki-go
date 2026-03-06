// Package pipeline 实现文档处理管道，包括 Git 克隆、文件读取、文本分割等功能。
package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport/http"
)

// Cloner 定义 Git 克隆器接口。
//
// 用途：抽象 Git 克隆操作，支持测试和扩展。
type Cloner interface {
	Clone(ctx context.Context, url, targetDir string, depth int, token string) (string, error)
	Cleanup(targetDir string) error
}

// GitCloner 实现标准的 Git 克隆器。
type GitCloner struct {
	cacheDir string
}

// NewGitCloner 创建 Git 克隆器实例。
//
// 参数：
//   - cacheDir: 克隆缓存目录
//
// 返回：Git 克隆器实例
func NewGitCloner(cacheDir string) *GitCloner {
	return &GitCloner{cacheDir: cacheDir}
}

// Clone 执行 Git 克隆操作。
//
// 参数：
//   - ctx: 控制上下文，支持取消操作
//   - url: 仓库 URL
//   - targetDir: 目标目录
//   - depth: 浅克隆深度，0 表示完整克隆
//   - token: 认证 token（可选）
//
// 返回：
//   - string: 实际克隆的目录路径
//   - error: 克隆错误
//
// 行为说明：
// 1. 检查缓存目录是否存在，不存在则创建
// 2. 检查是否已克隆，已存在则直接返回
// 3. 使用 go-git 执行克隆操作
// 4. 支持 HTTP token 认证和 SSH 密钥
func (c *GitCloner) Clone(ctx context.Context, url, targetDir string, depth int, token string) (string, error) {
	// 确保缓存目录存在
	if err := os.MkdirAll(c.cacheDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create cache dir: %w", err)
	}

	// 如果 targetDir 未指定，使用 URL 生成目录名
	if targetDir == "" {
		dirName := c.dirNameFromURL(url)
		targetDir = filepath.Join(c.cacheDir, dirName)
	}

	// 检查是否已存在
	if c.isCloned(targetDir) {
		return targetDir, nil
	}

	// 准备克隆选项
	opts := &git.CloneOptions{
		URL:      url,
		Progress: nil, // 可以传入 os.Stdout 用于调试
	}

	// 浅克隆配置
	if depth > 0 {
		opts.Depth = depth
	}

	// 认证配置
	if token != "" {
		opts.Auth = &http.BasicAuth{
			Username: "token",
			Password: token,
		}
	}

	// 执行克隆
	_, err := git.PlainCloneContext(ctx, targetDir, false, opts)
	if err != nil {
		return "", fmt.Errorf("git clone failed: %w", err)
	}

	return targetDir, nil
}

// CloneWithBranch 克隆指定分支。
//
// 参数：
//   - ctx: 上下文
//   - url: 仓库 URL
//   - targetDir: 目标目录
//   - branch: 分支名
//   - depth: 浅克隆深度
//   - token: 认证 token
//
// 返回：
//   - string: 实际克隆的目录路径
//   - error: 克隆错误
func (c *GitCloner) CloneWithBranch(ctx context.Context, url, targetDir, branch string, depth int, token string) (string, error) {
	if err := os.MkdirAll(c.cacheDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create cache dir: %w", err)
	}

	if targetDir == "" {
		dirName := c.dirNameFromURL(url)
		targetDir = filepath.Join(c.cacheDir, dirName)
	}

	opts := &git.CloneOptions{
		URL:           url,
		ReferenceName: plumbing.NewBranchReferenceName(branch),
		SingleBranch:  true,
	}

	if depth > 0 {
		opts.Depth = depth
	}

	if token != "" {
		opts.Auth = &http.BasicAuth{
			Username: "token",
			Password: token,
		}
	}

	_, err := git.PlainCloneContext(ctx, targetDir, false, opts)
	if err != nil {
		return "", fmt.Errorf("git clone with branch failed: %w", err)
	}

	return targetDir, nil
}

// Cleanup 清理克隆的目录。
//
// 参数：
//   - targetDir: 要清理的目录
//
// 返回：
//   - error: 删除错误
func (c *GitCloner) Cleanup(targetDir string) error {
	if targetDir == "" {
		return nil
	}
	return os.RemoveAll(targetDir)
}

// isCloned 检查目录是否已克隆。
func (c *GitCloner) isCloned(targetDir string) bool {
	gitDir := filepath.Join(targetDir, ".git")
	info, err := os.Stat(gitDir)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// dirNameFromURL 从 URL 生成安全的目录名。
func (c *GitCloner) dirNameFromURL(url string) string {
	// 移除协议前缀
	url = strings.TrimPrefix(url, "https://")
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "git@")

	// 替换特殊字符
	url = strings.ReplaceAll(url, "/", "_")
	url = strings.ReplaceAll(url, ":", "_")
	url = strings.ReplaceAll(url, ".", "_")

	return url
}

// RepoInfo 定义仓库信息接口。
type RepoInfo interface {
	CloneURL() string
	Token() string
}

// CloneRepo 克隆仓库的便捷函数。
//
// 参数：
//   - ctx: 上下文
//   - repoInfo: 仓库信息
//   - cacheDir: 缓存目录
//
// 返回：
//   - string: 克隆目录路径
//   - error: 克隆错误
func CloneRepo(ctx context.Context, repoInfo RepoInfo, cacheDir string) (string, error) {
	cloner := NewGitCloner(cacheDir)
	return cloner.Clone(ctx, repoInfo.CloneURL(), "", 1, repoInfo.Token())
}
