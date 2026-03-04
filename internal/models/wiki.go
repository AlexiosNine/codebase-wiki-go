// Package models defines all core data structures for the application.
package models

// WikiPage represents a single wiki page.
type WikiPage struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	FilePaths    []string `json:"filePaths"`
	Importance   string   `json:"importance"` // high, medium, low
	RelatedPages []string `json:"relatedPages,omitempty"`
}

// WikiSection represents a section in the wiki structure.
type WikiSection struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Pages       []string `json:"pages"`
	Subsections []string `json:"subsections,omitempty"`
}

// WikiStructure represents the overall wiki structure.
type WikiStructure struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	Pages        []WikiPage    `json:"pages"`
	Sections     []WikiSection `json:"sections,omitempty"`
	RootSections []string      `json:"rootSections,omitempty"`
}

// WikiCacheData represents cached wiki data.
type WikiCacheData struct {
	WikiStructure  WikiStructure       `json:"wiki_structure"`
	GeneratedPages map[string]WikiPage `json:"generated_pages"`
	RepoURL        string              `json:"repo_url,omitempty"`
	Repo           *RepoInfo           `json:"repo,omitempty"`
	Provider       string              `json:"provider,omitempty"`
	Model          string              `json:"model,omitempty"`
}

// WikiCacheRequest represents a request to cache wiki data.
type WikiCacheRequest struct {
	Repo           RepoInfo            `json:"repo"`
	Language       string              `json:"language"`
	WikiStructure  WikiStructure       `json:"wiki_structure"`
	GeneratedPages map[string]WikiPage `json:"generated_pages"`
	Provider       string              `json:"provider"`
	Model          string              `json:"model"`
}

// WikiExportRequest represents a request to export wiki content.
type WikiExportRequest struct {
	RepoURL string     `json:"repo_url"`
	Pages   []WikiPage `json:"pages"`
	Format  string     `json:"format"` // markdown or json
}

// ProcessedProjectEntry represents a processed project in the cache.
type ProcessedProjectEntry struct {
	ID           string `json:"id"`
	Owner        string `json:"owner"`
	Repo         string `json:"repo"`
	Name         string `json:"name"`
	RepoType     string `json:"repo_type"`
	SubmittedAt  int64  `json:"submittedAt"` // Unix timestamp in milliseconds
	Language     string `json:"language"`
}

// LocalRepoStructure represents the structure of a local repository.
type LocalRepoStructure struct {
	FileTree string `json:"file_tree"`
	Readme   string `json:"readme"`
}