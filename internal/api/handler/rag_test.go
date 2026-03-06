package handler

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/alexioschen/deepwiki-open-go/internal/rag"
	"github.com/stretchr/testify/assert"
)

func TestRAGQueryHandler_MissingQuery(t *testing.T) {
	mockEngine := &testutil.MockRAGEngine{}
	InitRAGHandler(mockEngine)

	req := QueryRequest{}
	c, w := testutil.CreateTestContext("POST", "/rag/query", req)

	RAGQueryHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestRAGQueryHandler_ValidRequest(t *testing.T) {
	mockEngine := &testutil.MockRAGEngine{}
	InitRAGHandler(mockEngine)

	req := QueryRequest{Query: "test query", TopK: 5}
	c, w := testutil.CreateTestContext("POST", "/rag/query", req)

	RAGQueryHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Equal(t, "success", body["status"])
		assert.Contains(t, body, "data")
	})
}

func TestRAGQueryHandler_NotInitialized(t *testing.T) {
	defaultRAGHandler = nil

	req := QueryRequest{Query: "test"}
	c, w := testutil.CreateTestContext("POST", "/rag/query", req)

	RAGQueryHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusServiceUnavailable, "not initialized")
}

func TestRAGQueryHandler_EngineError(t *testing.T) {
	mockEngine := &testutil.MockRAGEngine{
		QueryFunc: func(ctx context.Context, query string, opts ...rag.QueryOption) (*rag.QueryResponse, error) {
			return nil, errors.New("engine error")
		},
	}
	InitRAGHandler(mockEngine)

	req := QueryRequest{Query: "test"}
	c, w := testutil.CreateTestContext("POST", "/rag/query", req)

	RAGQueryHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusInternalServerError, "engine error")
}

func TestRAGIndexHandler_MissingChunks(t *testing.T) {
	mockEngine := &testutil.MockRAGEngine{}
	InitRAGHandler(mockEngine)

	req := IndexRequest{}
	c, w := testutil.CreateTestContext("POST", "/rag/index", req)

	RAGIndexHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestRAGIndexHandler_ValidRequest(t *testing.T) {
	mockEngine := &testutil.MockRAGEngine{}
	InitRAGHandler(mockEngine)

	req := IndexRequest{
		Chunks: []models.Chunk{
			{Content: "test", Metadata: models.ChunkMetadata{FilePath: "test.go"}},
		},
	}
	c, w := testutil.CreateTestContext("POST", "/rag/index", req)

	RAGIndexHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Equal(t, "success", body["status"])
		assert.Equal(t, float64(1), body["count"])
	})
}

func TestRAGIndexHandler_EngineError(t *testing.T) {
	mockEngine := &testutil.MockRAGEngine{
		IndexFunc: func(ctx context.Context, chunks []models.Chunk) error {
			return errors.New("index error")
		},
	}
	InitRAGHandler(mockEngine)

	req := IndexRequest{
		Chunks: []models.Chunk{{Content: "test"}},
	}
	c, w := testutil.CreateTestContext("POST", "/rag/index", req)

	RAGIndexHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusInternalServerError, "index error")
}
