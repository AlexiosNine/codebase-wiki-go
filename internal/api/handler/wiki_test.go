package handler

import (
	"net/http"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/api/handler/testutil"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestWikiGenerateHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("POST", "/api/wiki/generate", map[string]string{"repo_url": "test"})

	WikiGenerateHandler(c)

	assert.Equal(t, http.StatusNotImplemented, w.Code)
}

func TestWikiGetHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/api/wiki/test-id", nil)
	c.Params = []gin.Param{{Key: "id", Value: "test-id"}}

	WikiGetHandler(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWikiDeleteHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("DELETE", "/api/wiki/test-id", nil)
	c.Params = []gin.Param{{Key: "id", Value: "test-id"}}

	WikiDeleteHandler(c)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestWikiListHandler(t *testing.T) {
	testutil.SetupTestConfig(t)
	c, w := testutil.CreateTestContext("GET", "/api/wiki", nil)

	WikiListHandler(c)

	testutil.AssertJSONResponse(t, w, http.StatusOK, func(body map[string]interface{}) {
		assert.Contains(t, body, "data")
	})
}
