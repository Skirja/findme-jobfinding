package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// SavedStore implements saved.Store over the job schema (S9).
type SavedStore struct{ s *Store }

// NewSavedStore builds a SavedStore over pool.
func NewSavedStore(pool *pgxpool.Pool) *SavedStore {
	return &SavedStore{s: NewStore(pool)}
}

// InTx implements saved.Store.
func (a *SavedStore) InTx(ctx context.Context, fn func(ctx context.Context, tx saved.Tx) error) error {
	return a.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, a.s.repo(tx))
	})
}

// Bind returns the saved Tx over a transaction the caller owns (the event
// consumer's).
func (a *SavedStore) Bind(tx pgx.Tx) saved.Tx { return a.s.repo(tx) }

var _ saved.Tx = (*txRepo)(nil)

// SavableJob implements saved.Tx.
func (r *txRepo) SavableJob(ctx context.Context, jobID uuid.UUID) (*uuid.UUID, error) {
	audience, err := r.q.SavableJob(ctx, jobID)
	return audience, notFound(err)
}

// InsertSavedJob implements saved.Tx.
func (r *txRepo) InsertSavedJob(ctx context.Context, userID, jobID uuid.UUID, at time.Time) (bool, error) {
	_, err := r.q.InsertSavedJob(ctx, sqlc.InsertSavedJobParams{UserID: userID, JobID: jobID, SavedAt: at})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// SavedJobAt implements saved.Tx.
func (r *txRepo) SavedJobAt(ctx context.Context, userID, jobID uuid.UUID) (time.Time, error) {
	t, err := r.q.SavedJobOf(ctx, sqlc.SavedJobOfParams{UserID: userID, JobID: jobID})
	return t.UTC(), notFound(err)
}

// DeleteSavedJob implements saved.Tx.
func (r *txRepo) DeleteSavedJob(ctx context.Context, userID, jobID uuid.UUID) error {
	return r.q.DeleteSavedJob(ctx, sqlc.DeleteSavedJobParams{UserID: userID, JobID: jobID})
}

// SavedJobs implements saved.Tx.
func (r *txRepo) SavedJobs(ctx context.Context, userID uuid.UUID, limit, offset int) ([]saved.Job, int64, error) {
	rows, err := r.q.ListSavedJobs(ctx, sqlc.ListSavedJobsParams{UserID: userID, PageLimit: toInt32(limit), PageOffset: toInt32(offset)})
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		// A page past the end still reports the total.
		total, err := r.q.CountSavedJobs(ctx, userID)
		return []saved.Job{}, total, err
	}
	out := make([]saved.Job, len(rows))
	for i, j := range rows {
		posted := j.CreatedAt
		if j.PostedAt != nil {
			posted = *j.PostedAt
		}
		out[i] = saved.Job{
			JobID: j.ID, Slug: j.Slug, Title: j.Title,
			Org: jobs.OrgCard{
				ID: j.OrgID, Type: domain.OrgType(j.OrgType), Name: j.OrgName, Slug: j.OrgSlug, LogoKey: j.OrgLogoKey,
				Verification: domain.VerificationStatus(j.OrgVerificationStatus),
			},
			EmploymentType: domain.EmploymentType(j.EmploymentType), ExperienceLevel: domain.ExperienceLevel(j.ExperienceLevel),
			City: j.LocationCity, Province: j.LocationProvince, IsRemote: j.IsRemote,
			SalaryMin: j.SalaryMin, SalaryMax: j.SalaryMax, Currency: j.Currency, Deadline: j.ApplicationDeadline,
			Status: domain.JobStatus(j.Status), PostedAt: posted.UTC(), SavedAt: j.SavedAt.UTC(),
		}
	}
	return out, rows[0].Total, nil
}

// SavedAmong implements saved.Tx.
func (r *txRepo) SavedAmong(ctx context.Context, userID uuid.UUID, jobIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	ids, err := r.q.SavedAmong(ctx, sqlc.SavedAmongParams{UserID: userID, JobIds: jobIDs})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// LockUserSearches implements saved.Tx.
func (r *txRepo) LockUserSearches(ctx context.Context, userID uuid.UUID) error {
	return r.q.LockUserSavedSearches(ctx, userID)
}

// CountSearches implements saved.Tx.
func (r *txRepo) CountSearches(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.q.CountSavedSearches(ctx, userID)
	return int(n), err
}

// InsertSearch implements saved.Tx.
func (r *txRepo) InsertSearch(ctx context.Context, s domain.SavedSearch) error {
	f, err := toJSON(s.Filter)
	if err != nil {
		return err
	}
	return r.q.InsertSavedSearch(ctx, sqlc.InsertSavedSearchParams{
		ID: s.ID, UserID: s.UserID, Name: s.Name, FilterParams: f, AlertFrequency: string(s.Frequency), CreatedAt: s.CreatedAt,
	})
}

func savedSearch(row sqlc.SavedSearch) (domain.SavedSearch, error) {
	f, err := fromJSON[domain.SearchFilter](row.FilterParams)
	if err != nil {
		return domain.SavedSearch{}, err
	}
	return domain.SavedSearch{
		ID: row.ID, UserID: row.UserID, Name: row.Name, Filter: f, Frequency: domain.AlertFrequency(row.AlertFrequency),
		LastAlertAt: row.LastAlertAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

// Searches implements saved.Tx.
func (r *txRepo) Searches(ctx context.Context, userID uuid.UUID) ([]domain.SavedSearch, error) {
	rows, err := r.q.ListSavedSearches(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SavedSearch, len(rows))
	for i, row := range rows {
		if out[i], err = savedSearch(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// SearchOf implements saved.Tx.
func (r *txRepo) SearchOf(ctx context.Context, userID, id uuid.UUID) (domain.SavedSearch, error) {
	row, err := r.q.SavedSearchOf(ctx, sqlc.SavedSearchOfParams{ID: id, UserID: userID})
	if err != nil {
		return domain.SavedSearch{}, notFound(err)
	}
	return savedSearch(row)
}

// UpdateSearch implements saved.Tx.
func (r *txRepo) UpdateSearch(ctx context.Context, s domain.SavedSearch) error {
	f, err := toJSON(s.Filter)
	if err != nil {
		return err
	}
	return r.q.UpdateSavedSearch(ctx, sqlc.UpdateSavedSearchParams{
		ID: s.ID, Name: s.Name, FilterParams: f, AlertFrequency: string(s.Frequency), UpdatedAt: s.UpdatedAt,
	})
}

// DeleteSearch implements saved.Tx.
func (r *txRepo) DeleteSearch(ctx context.Context, userID, id uuid.UUID) error {
	n, err := r.q.DeleteSavedSearch(ctx, sqlc.DeleteSavedSearchParams{ID: id, UserID: userID})
	if err == nil && n == 0 {
		return domain.ErrNotFound
	}
	return err
}
