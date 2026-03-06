# Phase 7: Wiki Generation - 任务分配

**日期**: 2026-03-06
**主控 Agent**: Phase 7 Coordinator
**执行团队**: Code Agent + Review Agent

---

## 任务总览

| 任务 | 负责人 | 预计时间 | 依赖 | 状态 |
|------|--------|----------|------|------|
| Task 1: 数据结构 | Code Agent | 30min | - | ⏳ 待开始 |
| Task 2: Generator 核心 | Code Agent | 2h | Task 1 | ⏳ 待开始 |
| Task 3: Cache 系统 | Code Agent | 1h | Task 1 | ⏳ 待开始 |
| Task 4: API Handler | Code Agent | 1h | Task 2,3 | ⏳ 待开始 |
| Task 5: 路由注册 | Code Agent | 15min | Task 4 | ⏳ 待开始 |
| Task 6: 配置文件 | Code Agent | 15min | - | ⏳ 待开始 |
| Task 7: 单元测试 | Review Agent | 1.5h | Task 2,3 | ⏳ 待开始 |
| Task 8: 代码审查 | Review Agent | 30min | All | ⏳ 待开始 |

---

## Task 1: Wiki 数据结构

**负责人**: Code Agent
**文件**: `internal/models/wiki.go`
**优先级**: P0（阻塞其他任务）

### 要求

创建最小化的 Wiki 数据结构：

```go
package models

import "time"

// WikiNode Wiki 节点
type WikiNode struct {
    ID       string     `json:"id"`
    Title    string     `json:"title"`
    Content  string     `json:"content"`
    Children []WikiNode `json:"children,omitempty"`
    Level    int        `json:"level"`
}

// WikiStructure Wiki 完整结构
type WikiStructure struct {
    ID        string    `json:"id"`
    RepoURL   string    `json:"repo_url"`
    RepoName  string    `json:"repo_name"`
    Root      WikiNode  `json:"root"`
    CreatedAt time.Time `json:"created_at"`
}

// WikiGenerateRequest 生成请求
type WikiGenerateRequest struct {
    RepoURL string `json:"repo_url" binding:"required"`
    Token   string `json:"token,omitempty"`
}

// WikiCacheEntry 缓存条目
type WikiCacheEntry struct {
    ID        string    `json:"id"`
    RepoURL   string    `json:"repo_url"`
    RepoName  string    `json:"repo_name"`
    CreatedAt time.Time `json:"created_at"`
    Size      int64     `json:"size"`
}

// WikiChunk 流式生成块
type WikiChunk struct {
    NodeID  string `json:"node_id"`
    Title   string `json:"title,omitempty"`
    Content string `json:"content,omitempty"`
    Done    bool   `json:"done"`
    Error   string `json:"error,omitempty"`
}
```

### 验收标准
- [ ] 文件创建成功
- [ ] 结构体定义完整
- [ ] JSON tag 正确
- [ ] 编译通过

---

## Task 2: Wiki Generator 核心逻辑

**负责人**: Code Agent
**文件**: `internal/wiki/generator.go`
**优先级**: P0

### 要求

实现最小化的 Wiki 生成器：

**接口**:
```go
type Generator interface {
    Generate(ctx context.Context, req *models.WikiGenerateRequest) (*models.WikiStructure, error)
}
```

**实现逻辑**:
1. 克隆/处理仓库（使用 Pipeline）
2. 索引文档（使用 RAG Engine）
3. 生成结构（基于文件树，最多 2 层）
4. 生成内容（每个节点用 RAG Query）

**最小化约束**:
- 只生成 2 层结构
- 最多 10 个子节点
- 每节点内容 ≤ 500 tokens
- 固定 prompt（不支持自定义）

### 验收标准
- [ ] 接口定义清晰
- [ ] 实现编译通过
- [ ] 可以生成基本结构
- [ ] 错误处理完整

---

## Task 3: Wiki Cache 系统

**负责人**: Code Agent
**文件**: `internal/wiki/cache.go`
**优先级**: P1

### 要求

实现文件系统缓存：

**接口**:
```go
type Cache interface {
    Save(wiki *models.WikiStructure) (string, error)
    Get(id string) (*models.WikiStructure, error)
    List() ([]models.WikiCacheEntry, error)
    Delete(id string) error
}
```

**存储**:
- 路径: `~/.adalflow/wikicache/`
- 格式: `{repo_name}_{timestamp}.json`
- 自动创建目录

### 验收标准
- [ ] CRUD 操作完整
- [ ] 文件路径处理正确
- [ ] 错误处理完整
- [ ] 线程安全（如需要）

---

## Task 4: Wiki API Handler

**负责人**: Code Agent
**文件**: `internal/api/handler/wiki.go`
**优先级**: P1

### 要求

实现 5 个 API 端点：

1. **POST /wiki/generate** - 生成 Wiki
2. **GET /wiki/cache** - 列出缓存
3. **GET /wiki/cache/:id** - 获取缓存
4. **DELETE /wiki/cache/:id** - 删除缓存
5. **POST /wiki/generate/stream** - 流式生成（可选）

**Handler 模式**:
```go
func WikiGenerateHandler(c *gin.Context) {
    ctx := c.Request.Context()
    var req models.WikiGenerateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    wiki, err := generator.Generate(ctx, &req)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{"data": wiki})
}
```

### 验收标准
- [ ] 5 个 Handler 实现
- [ ] 参数验证正确
- [ ] 错误处理统一
- [ ] 响应格式一致

---

## Task 5: 路由注册

**负责人**: Code Agent
**文件**: `internal/api/router.go`
**优先级**: P1

### 要求

在 `SetupRouter` 中添加 Wiki 路由组：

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

### 验收标准
- [ ] 路由注册成功
- [ ] 路径正确
- [ ] 编译通过

---

## Task 6: 配置文件

**负责人**: Code Agent
**文件**: `configs/wiki.yaml`
**优先级**: P2

### 要求

创建 Wiki 配置：

```yaml
wiki:
  cache_dir: "~/.adalflow/wikicache"
  max_cache_size: 100

  generation:
    max_depth: 2
    max_nodes: 10
    content_max_tokens: 500

  prompts:
    structure: "Generate a wiki outline for this repository. List main sections only."
    content: "Write documentation for: {{title}}. Be concise (max 500 tokens)."
```

### 验收标准
- [ ] 文件创建
- [ ] 格式正确
- [ ] 参数合理

---

## Task 7: 单元测试

**负责人**: Review Agent
**文件**:
- `internal/wiki/generator_test.go`
- `internal/wiki/cache_test.go`

**优先级**: P1

### 要求

编写单元测试：

**Generator 测试**:
- TestNewGenerator
- TestGenerator_Generate (Mock RAG)
- TestGenerator_Generate_Error

**Cache 测试**:
- TestCache_Save
- TestCache_Get
- TestCache_List
- TestCache_Delete
- TestCache_NotFound

### 验收标准
- [ ] 测试覆盖率 ≥ 80%
- [ ] 所有测试通过
- [ ] Mock 使用正确
- [ ] 边界情况覆盖

---

## Task 8: 代码审查

**负责人**: Review Agent
**优先级**: P0

### 检查清单

**代码质量**:
- [ ] 遵循 Go 命名规范
- [ ] 注释完整（包/方法/关键逻辑）
- [ ] 错误处理完整
- [ ] 无硬编码值

**安全性**:
- [ ] 输入验证
- [ ] 路径遍历防护
- [ ] 无敏感信息泄露

**性能**:
- [ ] 无明显性能问题
- [ ] 资源正确释放
- [ ] 并发安全（如需要）

**测试**:
- [ ] 单元测试通过
- [ ] 覆盖率达标
- [ ] 集成测试就绪

---

## 执行流程

### Day 1: 核心实现

```
09:00 - 09:30  Task 1: 数据结构 (Code Agent)
09:30 - 11:30  Task 2: Generator (Code Agent)
11:30 - 12:30  Task 3: Cache (Code Agent)
```

### Day 2: API 和测试

```
09:00 - 10:00  Task 4: API Handler (Code Agent)
10:00 - 10:15  Task 5: 路由注册 (Code Agent)
10:15 - 10:30  Task 6: 配置文件 (Code Agent)
10:30 - 12:00  Task 7: 单元测试 (Review Agent)
12:00 - 12:30  Task 8: 代码审查 (Review Agent)
```

---

## 沟通协议

### Code Agent → 主控 Agent

**完成任务时报告**:
```
✅ Task X 完成
- 文件: xxx.go
- 代码行数: XXX
- 编译状态: 通过/失败
- 遇到的问题: XXX
```

### Review Agent → 主控 Agent

**审查完成时报告**:
```
✅ Task X 审查完成
- 测试通过: X/X
- 覆盖率: XX%
- 发现问题: X 个
- 建议: XXX
```

---

## 风险管理

| 风险 | 概率 | 影响 | 应对措施 |
|------|------|------|----------|
| RAG 生成质量差 | 中 | 高 | 优化 prompt，限制长度 |
| 生成时间过长 | 中 | 中 | 限制节点数，异步处理 |
| 缓存冲突 | 低 | 低 | 使用唯一 ID |
| 测试覆盖不足 | 低 | 中 | Review Agent 严格把关 |

---

## 成功标准

**Phase 7 完成条件**:
- [ ] 所有 8 个任务完成
- [ ] 单元测试通过（80%+ 覆盖）
- [ ] 代码审查通过
- [ ] 可以生成真实仓库的 Wiki
- [ ] API 端点可用
- [ ] 文档完整

---

*创建时间: 2026-03-06 04:25*
*主控 Agent: Phase 7 Coordinator*
