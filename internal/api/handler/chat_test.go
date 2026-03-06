package handler

import (
	"net/http"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestChatCompletionsHandler_MissingMessages(t *testing.T) {
	testutil.SetupTestConfig(t)
	req := models.ChatCompletionRequest{}
	c, w := testutil.CreateTestContext("POST", "/chat/completions", req)

	ChatCompletionsHandler(c)

	testutil.AssertErrorResponse(t, w, http.StatusBadRequest, "messages is required")
}

func TestChatCompletionsHandler_ValidRequest(t *testing.T) {
	testutil.SetupTestConfig(t)
	req := models.ChatCompletionRequest{
		Messages: []models.ChatMessage{
			{Role: "user", Content: "Hello"},
		},
	}
	c, w := testutil.CreateTestContext("POST", "/chat/completions", req)

	ChatCompletionsHandler(c)

	// Should not be 400 (bad request)
	assert.NotEqual(t, http.StatusBadRequest, w.Code)
}
