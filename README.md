# pgvector-demo

A Go application demonstrating vector similarity search using [pgvector](https://github.com/pgvector/pgvector) in PostgreSQL. It stores documents as 768-dimensional embeddings and performs semantic search using cosine distance.

## How it works

1. Documents are sent to the [HuggingFace Inference API](https://huggingface.co/docs/api-inference) to generate embeddings using the `BAAI/bge-base-en-v1.5` model
2. The document text and embedding vector are stored in PostgreSQL via pgvector
3. Search queries are embedded the same way, then compared against stored vectors using cosine distance (`<=>`) with an HNSW index

## Architecture

The project follows hexagonal architecture:

```
cmd/api/main.go                                  # Entry point & demo runner
internal/
  document/
    domain.go                                    # Core types (Document, SearchResult)
    service.go                                   # Business logic (Store, Search)
    repository/postgres/
      repository.go                              # PostgreSQL adapter
      migrate.go                                 # Schema & index creation
  embedding/
    port.go                                      # Embedder interface
    nomic/embedder.go                            # HuggingFace API adapter
  platform/postgres/
    connect.go                                   # Connection pool & pgvector setup
```

## Prerequisites

- Docker and Docker Compose
- A [HuggingFace API key](https://huggingface.co/settings/tokens) (free tier works)

## Getting started

1. Clone the repository:

```bash
git clone https://github.com/dominic/pgvector-demo.git
cd pgvector-demo
```

2. Create a `.env` file:

```bash
HUGGINGFACE_API_KEY=hf_your_token_here
DATABASE_URL=postgres://postgres:postgres@localhost:5433/pgvector_demo?sslmode=disable
```

3. Start the stack:

```bash
docker compose up
```

This starts PostgreSQL 16 with pgvector and runs the demo application. The app will:

- Connect to the database and create the `vector` extension
- Create the `documents` table with an HNSW index
- Store 4 example documents with their embeddings
- Search for "How does vector search work in databases?" and print the top 3 results

## Example output

```
stored id=1  "pgvector enables vector similarity search in PostgreSQL"
stored id=2  "Go is a statically typed, compiled language"
stored id=3  "Embeddings represent text as dense numerical vectors"
stored id=4  "Hexagonal architecture separates domain logic from infrastructure"

Top results for "How does vector search work in databases?":
  1. [dist=0.1842] pgvector enables vector similarity search in PostgreSQL
  2. [dist=0.3156] Embeddings represent text as dense numerical vectors
  3. [dist=0.5791] Go is a statically typed, compiled language
```

## Running locally (without Docker)

Requires Go 1.22+ and a running PostgreSQL instance with pgvector installed.

```bash
go run ./cmd/api
```

## Environment variables

| Variable | Required | Description |
|---|---|---|
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `HUGGINGFACE_API_KEY` | Yes | HuggingFace API token for generating embeddings |

## Database schema

```sql
CREATE TABLE documents (
    id        BIGSERIAL PRIMARY KEY,
    content   TEXT        NOT NULL,
    embedding vector(768)
);

CREATE INDEX documents_embedding_hnsw_idx
    ON documents USING hnsw (embedding vector_cosine_ops);
```
