package llm

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// OpenAI is a client of an OpenAI-compatible chat completions endpoint.
type OpenAI struct {
	BaseURL   string
	APIKey    string
	Model     string
	Timeout   time.Duration
	MaxTokens int
	Attempts  int
	Backoff   []time.Duration
	HTTP      *http.Client
}

// Complete implements Provider.
func (c *OpenAI) Complete(_ context.Context, _ domain.Prompt, _ string) (string, error) {
	return "", errors.New("not implemented")
}
