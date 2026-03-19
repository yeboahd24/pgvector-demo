package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	"github.com/dominic/pgvector-demo/internal/document"
	docrepo "github.com/dominic/pgvector-demo/internal/document/repository/postgres"
	"github.com/dominic/pgvector-demo/internal/embedding/nomic"
	"github.com/dominic/pgvector-demo/internal/platform/postgres"
)

func main() {
	// Load .env if present (ignored in prod where env vars come from the runtime).
	_ = godotenv.Load()

	ctx := context.Background()

	// ── Infrastructure ────────────────────────────────────────────────────
	pool, err := postgres.NewPool(ctx, mustEnv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := docrepo.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	// ── Adapters ──────────────────────────────────────────────────────────
	embedder := nomic.New(mustEnv("HUGGINGFACE_API_KEY"))
	repo := docrepo.NewRepository(pool)

	// ── Service (domain) ──────────────────────────────────────────────────
	svc := document.NewService(repo, embedder)

	// ── Demo: store + search ──────────────────────────────────────────────
	docs := []string{
		"pgvector enables vector similarity search in PostgreSQL",
		"Go is a statically typed, compiled language",
		"Embeddings represent text as dense numerical vectors",
		"Hexagonal architecture separates domain logic from infrastructure",
	}

	for _, d := range docs {
		id, err := svc.Store(ctx, d)
		if err != nil {
			log.Fatalf("store: %v", err)
		}
		fmt.Printf("stored id=%d  %q\n", id, d)
	}

	query := "How does vector search work in databases?"
	results, err := svc.Search(ctx, query, 3)
	if err != nil {
		log.Fatalf("search: %v", err)
	}

	fmt.Printf("\nTop results for %q:\n", query)
	for i, r := range results {
		fmt.Printf("  %d. [dist=%.4f] %s\n", i+1, r.Distance, r.Document.Content)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required env var %q is not set", key)
	}
	return v
}
