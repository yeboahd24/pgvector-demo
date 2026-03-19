package document

import (
	"context"
	"fmt"

	"github.com/dominic/pgvector-demo/internal/embedding"
)

// Service holds the core use-cases. It depends on ports (interfaces),
// never on concrete adapters — classic hexagonal.
type Service struct {
	repo     Repository
	embedder embedding.Embedder
}

func NewService(repo Repository, embedder embedding.Embedder) *Service {
	return &Service{repo: repo, embedder: embedder}
}

// Store embeds the text and persists it.
func (s *Service) Store(ctx context.Context, content string) (int64, error) {
	vecs, err := s.embedder.Embed(ctx, []string{content})
	if err != nil {
		return 0, fmt.Errorf("embed: %w", err)
	}

	return s.repo.Save(ctx, Document{
		Content:   content,
		Embedding: vecs[0],
	})
}

// Search embeds the query text and returns the top-k nearest documents.
func (s *Service) Search(ctx context.Context, query string, topK int) ([]SearchResult, error) {
	vecs, err := s.embedder.Embed(ctx, []string{query})
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	return s.repo.Search(ctx, vecs[0], topK)
}
