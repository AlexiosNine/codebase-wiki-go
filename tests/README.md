# DeepWiki-Open-Go Testing Guide

This directory contains comprehensive tests for the DeepWiki-Open-Go project.

## Test Structure

```
tests/
├── e2e/                    # End-to-end tests
│   ├── pipeline_e2e_test.go       # Full RAG pipeline tests
│   └── performance_test.go        # Performance benchmarks
├── blackbox/               # API blackbox tests
│   └── api_blackbox_test.go       # HTTP API tests
└── whitebox/               # Component whitebox tests
    ├── clone_whitebox_test.go     # Git clone tests
    ├── reader_whitebox_test.go    # File reader tests
    ├── splitter_whitebox_test.go  # Text splitter tests
    ├── embedder_whitebox_test.go  # Embedder tests
    └── retriever_whitebox_test.go # Retriever tests
```

## Test Types

### 1. End-to-End Tests (E2E)

Tests the complete RAG pipeline from repository cloning to answer generation.

**Test Repository**: `https://github.com/trpc-group/trpc-go`

**Tests**:
- `TestE2E_FullPipeline_TrpcGo` - Complete pipeline test
- `TestE2E_MultiTurnConversation` - Multi-turn chat test
- `TestE2E_StreamingResponse` - Streaming response test
- `TestE2E_PersistenceAndLoad` - Persistence test

### 2. Blackbox Tests

Tests HTTP API endpoints without knowledge of internal implementation.

**Tests**:
- Health check
- RAG query (sync and stream)
- Search endpoint
- Chat endpoint
- Configuration endpoints
- Error handling
- CORS, rate limiting, timeouts

### 3. Whitebox Tests

Tests individual components with knowledge of internal implementation.

**Components**:
- **Clone**: Git repository cloning
- **Reader**: File reading and filtering
- **Splitter**: Text chunking
- **Embedder**: Text vectorization
- **Retriever**: Vector search

## Prerequisites

### Required Environment Variables

```bash
# OpenAI API Key (required for E2E and embedder tests)
export OPENAI_API_KEY=sk-xxx

# Enable E2E tests (optional, default: disabled)
export RUN_E2E_TESTS=1
```

### Optional Environment Variables

```bash
# Custom test repository
export TEST_REPO_URL=https://github.com/trpc-group/trpc-go

# Custom cache directory
export TEST_CACHE_DIR=/tmp/deepwiki-test
```

## Running Tests

### Run All Tests

```bash
# Run all tests (excluding E2E)
make test

# Run all tests including E2E
make test-all
```

### Run Specific Test Types

```bash
# Run only unit tests
make test-unit

# Run only E2E tests
make test-e2e

# Run only blackbox tests
make test-blackbox

# Run only whitebox tests
make test-whitebox
```

### Run with Coverage

```bash
# Generate coverage report
make test-coverage

# View coverage in browser
make test-coverage-html
```

### Run Performance Benchmarks

```bash
# Run all benchmarks
make bench

# Run specific benchmark
go test -bench=BenchmarkE2E_Embed ./tests/e2e/performance_test.go -benchtime=3s
```

## Test Commands Reference

### Basic Commands

```bash
# Run all tests with verbose output
go test ./... -v

# Run tests with coverage
go test ./... -cover

# Run specific test
go test -v ./tests/e2e -run TestE2E_FullPipeline

# Run E2E tests (requires build tag)
go test -tags=e2e ./tests/e2e/... -v

# Run benchmarks
go test -bench=. ./tests/e2e/performance_test.go
```

### Advanced Commands

```bash
# Run tests in parallel
go test -parallel 4 ./...

# Run tests with timeout
go test -timeout 10m ./tests/e2e/...

# Run tests with race detector
go test -race ./...

# Generate coverage profile
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Expected Performance

Based on `trpc-go` repository (~500 Go files):

| Stage | Expected Time | Notes |
|-------|--------------|-------|
| Clone | 5-10s | Depends on network |
| Read | 1-2s | 500 files |
| Split | 2-5s | ~1000 chunks |
| Embed | 30-60s | OpenAI API, batch processing |
| Index | 1-3s | FAISS index build |
| Retrieve | <100ms | k=5 search |
| Generate | 2-5s | LLM answer generation |
| **Total** | **45-90s** | First run |

**Concurrency**:
- Query: 50-100 QPS
- Index: Sequential (avoid write conflicts)

## Test Coverage Goals

| Module | Current | Target |
|--------|---------|--------|
| Overall | 60% | 80% |
| Pipeline | 75% | 90% |
| RAG | 60% | 85% |
| API Handler | 37% | 80% |

## Troubleshooting

### E2E Tests Skipped

**Problem**: E2E tests are skipped with message "Set RUN_E2E_TESTS=1 to run."

**Solution**:
```bash
export RUN_E2E_TESTS=1
export OPENAI_API_KEY=sk-xxx
go test -tags=e2e ./tests/e2e/... -v
```

### API Key Errors

**Problem**: Tests fail with "OPENAI_API_KEY not set" or "invalid API key"

**Solution**:
```bash
# Check if API key is set
echo $OPENAI_API_KEY

# Set API key
export OPENAI_API_KEY=sk-your-actual-key-here
```

### Timeout Errors

**Problem**: Tests timeout during long operations

**Solution**:
```bash
# Increase timeout
go test -timeout 15m ./tests/e2e/...
```

### Network Errors

**Problem**: Git clone fails with network errors

**Solution**:
- Check internet connection
- Try using a different test repository
- Use cached repository if available

### Memory Issues

**Problem**: Tests fail with out of memory errors

**Solution**:
- Reduce test data size
- Run tests sequentially: `go test -parallel 1`
- Increase system memory limits

## CI/CD Integration

### GitHub Actions Example

```yaml
name: E2E Tests
on: [push, pull_request]

jobs:
  e2e:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Run E2E Tests
        env:
          OPENAI_API_KEY: ${{ secrets.OPENAI_API_KEY }}
          RUN_E2E_TESTS: 1
        run: |
          go test -tags=e2e ./tests/e2e/... -v -timeout 15m

      - name: Upload Coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out
```

## Writing New Tests

### E2E Test Template

```go
// +build e2e

func TestE2E_YourFeature(t *testing.T) {
    if os.Getenv("RUN_E2E_TESTS") != "1" {
        t.Skip("Skipping E2E test. Set RUN_E2E_TESTS=1 to run.")
    }

    ctx := context.Background()
    // Your test code here
}
```

### Whitebox Test Template

```go
func TestComponent_Feature(t *testing.T) {
    // Setup
    component := NewComponent(config)

    // Execute
    result, err := component.DoSomething()

    // Assert
    require.NoError(t, err)
    assert.Equal(t, expected, result)
}
```

## Best Practices

1. **Use table-driven tests** for multiple test cases
2. **Clean up resources** with `defer` or `t.Cleanup()`
3. **Use meaningful test names** that describe what is being tested
4. **Test edge cases** (empty input, nil values, large data)
5. **Mock external dependencies** when possible
6. **Use testify assertions** for better error messages
7. **Add comments** explaining complex test logic

## Resources

- [Go Testing Documentation](https://golang.org/pkg/testing/)
- [Testify Library](https://github.com/stretchr/testify)
- [Go Test Best Practices](https://go.dev/doc/tutorial/add-a-test)

## Contributing

When adding new features:
1. Write tests first (TDD)
2. Ensure tests pass locally
3. Maintain or improve coverage
4. Update this README if needed
