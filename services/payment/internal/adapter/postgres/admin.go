package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// AdminStore implements admin.Store over the payment schema.
type AdminStore struct {
	tx pgtx.Runner
}

var _ admin.Store = (*AdminStore)(nil)

// NewAdminStore builds an AdminStore over pool.
func NewAdminStore(pool *pgxpool.Pool) *AdminStore {
	return &AdminStore{tx: pgtx.Pool{DB: pool}}
}

// InTx implements admin.Store.
func (s *AdminStore) InTx(ctx context.Context, fn func(ctx context.Context, tx admin.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, &adminRepo{q: sqlc.New(tx)})
	})
}

type adminRepo struct {
	q *sqlc.Queries
}

var _ admin.Tx = (*adminRepo)(nil)

// slugTaken maps a duplicate plan slug to domain.ErrSlugTaken.
func slugTaken(err error) error {
	if uniqueViolation(err, "idx_plans_slug") {
		return domain.ErrSlugTaken
	}
	return err
}

func featuresJSON(features []string) ([]byte, error) {
	if features == nil {
		features = []string{}
	}
	return json.Marshal(features)
}

func (r *adminRepo) ListSubscriptions(ctx context.Context, f admin.SubscriptionFilter, p admin.Page) ([]domain.Subscription, int64, error) {
	var status *string
	if f.Status != nil {
		s := string(*f.Status)
		status = &s
	}
	rows, err := r.q.ListAdminSubscriptions(ctx, sqlc.ListAdminSubscriptionsParams{
		Status: status, PlanID: f.PlanID, OrganizationID: f.OrganizationID, Off: int32Of(p.Offset), Lim: int32Of(p.Limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.q.CountAdminSubscriptions(ctx, sqlc.CountAdminSubscriptionsParams{
		Status: status, PlanID: f.PlanID, OrganizationID: f.OrganizationID,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Subscription, len(rows))
	for i, row := range rows {
		out[i] = subscriptionFrom(row.Subscription, row.Plan, row.IsTrial)
	}
	return out, total, nil
}

func (r *adminRepo) ListTransactions(ctx context.Context, f admin.TransactionFilter, p admin.Page) ([]admin.TransactionRow, int64, error) {
	rows, err := r.q.ListAdminTransactions(ctx, sqlc.ListAdminTransactionsParams{
		Status: f.Status, PaymentMethod: f.PaymentMethod, OrganizationID: f.OrganizationID, FromAt: f.From, BeforeAt: f.Before,
		Off: int32Of(p.Offset), Lim: int32Of(p.Limit),
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.q.CountAdminTransactions(ctx, sqlc.CountAdminTransactionsParams{
		Status: f.Status, PaymentMethod: f.PaymentMethod, OrganizationID: f.OrganizationID, FromAt: f.From, BeforeAt: f.Before,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]admin.TransactionRow, len(rows))
	for i, row := range rows {
		purpose := domain.PurposePostPurchase
		if row.IsSubscription {
			purpose = domain.PurposeSubscription
		}
		out[i] = admin.TransactionRow{
			ID: row.ID, InvoiceID: row.InvoiceID, InvoiceNumber: row.InvoiceNumber, OrganizationID: row.OrganizationID,
			Purpose: purpose, PlanName: row.PlanName, AmountIDR: row.AmountIdr, PaymentMethod: row.PaymentMethod,
			Status: row.Status, ProcessedAt: row.ProcessedAt, CreatedAt: row.CreatedAt,
		}
	}
	return out, total, nil
}

func (r *adminRepo) ListPlans(ctx context.Context) ([]admin.PlanRow, error) {
	rows, err := r.q.ListAdminPlans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]admin.PlanRow, len(rows))
	for i, row := range rows {
		out[i] = admin.PlanRow{Plan: planFrom(row.Plan), ActiveSubscriptions: row.ActiveSubscriptions}
	}
	return out, nil
}

func (r *adminRepo) ActiveSubscriptions(ctx context.Context, planID uuid.UUID) (int64, error) {
	return r.q.CountActivePlanSubscriptions(ctx, planID)
}

func (r *adminRepo) LockPlan(ctx context.Context, id uuid.UUID) (domain.Plan, error) {
	p, err := r.q.LockPlan(ctx, id)
	if err != nil {
		return domain.Plan{}, notFound(err)
	}
	return planFrom(p), nil
}

func (r *adminRepo) InsertPlan(ctx context.Context, p domain.Plan, at time.Time) (domain.Plan, error) {
	features, err := featuresJSON(p.Features)
	if err != nil {
		return domain.Plan{}, err
	}
	row, err := r.q.InsertPlan(ctx, sqlc.InsertPlanParams{
		Name: p.Name, Slug: p.Slug, PriceIdr: p.PriceIDR, DurationDays: p.DurationDays, PostLimit: p.PostLimit,
		IsFeaturedAllowed: p.FeaturedAllowed, IsSponsoredAllowed: p.SponsoredAllowed, HasAnalytics: p.HasAnalytics,
		HasTalentPool: p.HasTalentPool, Features: features, IsActive: p.Active, At: at,
	})
	if err != nil {
		return domain.Plan{}, slugTaken(err)
	}
	return planFrom(row), nil
}

func (r *adminRepo) UpdatePlan(ctx context.Context, p domain.Plan, at time.Time) (domain.Plan, error) {
	features, err := featuresJSON(p.Features)
	if err != nil {
		return domain.Plan{}, err
	}
	row, err := r.q.UpdatePlan(ctx, sqlc.UpdatePlanParams{
		ID: p.ID, Name: p.Name, Slug: p.Slug, PriceIdr: p.PriceIDR, DurationDays: p.DurationDays, PostLimit: p.PostLimit,
		IsFeaturedAllowed: p.FeaturedAllowed, IsSponsoredAllowed: p.SponsoredAllowed, HasAnalytics: p.HasAnalytics,
		HasTalentPool: p.HasTalentPool, Features: features, IsActive: p.Active, At: at,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Plan{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Plan{}, slugTaken(err)
	}
	return planFrom(row), nil
}

func (r *adminRepo) PlanUsage(ctx context.Context, id uuid.UUID) (admin.Usage, error) {
	u, err := r.q.PlanUsage(ctx, id)
	if err != nil {
		return admin.Usage{}, err
	}
	return admin.Usage{Open: u.Open, Total: u.Total}, nil
}

func (r *adminRepo) DeletePlan(ctx context.Context, id uuid.UUID) error {
	return r.q.DeletePlan(ctx, id)
}

func (r *adminRepo) DailyStats(ctx context.Context, from, to, today time.Time) (admin.Stats, error) {
	var (
		s   admin.Stats
		err error
	)
	if s.RevenueIDR, err = r.q.DailyRevenue(ctx, sqlc.DailyRevenueParams{FromAt: &from, BeforeAt: &to}); err != nil {
		return admin.Stats{}, err
	}
	if s.CompletedPayments, err = r.q.DailyCompletedPayments(ctx, sqlc.DailyCompletedPaymentsParams{FromAt: &from, BeforeAt: &to}); err != nil {
		return admin.Stats{}, err
	}
	if s.NewSubscriptions, err = r.q.DailyNewSubscriptions(ctx, sqlc.DailyNewSubscriptionsParams{FromAt: &from, BeforeAt: &to}); err != nil {
		return admin.Stats{}, err
	}
	if s.PostCreditsSold, err = r.q.DailyPostCreditsSold(ctx, sqlc.DailyPostCreditsSoldParams{FromAt: &from, BeforeAt: &to}); err != nil {
		return admin.Stats{}, err
	}
	rows, err := r.q.LiveSubscriptionsByPlan(ctx, today)
	if err != nil {
		return admin.Stats{}, err
	}
	s.ActiveByPlan = make([]admin.PlanCount, len(rows))
	for i, row := range rows {
		s.ActiveByPlan[i] = admin.PlanCount{Slug: row.Slug, Count: row.Subscriptions}
		s.ActiveSubscriptions += row.Subscriptions
	}
	return s, nil
}
