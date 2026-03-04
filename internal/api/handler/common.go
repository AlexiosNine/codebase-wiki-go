package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/alexioschen/deepwiki-open-go/internal/config"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// HealthHandler handles the health check endpoint.
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, models.HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Service:   "deepwiki-api",
	})
}

// RootHandler handles the root endpoint.
func RootHandler(c *gin.Context) {
	cfg := config.Get()

	endpoints := map[string][]string{
		"Health": {"GET /health"},
		"Models": {"GET /models/config"},
		"Lang":   {"GET /lang/config"},
		"Auth":   {"GET /auth/status", "POST /auth/validate"},
		"Wiki":   {"GET /api/wiki_cache", "POST /api/wiki_cache", "DELETE /api/wiki_cache"},
		"Projects": {"GET /api/processed_projects"},
		"Export": {"POST /export/wiki"},
		"Local":  {"GET /local_repo/structure"},
		"Chat":   {"POST /chat/completions/stream"},
		"WebSocket": {"WS /ws/chat"},
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Welcome to DeepWiki Open Go API",
		"version":   "1.0.0",
		"endpoints": endpoints,
	})
}

// GetModelConfigHandler handles GET /models/config.
func GetModelConfigHandler(c *gin.Context) {
	cfg := config.Get()

	providers := make([]models.Provider, 0, len(cfg.GeneratorConfig.Providers))

	for providerID, providerDef := range cfg.GeneratorConfig.Providers {
		modelsList := make([]models.Model, 0, len(providerDef.Models))
		for modelID := range providerDef.Models {
			modelsList = append(modelsList, models.Model{
				ID:   modelID,
				Name: modelID,
			})
		}

		providers = append(providers, models.Provider{
			ID:                  providerID,
			Name:                providerID,
			Models:              modelsList,
			SupportsCustomModel: providerDef.SupportsCustomModel,
		})
	}

	c.JSON(http.StatusOK, models.ModelConfig{
		Providers:       providers,
		DefaultProvider: cfg.GeneratorConfig.DefaultProvider,
	})
}

// GetLangConfigHandler handles GET /lang/config.
func GetLangConfigHandler(c *gin.Context) {
	cfg := config.Get()
	c.JSON(http.StatusOK, cfg.LangConfig)
}

// GetAuthStatusHandler handles GET /auth/status.
func GetAuthStatusHandler(c *gin.Context) {
	cfg := config.Get()
	c.JSON(http.StatusOK, models.AuthStatus{
		AuthRequired: cfg.AuthMode,
	})
}

// ValidateAuthHandler handles POST /auth/validate.
func ValidateAuthHandler(c *gin.Context) {
	var req models.AuthValidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	cfg := config.Get()
	success := !cfg.AuthMode || cfg.AuthCode == req.Code

	c.JSON(http.StatusOK, models.AuthValidateResponse{
		Success: success,
	})
}