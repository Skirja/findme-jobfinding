// Package moderation holds the admin moderation use cases: the dashboard
// (FR-701), user management (FR-702–FR-707), organization verification
// (FR-708–FR-710), job moderation (FR-711–FR-713) and the moderation log
// (FR-721), per ADR-0029, and the user reports of S18 (create, FR-714,
// FR-715), per ADR-0030, and the company review moderation of S20
// (FR-1104), per ADR-0032. Reads and changes of other services' data go
// through their gRPC APIs; Admin records each change in its own log.
package moderation

import (
	"context"
	"time"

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

// CompanyReviews is Job CompanyReviewModerationService (ADR-0032 §5).
type CompanyReviews interface {
	// ListCompanyReviews lists reviews oldest first with the matching
	// total; f.Status is set.
	ListCompanyReviews(ctx context.Context, adminID uuid.UUID, f domain.CompanyReviewFilter, offset int64, limit int32) ([]domain.CompanyReview, int64, error)
	// ModerateCompanyReview applies the decision and returns the review
	// after it and the status it had before it.
	ModerateCompanyReview(ctx context.Context, adminID, reviewID uuid.UUID, d domain.CompanyReviewDecision, reason string) (domain.CompanyReview, string, error)
}

// JobTargets is the part of Job JobService and OrganizationService that
// labels report targets (U6, H-11). Each call takes at most 100 ids;
// unknown or deleted ids are left out of the answer.
type JobTargets interface {
	JobSummaries(ctx context.Context, ids []uuid.UUID) ([]domain.JobSummary, error)
	OrganizationSummaries(ctx context.Context, ids []uuid.UUID) ([]domain.OrganizationSummary, error)
}

// UserTargets is User GetUserSummaries (U6, H-11): at most 100 ids per
// call; users without a profile are left out.
type UserTargets interface {
	UserSummaries(ctx context.Context, ids []uuid.UUID) ([]domain.UserSummary, error)
}

// Logs is the admin.moderation_logs store.
type Logs interface {
	Insert(ctx context.Context, l domain.NewLog) error
	List(ctx context.Context, f domain.LogFilter, offset int64, limit int32) ([]domain.LogEntry, int64, error)
}

// Reports is the admin.reports store (ERD §10.1, ADR-0030 §1-§3).
type Reports interface {
	// Create stores a pending report; a second open report by the same
	// reporter on the same target is domain.ErrAlreadyReported.
	Create(ctx context.Context, r domain.NewReport) (domain.Report, error)
	// Get returns a report or domain.ErrNotFound.
	Get(ctx context.Context, id uuid.UUID) (domain.Report, error)
	// List lists reports newest first, with the matching total.
	List(ctx context.Context, f domain.ReportFilter, offset int64, limit int32) ([]domain.Report, int64, error)
	// Decide applies the decision and inserts the log rows in one
	// transaction. A report no longer in one of d.From is
	// domain.ErrInvalidState and nothing is written.
	Decide(ctx context.Context, d domain.ReportDecision, logs []domain.NewLog) (domain.Report, error)
	// CountOpen counts the pending and reviewed reports.
	CountOpen(ctx context.Context) (int64, error)
}

// Stats reads admin.platform_stats (ERD §10.4).
type Stats interface {
	// Range returns the rows with stat_date in [from, to] (UTC days),
	// ordered by date.
	Range(ctx context.Context, from, to time.Time) ([]domain.DailyStats, error)
}

// Billing is Payment GetDailyStats (ADR-0030 §6, §7).
type Billing interface {
	// DailyStats returns the billing counters of the UTC day date
	// (YYYY-MM-DD).
	DailyStats(ctx context.Context, adminID uuid.UUID, date string) (domain.BillingStats, error)
}
