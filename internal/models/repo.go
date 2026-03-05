// Package models 定义 deepwiki-open-go 应用的核心数据结构。
package models

// RepoInfo 表示仓库信息。
//
// 用途: 在 API 请求中传递仓库标识，支持远程和本地仓库。
//
// 字段说明:
//   - Owner: 仓库所有者/组织名
//   - Repo: 仓库名称
//   - Type: 仓库类型 (github, gitlab, bitbucket, local)
//   - Token: 私有仓库访问令牌 (可选)
//   - LocalPath: 本地仓库路径 (仅 local 类型)
//   - RepoURL: 完整仓库 URL (可选)
type RepoInfo struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	Type      string `json:"type"` // github, gitlab, bitbucket, local
	Token     string `json:"token,omitempty"`
	LocalPath string `json:"localPath,omitempty"`
	RepoURL   string `json:"repoUrl,omitempty"`
}

// 仓库类型常量定义。
const (
	RepoTypeGitHub    = "github"
	RepoTypeGitLab    = "gitlab"
	RepoTypeBitbucket = "bitbucket"
	RepoTypeLocal     = "local"
)

// IsRemote 判断是否为远程仓库。
//
// 用途: 决定是否需要执行 Git 克隆操作。
//
// 返回:
//   - true: 远程仓库，需要克隆
//   - false: 本地仓库，直接读取
func (r *RepoInfo) IsRemote() bool {
	return r.Type != RepoTypeLocal
}

// CloneURL 返回用于克隆的仓库 URL。
//
// 用途: 获取 Git 克隆命令所需的 URL。
// 优先使用显式设置的 RepoURL，否则根据 Owner/Repo 构建。
//
// 返回: 完整的 Git 克隆 URL
func (r *RepoInfo) CloneURL() string {
	if r.RepoURL != "" {
		return r.RepoURL
	}
	return r.BuildRepoURL()
}

// BuildRepoURL 根据 Owner 和 Repo 名称构建仓库 URL。
//
// 用途: 当 RepoURL 未显式设置时，根据仓库类型构建标准 URL。
//
// 返回: 构建的仓库 URL，未知类型返回空字符串
func (r *RepoInfo) BuildRepoURL() string {
	switch r.Type {
	case RepoTypeGitHub:
		return "https://github.com/" + r.Owner + "/" + r.Repo
	case RepoTypeGitLab:
		return "https://gitlab.com/" + r.Owner + "/" + r.Repo
	case RepoTypeBitbucket:
		return "https://bitbucket.org/" + r.Owner + "/" + r.Repo
	default:
		return ""
	}
}