// Package career is the career guide and skill gap use case (FR-621–FR-625,
// ADR-0024 §7–§9): it compares the seeker's profile skills with the skills
// the LLM names for a target role, and stores the generated career path.
package career

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// ProfileSkill is one skill on the seeker's profile.
type ProfileSkill struct {
	Name  string
	Level string
}

// Profiles reads the seeker's profile skills; an unreachable User is
// domain.ErrUnavailable.
type Profiles interface {
	Skills(ctx context.Context, userID uuid.UUID) ([]ProfileSkill, error)
}

// LLM returns the schema-validated JSON answer of a prompt.
type LLM interface {
	Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error)
}

// Store persists career paths. GetCareerPath of another user's path is
// domain.ErrNotFound.
type Store interface {
	SaveCareerPath(ctx context.Context, p domain.CareerPath) error
	ListCareerPaths(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.CareerPath, int64, error)
	GetCareerPath(ctx context.Context, userID, id uuid.UUID) (domain.CareerPath, error)
}

// Deps are the ports of the use case.
type Deps struct {
	Profiles Profiles
	LLM      LLM
	Store    Store
	Clock    func() time.Time
	Logger   *slog.Logger
}
