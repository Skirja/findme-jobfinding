package recommend

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service serves job recommendations.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Service{d: d}
}

// Query selects a page of recommendations.
type Query struct {
	Limit    int
	MinScore float64
	Cursor   string
	Lang     domain.Language
}

// View is one recommendation as served: the reasons rendered in the
// request language and the organization logo presigned.
type View struct {
	domain.Recommendation
	ReasonTexts []string
	LogoURL     string
}

// Page is one page of recommendations.
type Page struct {
	Items      []View
	NextCursor string
	HasMore    bool
	Limit      int
}

// List returns a page of the caller's recommendations.
func (s *Service) List(_ context.Context, _ domain.Actor, _ Query) (Page, error) {
	return Page{}, nil
}

// Dismiss hides one of the caller's recommendations (FR-605).
func (s *Service) Dismiss(_ context.Context, _ domain.Actor, _ uuid.UUID) error {
	return nil
}
