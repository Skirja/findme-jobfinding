// Package admin holds the account administration use cases that Admin
// calls over gRPC (SRS FR-701-FR-707, ADR-0029): list, detail, suspend,
// ban, restore and soft delete of accounts, and the user totals of the
// admin dashboard. Every use case first checks that the acting user is a
// live admin account.
package admin

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// Errors of the admin use cases; an unknown or deleted target account is
// domain.ErrNotFound.
var (
	// ErrInvalidArgument is a malformed or out-of-range input.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrPermissionDenied means the actor is not a live admin account.
	ErrPermissionDenied = errors.New("actor is not a live admin account")
	// ErrInvalidState means the action is not allowed on the account: its
	// status forbids it, it is an admin account or it is the actor itself.
	ErrInvalidState = errors.New("action not allowed in the account's state")
)

// Limits of the inputs (ADR-0029 §2, API.md §10.2).
const (
	MaxReasonLength = 500
	MinDurationDays = 1
	MaxDurationDays = 365
	MaxQueryLength  = 100
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Sort is an order of the user list.
type Sort string

// Sorts of the user list.
const (
	SortCreatedDesc   Sort = "created_at:desc"
	SortCreatedAsc    Sort = "created_at:asc"
	SortLastLoginDesc Sort = "last_login_at:desc"
	SortEmailAsc      Sort = "email:asc"
)

// statusDeleted is the list filter of soft-deleted accounts.
const statusDeleted = "deleted"

// Reasons of findme.auth.session_revoked.v1 for the admin actions. A
// deletion has no reason of its own in the event schema, so it uses
// revoke_all.
const (
	reasonSuspended = "suspended"
	reasonBanned    = "banned"
	reasonDeleted   = "revoke_all"
)

// StatusChange is a new moderation status of an account.
type StatusChange struct {
	UserID         uuid.UUID
	Status         domain.Status
	SuspendedUntil *time.Time
	Reason         *string
	At             time.Time
}

// ListQuery is one page of the user list. Nil filters match anything;
// Deleted lists only soft-deleted accounts, otherwise only live ones.
// Status matches the effective status at Now (a lapsed suspension is
// active). EmailPattern is an ILIKE pattern with `\` as escape.
type ListQuery struct {
	Role         *domain.Role
	Status       *domain.Status
	Deleted      bool
	EmailPattern *string
	Sort         Sort
	Offset       int32
	Limit        int32
	Now          time.Time
}

// UserCounts are the raw user counters of one day.
type UserCounts struct {
	// Live is the number of live (not deleted) accounts per role.
	Live map[domain.Role]int64
	// New is the number of accounts created in the day per role.
	New map[domain.Role]int64
	// Suspended and Banned count live accounts in that state now.
	Suspended int64
	Banned    int64
}

// Tx is the unit of work of the admin use cases: the Auth transaction plus
// the administration reads and writes.
type Tx interface {
	auth.Tx
	// LockUser reads an account, deleted or not, and locks its row.
	LockUser(ctx context.Context, id uuid.UUID) (domain.User, error)
	// SetUserStatus changes the status of a live account.
	SetUserStatus(ctx context.Context, c StatusChange) error
	// SoftDeleteUser sets deleted_at of a live account.
	SoftDeleteUser(ctx context.Context, id uuid.UUID, at time.Time) error
	// ListUsers returns one page and the number of matching accounts.
	ListUsers(ctx context.Context, q ListQuery) ([]domain.User, int64, error)
	// UserCounts counts accounts for the day [dayStart, dayEnd).
	UserCounts(ctx context.Context, dayStart, dayEnd, now time.Time) (UserCounts, error)
}

// Store runs fn in one database transaction.
type Store interface {
	InAdminTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Sessions revokes the sessions of an account inside a transaction and
// sets the revoked-sid markers after it commits (implemented by
// *auth.Service).
type Sessions interface {
	RevokeAllInTx(ctx context.Context, tx auth.Tx, userID uuid.UUID, reason string) ([]uuid.UUID, error)
	MarkRevoked(ctx context.Context, families []uuid.UUID)
}

// Deps are the ports of the service.
type Deps struct {
	Store    Store
	Sessions Sessions
	Clock    func() time.Time
}

// Service implements the admin use cases.
type Service struct{ d Deps }

// New creates the service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	return &Service{d: d}
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

// requireAdmin checks that actorID is a live admin account.
func requireAdmin(ctx context.Context, tx Tx, actorID uuid.UUID) error {
	a, err := tx.UserByID(ctx, actorID)
	if errors.Is(err, domain.ErrNotFound) {
		return ErrPermissionDenied
	}
	if err != nil {
		return err
	}
	if a.Role != domain.RoleAdmin || !a.Available() {
		return ErrPermissionDenied
	}
	return nil
}

// view is the account as reported to Admin: a lapsed suspension reads as
// active (ADR-0029 §3).
func view(u domain.User, now time.Time) domain.User {
	if u.SuspensionLapsed(now) {
		return u.Reactivated()
	}
	return u
}

// GetUser returns one account, soft-deleted ones included (FR-703).
func (s *Service) GetUser(ctx context.Context, actorID, userID uuid.UUID) (domain.User, error) {
	now := s.now()
	var u domain.User
	err := s.d.Store.InAdminTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := requireAdmin(ctx, tx, actorID); err != nil {
			return err
		}
		var err error
		u, err = tx.UserByID(ctx, userID)
		return err
	})
	if err != nil {
		return domain.User{}, err
	}
	return view(u, now), nil
}

// ListInput is a request for one page of the user list (FR-702).
type ListInput struct {
	// Role, Status, Query and Sort are empty for no filter and the default
	// order. Status is active, suspended, banned or deleted.
	Role, Status, Query, Sort string
	// PageToken is the decimal offset of the first row ("" for 0).
	PageToken string
	// PageSize is 0 for the default; larger than MaxPageSize is capped.
	PageSize int32
}

// Page is one page of the user list.
type Page struct {
	Users []domain.User
	Total int64
	// NextPageToken is the offset of the next page; empty on the last.
	NextPageToken string
}

// ListUsers lists accounts with filters, email search, sort and offset
// pages (FR-702, ADR-0029 §2, §9).
func (s *Service) ListUsers(ctx context.Context, actorID uuid.UUID, in ListInput) (Page, error) {
	now := s.now()
	q, err := listQuery(in, now)
	if err != nil {
		return Page{}, err
	}
	var (
		users []domain.User
		total int64
	)
	err = s.d.Store.InAdminTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := requireAdmin(ctx, tx, actorID); err != nil {
			return err
		}
		var err error
		users, total, err = tx.ListUsers(ctx, q)
		return err
	})
	if err != nil {
		return Page{}, err
	}
	p := Page{Users: make([]domain.User, len(users)), Total: total}
	for i, u := range users {
		p.Users[i] = view(u, now)
	}
	if next := int64(q.Offset) + int64(q.Limit); next < total {
		p.NextPageToken = strconv.FormatInt(next, 10)
	}
	return p, nil
}

func listQuery(in ListInput, now time.Time) (ListQuery, error) {
	q := ListQuery{Sort: SortCreatedDesc, Limit: DefaultPageSize, Now: now}
	if in.Role != "" {
		r := domain.Role(in.Role)
		if !r.SelfService() && r != domain.RoleAdmin {
			return q, ErrInvalidArgument
		}
		q.Role = &r
	}
	switch in.Status {
	case "":
	case statusDeleted:
		q.Deleted = true
	case string(domain.StatusActive), string(domain.StatusSuspended), string(domain.StatusBanned):
		st := domain.Status(in.Status)
		q.Status = &st
	default:
		return q, ErrInvalidArgument
	}
	if query := domain.NormalizeEmail(in.Query); query != "" {
		if utf8.RuneCountInString(query) > MaxQueryLength {
			return q, ErrInvalidArgument
		}
		p := "%" + escapeLike(query) + "%"
		q.EmailPattern = &p
	}
	switch Sort(in.Sort) {
	case "":
	case SortCreatedDesc, SortCreatedAsc, SortLastLoginDesc, SortEmailAsc:
		q.Sort = Sort(in.Sort)
	default:
		return q, ErrInvalidArgument
	}
	switch {
	case in.PageSize < 0:
		return q, ErrInvalidArgument
	case in.PageSize > MaxPageSize:
		q.Limit = MaxPageSize
	case in.PageSize > 0:
		q.Limit = in.PageSize
	}
	if in.PageToken != "" {
		off, err := strconv.ParseInt(in.PageToken, 10, 32)
		if err != nil || off < 0 {
			return q, ErrInvalidArgument
		}
		q.Offset = int32(off)
	}
	return q, nil
}

// escapeLike makes s match literally in a LIKE pattern with `\` as escape.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// validReason trims a moderation reason and checks its length (1-500
// characters).
func validReason(reason string) (string, error) {
	r := strings.TrimSpace(reason)
	if r == "" || utf8.RuneCountInString(r) > MaxReasonLength {
		return "", ErrInvalidArgument
	}
	return r, nil
}

// SuspendUser suspends an account for days and revokes its sessions
// (FR-704). Allowed from active or suspended; a new suspension replaces
// the end and the reason.
func (s *Service) SuspendUser(ctx context.Context, actorID, userID uuid.UUID, reason string, days int) (domain.User, error) {
	r, err := validReason(reason)
	if err != nil {
		return domain.User{}, err
	}
	if days < MinDurationDays || days > MaxDurationDays {
		return domain.User{}, ErrInvalidArgument
	}
	return s.moderate(ctx, actorID, userID, func(u domain.User, now time.Time) (StatusChange, string, error) {
		if u.EffectiveStatus(now) == domain.StatusBanned {
			return StatusChange{}, "", ErrInvalidState
		}
		until := now.Add(time.Duration(days) * 24 * time.Hour)
		return StatusChange{Status: domain.StatusSuspended, SuspendedUntil: &until, Reason: &r}, reasonSuspended, nil
	})
}

// BanUser bans an account and revokes its sessions (FR-705). Allowed from
// active or suspended.
func (s *Service) BanUser(ctx context.Context, actorID, userID uuid.UUID, reason string) (domain.User, error) {
	r, err := validReason(reason)
	if err != nil {
		return domain.User{}, err
	}
	return s.moderate(ctx, actorID, userID, func(u domain.User, now time.Time) (StatusChange, string, error) {
		if u.EffectiveStatus(now) == domain.StatusBanned {
			return StatusChange{}, "", ErrInvalidState
		}
		return StatusChange{Status: domain.StatusBanned, Reason: &r}, reasonBanned, nil
	})
}

// RestoreUser lifts a suspension or a ban (FR-706).
func (s *Service) RestoreUser(ctx context.Context, actorID, userID uuid.UUID) (domain.User, error) {
	return s.moderate(ctx, actorID, userID, func(u domain.User, now time.Time) (StatusChange, string, error) {
		if u.EffectiveStatus(now) == domain.StatusActive {
			return StatusChange{}, "", ErrInvalidState
		}
		return StatusChange{Status: domain.StatusActive}, "", nil
	})
}

// moderate runs a status change of a live non-admin account other than the
// actor; decide returns the change and the session revocation reason (""
// keeps the sessions). The status and the revocation share one
// transaction; the markers are set after the commit.
func (s *Service) moderate(ctx context.Context, actorID, userID uuid.UUID,
	decide func(u domain.User, now time.Time) (StatusChange, string, error),
) (domain.User, error) {
	now := s.now()
	var (
		out      domain.User
		families []uuid.UUID
	)
	err := s.d.Store.InAdminTx(ctx, func(ctx context.Context, tx Tx) error {
		u, err := s.target(ctx, tx, actorID, userID)
		if err != nil {
			return err
		}
		c, reason, err := decide(u, now)
		if err != nil {
			return err
		}
		c.UserID, c.At = u.ID, now
		if err := tx.SetUserStatus(ctx, c); err != nil {
			return err
		}
		if reason != "" {
			if families, err = s.d.Sessions.RevokeAllInTx(ctx, tx, u.ID, reason); err != nil {
				return err
			}
		}
		u.Status, u.SuspendedUntil, u.StatusReason, u.UpdatedAt = c.Status, c.SuspendedUntil, c.Reason, now
		out = u
		return nil
	})
	if err != nil {
		return domain.User{}, err
	}
	s.markRevoked(ctx, families)
	return out, nil
}

// markRevoked sets the revoked-sid markers after the commit. The revocation
// has committed, so a caller that goes away now must not skip the markers:
// they run on a context that is not cancelled with the request.
func (s *Service) markRevoked(ctx context.Context, families []uuid.UUID) {
	s.d.Sessions.MarkRevoked(context.WithoutCancel(ctx), families)
}

// target checks the actor and locks the target account: it must exist, be
// live, not be an admin account and not be the actor.
func (s *Service) target(ctx context.Context, tx Tx, actorID, userID uuid.UUID) (domain.User, error) {
	if err := requireAdmin(ctx, tx, actorID); err != nil {
		return domain.User{}, err
	}
	u, err := tx.LockUser(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	if u.DeletedAt != nil {
		return domain.User{}, domain.ErrNotFound
	}
	if u.ID == actorID || u.Role == domain.RoleAdmin {
		return domain.User{}, ErrInvalidState
	}
	return u, nil
}

// DeleteUser soft-deletes an account, revokes its sessions and publishes
// findme.user.deleted.v1 with deleted_by admin (FR-707).
func (s *Service) DeleteUser(ctx context.Context, actorID, userID uuid.UUID) (domain.User, error) {
	now := s.now()
	var (
		out      domain.User
		families []uuid.UUID
	)
	err := s.d.Store.InAdminTx(ctx, func(ctx context.Context, tx Tx) error {
		u, err := s.target(ctx, tx, actorID, userID)
		if err != nil {
			return err
		}
		if err := tx.SoftDeleteUser(ctx, u.ID, now); err != nil {
			return err
		}
		if families, err = s.d.Sessions.RevokeAllInTx(ctx, tx, u.ID, reasonDeleted); err != nil {
			return err
		}
		if err := tx.AddEvent(ctx, outbox.Event{
			Subject: "findme.user.deleted.v1", AggregateType: "user", AggregateID: u.ID,
			Data: map[string]string{
				"user_id": u.ID.String(), "role": string(u.Role), "deleted_by": "admin", "deleted_at": now.Format(time.RFC3339Nano),
			},
		}); err != nil {
			return err
		}
		u.DeletedAt, u.UpdatedAt = &now, now
		out = view(u, now)
		return nil
	})
	if err != nil {
		return domain.User{}, err
	}
	s.markRevoked(ctx, families)
	return out, nil
}

// RoleCount is a number of accounts with one role.
type RoleCount struct {
	Role  domain.Role
	Count int64
}

// Stats are the user figures of one UTC day (FR-701, ADR-0029 §8).
type Stats struct {
	TotalUsers     int64
	UsersByRole    []RoleCount
	NewUsersByRole []RoleCount
	Suspended      int64
	Banned         int64
}

// roles is the order of the per-role counts.
var roles = []domain.Role{domain.RoleSeeker, domain.RoleEmployer, domain.RoleCampus, domain.RoleAdmin}

// ScheduledRunActor is the actor of the Admin service's own scheduled run:
// its platform stats aggregator calls DailyStats with the nil UUID
// (ADR-0030 §4). Only Admin can reach AdminUserService (caller allowlist,
// TDD §4.2), so the nil actor needs no account.
var ScheduledRunActor = uuid.Nil

// DailyStats returns the live user totals and the counters of date, a UTC
// day YYYY-MM-DD. The actor is a live admin account or ScheduledRunActor.
func (s *Service) DailyStats(ctx context.Context, actorID uuid.UUID, date string) (Stats, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return Stats{}, ErrInvalidArgument
	}
	now := s.now()
	var c UserCounts
	err = s.d.Store.InAdminTx(ctx, func(ctx context.Context, tx Tx) error {
		if actorID != ScheduledRunActor {
			if err := requireAdmin(ctx, tx, actorID); err != nil {
				return err
			}
		}
		var err error
		c, err = tx.UserCounts(ctx, day, day.AddDate(0, 0, 1), now)
		return err
	})
	if err != nil {
		return Stats{}, err
	}
	st := Stats{Suspended: c.Suspended, Banned: c.Banned}
	for _, r := range roles {
		st.UsersByRole = append(st.UsersByRole, RoleCount{Role: r, Count: c.Live[r]})
		st.NewUsersByRole = append(st.NewUsersByRole, RoleCount{Role: r, Count: c.New[r]})
		st.TotalUsers += c.Live[r]
	}
	return st, nil
}
