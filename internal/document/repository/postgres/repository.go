package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	pgvector "github.com/pgvector/pgvector-go"

	"github.com/dominic/pgvector-demo/internal/document"
)

// Repository implements document.Repository against PostgreSQL + pgvector.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Save inserts a document and returns its generated ID.
func (r *Repository) Save(ctx context.Context, doc document.Document) (int64, error) {
	vec := pgvector.NewVector(doc.Embedding)

	var id int64
	err := r.pool.QueryRow(ctx,
		`INSERT INTO documents (content, embedding) VALUES ($1, $2) RETURNING id`,
		doc.Content, vec,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("save document: %w", err)
	}
	return id, nil
}

// Search returns the top-k documents nearest to the given embedding
// using cosine distance (<=> operator).
func (r *Repository) Search(ctx context.Context, embedding []float32, topK int) ([]document.SearchResult, error) {
	vec := pgvector.NewVector(embedding)

	rows, err := r.pool.Query(ctx, `
		SELECT id, content, embedding <=> $1 AS distance
		FROM   documents
		ORDER  BY embedding <=> $1
		LIMIT  $2
	`, vec, topK)
	if err != nil {
		return nil, fmt.Errorf("search documents: %w", err)
	}
	defer rows.Close()

	var results []document.SearchResult
	for rows.Next() {
		var (
			id       int64
			content  string
			distance float32
		)
		if err := rows.Scan(&id, &content, &distance); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		results = append(results, document.SearchResult{
			Document: document.Document{ID: id, Content: content},
			Distance: distance,
		})
	}
	return results, rows.Err()
}
