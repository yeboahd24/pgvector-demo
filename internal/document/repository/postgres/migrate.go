package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate runs idempotent DDL to set up the schema.
// For production, swap this out for a proper migration tool (goose, atlas, etc.).
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS documents (
			id        BIGSERIAL PRIMARY KEY,
			content   TEXT          NOT NULL,
			embedding vector(768)
		);

		-- HNSW index: no training step required, handles incremental inserts well.
		-- vector_cosine_ops matches the <=> operator used in search queries.
		CREATE INDEX IF NOT EXISTS documents_embedding_hnsw_idx
			ON documents
			USING hnsw (embedding vector_cosine_ops);
	`)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
