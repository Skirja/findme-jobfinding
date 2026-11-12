// Package jobdesc is the AI job description generator (FR-641, FR-642,
// ADR-0027): an employer gives a job title and keywords, and the
// OpenAI-compatible LLM writes a description and requirements draft. Nothing
// is stored; the employer edits the draft in the job editor.
package jobdesc

import (
	"context"
	"encoding/json"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// LLM returns the schema-validated JSON answer of a prompt (the S12
// Generator: retry, validation, cache).
type LLM interface {
	Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error)
}

// Deps are the ports of the use case.
type Deps struct {
	LLM LLM
}
