package applications

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Event subjects (API.md §14).
const (
	SubjectApplicationSubmitted     = "findme.application.submitted.v1"
	SubjectApplicationStatusChanged = "findme.application.status_changed.v1"
)

// Config holds the limits of the use cases.
type Config struct {
	// MaxResumeBytes bounds the resume download of a snapshot.
	MaxResumeBytes int64
	// ProfileTimeout bounds reading the applicants' profiles.
	ProfileTimeout time.Duration
	// PlanTTL is how long an organization's analytics feature is cached
	// (API.md §6.13).
	PlanTTL time.Duration
	// SweepInterval is how often resume copies without an application are
	// removed; SweepGrace is how old a copy must be first, well beyond the
	// longest apply, so a copy whose row is still being written is kept.
	SweepInterval, SweepGrace time.Duration
}

// DefaultConfig returns the limits recorded in ADR-0020.
func DefaultConfig() Config {
	return Config{
		MaxResumeBytes: 5 << 20, ProfileTimeout: 2 * time.Second, PlanTTL: time.Minute,
		SweepInterval: time.Hour, SweepGrace: time.Hour,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store    Store
	Resumes  ResumeSource
	Files    SnapshotFiles
	Profiles ProfileDirectory
	// Skills names the skills of the applicants' badges (FR-340).
	Skills SkillCatalog
	Media  MediaSigner
	Plans  PlanFeatures
	// Campus checks a student's access to campus_only jobs (S10).
	Campus CampusAccess
	Clock  func() time.Time
	Logger *slog.Logger
}

// Service implements the application use cases.
type Service struct {
	cfg Config
	d   Deps

	mu    sync.Mutex
	plans map[uuid.UUID]cachedPlan

	// inflight joins copies of one apply sent at the same time.
	inflight singleflight.Group
}

type cachedPlan struct {
	analytics bool
	exp       time.Time
}

// New builds the service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	return &Service{cfg: cfg, d: d, plans: map[uuid.UUID]cachedPlan{}}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

// now is the current time at the database's precision.
func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// seeker refuses every role but seeker.
func seeker(a Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// member runs fn on the caller's organization. Every member of a company
// or campus tracks its applicants (ADR-0020); a seeker or admin gets
// ErrRoleNotAllowed and a caller without an organization
// ErrOrganizationNotFound.
func (s *Service) member(ctx context.Context, a Actor, fn func(ctx context.Context, tx Tx, org domain.Organization) error) error {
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
		return fn(ctx, tx, o)
	})
}

// signedLogo presigns an organization logo; a signing failure shows no
// logo instead of failing the read.
func (s *Service) signedLogo(ctx context.Context, key *string) *string {
	if key == nil {
		return nil
	}
	u, err := s.d.Media.LogoURL(ctx, *key)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "logo presign failed", "error", err.Error())
		return nil
	}
	return &u
}
