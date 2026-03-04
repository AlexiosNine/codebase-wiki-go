# Phase 2: Document Pipeline

**状态**: ⏳ 待开始
**预计时间**: 1-2 周
**依赖**: Phase 1 完成

## 目标

实现从 Git 仓库克隆代码、读取文件、分割文本的完整文档处理管道。

## 任务清单

### 2.1 仓库克隆

- [ ] `internal/pipeline/clone.go` - Git 克隆逻辑
  - 支持 GitHub/GitLab/Bitbucket
  - 支持 Token 认证
  - 支持本地路径
  - 浅克隆优化

### 2.2 文档读取

- [ ] `internal/pipeline/reader.go` - 文件读取
  - 递归遍历目录
  - 文件类型检测
  - 编码检测
  - 二进制文件过滤

### 2.3 文本分割

- [ ] `internal/pipeline/splitter.go` - 文本分块
  - Token-aware 分割
  - 支持代码块感知
  - 重叠支持

### 2.4 文件过滤

- [ ] `internal/pipeline/filters.go` - 文件过滤逻辑
  - 排除目录 (node_modules, .git, venv)
  - 排除文件模式
  - 最大文件大小限制

### 2.5 管道整合

- [ ] `internal/pipeline/processor.go` - 处理管道编排

## 核心接口

```go
type DocumentProcessor interface {
    Process(ctx context.Context, repoURL string) ([]Chunk, error)
    ProcessLocal(ctx context.Context, path string) ([]Chunk, error)
}

type Chunk struct {
    ID       string
    Content  string
    Metadata ChunkMetadata
}
```

## 依赖

```go
require (
    github.com/go-git/go-git/v5 v5.11.0
    github.com/pkoukk/tiktoken-go v0.1.6
    github.com/h2non/filetype v1.1.3
)
```

## 验证命令

```bash
# 测试克隆
curl "http://localhost:8001/local_repo/structure?path=/path/to/repo"

# 测试分割
go test ./internal/pipeline/...
```

## 完成标准

1. 可以克隆公开和私有仓库
2. 可以读取多种文件类型
3. 文本分割符合 token 限制
4. 文件过滤正确排除不需要的文件