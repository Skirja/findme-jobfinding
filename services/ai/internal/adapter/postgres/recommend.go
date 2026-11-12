package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

var _ recommend.Store = (*Store)(nil)

// Run implements recommend.Store.
func (s *Store) Run(ctx context.Context, user uuid.UUID) (domain.RecommendationRun, bool, error) {
	r, err := s.q.GetRecommendationRun(ctx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RecommendationRun{}, false, nil
	}
	if err != nil {
		return domain.RecommendationRun{}, false, err
	}
	return domain.RecommendationRun{
		UserID: r.UserID, ProfileHash: r.ProfileHash, GeneratedAt: r.GeneratedAt.UTC(), Invalidated: r.InvalidatedAt != nil,
		CampusIDs: r.CampusOrgIds,
	}, true, nil
}

// DismissedJobIDs implements recommend.Store.
func (s *Store) DismissedJobIDs(ctx context.Context, user uuid.UUID) ([]uuid.UUID, error) {
	return s.q.ListDismissedJobIDs(ctx, user)
}

// Replace implements recommend.Store. The run row is upserted first, so
// its row lock serializes concurrent regenerations of the same seeker. Jobs
// that stay in the list keep their row (and id); the others are deleted,
// and the new ones inserted in one batch.
func (s *Store) Replace(ctx context.Context, run domain.RecommendationRun, recs []domain.Recommendation, drop []uuid.UUID) error {
	params := make([]sqlc.UpsertRecommendationParams, len(recs))
	keep := make([]uuid.UUID, len(recs))
	for i, r := range recs {
		cols := make([][]byte, 0, 4)
		for _, v := range []any{nonNil(r.Reasons), nonNil(r.MatchedSkills), nonNil(r.GapSkills), r.Job} {
			b, err := toJSON(v)
			if err != nil {
				return err
			}
			cols = append(cols, b)
		}
		keep[i] = r.JobID
		params[i] = sqlc.UpsertRecommendationParams{
			ID: r.ID, UserID: r.UserID, JobID: r.JobID, MatchScore: r.Score, MatchReasons: cols[0],
			MatchedSkills: cols[1], GapSkills: cols[2], JobSnapshot: cols[3], GeneratedAt: r.GeneratedAt,
		}
	}
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := q.UpsertRecommendationRun(ctx, sqlc.UpsertRecommendationRunParams{
			UserID: run.UserID, ProfileHash: run.ProfileHash, GeneratedAt: run.GeneratedAt, CampusOrgIds: nonNil(run.CampusIDs),
		}); err != nil {
			return err
		}
		if err := q.DeleteStaleRecommendations(ctx, sqlc.DeleteStaleRecommendationsParams{
			UserID: run.UserID, KeepJobIds: keep, DropJobIds: nonNil(drop),
		}); err != nil {
			return err
		}
		if len(params) == 0 {
			return nil
		}
		var batchErr error
		results := q.UpsertRecommendation(ctx, params)
		results.Exec(func(_ int, err error) {
			if err != nil && batchErr == nil {
				batchErr = err
			}
		})
		if err := results.Close(); err != nil && batchErr == nil {
			batchErr = err
		}
		return batchErr
	})
}

// List implements recommend.Store.
func (s *Store) List(ctx context.Context, user uuid.UUID) ([]domain.Recommendation, error) {
	rows, err := s.q.ListRecommendations(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Recommendation, len(rows))
	for i, r := range rows {
		job := fromJSON[domain.JobSnapshot](r.JobSnapshot)
		if job.Visibility == "" {
			// Rows stored before campus support are public.
			job.Visibility = domain.VisibilityPublic
		}
		out[i] = domain.Recommendation{
			ID: r.ID, UserID: r.UserID, JobID: r.JobID, Score: r.MatchScore,
			Reasons:       nonNil(fromJSON[[]domain.Reason](r.MatchReasons)),
			MatchedSkills: nonNil(fromJSON[[]string](r.MatchedSkills)),
			GapSkills:     nonNil(fromJSON[[]string](r.GapSkills)),
			Job:           job,
			GeneratedAt:   r.GeneratedAt.UTC(),
		}
	}
	return out, nil
}

// Delete implements recommend.Store.
func (s *Store) Delete(ctx context.Context, user uuid.UUID, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	return s.q.DeleteRecommendations(ctx, sqlc.DeleteRecommendationsParams{UserID: user, Ids: ids})
}

// Dismiss implements recommend.Store.
func (s *Store) Dismiss(ctx context.Context, user, id uuid.UUID) error {
	n, err := s.q.DismissRecommendation(ctx, sqlc.DismissRecommendationParams{ID: id, UserID: user})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// InvalidateRecommendations marks the runs generated before postedAt stale,
// inside tx, the transaction of the findme.job.posted.v1 consumer
// (ADR-0025 §5).
func (s *Store) InvalidateRecommendations(ctx context.Context, tx pgx.Tx, postedAt time.Time) error {
	return sqlc.New(tx).InvalidateRecommendationRuns(ctx, &postedAt)
}

// InvalidateCampusRecommendations marks stale the runs generated before
// postedAt of the seekers that campus verified (ADR-0025 §12).
func (s *Store) InvalidateCampusRecommendations(ctx context.Context, tx pgx.Tx, campus uuid.UUID, postedAt time.Time) error {
	return sqlc.New(tx).InvalidateCampusRecommendationRuns(ctx, sqlc.InvalidateCampusRecommendationRunsParams{PostedAt: &postedAt, CampusID: campus})
}

// PurgeRecommendations deletes the non-dismissed recommendations and the
// runs generated before before (ERD §15.3, 90 days) and returns how many
// rows were deleted.
func (s *Store) PurgeRecommendations(ctx context.Context, before time.Time) (int64, error) {
	a, err := s.q.PurgeRecommendations(ctx, before)
	if err != nil {
		return 0, err
	}
	b, err := s.q.PurgeRecommendationRuns(ctx, before)
	return a + b, err
}

func deleteUserRecommendations(ctx context.Context, q *sqlc.Queries, user uuid.UUID) error {
	if err := q.DeleteUserRecommendations(ctx, user); err != nil {
		return err
	}
	return q.DeleteUserRecommendationRun(ctx, user)
}

// OldDismissed implements recommend.Store.
func (s *Store) OldDismissed(ctx context.Context, before time.Time, after uuid.UUID, limit int) ([]domain.Recommendation, error) {
	rows, err := s.q.ListOldDismissed(ctx, sqlc.ListOldDismissedParams{Before: before, AfterID: after, Lim: toInt32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Recommendation, len(rows))
	for i, r := range rows {
		out[i] = domain.Recommendation{ID: r.ID, JobID: r.JobID, Dismissed: true}
	}
	return out, nil
}

// DeleteDismissed implements recommend.Store.
func (s *Store) DeleteDismissed(ctx context.Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	return s.q.DeleteDismissedByIDs(ctx, ids)
}
