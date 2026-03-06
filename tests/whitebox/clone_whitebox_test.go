package whitebox

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestClone_PublicRepo 测试公开仓库克隆。
func TestClone_PublicRepo(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-clone-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	// 克隆小型公开仓库
	repoURL := "https://github.com/gin-gonic/examples"
	clonedDir, err := cloner.Clone(ctx, repoURL, "", 1, "")

	require.NoError(t, err)
	assert.NotEmpty(t, clonedDir)
	assert.DirExists(t, clonedDir)

	// 验证 .git 目录存在
	gitDir := filepath.Join(clonedDir, ".git")
	assert.DirExists(t, gitDir)

	// 清理
	err = cloner.Cleanup(clonedDir)
	assert.NoError(t, err)
}

// TestClone_ShallowClone 测试浅克隆。
func TestClone_ShallowClone(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-shallow-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	repoURL := "https://github.com/gin-gonic/examples"
	clonedDir, err := cloner.Clone(ctx, repoURL, "", 1, "")

	require.NoError(t, err)
	assert.NotEmpty(t, clonedDir)

	// 浅克隆应该更快，文件更少
	gitDir := filepath.Join(clonedDir, ".git")
	assert.DirExists(t, gitDir)

	// 清理
	cloner.Cleanup(clonedDir)
}

// TestClone_InvalidURL 测试无效 URL。
func TestClone_InvalidURL(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-invalid-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	invalidURLs := []string{
		"https://github.com/nonexistent/repo-that-does-not-exist-12345",
		"invalid-url",
		"",
	}

	for _, url := range invalidURLs {
		_, err := cloner.Clone(ctx, url, "", 1, "")
		assert.Error(t, err, "Should fail for invalid URL: %s", url)
	}
}

// TestClone_CacheHit 测试缓存命中。
func TestClone_CacheHit(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-cache-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	repoURL := "https://github.com/gin-gonic/examples"

	// 第一次克隆
	clonedDir1, err := cloner.Clone(ctx, repoURL, "", 1, "")
	require.NoError(t, err)
	assert.NotEmpty(t, clonedDir1)

	// 第二次克隆（应该使用缓存）
	clonedDir2, err := cloner.Clone(ctx, repoURL, "", 1, "")
	require.NoError(t, err)
	assert.NotEmpty(t, clonedDir2)

	// 两次应该返回相同的目录
	assert.Equal(t, clonedDir1, clonedDir2)

	// 清理
	cloner.Cleanup(clonedDir1)
}

// TestClone_DifferentBranches 测试不同分支克隆。
func TestClone_DifferentBranches(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-branch-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	repoURL := "https://github.com/gin-gonic/examples"

	// 克隆 main 分支
	clonedDir1, err := cloner.Clone(ctx, repoURL, "main", 1, "")
	require.NoError(t, err)
	assert.NotEmpty(t, clonedDir1)

	// 克隆 master 分支（如果存在）
	clonedDir2, err := cloner.Clone(ctx, repoURL, "master", 1, "")
	// 可能失败（如果没有 master 分支）
	if err == nil {
		assert.NotEmpty(t, clonedDir2)
		cloner.Cleanup(clonedDir2)
	}

	cloner.Cleanup(clonedDir1)
}

// TestClone_ContextCancellation 测试上下文取消。
func TestClone_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-cancel-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	// 立即取消上下文
	cancel()

	repoURL := "https://github.com/gin-gonic/examples"
	_, err := cloner.Clone(ctx, repoURL, "", 1, "")

	// 应该返回上下文取消错误
	assert.Error(t, err)
}

// TestClone_CleanupNonExistent 测试清理不存在的目录。
func TestClone_CleanupNonExistent(t *testing.T) {
	tmpDir := filepath.Join(os.TempDir(), "deepwiki-cleanup-test")
	cloner := pipeline.NewGitCloner(tmpDir)

	// 清理不存在的目录应该不报错
	err := cloner.Cleanup("/nonexistent/path/12345")
	assert.NoError(t, err)
}

// TestClone_MultipleRepos 测试克隆多个仓库。
func TestClone_MultipleRepos(t *testing.T) {
	ctx := context.Background()

	tmpDir := filepath.Join(os.TempDir(), "deepwiki-multi-test")
	defer os.RemoveAll(tmpDir)

	cloner := pipeline.NewGitCloner(tmpDir)

	repos := []string{
		"https://github.com/gin-gonic/examples",
		"https://github.com/gin-gonic/gin",
	}

	clonedDirs := make([]string, 0)

	for _, repoURL := range repos {
		clonedDir, err := cloner.Clone(ctx, repoURL, "", 1, "")
		require.NoError(t, err)
		assert.NotEmpty(t, clonedDir)
		clonedDirs = append(clonedDirs, clonedDir)
	}

	// 验证目录不同
	assert.NotEqual(t, clonedDirs[0], clonedDirs[1])

	// 清理
	for _, dir := range clonedDirs {
		cloner.Cleanup(dir)
	}
}
