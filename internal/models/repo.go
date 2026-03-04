package models

// RepoInfo represents repository information.
type RepoInfo struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Type     string `json:"type"` // github, gitlab, bitbucket, local
	Token    string `json:"token,omitempty"`
	LocalPath string `json:"localPath,omitempty"`
	RepoURL   string `json:"repoUrl,omitempty"`
}

// RepoType constants.
const (
	RepoTypeGitHub    = "github"
	RepoTypeGitLab    = "gitlab"
	RepoTypeBitbucket = "bitbucket"
	RepoTypeLocal     = "local"
)

// IsRemote returns true if the repository is a remote repository.
func (r *RepoInfo) IsRemote() bool {
	return r.Type != RepoTypeLocal
}

// CloneURL returns the URL for cloning the repository.
func (r *RepoInfo) CloneURL() string {
	if r.RepoURL != "" {
		return r.RepoURL
	}
	return r.BuildRepoURL()
}

// BuildRepoURL constructs the repository URL from owner and repo name.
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