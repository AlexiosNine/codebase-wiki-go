# 项目可复用代码清单

## 概述

本文档总结 deepwiki-open-go 项目中的可复用代码，避免重复实现，提高开发效率。

---

## 1. Mock 对象（测试用）

### 1.1 MockEmbedder

**位置**: `internal/rag/engine_test.go:13-37`

**用途**: 模拟 Embedder 接口，用于测试向量化功能

**实现**:
```go
type mockEmbedder struct{}

func (m *mockEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{1.0, 0.0, 0.0}, nil
}

func (m *mockEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	for i := range texts {
		result[i] = []float32{1.0, 0.0, 0.0}
	}
	return result, nil
}

func (m *mockEmbedder) Dimension() int {
	return 3
}

func (m *mockEmbedder) Model() string {
	return "mock-model"
}

func (m *mockEmbedder) Type() string {
	return "mock"
}
```

**使用场景**:
- ✅ RAG Engine 测试
- ✅ Search Service 测试
- ✅ Handler 测试（需要 embedder）

**注意**:
- 固定返回 3 维向量 `[1.0, 0.0, 0.0]`
- 如需不同维度，需要修改或创建新 mock

**已复用**:
- ✅ `internal/rag/engine_test.go`
- ✅ `internal/api/handler/search_test.go`

---

### 1.2 MockRetriever

**位置**: `internal/rag/engine_test.go:40-91`

**用途**: 模拟 Retriever 接口，用于测试向量检索功能

**实现**:
```go
type mockRetriever struct {
	chunks []models.Chunk
}

func (m *mockRetriever) Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error {
	m.chunks = append(m.chunks, chunks...)
	return nil
}

func (m *mockRetriever) Search(ctx context.Context, queryEmbedding []float32, k int) ([]retriever.SearchResult, error) {
	results := make([]retriever.SearchResult, 0, k)
	for i := 0; i < k && i < len(m.chunks); i++ {
		results = append(results, retriever.SearchResult{
			Chunk: m.chunks[i],
			Score: 0.9,
		})
	}
	return results, nil
}

// ... 其他方法
```

**使用场景**:
- ✅ RAG Engine 测试
- ✅ Cache 测试（需要 retriever）
- ✅ 任何需要模拟向量检索的场景

**已复用**:
- ✅ `internal/rag/engine_test.go`

---

### 1.3 MockLLM

**位置**: `internal/rag/engine_test.go:94-142`

**用途**: 模拟 LLM Provider 接口，用于测试 LLM 调用

**实现**:
```go
type mockLLM struct{}

func (m *mockLLM) Name() string {
	return "mock"
}

func (m *mockLLM) Models() []string {
	return []string{"mock-model"}
}

func (m *mockLLM) Chat(ctx context.Context, messages []models.ChatMessage, opts ...llm.Option) (*models.ChatCompletionResponse, error) {
	return &models.ChatCompletionResponse{
		Choices: []models.ChatChoice{
			{
				Message: models.ChatMessage{
					Content: "This is a mock answer",
				},
			},
		},
		Usage: &models.ChatUsage{
			TotalTokens: 100,
		},
	}, nil
}

func (m *mockLLM) ChatStream(...) (<-chan models.StreamChunk, error) {
	// 返回 mock stream
}
```

**使用场景**:
- ✅ RAG Engine 测试
- ✅ Chat Handler 测试
- ✅ Wiki Generator 测试

**已复用**:
- ✅ `internal/rag/engine_test.go`

---

### 1.4 MockLLMProvider (testutil)

**位置**: `internal/api/handler/testutil/mock_provider.go`

**用途**: 更灵活的 LLM Provider mock，支持自定义行为

**特点**:
- 支持注入自定义函数（`ChatFunc`, `ChatStreamFunc`）
- 提供默认实现
- 适合复杂测试场景

**实现**:
```go
type MockLLMProvider struct {
	ChatFunc       func(ctx context.Context, messages []models.ChatMessage, opts ...interface{}) (*models.ChatCompletionResponse, error)
	ChatStreamFunc func(ctx context.Context, messages []models.ChatMessage, opts ...interface{}) (<-chan models.StreamChunk, error)
	NameFunc       func() string
	ModelsFunc     func() []string
}
```

**使用场景**:
- ✅ Handler 层测试
- ✅ 需要自定义 LLM 行为的测试

**已复用**:
- ✅ `internal/api/handler/testutil/`

---

### 1.5 MockRAGEngine (testutil)

**位置**: `internal/api/handler/testutil/mock_engine.go`

**用途**: 模拟 RAG Engine，用于 Handler 测试

**特点**:
- 支持注入自定义函数
- 提供默认实现
- 适合 API 层测试

**使用场景**:
- ✅ RAG Handler 测试
- ✅ Chat Handler 测试

**已复用**:
- ✅ `internal/api/handler/testutil/`

---

## 2. 测试工具函数

### 2.1 CreateTestContext

**位置**: `internal/api/handler/testutil/helpers.go:14-28`

**用途**: 创建 Gin 测试上下文

**实现**:
```go
func CreateTestContext(method, path string, body interface{}) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	var bodyBytes []byte
	if body != nil {
		bodyBytes, _ = json.Marshal(body)
	}

	c.Request = httptest.NewRequest(method, path, bytes.NewBuffer(bodyBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	return c, w
}
```

**使用场景**:
- ✅ 所有 Handler 测试
- ✅ 需要模拟 HTTP 请求的测试

**已复用**:
- ✅ `internal/api/handler/*_test.go` (所有 handler 测试)

---

### 2.2 AssertJSONResponse

**位置**: `internal/api/handler/testutil/helpers.go:31-41`

**用途**: 断言 JSON 响应格式

**实现**:
```go
func AssertJSONResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, validate func(body map[string]interface{})) {
	assert.Equal(t, expectedStatus, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)

	if validate != nil {
		validate(resp)
	}
}
```

**使用场景**:
- ✅ 验证 API 响应格式
- ✅ 自定义响应内容验证

---

### 2.3 AssertErrorResponse

**位置**: `internal/api/handler/testutil/helpers.go:44-53`

**用途**: 断言错误响应

**实现**:
```go
func AssertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, expectedError string) {
	assert.Equal(t, expectedStatus, w.Code)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if expectedError != "" {
		assert.Contains(t, resp["error"], expectedError)
	}
}
```

**使用场景**:
- ✅ 验证错误处理
- ✅ 验证错误信息内容

**已复用**:
- ✅ 所有 Handler 测试的错误场景

---

### 2.4 ParseResponse

**位置**: `internal/api/handler/testutil/helpers.go:56-58`

**用途**: 解析响应到指定结构

**实现**:
```go
func ParseResponse(w *httptest.ResponseRecorder, v interface{}) error {
	return json.Unmarshal(w.Body.Bytes(), v)
}
```

**使用场景**:
- ✅ 解析响应到自定义结构体
- ✅ 验证响应字段

**已复用**:
- ✅ `internal/api/handler/search_test.go:177`

---

### 2.5 SetupTestConfig

**位置**: `internal/api/handler/testutil/config.go:10-15`

**用途**: 初始化测试配置

**实现**:
```go
func SetupTestConfig(t *testing.T) {
	_, err := config.Load()
	if err != nil {
		t.Logf("Warning: config load failed, using defaults: %v", err)
	}
}
```

**使用场景**:
- ✅ 需要加载配置的测试
- ✅ 集成测试

---

### 2.6 createTestRepo

**位置**: `internal/rag/search_service_test.go:195-207`

**用途**: 创建测试用的 Git 仓库

**实现**:
```go
func createTestRepo(path string) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}

	testFile := `package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
`
	return os.WriteFile(path+"/main.go", []byte(testFile), 0644)
}
```

**使用场景**:
- ✅ Pipeline 测试
- ✅ Search Service 测试
- ✅ 任何需要本地仓库的测试

**建议**:
- 🔄 应该提取到 `testutil/repo.go`
- 🔄 支持创建多文件仓库
- 🔄 支持创建不同语言的测试文件

---

## 3. 可复用的业务逻辑

### 3.1 extractTexts

**位置**: `internal/rag/search_service.go:169-175`

**用途**: 从 Chunk 列表中提取文本内容

**实现**:
```go
func extractTexts(chunks []models.Chunk) []string {
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}
	return texts
}
```

**使用场景**:
- ✅ Embedding 批处理
- ✅ 文本预处理
- ✅ 任何需要提取 chunk 内容的场景

**建议**:
- 🔄 可以提取到 `internal/models/chunk.go` 作为工具函数

---

### 3.2 isRemoteURL

**位置**: `internal/rag/search_service.go:178-180`

**用途**: 判断是否为远程 URL

**实现**:
```go
func isRemoteURL(url string) bool {
	return len(url) > 4 && (url[:4] == "http" || url[:3] == "git")
}
```

**使用场景**:
- ✅ 区分远程仓库和本地路径
- ✅ Pipeline 处理
- ✅ Clone 逻辑

**建议**:
- 🔄 可以提取到 `internal/pipeline/utils.go`
- 🔄 已在 `search.go:102` 有类似实现 `strings.HasPrefix(req.RepoURL, "http")`
- 🔄 应该统一使用一个实现

---

### 3.3 hashRepoURL

**位置**: `internal/rag/cache/index_cache.go:217-221`

**用途**: 生成仓库 URL 的哈希值（用于文件名）

**实现**:
```go
func hashRepoURL(repoURL string) string {
	h := sha256.Sum256([]byte(repoURL))
	return hex.EncodeToString(h[:])[:16]
}
```

**使用场景**:
- ✅ 缓存文件命名
- ✅ 任何需要将 URL 转换为文件名的场景

**建议**:
- 🔄 可以提取到 `pkg/utils/hash.go`
- 🔄 支持自定义哈希长度

---

## 4. 测试工具包总结

### 4.1 Handler 测试工具

**位置**: `internal/api/handler/testutil/`

**包含**:
- ✅ `CreateTestContext()` - 创建 Gin 测试上下文
- ✅ `AssertJSONResponse()` - 断言 JSON 响应
- ✅ `AssertErrorResponse()` - 断言错误响应
- ✅ `ParseResponse()` - 解析响应到结构体
- ✅ `SetupTestConfig()` - 初始化测试配置
- ✅ `MockLLMProvider` - 可注入行为的 LLM mock
- ✅ `MockRAGEngine` - 可注入行为的 RAG Engine mock

**使用方式**:
```go
import "github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"

func TestMyHandler(t *testing.T) {
	// 创建测试上下文
	c, w := testutil.CreateTestContext("POST", "/api", request)

	// 调用 handler
	MyHandler(c)

	// 断言响应
	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Equal(t, "success", body["status"])
	})
}
```

---

### 4.2 RAG 测试工具

**位置**: `internal/rag/engine_test.go`

**包含**:
- ✅ `mockEmbedder` - 简单的 embedder mock
- ✅ `mockRetriever` - 简单的 retriever mock
- ✅ `mockLLM` - 简单的 LLM mock

**使用方式**:
```go
func TestMyRAGFunction(t *testing.T) {
	emb := &mockEmbedder{}
	ret := &mockRetriever{}
	llm := &mockLLM{}

	// 使用 mock 对象测试
}
```

---

## 5. 重复代码识别

### 5.1 重复的 mockEmbedder

**问题**:
- ❌ `internal/rag/engine_test.go` 有 mockEmbedder
- ❌ `internal/api/handler/search_test.go` 重新定义了 mockEmbedder
- ❌ `internal/rag/search_service_test.go` 也尝试定义 mockEmbedder

**解决**:
- ✅ 删除重复定义
- ✅ 统一使用 `internal/rag/engine_test.go` 中的版本

**教训**:
- 实现前先搜索 `grep -r "type mock" internal/`
- 检查是否已有可复用的 mock

---

### 5.2 重复的 URL 判断逻辑

**问题**:
- ❌ `internal/api/handler/search.go:102` 使用 `strings.HasPrefix(req.RepoURL, "http")`
- ❌ `internal/rag/search_service.go:178` 使用 `isRemoteURL()`

**解决**:
- 🔄 应该统一使用 `isRemoteURL()` 函数
- 🔄 提取到 `internal/pipeline/utils.go`

**建议实现**:
```go
// internal/pipeline/utils.go
package pipeline

func IsRemoteURL(url string) bool {
	return strings.HasPrefix(url, "http://") ||
	       strings.HasPrefix(url, "https://") ||
	       strings.HasPrefix(url, "git@")
}
```

---

### 5.3 重复的测试仓库创建

**问题**:
- ❌ `internal/rag/search_service_test.go:195` 有 `createTestRepo()`
- ❌ `internal/api/handler/search_test.go:146-161` 内联创建测试仓库

**解决**:
- 🔄 应该提取到 `testutil/repo.go`
- 🔄 支持创建多文件、多语言的测试仓库

**建议实现**:
```go
// internal/testutil/repo.go
package testutil

func CreateTestRepo(path string, files map[string]string) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return err
	}

	for filename, content := range files {
		filePath := filepath.Join(path, filename)
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return err
		}
	}

	return nil
}

// 使用示例
CreateTestRepo(tmpDir, map[string]string{
	"main.go": `package main...`,
	"utils/helper.go": `package utils...`,
})
```

---

## 6. 改进建议

### 6.1 创建统一的测试工具包

**目标**: 将所有可复用的测试代码集中管理

**建议结构**:
```
internal/testutil/
├── mock_embedder.go      # 统一的 embedder mock
├── mock_retriever.go     # 统一的 retriever mock
├── mock_llm.go           # 统一的 LLM mock
├── repo.go               # 测试仓库创建工具
├── assert.go             # 自定义断言函数
└── fixtures.go           # 测试数据 fixtures
```

**好处**:
- ✅ 避免重复定义
- ✅ 统一测试风格
- ✅ 易于维护
- ✅ 提高开发效率

---

### 6.2 提取通用工具函数

**建议创建**: `pkg/utils/`

```
pkg/utils/
├── hash.go       # hashRepoURL, hashString
├── url.go        # isRemoteURL, parseRepoURL
├── slice.go      # extractTexts, filterSlice
└── file.go       # 文件操作工具
```

**好处**:
- ✅ 代码复用
- ✅ 统一实现
- ✅ 易于测试
- ✅ 公开 API（pkg/ 可被外部使用）

---

### 6.3 Mock 对象标准化

**当前问题**:
- `mockEmbedder` 返回固定 3 维向量
- 不同测试可能需要不同维度

**建议改进**:
```go
// internal/testutil/mock_embedder.go
type MockEmbedder struct {
	dimension int
	vectors   map[string][]float32  // 预定义的向量
}

func NewMockEmbedder(dimension int) *MockEmbedder {
	return &MockEmbedder{
		dimension: dimension,
		vectors:   make(map[string][]float32),
	}
}

func (m *MockEmbedder) SetVector(text string, vector []float32) {
	m.vectors[text] = vector
}

func (m *MockEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	if vec, ok := m.vectors[text]; ok {
		return vec, nil
	}
	// 返回随机向量
	return randomVector(m.dimension), nil
}
```

**好处**:
- ✅ 灵活的维度配置
- ✅ 可预定义特定文本的向量
- ✅ 更真实的测试场景

---

## 7. 代码复用检查清单

### 实现新功能前必须检查：

- [ ] **搜索现有 Mock 对象**
  ```bash
  grep -r "type mock" internal/ --include="*_test.go"
  ```

- [ ] **搜索现有测试工具**
  ```bash
  find . -name "testutil" -o -name "testhelper"
  ```

- [ ] **搜索类似功能实现**
  ```bash
  grep -r "functionName" internal/ --include="*.go"
  ```

- [ ] **检查是否有可复用的工具函数**
  ```bash
  grep -r "func.*Helper\|func.*Util" internal/
  ```

- [ ] **检查依赖是否已安装**
  ```bash
  go list -m all | grep package-name
  ```

---

## 8. 本次实施中的重复工作

### 8.1 重新定义 mockEmbedder

**浪费时间**: ~10分钟

**原因**:
- 未检查 `internal/rag/engine_test.go` 中已有实现
- 直接在 `search_service_test.go` 中重新定义

**应该做**:
```bash
# 实现前先搜索
grep -r "type mockEmbedder" internal/
# 发现已存在 → 直接复用
```

---

### 8.2 重复的测试仓库创建逻辑

**浪费时间**: ~5分钟

**原因**:
- `search_service_test.go` 定义了 `createTestRepo()`
- `search_test.go` 内联创建测试仓库（重复逻辑）

**应该做**:
- 提取到 `testutil/repo.go`
- 两个测试文件都复用

---

### 8.3 缺少 ParseResponse 函数

**浪费时间**: ~5分钟

**原因**:
- 使用了不存在的 `testutil.ParseResponse()`
- 需要回头添加实现

**应该做**:
- 实现前先检查 `testutil/helpers.go`
- 确认函数是否存在

---

## 9. 效率提升建议总结

### 立即可实施的改进

1. **创建统一测试工具包** (1小时投入)
   - 提取所有 mock 对象到 `internal/testutil/`
   - 提取测试工具函数
   - 预期节省: 每次新功能 10-15分钟

2. **提取通用工具函数** (30分钟投入)
   - 创建 `pkg/utils/`
   - 迁移 `hashRepoURL`, `isRemoteURL`, `extractTexts`
   - 预期节省: 每次新功能 5-10分钟

3. **建立代码复用检查流程** (0投入)
   - 实现前先搜索现有代码
   - 使用检查清单
   - 预期节省: 每次新功能 10-20分钟

---

### 长期改进方向

1. **测试数据 Fixtures**
   ```go
   // internal/testutil/fixtures.go
   var (
       TestChunks = []models.Chunk{...}
       TestEmbeddings = [][]float32{...}
       TestRepoURL = "https://github.com/test/repo"
   )
   ```

2. **测试仓库模板**
   ```
   testdata/
   ├── repos/
   │   ├── go-simple/      # 简单 Go 项目
   │   ├── go-complex/     # 复杂 Go 项目
   │   ├── python-simple/  # Python 项目
   │   └── multi-lang/     # 多语言项目
   ```

3. **Mock 对象生成器**
   ```bash
   # 自动生成 mock 对象
   go generate ./...
   ```

---

## 10. 总结

### 当前可复用资源

| 类型 | 数量 | 位置 |
|------|------|------|
| Mock 对象 | 5个 | `internal/rag/engine_test.go`, `testutil/` |
| 测试工具函数 | 5个 | `testutil/helpers.go` |
| 业务工具函数 | 3个 | 分散在各文件中 |

### 重复代码问题

| 问题 | 影响 | 解决方案 |
|------|------|---------|
| 重复定义 mockEmbedder | 浪费 10分钟 | 统一到 testutil |
| 重复的 URL 判断 | 代码不一致 | 提取到 utils |
| 重复的测试仓库创建 | 浪费 5分钟 | 提取到 testutil |

### 改进后预期效果

**当前**: 2-3小时完成功能
**改进后**: 1.5-2小时完成功能
**节省**: **30-40%** 时间

**关键措施**:
1. ✅ 实现前先搜索可复用代码
2. ✅ 创建统一测试工具包
3. ✅ 提取通用工具函数
4. ✅ 使用代码复用检查清单

---

## 11. 行动计划

### 立即执行（高优先级）

1. **创建 `internal/testutil/` 包** (1小时)
   - 迁移所有 mock 对象
   - 迁移测试工具函数
   - 更新所有测试文件引用

2. **创建 `pkg/utils/` 包** (30分钟)
   - 提取 `hashRepoURL`, `isRemoteURL`, `extractTexts`
   - 更新所有引用

3. **建立检查清单** (10分钟)
   - 添加到 `.claude/rules/reusable-code.md`
   - 每次实现新功能前检查

### 预期收益

**一次性投入**: 1.5小时
**每次节省**: 15-30分钟
**回本周期**: 3-6次新功能实现

**ROI**: 非常高 🚀
