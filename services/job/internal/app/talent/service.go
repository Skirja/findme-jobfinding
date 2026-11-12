package talent

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Field codes of the invite validation (API.md §6.13, ADR-0028).
const (
	CodeJobNotFound    = "not_found"
	CodeJobNotOpen     = "not_open"
	CodeJobNotEligible = "not_eligible"
)

// Config holds the limits of the use cases.
type Config struct {
	// PlanTTL is how long a granted talent pool feature is cached per
	// organization (API.md §6.13); a refusal is not cached.
	PlanTTL time.Duration
	// InvitationTTL is how long an invitation stays open (ADR-0028).
	InvitationTTL time.Duration
	// MaxMessage bounds an invitation message in characters.
	MaxMessage int
	// ProfileTimeout bounds reading the candidates' profiles.
	ProfileTimeout time.Duration
}

// DefaultConfig returns the limits recorded in ADR-0028.
func DefaultConfig() Config {
	return Config{PlanTTL: time.Minute, InvitationTTL: 30 * 24 * time.Hour, MaxMessage: 1000, ProfileTimeout: 2 * time.Second}
}

// Deps are the ports of the service.
type Deps struct {
	Store    Store
	Profiles Profiles
	Plans    Plans
	Campus   CampusAccess
	Media    Media
	Clock    func() time.Time
	Logger   *slog.Logger
}

// Service implements the talent pool use cases.
type Service struct {
	cfg Config
	d   Deps

	mu    sync.Mutex
	plans map[uuid.UUID]time.Time
}

// New builds the service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	return &Service{cfg: cfg, d: d, plans: map[uuid.UUID]time.Time{}}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

// now is the current time at the database's precision.
func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

// jakarta is the calendar of application deadlines (FR-310).
var jakarta = time.FixedZone("WIB", 7*60*60)

// today is the current date in Asia/Jakarta, as a UTC midnight.
func (s *Service) today() time.Time {
	y, m, d := s.d.Clock().In(jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// employer runs fn for a member of a company whose plan has the talent
// pool (FR-363): any role but employer is ErrRoleNotAllowed, a caller
// without an organization ErrOrganizationNotFound, a plan without the
// feature ErrForbidden and a Payment outage ErrUnavailable. The plan is
// read before the transaction, so no database transaction waits on
// Payment.
func (s *Service) employer(ctx context.Context, a Actor, fn func(ctx context.Context, tx Tx, org domain.Organization) error) error {
	if a.Role != domain.RoleEmployer {
		return domain.ErrRoleNotAllowed
	}
	var org domain.Organization
	if err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		org, err = s.organization(ctx, tx, a)
		return err
	}); err != nil {
		return err
	}
	ok, err := s.hasTalentPool(ctx, org.ID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrForbidden
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error { return fn(ctx, tx, org) })
}

// organization is the caller's live organization.
func (s *Service) organization(ctx context.Context, tx Tx, a Actor) (domain.Organization, error) {
	m, err := tx.MemberByUser(ctx, a.UserID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}
	if err != nil {
		return domain.Organization{}, err
	}
	o, err := tx.Organization(ctx, m.OrganizationID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Organization{}, domain.ErrOrganizationNotFound
	}
	return o, err
}

// hasTalentPool reads the plan feature. A granted feature is cached
// PlanTTL per organization (API.md §6.13); a refusal is not, so a plan
// bought a moment ago unlocks the talent pool at once.
func (s *Service) hasTalentPool(ctx context.Context, orgID uuid.UUID) (bool, error) {
	now := s.d.Clock()
	s.mu.Lock()
	exp, ok := s.plans[orgID]
	s.mu.Unlock()
	if ok && now.Before(exp) {
		return true, nil
	}
	granted, err := s.d.Plans.TalentPool(ctx, orgID)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	if granted && s.cfg.PlanTTL > 0 {
		s.plans[orgID] = now.Add(s.cfg.PlanTTL)
	} else {
		delete(s.plans, orgID)
	}
	s.mu.Unlock()
	return granted, nil
}

// cleanMessage trims an invitation message; an empty one is nil. A
// message longer than MaxMessage characters is a validation error.
func (s *Service) cleanMessage(m *string) (*string, error) {
	if m == nil {
		return nil, nil
	}
	t := strings.TrimSpace(*m)
	if t == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(t) > s.cfg.MaxMessage {
		return nil, domain.Invalid("message", domain.CodeOutOfRange)
	}
	return &t, nil
}

// likePattern escapes the LIKE wildcards of a search term, so a user's %
// or _ matches itself.
func likePattern(q string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
}
