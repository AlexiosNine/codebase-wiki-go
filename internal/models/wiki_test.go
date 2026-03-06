package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiPageJSON(t *testing.T) {
	page := WikiPage{
		ID:         "intro",
		Title:      "Introduction",
		Content:    "# Welcome",
		FilePaths:  []string{"README.md"},
		Importance: "high",
	}

	data, err := json.Marshal(page)
	assert.NoError(t, err)
	assert.Contains(t, string(data), "intro")

	var decoded WikiPage
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, page.ID, decoded.ID)
}

func TestWikiStructure(t *testing.T) {
	wiki := WikiStructure{
		ID:          "test-wiki",
		Title:       "Test Wiki",
		Description: "Test",
		Pages:       []WikiPage{{ID: "p1", Title: "Page 1"}},
	}

	assert.Equal(t, "test-wiki", wiki.ID)
	assert.Len(t, wiki.Pages, 1)
}
