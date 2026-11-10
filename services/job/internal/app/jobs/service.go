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
	// EntitlementTTL is how long an organization's entitlements are cached
	// (API.md §6.6: 60 s).
	EntitlementTTL time.Duration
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
		EntitlementTTL: time.Minute, SkillTTL: 10 * time.Minute,
		CommitRetries: 6, CommitRetryDelay: 2 * time.Second,
		ExpiryInterval: time.Hour,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store        Store
	Entitlements EntitlementService
	Skills       SkillDirectory
	Clock        func() time.Time
	Logger       *slog.Logger
	// Background runs f after the response (commit retries); it defaults
	// to a goroutine.
	Background func(f func())
}

// Service implements the job use cases.
type Service struct {
	cfg Config
	d   Deps

	mu     sync.Mutex
	ents   map[uuid.UUID]cachedEntitlements
	skills map[uuid.UUID]cachedSkill
}

type cachedEntitlements struct {
	v   Entitlements
	exp time.Time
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
	return &Service{cfg: cfg, d: d, ents: map[uuid.UUID]cachedEntitlements{}, skills: map[uuid.UUID]cachedSkill{}}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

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

// entitlements returns the organization's entitlements, from the 60-second
// cache unless fresh.
func (s *Service) entitlements(ctx context.Context, orgID uuid.UUID, fresh bool) (Entitlements, error) {
	now := s.now()
	if !fresh {
		s.mu.Lock()
		c, ok := s.ents[orgID]
		s.mu.Unlock()
		if ok && now.Before(c.exp) {
			return c.v, nil
		}
	}
	v, err := s.d.Entitlements.Get(ctx, orgID)
	if err != nil {
		return Entitlements{}, err
	}
	s.mu.Lock()
	s.ents[orgID] = cachedEntitlements{v: v, exp: now.Add(s.cfg.EntitlementTTL)}
	s.mu.Unlock()
	return v, nil
}

// forgetEntitlements drops the cached entitlements of an organization.
func (s *Service) forgetEntitlements(orgID uuid.UUID) {
	s.mu.Lock()
	delete(s.ents, orgID)
	s.mu.Unlock()
}

// skillNames resolves skill names, from the cache where possible.
func (s *Service) skillNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	now := s.now()
	out := make(map[uuid.UUID]string, len(ids))
	var missing []uuid.UUID
	s.mu.Lock()
	for _, id := range ids {
		if c, ok := s.skills[id]; ok && now.Before(c.exp) {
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
