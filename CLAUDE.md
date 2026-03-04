# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**deepwiki-open-go** is a high-performance Go implementation of [deepwiki-open](https://github.com/AsyncFuncAI/deepwiki-open), a system that automatically generates interactive wikis for GitHub/GitLab/Bitbucket repositories using RAG (Retrieval Augmented Generation).

### Key Features to Implement
- Repository cloning and analysis (GitHub, GitLab, Bitbucket, local)
- Document processing and text splitting
- Vector embeddings generation (OpenAI, Google, Ollama, Bedrock)
- RAG-based document retrieval using vector database
- Wiki structure generation with LLM (Gemini, OpenAI, Ollama, Azure, Bedrock, OpenRouter)
- WebSocket streaming for real-time chat completions
- REST API for wiki management and caching

## Go Project Structure

```
deepwiki-open-go/
├── cmd/
│   └── server/           # Main application entry point
├── internal/
│   ├── api/              # HTTP handlers, routes, middleware
│   ├── rag/              # RAG engine (retriever, embedder, generator)
│   ├── pipeline/         # Document processing pipeline
│   ├── llm/              # LLM provider clients
│   ├── cache/            # Wiki cache management
│   └── config/           # Configuration management
├── pkg/                  # Public packages
├── configs/              # Configuration files (JSON/YAML)
└── web/                  # Frontend assets (can reuse Next.js)
```

## Build & Development Commands

```bash
# Initialize module
go mod init github.com/alexioschen/deepwiki-open-go

# Download dependencies
go mod tidy

# Build
go build -o bin/deepwiki ./cmd/server

# Run
go run ./cmd/server

# Run with hot reload (install air first: go install github.com/air-verse/air@latest)
air

# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -v ./internal/rag -run TestRetriever

# Run tests in parallel
go test -parallel 4 ./...

# Lint (install golangci-lint first)
golangci-lint run

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## Architecture Reference (from Python version)

### Core Data Flow
```
Repository URL → Git Clone → Document Reading → Text Splitting → Embedding Generation
    → Vector Index (FAISS) → RAG Retrieval → LLM Generation → Wiki Pages
```

### Key Components

1. **Document Pipeline** (`internal/pipeline/`)
   - Read files from repository (code + documentation)
   - Split text into chunks (respecting token limits: ~8192 tokens max)
   - Filter excluded directories (node_modules, .git, venv, etc.)

2. **Embedder** (`internal/rag/embedder/`)
   - Support multiple providers: OpenAI, Google AI, Ollama, Bedrock
   - Handle token counting and truncation
   - Batch processing for efficiency

3. **Retriever** (`internal/rag/retriever/`)
   - Vector similarity search
   - Return relevant document chunks for queries

4. **LLM Clients** (`internal/llm/`)
   - Unified interface for multiple providers
   - Streaming support for real-time responses
   - Provider-specific configuration

5. **Cache System** (`internal/cache/`)
   - Store generated wikis in `~/.adalflow/wikicache/`
   - Store embeddings in `~/.adalflow/databases/`
   - Store cloned repos in `~/.adalflow/repos/`

### API Endpoints (from Python version)

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/health` | GET | Health check |
| `/models/config` | GET | Get available LLM providers/models |
| `/lang/config` | GET | Get supported languages |
| `/auth/status` | GET | Check if auth is required |
| `/auth/validate` | POST | Validate auth code |
| `/chat/completions/stream` | POST | Streaming chat with RAG |
| `/ws/chat` | WebSocket | WebSocket chat for wiki generation |
| `/api/wiki_cache` | GET/POST/DELETE | Wiki cache CRUD |
| `/api/processed_projects` | GET | List processed projects |
| `/export/wiki` | POST | Export wiki as markdown/json |
| `/local_repo/structure` | GET | Get local repo file tree |

## Configuration

Configuration loaded from JSON files in `configs/`:
- `generator.json` - LLM provider and model settings
- `embedder.json` - Embedding model and retriever settings
- `repo.json` - File filters and repository settings
- `lang.json` - Supported languages

Environment variables:
- `GOOGLE_API_KEY` - Google Gemini API key
- `OPENAI_API_KEY` - OpenAI API key
- `OPENROUTER_API_KEY` - OpenRouter API key
- `AZURE_OPENAI_API_KEY/ENDPOINT/VERSION` - Azure OpenAI
- `OLLAMA_HOST` - Ollama server URL (default: http://localhost:11434)
- `DEEPWIKI_EMBEDDER_TYPE` - Embedder type: openai/google/ollama/bedrock
- `DEEPWIKI_AUTH_MODE` - Enable auth mode
- `DEEPWIKI_AUTH_CODE` - Auth code for protected access
- `PORT` - Server port (default: 8001)

## Performance Considerations for Go Implementation

1. **Concurrency**: Use goroutines for parallel document processing
2. **Memory**: Stream large files instead of loading entirely into memory
3. **Caching**: Cache embeddings and wiki results to avoid recomputation
4. **Connection Pooling**: Reuse HTTP connections to LLM APIs
5. **Rate Limiting**: Implement backoff for API calls

## Dependencies

Recommended Go libraries:
- `github.com/gin-gonic/gin` - HTTP framework
- `github.com/spf13/viper` - Configuration
- `github.com/uber-go/zap` - Structured logging
- `github.com/gorilla/websocket` - WebSocket support
- `github.com/sashabaranov/go-openai` - OpenAI client
- `github.com/google/generative-ai-go` - Google AI client
- `github.com/tmc/langchaingo` - LLM abstractions