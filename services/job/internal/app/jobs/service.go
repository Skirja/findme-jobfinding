package jobs

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Config holds the limits and timings of the use cases.
type Config struct {
	// SkillTTL is how long a resolved skill name is cached.
	SkillTTL time.Duration
	// CommitRetries is how many background attempts follow a failed
	// entitlement commit; CommitRetryDelay is the first delay, doubled after
	// each attempt. Payment holds a reservation 10 minutes, so the retries
	// end well before that.
	CommitRetries    int
	CommitRetryDelay time.Duration
	// ExpiryInterval is how often active jobs past their deadline expire.
	ExpiryInterval time.Duration
}

// DefaultConfig returns the timings recorded in API.md §6.6–6.7.
func DefaultConfig() Config {
	return Config{
		SkillTTL:      10 * time.Minute,
		CommitRetries: 6, CommitRetryDelay: 2 * time.Second,
		ExpiryInterval: time.Hour,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store        Store
	Entitlements EntitlementService
	Skills       SkillDirectory
	// Search, Views and Logos serve the public search and detail (S7).
	Search SearchStore
	Views  ViewDedup
	Logos  LogoSigner
	// Audience opens campus_only jobs to verified students (S10).
	Audience CampusAudience
	Clock    func() time.Time
	Logger   *slog.Logger
	// Background runs f after the response (commit retries); it defaults
	// to a goroutine.
	Background func(f func())
}

// Service implements the job use cases.
type Service struct {
	cfg Config
	d   Deps

	mu     sync.Mutex
	skills map[uuid.UUID]cachedSkill

	// pending counts background commit retries; stop is closed when Run
	// ends, so they make their last attempt at once. stopMu orders
	// pending.Add against the drain, so no retry starts after it.
	pending sync.WaitGroup
	stop    chan struct{}
	stopMu  sync.Mutex
	stopped bool
}

type cachedSkill struct {
	name string
	exp  time.Time
}

// New builds the service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	if d.Background == nil {
		d.Background = func(f func()) { go f() }
	}
	return &Service{cfg: cfg, d: d, skills: map[uuid.UUID]cachedSkill{}, stop: make(chan struct{})}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

// now is the current time at the database's precision (microseconds), so
// responses and events carry the instant that is stored.
func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// scope is the caller's organization inside a transaction.
type scope struct {
	tx  Tx
	org domain.Organization
}

// within runs fn on the caller's organization. Every member manages the
// organization's jobs; a seeker or admin gets ErrRoleNotAllowed and a
// caller without an organization ErrOrganizationNotFound.
func (s *Service) within(ctx context.Context, a Actor, fn func(ctx context.Context, sc scope) error) error {
	if _, ok := domain.TypeForRole(a.Role); !ok {
		return domain.ErrRoleNotAllowed
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		m, err := tx.MemberByUser(ctx, a.UserID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrOrganizationNotFound
		}
		if err != nil {
			return err
		}
		o, err := tx.Organization(ctx, m.OrganizationID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrOrganizationNotFound
		}
		if err != nil {
			return err
		}
		return fn(ctx, scope{tx: tx, org: o})
	})
}

// skillNames resolves skill names, from the cache where possible unless
// fresh (checking new skills of a posting reads User, so a skill removed
// from the master list is refused at once).
func (s *Service) skillNames(ctx context.Context, ids []uuid.UUID, fresh bool) (map[uuid.UUID]string, error) {
	now := s.now()
	out := make(map[uuid.UUID]string, len(ids))
	var missing []uuid.UUID
	s.mu.Lock()
	for _, id := range ids {
		if c, ok := s.skills[id]; ok && !fresh && now.Before(c.exp) {
			out[id] = c.name
		} else {
			missing = append(missing, id)
		}
	}
	s.mu.Unlock()
	if len(missing) == 0 {
		return out, nil
	}
	got, err := s.d.Skills.Resolve(ctx, missing)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	for id, name := range got {
		out[id] = name
		s.skills[id] = cachedSkill{name: name, exp: now.Add(s.cfg.SkillTTL)}
	}
	s.mu.Unlock()
	return out, nil
}
