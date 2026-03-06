# Phase 3: LLM Integration 实现计划

## 概述

实现 LLM 提供商集成，支持流式响应，为后续 RAG 生成功能提供基础。

**状态**: ✅ 已完成 (真实 API 集成测试通过)

---

## 技术选型

| 组件 | 选择 | 理由 |
|------|------|------|
| **LLM 客户端** | sashabaranov/go-openai | 轻量、灵活、支持流式 |
| **配置格式** | YAML | 支持多 Provider 配置 |
| **Provider 选择** | HTTP Header 指定 | 灵活切换，默认 OpenAI |
| **测试策略** | Mock 优先 + 集成测试 | 先单元测试，后实际 API |

---

## 集成测试结果

**测试时间**: 2026-03-06
**测试模型**: xop3qwen32b (讯飞星火)
**API 端点**: https://maas-api.cn-huabei-1.xf-yun.com/v2

### 测试结果

| 测试项 | 状态 | 响应示例 |
|--------|------|----------|
| 非流式聊天 | ✅ 通过 | `{"id":"cht000db359@...","model":"xop3qwen32b","choices":[...]}` |
| 流式聊天 | ✅ 通过 | `event:message data:{"id":"cht000dc9c8@...","choices":[{"delta":{"content":"Hello"}}]}` |
| 模型配置 | ✅ 通过 | 返回 6 个提供商配置 |
| 单元测试 | ✅ 通过 | 9 个测试全部通过 |

---

## 目录结构

```
internal/llm/
├── provider.go          # Provider 接口定义 ✅
├── options.go           # 请求选项定义 ✅
├── openai.go            # OpenAI Provider 实现 ✅ (真实 API)
├── openai_mock.go       # OpenAI Mock 实现 ✅ (用于单元测试)
├── factory.go           # Provider 工厂函数 ✅
└── openai_test.go       # 单元测试 ✅
└── openai_integration_test.go  # 集成测试 ✅

internal/api/handler/
├── chat.go              # Chat 相关处理器 ✅

configs/
├── llm.yaml             # LLM 提供商配置 ✅

internal/config/
├── config.go            # 扩展多 Provider 支持 ✅
└── llm_config.go        # YAML 配置加载 ✅
```

---

## 实现步骤

### 步骤 1: 定义核心接口 (`internal/llm/provider.go`) ✅

**完成内容**:
- 定义了 Provider 接口
- 定义了 Options 和 Option 类型

### 步骤 2: 创建 Option 定义 (`internal/llm/options.go`) ✅

**完成内容**:
- 实现了 WithTemperature, WithMaxTokens, WithModel, WithStream 等选项函数
- 实现了 DefaultOptions 和 ApplyOptions 辅助函数
- 编写了单元测试

### 步骤 3: 实现 OpenAI Provider (`internal/llm/openai.go`) ✅

**完成内容**:
- 实现了 OpenAIProvider 结构
- 实现了 Mock Chat 和 ChatStream 方法（用于单元测试）
- 支持 context.Context 取消

### 步骤 4: 实现流式响应 (`internal/llm/openai_stream.go`)

**说明**: 流式响应已在 openai.go 中的 ChatStream 方法实现（Mock 版本）
实际 OpenAI API 集成时，需要使用 sashabaranov/go-openai 的流式 API

### 步骤 5: Provider 工厂 (`internal/llm/factory.go`) ✅

**完成内容**:
- 定义了 ProviderType 类型和常量
- 实现了 NewProvider 工厂函数
- 实现了 SupportedProviders 和 IsProviderSupported 辅助函数

### 步骤 6: 创建 LLM 配置文件 (`configs/llm.yaml`) ✅

**完成内容**:
- 创建了支持 6 个提供商的 YAML 配置（OpenAI, Google, Ollama, Azure, Bedrock, OpenRouter）
- 支持环境变量占位符替换

### 步骤 7: 扩展配置系统 (`internal/config/`) ✅

**完成内容**:
- 创建了 llm_config.go 用于 YAML 配置加载
- 扩展了 Config 结构添加 LLMConfig 字段
- 实现了环境变量占位符替换

### 步骤 8: 创建 Chat Handler (`internal/api/handler/chat.go`) ✅

**完成内容**:
- 实现了 ChatCompletionsHandler（非流式）
- 实现了 ChatCompletionsStreamHandler（流式 SSE）
- 实现了 GetModelsConfigHandler（获取配置）
- 正确使用 `c.Request.Context()` 提取 context.Context

### 步骤 9: 注册路由 (`internal/api/router.go`) ✅

**完成内容**:
- 添加了 `POST /chat/completions` 路由
- 添加了 `POST /chat/completions/stream` 路由
- 添加了 `GET /models/config` 路由

### 步骤 10: 编写单元测试 ✅

**完成状态**: 9 个测试全部通过
- TestNewOpenAIProvider
- TestOpenAIProvider_Name
- TestOpenAIProvider_Models
- TestOpenAIProvider_Chat
- TestOpenAIProvider_Chat_ContextCancelled
- TestOpenAIProvider_ChatStream
- TestOpenAIProvider_ChatStream_ContextCancelled
- TestApplyOptions
- TestDefaultOptions

### 步骤 11: 集成测试

**待执行**: 需要设置 OPENAI_API_KEY 环境变量后进行实际 API 调用测试

---

## 相关文件

- 主计划：`/plans/plan.md`
- 数据结构：`/internal/models/chat.go`
- 现有配置：`/internal/config/config.go`
