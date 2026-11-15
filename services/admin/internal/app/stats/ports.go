// Package stats holds the platform statistics use cases of S18: the daily
// aggregator that fills admin.platform_stats (FR-722) and the platform
// analytics read from it (FR-716), per ADR-0030 §4 and §5. Admin never reads
// other schemas: the figures come from the GetDailyStats RPCs of Auth, Job
// and Payment.
package stats

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Store is the admin.platform_stats table.
type Store interface {
	// Range returns the rows with stat_date in [from, to] (UTC days),
	// ordered by date.
	Range(ctx context.Context, from, to time.Time) ([]domain.DailyStats, error)
	// Upsert writes the row of s.StatDate, replacing an earlier one.
	Upsert(ctx context.Context, s domain.DailyStats) error
	// UpsertDayCounts writes the row of a day before today: a missing row
	// in full; an existing one keeps its total_* columns and the live active
	// subscriptions of its counts, and takes s's revenue and day's counts.
	UpsertDayCounts(ctx context.Context, s domain.DailyStats) error
}

// Users is Auth AdminUserService GetDailyStats.
type Users interface {
	Stats(ctx context.Context, adminID uuid.UUID, date string) (domain.UserStats, error)
}

// Jobs is Job JobModerationService GetDailyStats.
type Jobs interface {
	Stats(ctx context.Context, adminID uuid.UUID, date string) (domain.JobStats, error)
}

// Billing is Payment PaymentAdminService GetDailyStats.
type Billing interface {
	DailyStats(ctx context.Context, adminID uuid.UUID, date string) (domain.BillingStats, error)
}
