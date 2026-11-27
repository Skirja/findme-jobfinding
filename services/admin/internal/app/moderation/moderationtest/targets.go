package moderationtest

import (
	"context"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Targets is a fake of the report target lookups (U6, H-11): Job
// GetJobSummaries and GetOrganizationSummaries and User GetUserSummaries.
// Only the ids present in the maps are returned, like the real RPCs, which
// leave out unknown or deleted targets. Err, when set for a method name, is
// returned by that method.
type Targets struct {
	mu    sync.Mutex
	Jobs  map[uuid.UUID]domain.JobSummary
	Orgs  map[uuid.UUID]domain.OrganizationSummary
	Users map[uuid.UUID]domain.UserSummary
	Err   map[string]error
	// Asked records the ids of each call, per method name.
	Asked map[string][][]uuid.UUID
}

var (
	_ moderation.JobTargets  = (*Targets)(nil)
	_ moderation.UserTargets = (*Targets)(nil)
)

// NewTargets returns an empty fake.
func NewTargets() *Targets {
	return &Targets{
		Jobs: map[uuid.UUID]domain.JobSummary{}, Orgs: map[uuid.UUID]domain.OrganizationSummary{},
		Users: map[uuid.UUID]domain.UserSummary{}, Err: map[string]error{}, Asked: map[string][][]uuid.UUID{},
	}
}

// Calls returns the recorded ids of method m.
func (f *Targets) Calls(m string) [][]uuid.UUID {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.Asked[m])
}

// CallCount is the number of calls over every method.
func (f *Targets) CallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.Asked {
		n += len(c)
	}
	return n
}

func lookup[T any](f *Targets, m string, ids []uuid.UUID, known map[uuid.UUID]T) ([]T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Asked[m] = append(f.Asked[m], slices.Clone(ids))
	if err := f.Err[m]; err != nil {
		return nil, err
	}
	var out []T
	for _, id := range ids {
		if v, ok := known[id]; ok {
			out = append(out, v)
		}
	}
	return out, nil
}

// JobSummaries implements moderation.JobTargets.
func (f *Targets) JobSummaries(_ context.Context, ids []uuid.UUID) ([]domain.JobSummary, error) {
	return lookup(f, "JobSummaries", ids, f.Jobs)
}

// OrganizationSummaries implements moderation.JobTargets.
func (f *Targets) OrganizationSummaries(_ context.Context, ids []uuid.UUID) ([]domain.OrganizationSummary, error) {
	return lookup(f, "OrganizationSummaries", ids, f.Orgs)
}

// UserSummaries implements moderation.UserTargets.
func (f *Targets) UserSummaries(_ context.Context, ids []uuid.UUID) ([]domain.UserSummary, error) {
	return lookup(f, "UserSummaries", ids, f.Users)
}
