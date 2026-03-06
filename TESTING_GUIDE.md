# Testing Quick Reference Guide

## Running Tests

```bash
# Run all tests
make test

# Run handler tests only
make test-handler

# Run integration tests
make test-api-integration

# Generate coverage report
make test-handler-coverage

# Run all tests with coverage
make test-coverage
```

## Test Structure

```
internal/api/handler/
├── testutil/              # Test utilities
│   ├── helpers.go         # Test helpers
│   ├── mock_engine.go     # Mock RAG Engine
│   ├── mock_provider.go   # Mock LLM Provider
│   └── config.go          # Config setup
├── *_test.go              # Unit tests
└── integration_test.go    # Integration tests
```

## Writing New Tests

### Basic Handler Test

```go
func TestMyHandler(t *testing.T) {
    testutil.SetupTestConfig(t)
    c, w := testutil.CreateTestContext("GET", "/endpoint", nil)

    MyHandler(c)

    assert.Equal(t, http.StatusOK, w.Code)
}
```

### Test with Request Body

```go
func TestMyHandler_WithBody(t *testing.T) {
    testutil.SetupTestConfig(t)
    req := MyRequest{Field: "value"}
    c, w := testutil.CreateTestContext("POST", "/endpoint", req)

    MyHandler(c)

    testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
        assert.Contains(t, body, "expected_field")
    })
}
```

### Test with Mock RAG Engine

```go
func TestRAGHandler(t *testing.T) {
    mockEngine := &testutil.MockRAGEngine{
        QueryFunc: func(ctx context.Context, query string, opts ...rag.QueryOption) (*rag.QueryResponse, error) {
            return &rag.QueryResponse{Answer: "test"}, nil
        },
    }
    handler.InitRAGHandler(mockEngine)

    // Test handler...
}
```

## Coverage Goals

- Handler tests: 80%
- Integration tests: Full API workflows
- E2E tests: Real API calls (optional)
