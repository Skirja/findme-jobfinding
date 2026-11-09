package organization

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Config holds the limits of the use cases.
type Config struct {
	// MaxPhotos caps the gallery of an organization (FR-223).
	MaxPhotos int
	// UploadTTL is how long a presigned upload and its ticket live.
	UploadTTL time.Duration
	// InviteTTL is how long an invitation link is valid.
	InviteTTL time.Duration
	// MailRetryDelay is the base delay between invitation email attempts.
	MailRetryDelay time.Duration
	// WebOrigin is the origin of the web app, for invitation links.
	WebOrigin string
	// MaxPendingInvitations caps the open invitations of an organization,
	// so invitations cannot be used to mail arbitrary addresses in bulk.
	MaxPendingInvitations int
}

// DefaultConfig returns the limits recorded in API.md §6.1.
func DefaultConfig() Config {
	return Config{
		MaxPhotos: 10, UploadTTL: 10 * time.Minute, InviteTTL: 7 * 24 * time.Hour, MailRetryDelay: 2 * time.Second,
		MaxPendingInvitations: 50,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store   Store
	Objects ObjectStore
	Tickets TicketStore
	Mailer  Mailer
	Clock   func() time.Time
	Logger  *slog.Logger
	// Background runs f after the response (invitation emails); it
	// defaults to a goroutine.
	Background func(f func())
}

// Service implements the organization use cases.
type Service struct {
	cfg Config
	d   Deps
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
	return &Service{cfg: cfg, d: d}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// orgType is the organization type the caller's role may own or join;
// seekers and admins get ErrRoleNotAllowed.
func orgType(a Actor) (domain.OrgType, error) {
	t, ok := domain.TypeForRole(a.Role)
	if !ok {
		return "", domain.ErrRoleNotAllowed
	}
	return t, nil
}

// access is who may run a use case on the caller's organization.
type access int

const (
	anyMember access = iota
	managers
	ownerOnly
)

func (k access) allows(t domain.OrgType, r domain.MemberRole) bool {
	switch k {
	case managers:
		return domain.CanManage(t, r)
	case ownerOnly:
		return r == domain.MemberOwner
	}
	return true
}

// scope is the caller's organization and membership inside a transaction.
type scope struct {
	tx     Tx
	org    *domain.Organization
	member domain.Member
}

// within runs fn on the caller's organization. With lock the organization
// row is read FOR UPDATE. A caller without an organization gets
// ErrOrganizationNotFound; a member role below need gets ErrForbidden.
func (s *Service) within(ctx context.Context, a Actor, need access, lock bool, fn func(ctx context.Context, sc *scope) error) error {
	if _, err := orgType(a); err != nil {
		return err
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		m, err := tx.MemberByUser(ctx, a.UserID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrOrganizationNotFound
		}
		if err != nil {
			return err
		}
		read := tx.Organization
		if lock {
			read = tx.LockOrganization
		}
		o, err := read(ctx, m.OrganizationID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrOrganizationNotFound
		}
		if err != nil {
			return err
		}
		if !need.allows(o.Type, m.Role) {
			return domain.ErrForbidden
		}
		return fn(ctx, &scope{tx: tx, org: &o, member: m})
	})
}

// mutate runs fn on the caller's locked organization, validates the result
// and writes it.
func (s *Service) mutate(ctx context.Context, a Actor, need access, fn func(ctx context.Context, sc *scope) error) (View, error) {
	var (
		org  domain.Organization
		role domain.MemberRole
	)
	err := s.within(ctx, a, need, true, func(ctx context.Context, sc *scope) error {
		if err := fn(ctx, sc); err != nil {
			return err
		}
		domain.Normalize(sc.org)
		if err := domain.ValidateOrganization(*sc.org); err != nil {
			return err
		}
		sc.org.UpdatedAt = s.now()
		if err := sc.tx.UpdateOrganization(ctx, *sc.org, sc.org.UpdatedAt); err != nil {
			return err
		}
		org, role = *sc.org, sc.member.Role
		return nil
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, org, role)
}

// deleteObject removes an object; a failure is logged, not returned.
func (s *Service) deleteObject(ctx context.Context, kind UploadKind, key string) {
	if err := s.d.Objects.Delete(ctx, kind, key); err != nil {
		s.d.Logger.WarnContext(ctx, "delete object failed", "kind", kind, "error", err)
	}
}
