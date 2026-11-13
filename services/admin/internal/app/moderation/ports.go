// Package moderation holds the admin use cases of S17: the dashboard
// (FR-701), user management (FR-702–FR-707), organization verification
// (FR-708–FR-710), job moderation (FR-711–FR-713) and the moderation log
// (FR-721), per ADR-0029. Reads and changes of other services' data go
// through their gRPC APIs; Admin records each change in its own log.
package moderation

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Users is Auth AdminUserService. Errors are domain errors: ErrNotFound,
// ErrInvalidState, ErrForbidden, ErrInvalidArgument or ErrUnavailable.
type Users interface {
	List(ctx context.Context, adminID uuid.UUID, f domain.UserFilter, offset int64, limit int32) ([]domain.User, int64, error)
	Get(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error)
	Suspend(ctx context.Context, adminID, userID uuid.UUID, reason string, days int32) (domain.User, error)
	Ban(ctx context.Context, adminID, userID uuid.UUID, reason string) (domain.User, error)
	Restore(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error)
	Delete(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error)
	// Stats returns the live user totals; date is the UTC day YYYY-MM-DD.
	Stats(ctx context.Context, adminID uuid.UUID, date string) (domain.UserStats, error)
}

// Organizations is the admin part of Job OrganizationService.
type Organizations interface {
	// ListPending lists pending organizations, oldest request first; an
	// empty orgType means both types.
	ListPending(ctx context.Context, adminID uuid.UUID, orgType string, offset int64, limit int32) ([]domain.Organization, int64, error)
	// Review verifies or rejects a pending organization; note is the
	// optional verify note or the reject reason.
	Review(ctx context.Context, adminID, orgID uuid.UUID, d domain.ReviewDecision, note string) (domain.Organization, error)
}

// Jobs is Job JobModerationService.
type Jobs interface {
	// List lists jobs newest first; an empty status and a nil orgID mean any.
	List(ctx context.Context, adminID uuid.UUID, status string, orgID *uuid.UUID, offset int64, limit int32) ([]domain.Job, int64, error)
	// Moderate applies the decision and returns the job after it and the
	// moderation_status it had before it.
	Moderate(ctx context.Context, adminID, jobID uuid.UUID, a domain.JobAction, reason string, notify bool) (domain.Job, string, error)
	// Stats returns the live job, application and organization totals.
	Stats(ctx context.Context, adminID uuid.UUID, date string) (domain.JobStats, error)
}

// Logs is the admin.moderation_logs store.
type Logs interface {
	Insert(ctx context.Context, l domain.NewLog) error
	List(ctx context.Context, f domain.LogFilter, offset int64, limit int32) ([]domain.LogEntry, int64, error)
}
