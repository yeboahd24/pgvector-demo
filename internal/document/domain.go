package document

import "context"

// Document is the core domain type.
type Document struct {
	ID        int64
	Content   string
	Embedding []float32
}

// SearchResult pairs a document with its similarity distance.
type SearchResult struct {
	Document Document
	Distance float32 // cosine distance: 0 = identical, 2 = opposite
}

// Repository is the storage port — implemented by the postgres adapter.
type Repository interface {
	Save(ctx context.Context, doc Document) (int64, error)
	Search(ctx context.Context, embedding []float32, topK int) ([]SearchResult, error)
}
