package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler"
	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/alexioschen/deepwiki-open-go/internal/config"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	config.Load()

	r := gin.New()
	r.GET("/health", handler.HealthHandler)
	r.GET("/", handler.RootHandler)
	r.GET("/models/config", handler.GetModelConfigHandler)
	r.GET("/lang/config", handler.GetLangConfigHandler)
	r.GET("/auth/status", handler.GetAuthStatusHandler)
	r.POST("/auth/validate", handler.ValidateAuthHandler)

	mockEngine := &testutil.MockRAGEngine{}
	handler.InitRAGHandler(mockEngine)
	r.POST("/rag/query", handler.RAGQueryHandler)
	r.POST("/rag/index", handler.RAGIndexHandler)

	return r
}

func TestAPIIntegration_HealthCheck(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Equal(t, "healthy", resp["status"])
}

func TestAPIIntegration_ConfigEndpoints(t *testing.T) {
	router := setupRouter()

	tests := []struct {
		name     string
		endpoint string
		status   int
	}{
		{"Models Config", "/models/config", http.StatusOK},
		{"Lang Config", "/lang/config", http.StatusOK},
		{"Auth Status", "/auth/status", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", tt.endpoint, nil)
			router.ServeHTTP(w, req)
			assert.Equal(t, tt.status, w.Code)
		})
	}
}

func TestAPIIntegration_RAGWorkflow(t *testing.T) {
	router := setupRouter()

	// Step 1: Index documents
	indexReq := handler.IndexRequest{
		Chunks: []models.Chunk{
			{Content: "test content", Metadata: models.ChunkMetadata{FilePath: "test.go"}},
		},
	}
	body, _ := json.Marshal(indexReq)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/rag/index", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Step 2: Query documents
	queryReq := handler.QueryRequest{Query: "test"}
	body, _ = json.Marshal(queryReq)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/rag/query", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
