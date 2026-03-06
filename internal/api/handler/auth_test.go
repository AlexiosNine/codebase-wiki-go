package handler

import (
	"net/http"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestGetAuthStatusHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/auth/status", nil)

	GetAuthStatusHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Contains(t, body, "auth_required")
	})
}

func TestValidateAuthHandler_ValidRequest(t *testing.T) {
	testutil.SetupTestConfig(t)
	req := models.AuthValidateRequest{Code: "test-code"}
	c, w := testutil.CreateTestContext("POST", "/auth/validate", req)

	ValidateAuthHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Contains(t, body, "success")
	})
}

func TestValidateAuthHandler_InvalidJSON(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("POST", "/auth/validate", "invalid")

	ValidateAuthHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "invalid request")
}

func TestValidateAuthHandler_EmptyCode(t *testing.T) {
	testutil.SetupTestConfig(t)
	req := models.AuthValidateRequest{Code: ""}
	c, w := testutil.CreateTestContext("POST", "/auth/validate", req)

	ValidateAuthHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Contains(t, body, "success")
	})
}
