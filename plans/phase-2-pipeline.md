# Phase 2: Document Pipeline

**状态**: ✅ 已完成
**预计时间**: 1-2 周
**依赖**: Phase 1 完成
**实际完成**: 2026-03-05

## 目标

实现从 Git 仓库克隆代码、读取文件、分割文本的完整文档处理管道。

## 任务清单

### 2.1 仓库克隆

- [x] `internal/pipeline/clone.go` - Git 克隆逻辑
  - [x] 支持 GitHub/GitLab/Bitbucket
  - [x] 支持 Token 认证
  - [x] 支持本地路径
  - [x] 浅克隆优化

### 2.2 文档读取

- [x] `internal/pipeline/reader.go` - 文件读取
  - [x] 递归遍历目录
  - [x] 文件类型检测
  - [x] 编码检测
  - [x] 二进制文件过滤

### 2.3 文本分割

- [x] `internal/pipeline/splitter.go` - 文本分块
  - [x] Token-aware 分割
  - [x] 支持代码块感知
  - [x] 重叠支持

### 2.4 文件过滤

- [x] `internal/pipeline/filters.go` - 文件过滤逻辑
  - [x] 排除目录 (node_modules, .git, venv)
  - [x] 排除文件模式
  - [x] 最大文件大小限制

### 2.5 管道整合

- [x] `internal/pipeline/processor.go` - 处理管道编排

## 测试状态

| 组件 | 测试文件 | 状态 | 通过/总数 |
|------|----------|------|-----------|
| 文件过滤器 | filters_test.go | ✅ | 8/8 |
| Git 克隆 | clone_test.go | ✅ | 5/5 (skip 集成) |
| 文件读取 | reader_test.go | ✅ | 7/7 |
| 文本分割 | splitter_test.go | ✅ | 8/8 |
| 处理器编排 | processor_test.go | ✅ | 7/7 |
| **总计** | | ✅ | **35/35** |

## 核心接口

```go
type DocumentProcessor interface {
    ProcessRemote(ctx context.Context, repoURL string, token string) ([]Chunk, error)
    ProcessLocal(ctx context.Context, path string) ([]Chunk, error)
    Cleanup() error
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
)
```

## 验证命令

```bash
# 测试 pipeline 包
go test ./internal/pipeline/...

# 构建项目
go build ./...
```

## 完成标准

- [x] 可以克隆公开和私有仓库
- [x] 可以读取多种文件类型
- [x] 文本分割符合 token 限制
- [x] 文件过滤正确排除不需要的文件
- [x] 所有测试通过 (35/35)
- [x] 项目构建成功