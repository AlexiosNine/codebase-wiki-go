// Package models 定义 deepwiki-open-go 应用的核心数据结构。
//
// 该包包含 Wiki 文档、聊天消息、仓库信息和配置相关的数据模型。
// 所有模型都支持 JSON 序列化，用于 API 请求/响应和缓存存储。
//
// 典型用法:
//
//	page := models.WikiPage{
//	    ID:      "intro",
//	    Title:   "Introduction",
//	    Content: "# Welcome to DeepWiki",
//	}
package models

// WikiPage 表示 Wiki 中的单个页面。
//
// 用途: 存储生成的 Wiki 页面内容，用于 API 响应和缓存。
//
// 字段说明:
//   - ID: 页面唯一标识符，用于 URL 路由和内部引用
//   - Title: 页面标题，显示在导航和页面顶部
//   - Content: Markdown 格式的页面内容
//   - FilePaths: 关联的源代码文件路径列表
//   - Importance: 页面重要性级别 (high, medium, low)
//   - RelatedPages: 相关页面 ID 列表，用于交叉引用
type WikiPage struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	FilePaths    []string `json:"filePaths"`
	Importance   string   `json:"importance"` // high, medium, low
	RelatedPages []string `json:"relatedPages,omitempty"`
}

// WikiSection 表示 Wiki 中的章节结构。
//
// 用途: 组织 Wiki 页面的层级结构，支持多级嵌套。
//
// 字段说明:
//   - ID: 章节唯一标识符
//   - Title: 章节标题
//   - Pages: 该章节包含的页面 ID 列表
//   - Subsections: 子章节 ID 列表，支持多级嵌套
type WikiSection struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Pages       []string `json:"pages"`
	Subsections []string `json:"subsections,omitempty"`
}

// WikiStructure 表示 Wiki 的整体结构。
//
// 用途: 定义 Wiki 的完整文档结构，包含所有页面和章节组织。
// 作为 Wiki 生成的顶层输出结构。
//
// 字段说明:
//   - ID: Wiki 结构唯一标识符
//   - Title: Wiki 标题
//   - Description: Wiki 描述
//   - Pages: 所有页面列表
//   - Sections: 顶层章节列表
//   - RootSections: 根章节 ID 列表，定义导航入口
type WikiStructure struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	Pages        []WikiPage    `json:"pages"`
	Sections     []WikiSection `json:"sections,omitempty"`
	RootSections []string      `json:"rootSections,omitempty"`
}

// WikiCacheData 表示缓存的 Wiki 数据。
//
// 用途: 持久化已生成的 Wiki，支持后续快速加载和导出。
// 存储路径: ~/.adalflow/wikicache/deepwiki_cache_{type}_{owner}_{repo}_{lang}.json
//
// 字段说明:
//   - WikiStructure: Wiki 结构定义
//   - GeneratedPages: 已生成的页面映射，key 为页面 ID
//   - RepoURL: 仓库 URL (兼容旧版本缓存)
//   - Repo: 仓库详细信息
//   - Provider: 生成时使用的 LLM 提供商
//   - Model: 生成时使用的模型名称
type WikiCacheData struct {
	WikiStructure  WikiStructure       `json:"wiki_structure"`
	GeneratedPages map[string]WikiPage `json:"generated_pages"`
	RepoURL        string              `json:"repo_url,omitempty"`
	Repo           *RepoInfo           `json:"repo,omitempty"`
	Provider       string              `json:"provider,omitempty"`
	Model          string              `json:"model,omitempty"`
}

// WikiCacheRequest 表示存储 Wiki 缓存的请求。
//
// 用途: 接收前端提交的 Wiki 数据，用于服务端缓存。
//
// 参数说明:
//   - Repo: 仓库信息
//   - Language: Wiki 语言代码 (en, zh, ja 等)
//   - WikiStructure: Wiki 结构定义
//   - GeneratedPages: 已生成的页面
//   - Provider: LLM 提供商标识
//   - Model: 模型名称
type WikiCacheRequest struct {
	Repo           RepoInfo            `json:"repo"`
	Language       string              `json:"language"`
	WikiStructure  WikiStructure       `json:"wiki_structure"`
	GeneratedPages map[string]WikiPage `json:"generated_pages"`
	Provider       string              `json:"provider"`
	Model          string              `json:"model"`
}

// WikiExportRequest 表示导出 Wiki 的请求。
//
// 用途: 将 Wiki 内容导出为 Markdown 或 JSON 格式文件。
//
// 参数说明:
//   - RepoURL: 仓库 URL，用于生成文件名
//   - Pages: 要导出的页面列表
//   - Format: 导出格式 (markdown 或 json)
type WikiExportRequest struct {
	RepoURL string     `json:"repo_url"`
	Pages   []WikiPage `json:"pages"`
	Format  string     `json:"format"` // markdown 或 json
}

// ProcessedProjectEntry 表示已处理项目的缓存条目。
//
// 用途: 在项目列表 API 中返回已处理的仓库信息。
// 用于展示历史记录和快速访问已生成的 Wiki。
//
// 字段说明:
//   - ID: 缓存文件名
//   - Owner: 仓库所有者
//   - Repo: 仓库名称
//   - Name: 显示名称 (owner/repo 格式)
//   - RepoType: 仓库类型 (github, gitlab, bitbucket)
//   - SubmittedAt: 处理时间戳 (毫秒)
//   - Language: Wiki 语言
type ProcessedProjectEntry struct {
	ID          string `json:"id"`
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	Name        string `json:"name"`
	RepoType    string `json:"repo_type"`
	SubmittedAt int64  `json:"submittedAt"` // Unix 时间戳 (毫秒)
	Language    string `json:"language"`
}

// LocalRepoStructure 表示本地仓库的文件结构。
//
// 用途: 返回本地仓库的文件树和 README 内容，用于前端展示。
//
// 字段说明:
//   - FileTree: 文件树字符串，每行一个文件路径
//   - Readme: README.md 文件内容
type LocalRepoStructure struct {
	FileTree string `json:"file_tree"`
	Readme   string `json:"readme"`
}