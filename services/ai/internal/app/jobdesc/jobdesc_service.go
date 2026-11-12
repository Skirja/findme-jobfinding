package jobdesc

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service runs the job description generator.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service { return &Service{d: d} }

// Generate writes a description and requirements draft (FR-641, FR-642).
func (s *Service) Generate(_ context.Context, _ domain.Actor, _ domain.JobDescriptionInput, _ domain.Language) (domain.JobDescriptionDraft, error) {
	return domain.JobDescriptionDraft{}, errors.ErrUnsupported
}
