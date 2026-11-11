package llm

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Stub is a deterministic provider for tests and local development.
type Stub struct{}

// Complete implements Provider.
func (Stub) Complete(_ context.Context, _ domain.Prompt, _ string) (string, error) {
	return "", errors.New("not implemented")
}
