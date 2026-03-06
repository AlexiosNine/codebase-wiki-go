# Phase 6 任务分配计划

**日期**: 2026-03-06
**主控 Agent**: Coordinator
**当前进度**: Phase 6 - 60% 完成

---

## 📊 当前状态评估

### ✅ 已完成 (60%)

**核心 RAG Engine**:
- `internal/rag/engine.go` - 接口定义 ✅
- `internal/rag/engine_impl.go` - 核心实现 ✅
- `internal/rag/engine_test.go` - 基础测试 ✅

**功能覆盖**:
- ✅ Query (非流式查询)
- ✅ QueryStream (流式查询)
- ✅ Index (文档索引)
- ✅ 上下文构建
- ✅ Prompt 构建

### ⏳ 待完成 (40%)

**关键缺失**:
1. 会话记忆管理 (多轮对话)
2. 上下文 Token 管理和截断
3. RAG API 端点实现
4. 集成测试和性能测试
5. 配置文件和文档

---

## 🎯 任务优先级矩阵

| 优先级 | 任务 | 影响 | 工作量 | 负责 Agent |
|--------|------|------|--------|-----------|
| P0 | 会话记忆管理 | 高 | 中 | Code Agent |
| P0 | Token 管理和截断 | 高 | 中 | Code Agent |
| P1 | RAG API 端点 | 高 | 高 | Code Agent |
| P1 | 集成测试 | 高 | 中 | Review Agent |
| P2 | 配置文件 | 中 | 低 | Code Agent |
| P2 | 性能优化 | 中 | 中 | Review Agent |
| P3 | 文档完善 | 低 | 低 | Code Agent |

---

## 📋 详细任务分配

### Task 1: 会话记忆管理 (P0)

**负责**: Code Agent
**预计时间**: 4 小时
**依赖**: 无

**目标**: 实现多轮对话的上下文管理

**交付物**:
```
internal/rag/
├── memory.go           # 会话记忆实现
└── memory_test.go      # 单元测试
```

**核心功能**:
1. 会话历史存储 (in-memory)
2. Token 限制和自动截断
3. 线程安全 (sync.RWMutex)
4. 会话 ID 管理

**验收标准**:
- [ ] 支持添加/获取会话历史
- [ ] 自动截断超出 token 限制的历史
- [ ] 并发安全测试通过
- [ ] 单元测试覆盖率 >85%

**实现要点**:
```go
type ConversationMemory struct {
    sessions map[string][]models.ChatMessage
    maxTokens int
    mu sync.RWMutex
}

func (m *ConversationMemory) Add(sessionID string, msg models.ChatMessage)
func (m *ConversationMemory) Get(sessionID string) []models.ChatMessage
func (m *ConversationMemory) Clear(sessionID string)
```

---

### Task 2: Token 管理和截断 (P0)

**负责**: Code Agent
**预计时间**: 3 小时
**依赖**: Task 1

**目标**: 实现智能的上下文 Token 管理

**交付物**:
```
internal/rag/
├── context_builder.go      # 上下文构建器
└── context_builder_test.go # 单元测试
```

**核心功能**:
1. Token 计数 (使用 tiktoken-go)
2. 智能截断策略 (保留最相关文档)
3. 格式化上下文文本
4. 源文档引用构建

**验收标准**:
- [ ] 准确计算 token 数量
- [ ] 超出限制时智能截断
- [ ] 保留文档完整性
- [ ] 单元测试覆盖率 >85%

**实现要点**:
```go
type ContextBuilder struct {
    maxTokens int
    tokenizer *tiktoken.Tiktoken
}

func (b *ContextBuilder) Build(query string, results []retriever.SearchResult) (string, error)
func (b *ContextBuilder) countTokens(text string) int
func (b *ContextBuilder) truncate(text string, maxTokens int) string
```

---

### Task 3: RAG API 端点 (P1)

**负责**: Code Agent
**预计时间**: 6 小时
**依赖**: Task 1, Task 2

**目标**: 实现完整的 RAG HTTP API

**交付物**:
```
internal/api/handler/
├── rag.go              # RAG 处理器
└── rag_test.go         # Handler 测试

internal/api/
└── router.go           # 路由更新
```

**API 端点**:
1. `POST /api/rag/index` - 索引文档
2. `POST /api/rag/query` - RAG 查询 (非流式)
3. `POST /api/rag/query/stream` - RAG 查询 (流式)
4. `GET /api/rag/sessions/:id` - 获取会话历史
5. `DELETE /api/rag/sessions/:id` - 清空会话

**验收标准**:
- [ ] 所有端点实现完成
- [ ] 请求验证和错误处理
- [ ] 流式响应正确工作
- [ ] Handler 测试通过

**请求/响应格式**:
```go
// POST /api/rag/query
type RAGQueryRequest struct {
    Query          string   `json:"query" binding:"required"`
    SessionID      string   `json:"session_id,omitempty"`
    TopK           int      `json:"top_k,omitempty"`
    Temperature    float32  `json:"temperature,omitempty"`
    MaxTokens      int      `json:"max_tokens,omitempty"`
    IncludeHistory bool     `json:"include_history,omitempty"`
}

type RAGQueryResponse struct {
    Answer       string         `json:"answer"`
    Sources      []SourceInfo   `json:"sources"`
    TokensUsed   int            `json:"tokens_used"`
    RetrievalMs  int64          `json:"retrieval_ms"`
    GenerationMs int64          `json:"generation_ms"`
}
```

---

### Task 4: 集成测试 (P1)

**负责**: Review Agent
**预计时间**: 4 小时
**依赖**: Task 1, Task 2, Task 3

**目标**: 端到端集成测试

**交付物**:
```
internal/rag/
└── integration_test.go  # 集成测试

scripts/
└── test-rag.sh          # 测试脚本
```

**测试场景**:
1. 端到端 RAG 流程 (索引 → 查询 → 验证)
2. 多轮对话测试
3. 流式响应测试
4. 并发查询测试
5. 错误处理测试

**验收标准**:
- [ ] 所有集成测试通过
- [ ] 覆盖主要使用场景
- [ ] 性能基准测试完成
- [ ] 测试脚本可独立运行

---

### Task 5: 配置文件 (P2)

**负责**: Code Agent
**预计时间**: 2 小时
**依赖**: 无

**目标**: 完善 RAG 配置管理

**交付物**:
```
configs/
└── rag.yaml             # RAG 配置文件

internal/config/
└── rag_config.go        # 配置加载
```

**配置项**:
```yaml
rag:
  retrieval:
    default_top_k: 5
    min_score: 0.5
    max_context_tokens: 4000

  generation:
    default_temperature: 0.7
    default_max_tokens: 1000

  memory:
    max_history_tokens: 2000
    max_sessions: 100
    session_ttl: 3600

  system_prompt: |
    You are a helpful assistant...
```

**验收标准**:
- [ ] 配置文件完整
- [ ] 支持环境变量覆盖
- [ ] 配置加载测试通过

---

### Task 6: 性能优化 (P2)

**负责**: Review Agent
**预计时间**: 4 小时
**依赖**: Task 4

**目标**: 性能分析和优化

**工作内容**:
1. 性能基准测试
2. 瓶颈分析 (pprof)
3. 优化建议
4. 实施关键优化

**性能目标**:
- 查询延迟 <2s (p95)
- 检索延迟 <200ms
- 索引速度 >100 docs/s
- 内存占用 <500MB (10k docs)

**验收标准**:
- [ ] 性能基准测试完成
- [ ] 识别主要瓶颈
- [ ] 实施至少 2 项优化
- [ ] 性能报告文档

---

### Task 7: 文档完善 (P3)

**负责**: Code Agent
**预计时间**: 2 小时
**依赖**: 所有任务

**目标**: 完善文档和示例

**交付物**:
```
examples/
└── rag_example.go       # 使用示例

docs/
└── rag-guide.md         # 使用指南
```

**文档内容**:
1. 快速开始指南
2. API 使用示例
3. 配置说明
4. 常见问题

**验收标准**:
- [ ] 示例代码可运行
- [ ] 文档清晰完整
- [ ] 包含故障排查指南

---

## 📅 时间线规划

### Week 1 (Day 1-3)

**Day 1** (2026-03-06):
- Morning: Task 1 - 会话记忆管理 (Code Agent)
- Afternoon: Task 2 - Token 管理 (Code Agent)

**Day 2** (2026-03-07):
- Morning: Task 3 - RAG API 端点 (Part 1)
- Afternoon: Task 3 - RAG API 端点 (Part 2)

**Day 3** (2026-03-08):
- Morning: Task 4 - 集成测试
- Afternoon: Task 5 - 配置文件

### Week 2 (Day 4-5)

**Day 4** (2026-03-09):
- Morning: Task 6 - 性能优化
- Afternoon: Task 7 - 文档完善

**Day 5** (2026-03-10):
- Morning: 最终测试和修复
- Afternoon: Phase 6 验收

---

## 🔄 协调机制

### 每日站会 (Daily Standup)

**时间**: 每天 09:00
**参与**: Coordinator, Code Agent, Review Agent

**议程**:
1. 昨日完成情况
2. 今日计划
3. 阻塞问题
4. 需要协调的事项

### 代码审查流程

**触发**: 每个任务完成后
**审查者**: Review Agent
**标准**:
- 代码质量 (可读性、可维护性)
- 测试覆盖率 (>85%)
- 性能影响
- 安全性

### 问题升级机制

**Level 1**: Agent 内部解决 (30 分钟)
**Level 2**: 协调 Agent 介入 (1 小时)
**Level 3**: 用户介入 (2 小时)

---

## 📊 进度跟踪

### 完成度计算

```
Phase 6 进度 = (已完成任务权重 / 总任务权重) × 100%

任务权重:
- Task 1: 15%
- Task 2: 15%
- Task 3: 30%
- Task 4: 20%
- Task 5: 5%
- Task 6: 10%
- Task 7: 5%

当前: 60% (核心引擎完成)
目标: 100%
```

### 里程碑

- **M1** (Day 1): 会话记忆和 Token 管理完成 → 70%
- **M2** (Day 3): API 端点和集成测试完成 → 90%
- **M3** (Day 5): 性能优化和文档完成 → 100%

---

## ⚠️ 风险管理

### 识别的风险

| 风险 | 概率 | 影响 | 缓解措施 |
|------|------|------|----------|
| Token 计数不准确 | 中 | 高 | 使用 tiktoken-go 官方库 |
| 流式响应延迟 | 中 | 中 | 实现缓冲和批处理 |
| 并发安全问题 | 低 | 高 | 严格的并发测试 |
| 性能不达标 | 中 | 中 | 预留优化时间 |

### 应急预案

**场景 1**: 任务延期
- 调整优先级，P3 任务延后
- 增加 Agent 并行度

**场景 2**: 技术难题
- 快速原型验证
- 寻求外部资源

**场景 3**: 测试失败
- 回滚到稳定版本
- 增量修复

---

## ✅ 验收标准

### 功能验收

- [ ] 所有 P0/P1 任务完成
- [ ] 单元测试覆盖率 >85%
- [ ] 集成测试全部通过
- [ ] API 端点正常工作

### 性能验收

- [ ] 查询延迟 <2s (p95)
- [ ] 检索延迟 <200ms
- [ ] 索引速度 >100 docs/s
- [ ] 并发 10 QPS 稳定

### 质量验收

- [ ] 代码审查通过
- [ ] 无 Critical/High 问题
- [ ] 文档完整
- [ ] 示例可运行

---

## 📝 下一步行动

### 立即执行 (今天)

1. **Code Agent**: 开始 Task 1 - 会话记忆管理
2. **Review Agent**: 审查现有 RAG Engine 代码
3. **Coordinator**: 监控进度，准备每日站会

### 本周目标

- 完成 Task 1-5
- 达到 90% 进度
- 准备 Phase 7 规划

---

**创建时间**: 2026-03-06 04:00
**更新时间**: 2026-03-06 04:00
**状态**: Active
