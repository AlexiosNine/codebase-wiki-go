# Phase 5: Vector Database (FAISS)

**状态**: ⏳ 待开始
**预计时间**: 1-2 周
**依赖**: Phase 4 完成

## 目标

集成 FAISS 向量数据库进行相似性搜索。

## 任务清单

### 5.1 FAISS 安装

- [ ] `scripts/install-faiss.sh` - FAISS 安装脚本
- [ ] 文档化 macOS/Linux 安装步骤

### 5.2 检索器实现

- [ ] `internal/rag/retriever/retriever.go` - Retriever 接口定义
- [ ] `internal/rag/retriever/faiss.go` - FAISS 实现 (CGO)
- [ ] `internal/rag/retriever/memory.go` - 内存实现 (fallback)

### 5.3 持久化

- [ ] 索引保存/加载
- [ ] 元数据存储

## 核心接口

```go
type Retriever interface {
    Add(ctx context.Context, docs []Document) error
    Search(ctx context.Context, query []float32, k int) ([]Document, error)
    Save(path string) error
    Load(path string) error
    Count() int
}
```

## 依赖

```go
require (
    github.com/ynqa/go-faiss v1.0.0-beta.1
)
```

## 安装要求

```bash
# macOS
brew install faiss

# Ubuntu
sudo apt-get install libfaiss-dev
```

## 完成标准

1. FAISS 可以正常添加向量
2. 相似性搜索返回正确结果
3. 索引可以持久化
4. 内存实现作为 fallback 工作