package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Stats implements stats.Store and moderation.Stats over
// admin.platform_stats (ERD §10.4).
type Stats struct{ q *sqlc.Queries }

var (
	_ stats.Store      = (*Stats)(nil)
	_ moderation.Stats = (*Stats)(nil)
)

// NewStats builds the store over db.
func NewStats(db sqlc.DBTX) *Stats { return &Stats{q: sqlc.New(db)} }

// extraStats is the extra_stats JSON (ERD §10.4, ADR-0030 §4).
type extraStats struct {
	NewUsers              int64            `json:"new_users"`
	NewUsersByRole        map[string]int64 `json:"new_users_by_role"`
	JobsPosted            int64            `json:"jobs_posted"`
	ApplicationsSubmitted int64            `json:"applications_submitted"`
	OrganizationsCreated  int64            `json:"organizations_created"`
	CompletedPayments     int64            `json:"completed_payments"`
	NewSubscriptions      int64            `json:"new_subscriptions"`
	ActiveSubscriptions   activeSubs       `json:"active_subscriptions"`
	PostCreditsSold       int64            `json:"post_credits_sold"`
}

// activeSubs is the live active subscriptions, in total and per plan slug.
type activeSubs struct {
	Total  int64            `json:"total"`
	ByPlan map[string]int64 `json:"by_plan"`
}

// Upsert implements stats.Store.
func (s *Stats) Upsert(ctx context.Context, d domain.DailyStats) error {
	p, err := upsertParams(d)
	if err != nil {
		return err
	}
	return s.q.UpsertPlatformStats(ctx, p)
}

// UpsertDayCounts implements stats.Store.
func (s *Stats) UpsertDayCounts(ctx context.Context, d domain.DailyStats) error {
	p, err := upsertParams(d)
	if err != nil {
		return err
	}
	return s.q.UpsertPlatformStatsDayCounts(ctx, sqlc.UpsertPlatformStatsDayCountsParams(p))
}

// upsertParams are the columns of a platform_stats row.
func upsertParams(d domain.DailyStats) (sqlc.UpsertPlatformStatsParams, error) {
	c := d.Counts
	extra, err := json.Marshal(extraStats{
		NewUsers: c.NewUsers, NewUsersByRole: nonNilCounts(c.NewUsersByRole), JobsPosted: c.JobsPosted,
		ApplicationsSubmitted: c.ApplicationsSubmitted, OrganizationsCreated: c.OrganizationsCreated,
		CompletedPayments: c.CompletedPayments, NewSubscriptions: c.NewSubscriptions,
		ActiveSubscriptions: activeSubs{Total: c.ActiveSubscriptions, ByPlan: nonNilCounts(c.ActiveSubscriptionsByPlan)},
		PostCreditsSold:     c.PostCreditsSold,
	})
	if err != nil {
		return sqlc.UpsertPlatformStatsParams{}, fmt.Errorf("platform stats extra: %w", err)
	}
	return sqlc.UpsertPlatformStatsParams{
		StatDate: domain.UTCDay(d.StatDate), TotalUsers: int32Of(d.TotalUsers), TotalSeekers: int32Of(d.TotalSeekers),
		TotalEmployers: int32Of(d.TotalEmployers), TotalOrganizations: int32Of(d.TotalOrganizations),
		TotalJobs: int32Of(d.TotalJobs), TotalActiveJobs: int32Of(d.TotalActiveJobs),
		TotalApplications: int32Of(d.TotalApplications), RevenueIdr: d.RevenueIDR, ExtraStats: extra,
	}, nil
}

// Range implements stats.Store and moderation.Stats.
func (s *Stats) Range(ctx context.Context, from, to time.Time) ([]domain.DailyStats, error) {
	rows, err := s.q.ListPlatformStats(ctx, sqlc.ListPlatformStatsParams{FromDate: domain.UTCDay(from), ToDate: domain.UTCDay(to)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.DailyStats, len(rows))
	for i, r := range rows {
		var e extraStats
		if len(r.ExtraStats) > 0 {
			if err := json.Unmarshal(r.ExtraStats, &e); err != nil {
				return nil, fmt.Errorf("platform stats extra: %w", err)
			}
		}
		out[i] = domain.DailyStats{
			StatDate: domain.UTCDay(r.StatDate), TotalUsers: int64(r.TotalUsers), TotalSeekers: int64(r.TotalSeekers),
			TotalEmployers: int64(r.TotalEmployers), TotalOrganizations: int64(r.TotalOrganizations),
			TotalJobs: int64(r.TotalJobs), TotalActiveJobs: int64(r.TotalActiveJobs), TotalApplications: int64(r.TotalApplications),
			RevenueIDR: r.RevenueIdr,
			Counts: domain.DailyCounts{
				NewUsers: e.NewUsers, NewUsersByRole: e.NewUsersByRole, JobsPosted: e.JobsPosted,
				ApplicationsSubmitted: e.ApplicationsSubmitted, OrganizationsCreated: e.OrganizationsCreated,
				CompletedPayments: e.CompletedPayments, NewSubscriptions: e.NewSubscriptions,
				ActiveSubscriptions: e.ActiveSubscriptions.Total, ActiveSubscriptionsByPlan: e.ActiveSubscriptions.ByPlan,
				PostCreditsSold: e.PostCreditsSold,
			},
		}
	}
	return out, nil
}

// int32Of clamps a count to the INT column (ERD §10.4).
func int32Of(n int64) int32 {
	switch {
	case n > math.MaxInt32:
		return math.MaxInt32
	case n < 0:
		return 0
	}
	return int32(n)
}

func nonNilCounts(m map[string]int64) map[string]int64 {
	if m == nil {
		return map[string]int64{}
	}
	return m
}
