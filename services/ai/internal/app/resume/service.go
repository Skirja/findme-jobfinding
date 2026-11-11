package resume

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service runs the resume analyzer.
type Service struct {
	cfg Config
	d   Deps
}

// New builds a Service.
func New(cfg Config, d Deps) *Service { return &Service{cfg: cfg, d: d} }

// Page is one page of analyses.
type Page struct {
	Items   []domain.ResumeAnalysis
	Total   int64
	Page    int
	PerPage int
}

var errTODO = errors.New("not implemented")

// Analyze analyzes one of the caller's resumes (FR-611–FR-617).
func (s *Service) Analyze(_ context.Context, _ domain.Actor, _ uuid.UUID, _ domain.Language) (domain.ResumeAnalysis, error) {
	return domain.ResumeAnalysis{}, errTODO
}

// List pages through the caller's analyses, newest first (FR-616).
func (s *Service) List(_ context.Context, _ domain.Actor, _ *uuid.UUID, _, _ int) (Page, error) {
	return Page{}, errTODO
}

// Get returns one of the caller's analyses (FR-616).
func (s *Service) Get(_ context.Context, _ domain.Actor, _ uuid.UUID) (domain.ResumeAnalysis, error) {
	return domain.ResumeAnalysis{}, errTODO
}
