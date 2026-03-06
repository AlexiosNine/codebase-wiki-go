package handler

import (
	"net/http"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/stretchr/testify/assert"
)

func TestGetModelConfigHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/models/config", nil)

	GetModelConfigHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Contains(t, body, "providers")
		assert.Contains(t, body, "defaultProvider")
	})
}

func TestGetModelConfigHandler_ProvidersNotEmpty(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/models/config", nil)

	GetModelConfigHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		providers, ok := body["providers"].([]interface{})
		assert.True(t, ok)
		assert.Greater(t, len(providers), 0)
	})
}

func TestGetLangConfigHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/lang/config", nil)

	GetLangConfigHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGetLangConfigHandler_ReturnsValidJSON(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/lang/config", nil)

	GetLangConfigHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.NotNil(t, body)
	})
}
