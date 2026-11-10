package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Job alert matching (FR-355, ADR-0021).

// PrepareMatching implements saved.Tx: the keyword match of the S7 search.
func (r *txRepo) PrepareMatching(ctx context.Context) error {
	return r.q.SetSearchThreshold(ctx, trigramThreshold)
}

// InstantMatches implements saved.Tx.
func (r *txRepo) InstantMatches(ctx context.Context, jobID uuid.UUID, today time.Time) ([]saved.Match, error) {
	rows, err := r.q.InstantAlertMatches(ctx, sqlc.InstantAlertMatchesParams{JobID: jobID, Today: today})
	if err != nil {
		return nil, err
	}
	out := make([]saved.Match, len(rows))
	for i, m := range rows {
		out[i] = saved.Match{
			SearchID: m.SavedSearchID, UserID: m.UserID, SearchName: m.SavedSearchName,
			Job: domain.AlertJob{ID: m.JobID, Slug: m.Slug, Title: m.Title, OrganizationName: m.OrganizationName},
		}
	}
	return out, nil
}

// DueSearchIDs implements saved.Tx.
func (r *txRepo) DueSearchIDs(ctx context.Context, w saved.Windows, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	return r.q.DueDigestSearches(ctx, sqlc.DueDigestSearchesParams{
		DailyBefore: w.Daily, WeeklyBefore: w.Weekly, After: after, PageLimit: toInt32(limit),
	})
}

// LockDueSearch implements saved.Tx.
func (r *txRepo) LockDueSearch(ctx context.Context, id uuid.UUID, w saved.Windows) (saved.DueSearch, error) {
	row, err := r.q.LockDueDigestSearch(ctx, sqlc.LockDueDigestSearchParams{ID: id, DailyBefore: w.Daily, WeeklyBefore: w.Weekly})
	if err != nil {
		return saved.DueSearch{}, notFound(err)
	}
	return saved.DueSearch{ID: row.ID, UserID: row.UserID, Name: row.Name, Frequency: domain.AlertFrequency(row.AlertFrequency)}, nil
}

// DigestMatches implements saved.Tx.
func (r *txRepo) DigestMatches(ctx context.Context, searchID uuid.UUID, today, postedAfter time.Time, limit int) ([]domain.AlertJob, error) {
	rows, err := r.q.DigestAlertMatches(ctx, sqlc.DigestAlertMatchesParams{
		SavedSearchID: searchID, Today: today, PostedAfter: postedAfter, PageLimit: toInt32(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.AlertJob, len(rows))
	for i, m := range rows {
		out[i] = domain.AlertJob{ID: m.JobID, Slug: m.Slug, Title: m.Title, OrganizationName: m.OrganizationName}
	}
	return out, nil
}

// RecordAlert implements saved.Tx.
func (r *txRepo) RecordAlert(ctx context.Context, searchID uuid.UUID, jobs []domain.AlertJob, at time.Time) error {
	snap, err := toJSON(jobs)
	if err != nil {
		return err
	}
	if err := r.q.InsertJobAlert(ctx, sqlc.InsertJobAlertParams{SavedSearchID: searchID, JobsSnapshot: snap, SentAt: at}); err != nil {
		return err
	}
	return r.q.SetLastAlert(ctx, sqlc.SetLastAlertParams{ID: searchID, LastAlertAt: &at})
}

// DeleteAlertsBefore implements saved.Tx.
func (r *txRepo) DeleteAlertsBefore(ctx context.Context, t time.Time) (int64, error) {
	return r.q.DeleteOldJobAlerts(ctx, t)
}
