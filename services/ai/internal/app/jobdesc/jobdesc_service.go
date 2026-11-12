package jobdesc

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service runs the job description generator.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service { return &Service{d: d} }

// Generate writes a description and requirements draft from a job title and
// keywords (FR-641) through the OpenAI-compatible LLM (FR-642), in lang.
// Only employers may call it; the input is normalized and checked before
// the LLM is called; nothing is stored (ADR-0027).
func (s *Service) Generate(ctx context.Context, a domain.Actor, in domain.JobDescriptionInput, lang domain.Language) (domain.JobDescriptionDraft, error) {
	if a.Role != domain.RoleEmployer {
		return domain.JobDescriptionDraft{}, domain.ErrRoleNotAllowed
	}
	in, err := domain.NormalizeJobDescriptionInput(in)
	if err != nil {
		return domain.JobDescriptionDraft{}, err
	}
	p, err := Prompt(in, lang)
	if err != nil {
		return domain.JobDescriptionDraft{}, err
	}
	raw, err := s.d.LLM.Generate(ctx, p)
	if err != nil {
		return domain.JobDescriptionDraft{}, err
	}
	var ans answer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return domain.JobDescriptionDraft{}, fmt.Errorf("%w: %w", domain.ErrLLMFailed, err)
	}
	if err := check(raw); err != nil {
		return domain.JobDescriptionDraft{}, fmt.Errorf("%w: %w", domain.ErrLLMFailed, err)
	}
	return domain.JobDescriptionDraft{
		Description: clean(ans.Description), Requirements: clean(ans.Requirements), Language: lang,
	}, nil
}
