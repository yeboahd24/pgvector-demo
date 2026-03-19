package nomic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const defaultModel = "BAAI/bge-base-en-v1.5"

type Embedder struct {
	apiKey string
	model  string
	client *http.Client
}

func New(apiKey string) *Embedder {
	return &Embedder{
		apiKey: apiKey,
		model:  defaultModel,
		client: &http.Client{},
	}
}

func (e *Embedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	body, err := json.Marshal(struct {
		Inputs []string `json:"inputs"`
	}{Inputs: texts})
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://router.huggingface.co/hf-inference/models/%s", e.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+e.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errBody bytes.Buffer
		errBody.ReadFrom(resp.Body)
		return nil, fmt.Errorf("nomic: unexpected status %s: %s", resp.Status, errBody.String())
	}

	var results [][]float32
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("nomic: decode response: %w", err)
	}
	return results, nil
}
