package career

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service runs the career guide.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service { return &Service{d: d} }

// Page is one page of career paths.
type Page struct {
	Items   []domain.CareerPath
	Total   int64
	Page    int
	PerPage int
}

var errTODO = errors.New("not implemented")

// Guide generates and stores a career path for a target role (FR-621–FR-625).
func (s *Service) Guide(_ context.Context, _ domain.Actor, _ string, _ domain.Language) (domain.CareerPath, error) {
	return domain.CareerPath{}, errTODO
}

// SkillGap analyzes the skill gap for a target role without storing it.
func (s *Service) SkillGap(_ context.Context, _ domain.Actor, _ string, _ domain.Language) (domain.SkillGap, error) {
	return domain.SkillGap{}, errTODO
}

// List pages through the caller's career paths, newest first (FR-625).
func (s *Service) List(_ context.Context, _ domain.Actor, _, _ int) (Page, error) {
	return Page{}, errTODO
}

// Get returns one of the caller's career paths (FR-625).
func (s *Service) Get(_ context.Context, _ domain.Actor, _ uuid.UUID) (domain.CareerPath, error) {
	return domain.CareerPath{}, errTODO
}
