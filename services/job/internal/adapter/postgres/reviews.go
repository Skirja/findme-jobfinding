package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// ReviewStore implements reviews.Store over the job schema.
type ReviewStore struct{ s *Store }

// NewReviewStore builds a ReviewStore over pool.
func NewReviewStore(pool *pgxpool.Pool) *ReviewStore {
	return &ReviewStore{s: NewStore(pool)}
}

// InTx implements reviews.Store.
func (r *ReviewStore) InTx(ctx context.Context, fn func(ctx context.Context, tx reviews.Tx) error) error {
	return r.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, reviewRepo{q: sqlc.New(tx)})
	})
}

type reviewRepo struct{ q *sqlc.Queries }

var _ reviews.Tx = reviewRepo{}

// uniqueReviewIndex is the one-review-per-seeker-per-company index
// (ADR-0032 §2).
const uniqueReviewIndex = "uq_company_reviews_org_user"

func rating(v *int16) int {
	if v == nil {
		return 0
	}
	return int(*v)
}

// toRating narrows a rating, checked to be 1-5 by the use case, to the
// smallint column.
func toRating(v int) int16 {
	switch {
	case v < 0:
		return 0
	case v > 5:
		return 5
	}
	return int16(v)
}

func ratingPtr(v int) *int16 {
	r := toRating(v)
	return &r
}

// reviewRow is the column set of a review.
type reviewRow = sqlc.CompanyReview

func toReview(r reviewRow) reviews.Review {
	return reviews.Review{
		ID: r.ID, OrganizationID: r.OrganizationID, UserID: r.UserID, ApplicationID: r.ApplicationID,
		Ratings: reviews.Ratings{
			Overall: int(r.RatingOverall), Culture: rating(r.RatingCulture), Compensation: rating(r.RatingCompensation),
			WorkLifeBalance: rating(r.RatingWorkLifeBalance),
		},
		Title: r.Title, Body: r.Body, Status: reviews.Status(r.Status), ModeratedBy: r.ModeratedBy, ModeratedAt: r.ModeratedAt,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

// Company implements reviews.Tx.
func (r reviewRepo) Company(ctx context.Context, id uuid.UUID) error {
	ok, err := r.q.ReviewCompanyExists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}

// OfferedApplication implements reviews.Tx.
func (r reviewRepo) OfferedApplication(ctx context.Context, orgID, userID uuid.UUID) (uuid.UUID, error) {
	id, err := r.q.ReviewOfferedApplication(ctx, sqlc.ReviewOfferedApplicationParams{OrganizationID: orgID, UserID: userID})
	if err != nil {
		return uuid.Nil, notFound(err)
	}
	return id, nil
}

// HasReview implements reviews.Tx.
func (r reviewRepo) HasReview(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	return r.q.CompanyReviewExists(ctx, sqlc.CompanyReviewExistsParams{OrganizationID: orgID, UserID: userID})
}

// InsertReview implements reviews.Tx.
func (r reviewRepo) InsertReview(ctx context.Context, rv reviews.Review) (reviews.Review, error) {
	row, err := r.q.InsertCompanyReview(ctx, sqlc.InsertCompanyReviewParams{
		OrganizationID: rv.OrganizationID, UserID: rv.UserID, ApplicationID: rv.ApplicationID,
		RatingOverall: toRating(rv.Ratings.Overall), RatingCulture: ratingPtr(rv.Ratings.Culture),
		RatingCompensation: ratingPtr(rv.Ratings.Compensation), RatingWorkLifeBalance: ratingPtr(rv.Ratings.WorkLifeBalance),
		Title: rv.Title, Body: rv.Body,
	})
	if uniqueIndex(err) == uniqueReviewIndex {
		return reviews.Review{}, domain.ErrDuplicate
	}
	if err != nil {
		return reviews.Review{}, err
	}
	return toReview(row), nil
}

// ApprovedReviews implements reviews.Tx.
func (r reviewRepo) ApprovedReviews(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]reviews.Review, error) {
	rows, err := r.q.ApprovedCompanyReviews(ctx, sqlc.ApprovedCompanyReviewsParams{
		OrganizationID: orgID, PageLimit: toInt32(limit), PageOffset: toInt32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]reviews.Review, len(rows))
	for i, row := range rows {
		out[i] = toReview(row)
	}
	return out, nil
}

// ApprovedTotals implements reviews.Tx.
func (r reviewRepo) ApprovedTotals(ctx context.Context, orgID uuid.UUID) (reviews.Totals, error) {
	t, err := r.q.ApprovedCompanyReviewTotals(ctx, orgID)
	if err != nil {
		return reviews.Totals{}, err
	}
	return reviews.Totals{
		Count:           t.ReviewCount,
		Overall:         reviews.Agg{Sum: t.OverallSum, N: t.OverallN},
		Culture:         reviews.Agg{Sum: t.CultureSum, N: t.CultureN},
		Compensation:    reviews.Agg{Sum: t.CompensationSum, N: t.CompensationN},
		WorkLifeBalance: reviews.Agg{Sum: t.WorkLifeBalanceSum, N: t.WorkLifeBalanceN},
		Distribution:    [5]int64{t.Overall1, t.Overall2, t.Overall3, t.Overall4, t.Overall5},
	}, nil
}

// adminReviewRow is the column set of the moderation reads.
type adminReviewRow = sqlc.AdminLockCompanyReviewRow

func toAdminReview(r adminReviewRow) reviews.AdminReview {
	return reviews.AdminReview{
		Review: toReview(reviewRow{
			ID: r.ID, OrganizationID: r.OrganizationID, UserID: r.UserID, ApplicationID: r.ApplicationID,
			RatingOverall: r.RatingOverall, RatingCulture: r.RatingCulture, RatingCompensation: r.RatingCompensation,
			RatingWorkLifeBalance: r.RatingWorkLifeBalance, Title: r.Title, Body: r.Body, Status: r.Status,
			ModeratedBy: r.ModeratedBy, ModeratedAt: r.ModeratedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		}),
		OrganizationName: r.OrganizationName,
		OrganizationSlug: r.OrganizationSlug,
	}
}

// ListForModeration implements reviews.Tx.
func (r reviewRepo) ListForModeration(ctx context.Context, f reviews.Filter, p reviews.Page) ([]reviews.AdminReview, int64, error) {
	arg := sqlc.AdminListCompanyReviewsParams{
		Status: string(f.Status), OrganizationID: f.OrganizationID, PageOffset: toInt32(p.Offset), PageLimit: toInt32(p.Limit),
	}
	rows, err := r.q.AdminListCompanyReviews(ctx, arg)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		total, err := r.q.AdminCountCompanyReviews(ctx, sqlc.AdminCountCompanyReviewsParams{Status: arg.Status, OrganizationID: arg.OrganizationID})
		return nil, total, err
	}
	out := make([]reviews.AdminReview, len(rows))
	for i, row := range rows {
		out[i] = toAdminReview(adminReviewRow{
			ID: row.ID, OrganizationID: row.OrganizationID, OrganizationName: row.OrganizationName, OrganizationSlug: row.OrganizationSlug,
			UserID: row.UserID, ApplicationID: row.ApplicationID, RatingOverall: row.RatingOverall, RatingCulture: row.RatingCulture,
			RatingCompensation: row.RatingCompensation, RatingWorkLifeBalance: row.RatingWorkLifeBalance, Title: row.Title,
			Body: row.Body, Status: row.Status, ModeratedBy: row.ModeratedBy, ModeratedAt: row.ModeratedAt,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return out, rows[0].Total, nil
}

// LockReview implements reviews.Tx.
func (r reviewRepo) LockReview(ctx context.Context, id uuid.UUID) (reviews.AdminReview, error) {
	row, err := r.q.AdminLockCompanyReview(ctx, id)
	if err != nil {
		return reviews.AdminReview{}, notFound(err)
	}
	return toAdminReview(row), nil
}

// SetStatus implements reviews.Tx.
func (r reviewRepo) SetStatus(ctx context.Context, rv reviews.Review) error {
	return r.q.AdminSetCompanyReviewStatus(ctx, sqlc.AdminSetCompanyReviewStatusParams{
		ID: rv.ID, Status: string(rv.Status), ModeratedBy: rv.ModeratedBy, ModeratedAt: rv.ModeratedAt,
	})
}
