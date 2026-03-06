# Phase 7: Wiki Generation 实现计划

**日期**: 2026-03-06
**状态**: 🚀 启动中
**预计时间**: 3-5 天
**依赖**: Phase 1-6 完成 ✅

---

## 目标

实现自动 Wiki 生成功能，基于 RAG 引擎生成结构化的项目文档。

**核心原则**: 最小化实现，只实现必要功能。

---

## 架构设计

### 数据流

```
Repository → RAG Index → Wiki Structure Generation → Wiki Content Generation → Cache
```

### 核心组件

1. **Wiki Generator** (`internal/wiki/generator.go`)
   - 生成 Wiki 结构（目录树）
   - 生成 Wiki 内容（基于 RAG）

2. **Wiki Cache** (`internal/wiki/cache.go`)
   - 缓存生成的 Wiki
   - 存储路径: `~/.adalflow/wikicache/`

3. **Wiki API** (`internal/api/handler/wiki.go`)
   - POST /wiki/generate - 生成 Wiki
   - GET /wiki/cache - 获取缓存列表
   - GET /wiki/cache/:id - 获取特定 Wiki
   - DELETE /wiki/cache/:id - 删除缓存

---

## 任务分解

### Task 1: Wiki 数据结构 (30 分钟)

**文件**: `internal/models/wiki.go`

**内容**:
```go
// WikiNode Wiki 节点（章节）
type WikiNode struct {
    ID       string      `json:"id"`
    Title    string      `json:"title"`
    Content  string      `json:"content"`
    Children []WikiNode  `json:"children,omitempty"`
    Level    int         `json:"level"`
}

// WikiStructure Wiki 结构
type WikiStructure struct {
    RepoURL   string     `json:"repo_url"`
    RepoName  string     `json:"repo_name"`
    Root      WikiNode   `json:"root"`
    CreatedAt time.Time  `json:"created_at"`
}

// WikiGenerateRequest 生成请求
type WikiGenerateRequest struct {
    RepoURL string `json:"repo_url" binding:"required"`
    Token   string `json:"token,omitempty"`
    Stream  bool   `json:"stream,omitempty"`
}

// WikiCacheEntry 缓存条目
type WikiCacheEntry struct {
    ID        string    `json:"id"`
    RepoURL   string    `json:"repo_url"`
    RepoName  string    `json:"repo_name"`
    CreatedAt time.Time `json:"created_at"`
    Size      int64     `json:"size"`
}
```

---

### Task 2: Wiki Generator 核心逻辑 (2 小时)

**文件**: `internal/wiki/generator.go`

**接口定义**:
```go
type Generator interface {
    // Generate 生成完整 Wiki
    Generate(ctx context.Context, req *models.WikiGenerateRequest) (*models.WikiStructure, error)

    // GenerateStream 流式生成 Wiki
    GenerateStream(ctx context.Context, req *models.WikiGenerateRequest) (<-chan WikiChunk, error)
}

type WikiChunk struct {
    NodeID  string `json:"node_id"`
    Title   string `json:"title,omitempty"`
    Content string `json:"content,omitempty"`
    Done    bool   `json:"done"`
    Error   string `json:"error,omitempty"`
}
```

**实现步骤**:
1. 使用 RAG Engine 索引仓库
2. 生成 Wiki 结构（基于文件树）
3. 为每个节点生成内容（RAG Query）

**最小化实现**:
- 只生成 2 层结构（根 + 子节点）
- 每个节点内容限制 500 tokens
- 不支持自定义模板（使用固定 prompt）

---

### Task 3: Wiki Cache 系统 (1 小时)

**文件**: `internal/wiki/cache.go`

**功能**:
```go
type Cache interface {
    // Save 保存 Wiki
    Save(wiki *models.WikiStructure) (string, error)

    // Get 获取 Wiki
    Get(id string) (*models.WikiStructure, error)

    // List 列出所有缓存
    List() ([]models.WikiCacheEntry, error)

    // Delete 删除缓存
    Delete(id string) error
}
```

**存储格式**: JSON 文件
**路径**: `~/.adalflow/wikicache/{repo_name}_{timestamp}.json`

---

### Task 4: Wiki API Handler (1 小时)

**文件**: `internal/api/handler/wiki.go`

**端点**:
1. `POST /wiki/generate` - 生成 Wiki（非流式）
2. `POST /wiki/generate/stream` - 生成 Wiki（流式 SSE）
3. `GET /wiki/cache` - 列出缓存
4. `GET /wiki/cache/:id` - 获取缓存
5. `DELETE /wiki/cache/:id` - 删除缓存

**最小化实现**:
- 不支持增量更新
- 不支持自定义语言
- 不支持导出格式（只有 JSON）

---

### Task 5: 路由注册 (15 分钟)

**文件**: `internal/api/router.go`

添加路由:
```go
wiki := v1.Group("/wiki")
{
    wiki.POST("/generate", handler.WikiGenerateHandler)
    wiki.POST("/generate/stream", handler.WikiGenerateStreamHandler)
    wiki.GET("/cache", handler.WikiCacheListHandler)
    wiki.GET("/cache/:id", handler.WikiCacheGetHandler)
    wiki.DELETE("/cache/:id", handler.WikiCacheDeleteHandler)
}
```

---

### Task 6: 配置文件 (15 分钟)

**文件**: `configs/wiki.yaml`

```yaml
wiki:
  cache_dir: "~/.adalflow/wikicache"
  max_cache_size: 100  # 最多缓存 100 个 Wiki

  generation:
    max_depth: 2  # 最大层级
    max_nodes: 20  # 最大节点数
    content_max_tokens: 500  # 每节点最大 tokens

  prompts:
    structure: "Based on the repository structure, generate a wiki outline with titles only."
    content: "Generate documentation for: {{title}}. Keep it concise (max 500 tokens)."
```

---

### Task 7: 单元测试 (1.5 小时)

**文件**:
- `internal/wiki/generator_test.go`
- `internal/wiki/cache_test.go`

**测试覆盖**:
- Wiki 结构生成
- 内容生成（Mock RAG）
- 缓存 CRUD
- 错误处理

---

## 实现顺序

```
Day 1 (3-4 小时):
├── Task 1: 数据结构 (30min)
├── Task 2: Generator 核心 (2h)
└── Task 3: Cache 系统 (1h)

Day 2 (2-3 小时):
├── Task 4: API Handler (1h)
├── Task 5: 路由注册 (15min)
├── Task 6: 配置文件 (15min)
└── Task 7: 单元测试 (1.5h)

Day 3 (可选):
└── 集成测试和优化
```

---

## 最小化实现范围

### ✅ 包含功能
- 基本 Wiki 结构生成（2 层）
- 基于 RAG 的内容生成
- JSON 格式缓存
- REST API（非流式优先）
- 基本错误处理

### ❌ 不包含功能
- 多语言支持（只支持英文）
- 自定义模板
- 增量更新
- 导出为 Markdown/HTML
- WebSocket 支持
- 复杂的结构优化

---

## 依赖关系

```
Wiki Generator
    ↓
RAG Engine (Phase 6) ✅
    ↓
Embedder (Phase 4) ✅ + Retriever (Phase 5) ✅ + LLM (Phase 3) ✅
    ↓
Pipeline (Phase 2) ✅
```

所有依赖已完成 ✅

---

## 成功标准

- [ ] 可以生成基本 Wiki 结构
- [ ] 可以为每个节点生成内容
- [ ] 缓存系统正常工作
- [ ] API 端点可用
- [ ] 单元测试通过（80%+ 覆盖）
- [ ] 可以处理真实仓库

---

## 风险和缓解

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| LLM 生成质量差 | 高 | 优化 prompt，限制长度 |
| 生成时间过长 | 中 | 限制节点数，使用流式 |
| 缓存占用空间大 | 低 | 限制缓存数量，定期清理 |

---

## 下一步

**立即启动**: Task 1 - 定义数据结构

**Agent 分配**:
- Code Agent: 实现 Task 1-6
- Review Agent: 测试和代码审查
- 主控 Agent: 监控进度和协调

---

*创建时间: 2026-03-06 04:25*
