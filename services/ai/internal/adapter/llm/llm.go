// Package llm is the LLM adapter of the AI service (ADR-0024 §1–§2): an
// OpenAI-compatible chat completions client, a deterministic stub provider,
// and a Generator that validates the JSON answer against the prompt's JSON
// Schema (one retry) and caches valid answers by input hash.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Provider completes one prompt and returns the raw answer content.
// retryNote, when not empty, tells the model why its previous answer was
// rejected.
type Provider interface {
	Complete(ctx context.Context, p domain.Prompt, retryNote string) (string, error)
}

// Cache stores valid answers by input hash (ephemeral, ADR-0011).
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

// Generator runs prompts through a Provider with validation and caching.
type Generator struct {
	Provider Provider
	Cache    Cache
	// ID names the provider and model in the cache key.
	ID     string
	TTL    time.Duration
	Logger *slog.Logger
}

// Generate returns the validated JSON answer of p.
func (g *Generator) Generate(_ context.Context, _ domain.Prompt) (json.RawMessage, error) {
	return nil, errors.New("not implemented")
}
