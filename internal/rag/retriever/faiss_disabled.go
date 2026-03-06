// +build !faiss

package retriever

import (
	"context"
	"fmt"

	"github.com/alexioschen/deepwiki-open-go/internal/models"
)

// NewFaissRetriever 在未启用 FAISS 时返回错误
func NewFaissRetriever(config Config) (Retriever, error) {
	return nil, fmt.Errorf("FAISS support not enabled (build with -tags faiss)")
}

// FaissRetriever 占位类型
type FaissRetriever struct{}

func (r *FaissRetriever) Add(ctx context.Context, chunks []models.Chunk, embeddings [][]float32) error {
	return fmt.Errorf("FAISS not enabled")
}

func (r *FaissRetriever) Search(ctx context.Context, queryEmbedding []float32, k int) ([]SearchResult, error) {
	return nil, fmt.Errorf("FAISS not enabled")
}

func (r *FaissRetriever) SearchWithFilter(ctx context.Context, queryEmbedding []float32, k int, filter MetadataFilter) ([]SearchResult, error) {
	return nil, fmt.Errorf("FAISS not enabled")
}

func (r *FaissRetriever) Delete(ctx context.Context, chunkIDs []string) error {
	return fmt.Errorf("FAISS not enabled")
}

func (r *FaissRetriever) Save(path string) error {
	return fmt.Errorf("FAISS not enabled")
}

func (r *FaissRetriever) Load(path string) error {
	return fmt.Errorf("FAISS not enabled")
}

func (r *FaissRetriever) Count() int {
	return 0
}

func (r *FaissRetriever) Dimension() int {
	return 0
}

func (r *FaissRetriever) Type() string {
	return "faiss"
}

func (r *FaissRetriever) Clear() error {
	return fmt.Errorf("FAISS not enabled")
}
