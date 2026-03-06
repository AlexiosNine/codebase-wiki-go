# Phase 5 Day 3-5: FAISS Retriever 实现

**日期**: 2026-03-06 ~ 2026-03-09
**状态**: ⏳ 待开始
**前置条件**: Phase 5 Day 1-2 完成 (Memory Retriever)

---

## 目标

实现基于 FAISS 的高性能向量检索器，支持 Flat、IVF、HNSW 索引类型，性能目标为 Memory Retriever 的 10-100x 提升。

---

## 任务清单

### Day 3: FAISS 集成和基础实现

- [ ] 添加 go-faiss 依赖
- [ ] 创建 FAISS 安装脚本
- [ ] 实现 FaissRetriever 基础结构
- [ ] 实现 Flat 索引（最简单）
- [ ] 编写 Flat 索引单元测试

### Day 4: 高级索引实现

- [ ] 实现 IVF 索引（倒排文件）
- [ ] 实现 HNSW 索引（分层图）
- [ ] 添加索引类型自动选择逻辑
- [ ] 编写 IVF/HNSW 单元测试

### Day 5: 集成测试和文档

- [ ] 编写 FAISS 集成测试
- [ ] 性能基准测试（对比 Memory）
- [ ] 更新 Factory 自动降级逻辑
- [ ] 编写 FAISS 使用文档
- [ ] 更新 README 和 PROJECT_STATUS

---

## 技术方案

### 1. FAISS 依赖选择

经过 Research Agent 调研，推荐使用：

**主力方案**: `github.com/DataIntelligenceCrew/go-faiss`
- 完整的 FAISS C++ 绑定
- 支持 Flat, IVF, HNSW 索引
- 活跃维护，文档完善
- 需要 CGO 和 FAISS C++ 库

**备选方案**: `github.com/ynqa/go-faiss`
- 轻量级实现
- 仅支持基础功能

### 2. 索引类型选择策略

| 索引类型 | 适用场景 | 性能 | 内存 |
|---------|---------|------|------|
| **Flat** | <10k 向量，精确搜索 | 慢 | 低 |
| **IVF** | 10k-1M 向量，平衡 | 中 | 中 |
| **HNSW** | >100k 向量，高速 | 快 | 高 |

**自动选择逻辑**:
```go
func selectIndexType(vectorCount int) IndexType {
    if vectorCount < 10000 {
        return IndexTypeFlat
    } else if vectorCount < 100000 {
        return IndexTypeIVF
    } else {
        return IndexTypeHNSW
    }
}
```

### 3. 核心接口实现

```go
// FaissRetriever FAISS 向量检索器
type FaissRetriever struct {
    dimension  int
    indexType  IndexType
    index      faiss.Index
    chunks     []models.Chunk
    idToIndex  map[string]int
    metric     DistanceMetric
    mu         sync.RWMutex
}

// IndexType FAISS 索引类型
type IndexType string

const (
    IndexTypeFlat  IndexType = "flat"   // 精确搜索
    IndexTypeIVF   IndexType = "ivf"    // 倒排文件
    IndexTypeHNSW  IndexType = "hnsw"   // 分层图
)

// NewFaissRetriever 创建 FAISS 检索器
func NewFaissRetriever(config Config) (*FaissRetriever, error) {
    // 根据配置创建对应的 FAISS 索引
    var index faiss.Index
    var err error

    switch config.IndexType {
    case IndexTypeFlat:
        index, err = faiss.NewIndexFlatL2(config.Dimension)
    case IndexTypeIVF:
        quantizer, _ := faiss.NewIndexFlatL2(config.Dimension)
        index, err = faiss.NewIndexIVFFlat(quantizer, config.Dimension, config.NClusters)
    case IndexTypeHNSW:
        index, err = faiss.NewIndexHNSWFlat(config.Dimension, config.M)
    default:
        return nil, fmt.Errorf("unsupported index type: %s", config.IndexType)
    }

    if err != nil {
        return nil, fmt.Errorf("create FAISS index: %w", err)
    }

    return &FaissRetriever{
        dimension: config.Dimension,
        indexType: config.IndexType,
        index:     index,
        chunks:    make([]models.Chunk, 0),
        idToIndex: make(map[string]int),
        metric:    config.Metric,
    }, nil
}

// Add 添加向量到索引
func (r *FaissRetriever) Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    // 检查取消
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }

    // 验证输入
    if len(chunks) != len(embeddings) {
        return fmt.Errorf("chunks and embeddings length mismatch")
    }

    // 转换为 FAISS 格式（float32 数组）
    vectors := make([]float32, 0, len(embeddings)*r.dimension)
    for _, emb := range embeddings {
        if len(emb) != r.dimension {
            return fmt.Errorf("embedding dimension mismatch: got %d, want %d", len(emb), r.dimension)
        }
        vectors = append(vectors, emb...)
    }

    // 添加到 FAISS 索引
    if err := r.index.Add(vectors); err != nil {
        return fmt.Errorf("add to FAISS index: %w", err)
    }

    // 保存元数据
    startIdx := len(r.chunks)
    for i, chunk := range chunks {
        r.chunks = append(r.chunks, chunk)
        r.idToIndex[chunk.ID] = startIdx + i
    }

    return nil
}

// Search 搜索最相似的向量
func (r *FaissRetriever) Search(ctx context.Context, queryEmbedding []float32, k int) ([]SearchResult, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    // 检查取消
    select {
    case <-ctx.Done():
        return nil, ctx.Err()
    default:
    }

    // 验证输入
    if len(queryEmbedding) != r.dimension {
        return nil, fmt.Errorf("query embedding dimension mismatch")
    }

    if k > len(r.chunks) {
        k = len(r.chunks)
    }

    // FAISS 搜索
    distances, indices, err := r.index.Search(queryEmbedding, k)
    if err != nil {
        return nil, fmt.Errorf("FAISS search: %w", err)
    }

    // 转换结果
    results := make([]SearchResult, 0, k)
    for i := 0; i < k; i++ {
        idx := indices[i]
        if idx < 0 || idx >= len(r.chunks) {
            continue
        }

        score := distances[i]
        // 如果使用余弦相似度，需要转换
        if r.metric == MetricCosine {
            score = 1.0 - score // FAISS 返回距离，转换为相似度
        }

        results = append(results, SearchResult{
            Chunk: r.chunks[idx],
            Score: score,
        })
    }

    return results, nil
}

// Save 保存索引到文件
func (r *FaissRetriever) Save(path string) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    // 保存 FAISS 索引
    indexPath := path + ".index"
    if err := faiss.WriteIndex(r.index, indexPath); err != nil {
        return fmt.Errorf("save FAISS index: %w", err)
    }

    // 保存元数据（chunks）
    metaPath := path + ".meta.json"
    data, err := json.Marshal(r.chunks)
    if err != nil {
        return fmt.Errorf("marshal metadata: %w", err)
    }

    if err := os.WriteFile(metaPath, data, 0644); err != nil {
        return fmt.Errorf("write metadata: %w", err)
    }

    return nil
}

// Load 从文件加载索引
func (r *FaissRetriever) Load(path string) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    // 加载 FAISS 索引
    indexPath := path + ".index"
    index, err := faiss.ReadIndex(indexPath)
    if err != nil {
        return fmt.Errorf("load FAISS index: %w", err)
    }
    r.index = index

    // 加载元数据
    metaPath := path + ".meta.json"
    data, err := os.ReadFile(metaPath)
    if err != nil {
        return fmt.Errorf("read metadata: %w", err)
    }

    if err := json.Unmarshal(data, &r.chunks); err != nil {
        return fmt.Errorf("unmarshal metadata: %w", err)
    }

    // 重建 ID 映射
    r.idToIndex = make(map[string]int)
    for i, chunk := range r.chunks {
        r.idToIndex[chunk.ID] = i
    }

    return nil
}
```

---

## 安装脚本

### `scripts/install-faiss.sh`

```bash
#!/bin/bash
set -e

echo "=== FAISS 安装脚本 ==="

OS=$(uname -s)

if [ "$OS" = "Darwin" ]; then
    echo "检测到 macOS，使用 Homebrew 安装..."

    if ! command -v brew &> /dev/null; then
        echo "错误: 未安装 Homebrew"
        echo "请访问 https://brew.sh 安装 Homebrew"
        exit 1
    fi

    echo "安装 FAISS..."
    brew install faiss

    echo "✅ FAISS 安装完成"
    echo "FAISS 路径: $(brew --prefix faiss)"

elif [ "$OS" = "Linux" ]; then
    echo "检测到 Linux，使用 apt 安装..."

    if ! command -v apt-get &> /dev/null; then
        echo "错误: 不支持的 Linux 发行版（需要 apt）"
        exit 1
    fi

    echo "更新包列表..."
    sudo apt-get update

    echo "安装 FAISS..."
    sudo apt-get install -y libfaiss-dev

    echo "✅ FAISS 安装完成"

else
    echo "错误: 不支持的操作系统: $OS"
    echo "支持的系统: macOS, Linux"
    exit 1
fi

echo ""
echo "=== 验证安装 ==="
echo "尝试编译测试程序..."

cat > /tmp/test_faiss.go <<'EOF'
package main

import "C"
import "fmt"

func main() {
    fmt.Println("FAISS CGO 测试成功")
}
EOF

cd /tmp
if CGO_ENABLED=1 go build -o test_faiss test_faiss.go; then
    echo "✅ CGO 编译成功"
    rm -f test_faiss test_faiss.go
else
    echo "❌ CGO 编译失败"
    echo "请检查 FAISS 库是否正确安装"
    exit 1
fi

echo ""
echo "=== 安装完成 ==="
echo "现在可以运行: go get github.com/DataIntelligenceCrew/go-faiss"
```

---

## 配置更新

### `configs/retriever.yaml`

```yaml
retrievers:
  memory:
    metric: cosine  # l2, ip, cosine
    cache_dir: ~/.deepwiki/databases

  faiss:
    # 索引类型: flat, ivf, hnsw
    index_type: hnsw

    # 距离度量: l2, ip, cosine
    metric: cosine

    # IVF 参数
    n_clusters: 100  # 聚类数量（向量数的 sqrt）
    n_probe: 10      # 搜索时探测的聚类数

    # HNSW 参数
    m: 32            # 每层的连接数
    ef_construction: 200  # 构建时的搜索深度
    ef_search: 50    # 搜索时的深度

    # 持久化
    cache_dir: ~/.deepwiki/databases
    auto_save: true
    save_interval: 300  # 秒
```

---

## 测试计划

### 1. 单元测试

```go
// internal/rag/retriever/faiss_test.go

func TestFaissRetriever_Flat(t *testing.T) {
    // 测试 Flat 索引的基本功能
}

func TestFaissRetriever_IVF(t *testing.T) {
    // 测试 IVF 索引
}

func TestFaissRetriever_HNSW(t *testing.T) {
    // 测试 HNSW 索引
}

func TestFaissRetriever_SaveLoad(t *testing.T) {
    // 测试持久化
}
```

### 2. 集成测试

```bash
#!/bin/bash
# scripts/test-faiss-integration.sh

echo "=== FAISS Retriever 集成测试 ==="

# 检查环境变量
if [ -z "$EMBEDDING_API_KEY" ]; then
    echo "错误: 未设置 EMBEDDING_API_KEY"
    exit 1
fi

# 运行集成测试
go test -v ./internal/rag/retriever/ \
    -run TestFaissRetriever_Integration \
    -timeout 5m

echo "✅ 集成测试完成"
```

### 3. 性能基准测试

```go
// internal/rag/retriever/benchmark_test.go

func BenchmarkMemoryRetriever_Search(b *testing.B) {
    // Memory 基准
}

func BenchmarkFaissRetriever_Flat_Search(b *testing.B) {
    // FAISS Flat 基准
}

func BenchmarkFaissRetriever_IVF_Search(b *testing.B) {
    // FAISS IVF 基准
}

func BenchmarkFaissRetriever_HNSW_Search(b *testing.B) {
    // FAISS HNSW 基准
}
```

**预期性能提升**:
- Flat: 2-5x（向量化操作）
- IVF: 10-50x（倒排索引）
- HNSW: 50-100x（图搜索）

---

## Factory 更新

### `internal/rag/retriever/factory.go`

```go
// NewRetriever 创建 Retriever 实例，支持自动降级
func NewRetriever(config Config) (Retriever, error) {
    switch config.Type {
    case "faiss":
        // 检查 FAISS 是否可用
        if !IsFAISSAvailable() {
            log.Println("FAISS 不可用，自动降级到 Memory Retriever")
            config.Type = "memory"
            return NewMemoryRetriever(config)
        }
        return NewFaissRetriever(config)

    case "memory":
        return NewMemoryRetriever(config)

    default:
        return nil, fmt.Errorf("unsupported retriever type: %s", config.Type)
    }
}

// IsFAISSAvailable 检查 FAISS 是否可用
func IsFAISSAvailable() bool {
    // 尝试创建一个简单的 FAISS 索引
    index, err := faiss.NewIndexFlatL2(128)
    if err != nil {
        return false
    }
    index.Delete()
    return true
}
```

---

## 文档更新

### README.md 更新

添加 FAISS 安装说明：

```markdown
## FAISS 安装

### macOS
```bash
brew install faiss
```

### Ubuntu/Debian
```bash
sudo apt-get install libfaiss-dev
```

### 验证安装
```bash
./scripts/install-faiss.sh
```

## 性能对比

| Retriever | 10k 向量 | 100k 向量 | 1M 向量 |
|-----------|---------|-----------|---------|
| Memory    | 3ms     | 30ms      | 300ms   |
| FAISS Flat| 1ms     | 10ms      | 100ms   |
| FAISS IVF | 0.5ms   | 2ms       | 10ms    |
| FAISS HNSW| 0.3ms   | 1ms       | 3ms     |
```

---

## 风险和缓解

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| CGO 编译复杂 | 高 | 提供详细安装脚本和文档 |
| FAISS 库缺失 | 高 | 自动降级到 Memory Retriever |
| 跨平台兼容性 | 中 | 支持 macOS 和 Linux |
| 内存占用增加 | 中 | 提供索引类型选择建议 |

---

## 成功标准

- [ ] FAISS 安装脚本在 macOS 和 Linux 上运行成功
- [ ] Flat、IVF、HNSW 三种索引都能正常工作
- [ ] 单元测试覆盖率 >80%
- [ ] 集成测试通过（真实 API）
- [ ] 性能提升达到 10x 以上（IVF/HNSW）
- [ ] 自动降级机制正常工作
- [ ] 文档完整清晰

---

## 时间估算

| 任务 | 预估时间 |
|------|----------|
| Day 3: FAISS 集成 + Flat | 4 小时 |
| Day 4: IVF + HNSW | 4 小时 |
| Day 5: 测试 + 文档 | 4 小时 |
| **总计** | **12 小时** |

---

## 参考资源

- [FAISS GitHub](https://github.com/facebookresearch/faiss)
- [go-faiss](https://github.com/DataIntelligenceCrew/go-faiss)
- [FAISS Wiki](https://github.com/facebookresearch/faiss/wiki)
- [FAISS 索引选择指南](https://github.com/facebookresearch/faiss/wiki/Guidelines-to-choose-an-index)
