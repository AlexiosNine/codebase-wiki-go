package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestDirNameFromURL 测试从 URL 生成目录名。
func TestDirNameFromURL(t *testing.T) {
	cloner := NewGitCloner("/tmp/cache")

	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{"GitHub HTTPS", "https://github.com/owner/repo", "github_com_owner_repo"},
		{"GitLab HTTPS", "https://gitlab.com/owner/repo", "gitlab_com_owner_repo"},
		{"Bitbucket HTTPS", "https://bitbucket.org/owner/repo", "bitbucket_org_owner_repo"},
		{"Git SSH", "git@github.com:owner/repo.git", "github_com_owner_repo_git"},
		{"带点的 URL", "https://github.com/owner/my.repo", "github_com_owner_my_repo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cloner.dirNameFromURL(tt.url)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestIsCloned 测试检查是否已克隆。
func TestIsCloned(t *testing.T) {
	cloner := NewGitCloner(t.TempDir())

	// 测试不存在的目录
	assert.False(t, cloner.isCloned("/nonexistent/path"), "不存在的目录应该返回 false")

	// 测试存在但没有.git 的目录
	tempDir := t.TempDir()
	assert.False(t, cloner.isCloned(tempDir), "没有.git 的目录应该返回 false")

	// 测试已克隆的目录（创建.mock.git 目录）
	gitDir := filepath.Join(tempDir, ".git")
	err := os.Mkdir(gitDir, 0755)
	assert.NoError(t, err)
	assert.True(t, cloner.isCloned(tempDir), "有.git 目录的应该返回 true")
}

// TestGitClonerClone 测试克隆功能（集成测试）。
func TestGitClonerClone(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	cacheDir := t.TempDir()
	cloner := NewGitCloner(cacheDir)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 测试克隆公开仓库
	targetDir, err := cloner.Clone(ctx, "https://github.com/golang/example.git", "", 1, "")
	assert.NoError(t, err)
	assert.NotEmpty(t, targetDir)

	// 验证目录存在
	_, err = os.Stat(targetDir)
	assert.NoError(t, err)

	// 验证.git 目录存在
	gitDir := filepath.Join(targetDir, ".git")
	_, err = os.Stat(gitDir)
	assert.NoError(t, err)

	// 测试重复克隆（应该直接返回）
	targetDir2, err := cloner.Clone(ctx, "https://github.com/golang/example.git", "", 1, "")
	assert.NoError(t, err)
	assert.Equal(t, targetDir, targetDir2)
}

// TestGitClonerCloneWithBranch 测试克隆指定分支（集成测试）。
func TestGitClonerCloneWithBranch(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	cacheDir := t.TempDir()
	cloner := NewGitCloner(cacheDir)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 测试克隆主分支
	targetDir, err := cloner.CloneWithBranch(ctx, "https://github.com/golang/example.git", "", "master", 1, "")
	assert.NoError(t, err)
	assert.NotEmpty(t, targetDir)

	// 验证目录存在
	_, err = os.Stat(targetDir)
	assert.NoError(t, err)
}

// TestGitClonerCleanup 测试清理功能。
func TestGitClonerCleanup(t *testing.T) {
	cacheDir := t.TempDir()
	cloner := NewGitCloner(cacheDir)

	// 创建测试目录
	testDir := filepath.Join(cacheDir, "test_dir")
	err := os.MkdirAll(testDir, 0755)
	assert.NoError(t, err)

	// 验证目录存在
	_, err = os.Stat(testDir)
	assert.NoError(t, err)

	// 清理
	err = cloner.Cleanup(testDir)
	assert.NoError(t, err)

	// 验证目录已删除
	_, err = os.Stat(testDir)
	assert.True(t, os.IsNotExist(err))
}

// TestCloneRepo 测试便捷克隆函数（集成测试）。
func TestCloneRepo(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	cacheDir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 创建 mock repo info
	repoInfo := &mockRepoInfo{
		cloneURL: "https://github.com/golang/example.git",
		token:    "",
	}

	targetDir, err := CloneRepo(ctx, repoInfo, cacheDir)
	assert.NoError(t, err)
	assert.NotEmpty(t, targetDir)

	// 验证目录存在
	_, err = os.Stat(targetDir)
	assert.NoError(t, err)
}

// mockRepoInfo 用于测试的 mock RepoInfo 实现。
type mockRepoInfo struct {
	cloneURL string
	token    string
}

func (m *mockRepoInfo) CloneURL() string {
	return m.cloneURL
}

func (m *mockRepoInfo) Token() string {
	return m.token
}
