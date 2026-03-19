package embedding

import "context"

// Embedder is the port — domain code depends only on this interface,
// never on a concrete HTTP client or provider SDK.
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}
