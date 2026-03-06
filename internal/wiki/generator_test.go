package wiki

import (
	"context"
	"testing"

	"github.com/alexioschen/deepwiki-open-go/internal/llm"
	"github.com/alexioschen/deepwiki-open-go/internal/models"
	"github.com/stretchr/testify/assert"
)

type mockProvider struct{}

func (m *mockProvider) Name() string { return "mock" }
func (m *mockProvider) Models() []string { return []string{"test"} }

func (m *mockProvider) Chat(ctx context.Context, messages []models.ChatMessage, opts ...llm.Option) (*models.ChatCompletionResponse, error) {
	return &models.ChatCompletionResponse{
		ID:      "test",
		Created: 123,
		Model:   "test",
		Choices: []models.ChatChoice{
			{Index: 0, Message: models.ChatMessage{Role: "assistant", Content: "Test content"}},
		},
	}, nil
}

func (m *mockProvider) ChatStream(ctx context.Context, messages []models.ChatMessage, opts ...llm.Option) (<-chan models.StreamChunk, error) {
	ch := make(chan models.StreamChunk, 1)
	close(ch)
	return ch, nil
}

func TestNewGenerator(t *testing.T) {
	provider := &mockProvider{}
	gen := NewGenerator(provider)
	assert.NotNil(t, gen)
}

func TestGenerate(t *testing.T) {
	provider := &mockProvider{}
	gen := NewGenerator(provider)

	req := &GenerateRequest{
		RepoURL:  "https://github.com/test/repo",
		Sections: []string{"Overview"},
	}

	wiki, err := gen.Generate(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, wiki)
	assert.Equal(t, req.RepoURL, wiki.RepoURL)
	assert.Len(t, wiki.Sections, 1)
}
