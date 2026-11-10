package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Store implements billing.Store over the payment schema.
type Store struct {
	tx     pgtx.Runner
	q      *sqlc.Queries
	outbox *outbox.Writer
}

var _ billing.Store = (*Store)(nil)

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{tx: pgtx.Pool{DB: pool}, q: sqlc.New(pool), outbox: outbox.NewWriter("payment", NewEventStore(pool))}
}

// InTx implements billing.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx billing.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, &txRepo{q: sqlc.New(tx), tx: tx, outbox: s.outbox})
	})
}

// MarkStaleAttempts implements billing.Store.
func (s *Store) MarkStaleAttempts(ctx context.Context, cutoff time.Time) (int64, error) {
	return s.q.MarkStaleAttempts(ctx, cutoff)
}

// PurgeIdempotency implements billing.Store.
func (s *Store) PurgeIdempotency(ctx context.Context, now time.Time) (int64, error) {
	return s.q.PurgeIdempotency(ctx, &now)
}

type txRepo struct {
	q      *sqlc.Queries
	tx     pgx.Tx
	outbox *outbox.Writer
}

var _ billing.Tx = (*txRepo)(nil)

// notFound maps a missing row to domain.ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// int32Of clamps a page size or offset to the int32 range of the queries.
func int32Of(n int) int32 {
	if n > math.MaxInt32 {
		return math.MaxInt32
	}
	if n < 0 {
		return 0
	}
	return int32(n)
}

// uniqueViolation reports a unique-constraint violation of index name.
func uniqueViolation(err error, name string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == name
}

func planFrom(p sqlc.Plan) domain.Plan {
	var features []string
	if len(p.Features) > 0 {
		_ = json.Unmarshal(p.Features, &features)
	}
	if features == nil {
		features = []string{}
	}
	return domain.Plan{
		ID: p.ID, Name: p.Name, Slug: p.Slug, PriceIDR: p.PriceIdr, DurationDays: p.DurationDays,
		PostLimit: p.PostLimit, FeaturedAllowed: p.IsFeaturedAllowed, SponsoredAllowed: p.IsSponsoredAllowed,
		HasAnalytics: p.HasAnalytics, HasTalentPool: p.HasTalentPool, Features: features, Active: p.IsActive,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func subscriptionFrom(s sqlc.Subscription, p sqlc.Plan, trial bool) domain.Subscription {
	return domain.Subscription{
		ID: s.ID, OrganizationID: s.OrganizationID, Plan: planFrom(p), Status: domain.SubscriptionStatus(s.Status),
		StartDate: s.StartDate, EndDate: s.EndDate, PostsUsed: s.PostsUsed, PostsLimit: s.PostsLimit,
		ActivatedAt: s.ActivatedAt, ExpiredAt: s.ExpiredAt, CancelledAt: s.CancelledAt,
		ReminderSentAt: s.ExpiryReminderSentAt, Trial: trial, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt,
	}
}

func purchaseFrom(p sqlc.PostPurchase) domain.PostPurchase {
	return domain.PostPurchase{
		ID: p.ID, OrganizationID: p.OrganizationID, Quantity: p.Quantity, PostsUsed: p.PostsUsed,
		UnitPriceIDR: p.UnitPriceIdr, TotalIDR: p.TotalAmountIdr, Status: domain.PurchaseStatus(p.Status),
		ActivatedAt: p.ActivatedAt, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func invoiceFrom(i sqlc.Invoice, orgID uuid.UUID, planName *string, quantity *int32) domain.Invoice {
	return domain.Invoice{
		ID: i.ID, OrganizationID: orgID, SubscriptionID: i.SubscriptionID, PostPurchaseID: i.PostPurchaseID,
		Number: i.InvoiceNumber, AmountIDR: i.AmountIdr, Currency: i.Currency, Status: domain.InvoiceStatus(i.Status),
		ProviderPaymentRequestID: i.ProviderPaymentRequestID, CheckoutURL: i.CheckoutUrl, DueDate: i.DueDate,
		PaidAt: i.PaidAt, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, PlanName: planName, Quantity: quantity,
	}
}

func reservationFrom(r sqlc.EntitlementReservation) domain.Reservation {
	return domain.Reservation{
		ID: r.ID, OrganizationID: r.OrganizationID, JobID: r.JobID, SubscriptionID: r.SubscriptionID,
		PostPurchaseID: r.PostPurchaseID, Status: domain.ReservationStatus(r.Status), Generation: r.Generation,
		ExpiresAt: r.ExpiresAt,
	}
}

func recordFrom(r sqlc.IdempotencyRecord) billing.IdempotencyRecord {
	return billing.IdempotencyRecord{
		ID: r.ID, OrganizationID: r.OrganizationID, Operation: r.Operation, Key: r.IdempotencyKey,
		RequestHash: r.RequestHash, ReferenceID: r.ProviderReferenceID, AttemptStatus: r.ProviderAttemptStatus,
		ResourceType: r.ResourceType, ResourceID: r.ResourceID, ResponseStatus: r.ResponseStatus,
		ResponseBody: r.ResponseBody, CreatedAt: r.CreatedAt,
	}
}

// --- Plans ---

func (r *txRepo) ListPublicPlans(ctx context.Context) ([]domain.Plan, error) {
	rows, err := r.q.ListPublicPlans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Plan, len(rows))
	for i, p := range rows {
		out[i] = planFrom(p)
	}
	return out, nil
}

func (r *txRepo) Plan(ctx context.Context, id uuid.UUID) (domain.Plan, error) {
	p, err := r.q.GetPlan(ctx, id)
	if err != nil {
		return domain.Plan{}, notFound(err)
	}
	return planFrom(p), nil
}

func (r *txRepo) PlanBySlug(ctx context.Context, slug string) (domain.Plan, error) {
	p, err := r.q.GetPlanBySlug(ctx, slug)
	if err != nil {
		return domain.Plan{}, notFound(err)
	}
	return planFrom(p), nil
}

// --- Subscriptions ---

func (r *txRepo) LockLiveSubscription(ctx context.Context, orgID uuid.UUID, day time.Time) (domain.Subscription, error) {
	row, err := r.q.LockLiveSubscription(ctx, sqlc.LockLiveSubscriptionParams{OrganizationID: orgID, Day: day})
	if err != nil {
		return domain.Subscription{}, notFound(err)
	}
	return subscriptionFrom(row.Subscription, row.Plan, row.IsTrial), nil
}

func (r *txRepo) LockSubscription(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	row, err := r.q.LockSubscription(ctx, id)
	if err != nil {
		return domain.Subscription{}, notFound(err)
	}
	return subscriptionFrom(row.Subscription, row.Plan, row.IsTrial), nil
}

func (r *txRepo) CurrentSubscription(ctx context.Context, orgID uuid.UUID, day time.Time) (domain.Subscription, error) {
	row, err := r.q.CurrentSubscription(ctx, sqlc.CurrentSubscriptionParams{OrganizationID: orgID, Day: day})
	if err != nil {
		return domain.Subscription{}, notFound(err)
	}
	return subscriptionFrom(row.Subscription, row.Plan, row.IsTrial), nil
}

func (r *txRepo) InsertSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	row, err := r.q.InsertSubscription(ctx, sqlc.InsertSubscriptionParams{
		OrganizationID: s.OrganizationID, PlanID: s.Plan.ID, Status: string(s.Status), PostsLimit: s.PostsLimit,
	})
	if err != nil {
		return domain.Subscription{}, err
	}
	out := s
	out.ID, out.CreatedAt, out.UpdatedAt = row.ID, row.CreatedAt, row.UpdatedAt
	return out, nil
}

func (r *txRepo) ActivateSubscription(ctx context.Context, id uuid.UUID, start time.Time, end *time.Time, at time.Time) error {
	err := r.q.ActivateSubscription(ctx, sqlc.ActivateSubscriptionParams{StartDate: &start, EndDate: end, At: &at, ID: id})
	if uniqueViolation(err, "idx_subscriptions_org_active") {
		return domain.ErrInvalidState
	}
	return err
}

func (r *txRepo) CancelSubscription(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.q.CancelSubscription(ctx, sqlc.CancelSubscriptionParams{At: &at, ID: id})
}

func (r *txRepo) ExpireSubscription(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.q.ExpireSubscription(ctx, sqlc.ExpireSubscriptionParams{At: &at, ID: id})
}

func (r *txRepo) MarkReminderSent(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.q.MarkReminderSent(ctx, sqlc.MarkReminderSentParams{At: &at, ID: id})
}

func (r *txRepo) AddSubscriptionPosts(ctx context.Context, id uuid.UUID, delta int32) error {
	if err := r.q.AddSubscriptionPosts(ctx, sqlc.AddSubscriptionPostsParams{Delta: delta, ID: id}); err != nil {
		return err
	}
	return r.q.AddTrialPosts(ctx, sqlc.AddTrialPostsParams{Delta: delta, SubscriptionID: id})
}

func (r *txRepo) ExpiringSubscriptions(ctx context.Context, from, to time.Time, limit int) ([]domain.Subscription, error) {
	rows, err := r.q.ExpiringSubscriptions(ctx, sqlc.ExpiringSubscriptionsParams{FromDay: from, ToDay: to, Lim: int32Of(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Subscription, len(rows))
	for i, row := range rows {
		out[i] = subscriptionFrom(row.Subscription, row.Plan, row.IsTrial)
	}
	return out, nil
}

func (r *txRepo) EndedSubscriptions(ctx context.Context, day time.Time, limit int) ([]domain.Subscription, error) {
	rows, err := r.q.EndedSubscriptions(ctx, sqlc.EndedSubscriptionsParams{Day: day, Lim: int32Of(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Subscription, len(rows))
	for i, row := range rows {
		out[i] = subscriptionFrom(row.Subscription, row.Plan, row.IsTrial)
	}
	return out, nil
}

func (r *txRepo) ProvisionCampusPlan(ctx context.Context, orgID, planID uuid.UUID, day, at time.Time) error {
	return r.q.ProvisionCampusPlan(ctx, sqlc.ProvisionCampusPlanParams{OrganizationID: orgID, PlanID: planID, Day: &day, At: &at})
}

// --- Free trials ---

func (r *txRepo) TrialExists(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return r.q.TrialExists(ctx, orgID)
}

func (r *txRepo) InsertTrial(ctx context.Context, orgID, subscriptionID uuid.UUID, start, end time.Time, limit int32) (uuid.UUID, error) {
	id, err := r.q.InsertTrial(ctx, sqlc.InsertTrialParams{
		OrganizationID: orgID, SubscriptionID: subscriptionID, StartDate: start, EndDate: end, PostsLimit: limit,
	})
	if uniqueViolation(err, "idx_free_trials_org") {
		return uuid.Nil, domain.ErrDuplicate
	}
	return id, err
}

func (r *txRepo) EndTrial(ctx context.Context, subscriptionID uuid.UUID, at time.Time) error {
	return r.q.EndTrial(ctx, sqlc.EndTrialParams{At: &at, SubscriptionID: subscriptionID})
}

// --- Post purchases ---

func (r *txRepo) InsertPostPurchase(ctx context.Context, p domain.PostPurchase) (domain.PostPurchase, error) {
	row, err := r.q.InsertPostPurchase(ctx, sqlc.InsertPostPurchaseParams{
		OrganizationID: p.OrganizationID, Quantity: p.Quantity, UnitPriceIdr: p.UnitPriceIDR,
		TotalAmountIdr: p.TotalIDR, Status: string(p.Status),
	})
	if err != nil {
		return domain.PostPurchase{}, err
	}
	return purchaseFrom(row), nil
}

func (r *txRepo) LockPostPurchase(ctx context.Context, id uuid.UUID) (domain.PostPurchase, error) {
	row, err := r.q.LockPostPurchase(ctx, id)
	if err != nil {
		return domain.PostPurchase{}, notFound(err)
	}
	return purchaseFrom(row), nil
}

func (r *txRepo) ActivatePostPurchase(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.q.ActivatePostPurchase(ctx, sqlc.ActivatePostPurchaseParams{At: &at, ID: id})
}

func (r *txRepo) CancelPostPurchase(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.q.CancelPostPurchase(ctx, sqlc.CancelPostPurchaseParams{At: at, ID: id})
}

func (r *txRepo) LockUsableCredit(ctx context.Context, orgID uuid.UUID) (domain.PostPurchase, error) {
	row, err := r.q.LockUsableCredit(ctx, orgID)
	if err != nil {
		return domain.PostPurchase{}, notFound(err)
	}
	return purchaseFrom(row), nil
}

func (r *txRepo) AddPurchasePosts(ctx context.Context, id uuid.UUID, delta int32, at time.Time) error {
	return r.q.AddPurchasePosts(ctx, sqlc.AddPurchasePostsParams{Delta: delta, At: at, ID: id})
}

func (r *txRepo) ListPostPurchases(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]domain.PostPurchase, int64, error) {
	rows, err := r.q.ListPostPurchases(ctx, sqlc.ListPostPurchasesParams{OrganizationID: orgID, Limit: int32Of(limit), Offset: int32Of(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.q.CountPostPurchases(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.PostPurchase, len(rows))
	for i, p := range rows {
		out[i] = purchaseFrom(p)
	}
	return out, total, nil
}

func (r *txRepo) CreditsRemaining(ctx context.Context, orgID uuid.UUID) (int64, error) {
	return r.q.CreditsRemaining(ctx, orgID)
}

// --- Invoices ---

func (r *txRepo) NextInvoiceNumber(ctx context.Context) (int64, error) {
	return r.q.NextInvoiceNumber(ctx)
}

func (r *txRepo) InsertInvoice(ctx context.Context, inv domain.Invoice) (domain.Invoice, error) {
	row, err := r.q.InsertInvoice(ctx, sqlc.InsertInvoiceParams{
		SubscriptionID: inv.SubscriptionID, PostPurchaseID: inv.PostPurchaseID, InvoiceNumber: inv.Number,
		AmountIdr: inv.AmountIDR, Currency: inv.Currency, Status: string(inv.Status), DueDate: inv.DueDate,
	})
	if err != nil {
		return domain.Invoice{}, err
	}
	return invoiceFrom(row, inv.OrganizationID, inv.PlanName, inv.Quantity), nil
}

func (r *txRepo) SetInvoiceCheckout(ctx context.Context, id uuid.UUID, providerID, checkoutURL string, at time.Time) error {
	err := r.q.SetInvoiceCheckout(ctx, sqlc.SetInvoiceCheckoutParams{ProviderID: &providerID, CheckoutUrl: &checkoutURL, At: at, ID: id})
	if uniqueViolation(err, "idx_invoices_provider_payment_request") {
		return domain.ErrDuplicate
	}
	return err
}

func (r *txRepo) SetInvoiceProviderID(ctx context.Context, id uuid.UUID, providerID string, at time.Time) error {
	err := r.q.SetInvoiceProviderID(ctx, sqlc.SetInvoiceProviderIDParams{ProviderID: &providerID, At: at, ID: id})
	if uniqueViolation(err, "idx_invoices_provider_payment_request") {
		return domain.ErrDuplicate
	}
	return err
}

func (r *txRepo) SetInvoiceStatus(ctx context.Context, id uuid.UUID, status domain.InvoiceStatus, paidAt *time.Time, at time.Time) error {
	return r.q.SetInvoiceStatus(ctx, sqlc.SetInvoiceStatusParams{Status: string(status), PaidAt: paidAt, At: at, ID: id})
}

func (r *txRepo) LockInvoiceByNumber(ctx context.Context, number string) (domain.Invoice, error) {
	row, err := r.q.LockInvoiceByNumber(ctx, number)
	if err != nil {
		return domain.Invoice{}, notFound(err)
	}
	return invoiceFrom(row.Invoice, row.OrganizationID, row.PlanName, row.Quantity), nil
}

func (r *txRepo) InvoiceByNumber(ctx context.Context, number string) (domain.Invoice, error) {
	row, err := r.q.InvoiceByNumber(ctx, number)
	if err != nil {
		return domain.Invoice{}, notFound(err)
	}
	return invoiceFrom(row.Invoice, row.OrganizationID, row.PlanName, row.Quantity), nil
}

func (r *txRepo) Invoice(ctx context.Context, orgID, id uuid.UUID) (domain.Invoice, error) {
	row, err := r.q.GetInvoice(ctx, sqlc.GetInvoiceParams{ID: id, OrganizationID: orgID})
	if err != nil {
		return domain.Invoice{}, notFound(err)
	}
	return invoiceFrom(row.Invoice, row.OrganizationID, row.PlanName, row.Quantity), nil
}

func (r *txRepo) ListInvoices(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]domain.Invoice, int64, error) {
	rows, err := r.q.ListInvoices(ctx, sqlc.ListInvoicesParams{OrganizationID: orgID, Lim: int32Of(limit), Off: int32Of(offset)})
	if err != nil {
		return nil, 0, err
	}
	total, err := r.q.CountInvoices(ctx, orgID)
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Invoice, len(rows))
	for i, row := range rows {
		out[i] = invoiceFrom(row.Invoice, row.OrganizationID, row.PlanName, row.Quantity)
	}
	return out, total, nil
}

func (r *txRepo) Transactions(ctx context.Context, invoiceID uuid.UUID) ([]domain.Transaction, error) {
	rows, err := r.q.ListTransactions(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Transaction, len(rows))
	for i, t := range rows {
		out[i] = domain.Transaction{
			ID: t.ID, InvoiceID: t.InvoiceID, ProviderPaymentID: t.ProviderPaymentID, AmountIDR: t.AmountIdr,
			Method: t.PaymentMethod, Status: t.Status, ProcessedAt: t.ProcessedAt, CreatedAt: t.CreatedAt,
		}
	}
	return out, nil
}

func (r *txRepo) InsertTransaction(ctx context.Context, t domain.Transaction, providerResponse []byte) (bool, error) {
	n, err := r.q.InsertTransaction(ctx, sqlc.InsertTransactionParams{
		InvoiceID: t.InvoiceID, ProviderPaymentID: t.ProviderPaymentID, AmountIdr: t.AmountIDR,
		PaymentMethod: t.Method, Status: t.Status, ProviderResponse: providerResponse, ProcessedAt: t.ProcessedAt,
	})
	return n == 1, err
}

// --- Idempotency ---

func (r *txRepo) ClaimIdempotency(ctx context.Context, rec billing.IdempotencyRecord, expires time.Time) (billing.IdempotencyRecord, bool, error) {
	row, err := r.q.InsertIdempotency(ctx, sqlc.InsertIdempotencyParams{
		OrganizationID: rec.OrganizationID, Operation: rec.Operation, IdempotencyKey: rec.Key,
		RequestHash: rec.RequestHash, ExpiresAt: &expires,
	})
	if err == nil {
		return recordFrom(row), true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return billing.IdempotencyRecord{}, false, err
	}
	row, err = r.q.LockIdempotency(ctx, sqlc.LockIdempotencyParams{
		OrganizationID: rec.OrganizationID, Operation: rec.Operation, IdempotencyKey: rec.Key,
	})
	if err != nil {
		return billing.IdempotencyRecord{}, false, err
	}
	return recordFrom(row), false, nil
}

func (r *txRepo) StartAttempt(ctx context.Context, id uuid.UUID, reference, resourceType string, resourceID uuid.UUID) error {
	return r.q.StartAttempt(ctx, sqlc.StartAttemptParams{
		Reference: &reference, ResourceType: &resourceType, ResourceID: &resourceID, ID: id,
	})
}

func (r *txRepo) FinishAttempt(ctx context.Context, id uuid.UUID, status string, responseStatus int16, body []byte) error {
	return r.q.FinishAttempt(ctx, sqlc.FinishAttemptParams{Status: status, ResponseStatus: &responseStatus, ResponseBody: body, ID: id})
}

func (r *txRepo) SetAttemptStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.q.SetAttemptStatus(ctx, sqlc.SetAttemptStatusParams{Status: status, ID: id})
}

func (r *txRepo) LockAttemptByReference(ctx context.Context, reference string) (billing.IdempotencyRecord, error) {
	row, err := r.q.LockAttemptByReference(ctx, &reference)
	if err != nil {
		return billing.IdempotencyRecord{}, notFound(err)
	}
	return recordFrom(row), nil
}

// --- Webhook receipts ---

func (r *txRepo) InsertReceipt(ctx context.Context, w domain.Webhook, at time.Time) (uuid.UUID, bool, error) {
	id, err := r.q.InsertReceipt(ctx, sqlc.InsertReceiptParams{
		Provider: domain.ProviderXendit, WebhookID: w.ID, EventType: w.Event, PayloadHash: w.Hash, ReceivedAt: at,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	return id, err == nil, err
}

func (r *txRepo) Receipt(ctx context.Context, webhookID string) (domain.Receipt, error) {
	row, err := r.q.GetReceipt(ctx, sqlc.GetReceiptParams{Provider: domain.ProviderXendit, WebhookID: webhookID})
	if err != nil {
		return domain.Receipt{}, notFound(err)
	}
	return domain.Receipt{
		ID: row.ID, WebhookID: row.WebhookID, EventType: row.EventType, PayloadHash: row.PayloadHash,
		Status: row.Status, FailureReason: row.FailureReason,
	}, nil
}

func (r *txRepo) FinishReceipt(ctx context.Context, id uuid.UUID, status string, reason *string, at time.Time) error {
	return r.q.FinishReceipt(ctx, sqlc.FinishReceiptParams{Status: status, FailureReason: reason, At: &at, ID: id})
}

// --- Entitlements ---

func (r *txRepo) LockOrganization(ctx context.Context, orgID uuid.UUID) error {
	return r.q.LockOrganization(ctx, orgID)
}

func (r *txRepo) LockReservation(ctx context.Context, orgID, jobID uuid.UUID) (domain.Reservation, error) {
	row, err := r.q.LockReservation(ctx, sqlc.LockReservationParams{OrganizationID: orgID, JobID: jobID})
	if err != nil {
		return domain.Reservation{}, notFound(err)
	}
	return reservationFrom(row), nil
}

func (r *txRepo) InsertReservation(ctx context.Context, res domain.Reservation, key string, at time.Time) (domain.Reservation, error) {
	row, err := r.q.InsertReservation(ctx, sqlc.InsertReservationParams{
		OrganizationID: res.OrganizationID, JobID: res.JobID, IdempotencyKey: key,
		SubscriptionID: res.SubscriptionID, PostPurchaseID: res.PostPurchaseID, ReservedAt: at, ExpiresAt: res.ExpiresAt,
	})
	if uniqueViolation(err, "idx_entitlement_reservations_key") {
		return domain.Reservation{}, domain.ErrRequestKeyReused
	}
	if err != nil {
		return domain.Reservation{}, err
	}
	return reservationFrom(row), nil
}

func (r *txRepo) RenewReservation(ctx context.Context, res domain.Reservation, at time.Time) (domain.Reservation, error) {
	row, err := r.q.RenewReservation(ctx, sqlc.RenewReservationParams{
		SubscriptionID: res.SubscriptionID, PostPurchaseID: res.PostPurchaseID, Generation: res.Generation,
		At: at, ExpiresAt: res.ExpiresAt, ID: res.ID,
	})
	if err != nil {
		return domain.Reservation{}, err
	}
	return reservationFrom(row), nil
}

func (r *txRepo) SetReservationStatus(ctx context.Context, id uuid.UUID, status domain.ReservationStatus, at time.Time) (domain.Reservation, error) {
	row, err := r.q.SetReservationStatus(ctx, sqlc.SetReservationStatusParams{Status: string(status), At: at, ID: id})
	if err != nil {
		return domain.Reservation{}, notFound(err)
	}
	return reservationFrom(row), nil
}

func (r *txRepo) LedgerEntry(ctx context.Context, key string) (string, []byte, error) {
	row, err := r.q.LedgerEntry(ctx, key)
	if err != nil {
		return "", nil, notFound(err)
	}
	return row.RequestHash, row.Response, nil
}

func (r *txRepo) AddLedgerEntry(ctx context.Context, reservationID uuid.UUID, generation int32, action, key, hash string, response []byte) (bool, error) {
	n, err := r.q.AddLedgerEntry(ctx, sqlc.AddLedgerEntryParams{
		ReservationID: reservationID, Generation: generation, Action: action, IdempotencyKey: key,
		RequestHash: hash, Response: response,
	})
	return n == 1, err
}

func (r *txRepo) LockExpiredReservations(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error) {
	rows, err := r.q.LockExpiredReservations(ctx, sqlc.LockExpiredReservationsParams{Now: now, Lim: int32Of(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Reservation, len(rows))
	for i, row := range rows {
		out[i] = reservationFrom(row)
	}
	return out, nil
}

// --- Outbox ---

func (r *txRepo) AddEvent(ctx context.Context, e outbox.Event) error {
	_, err := r.outbox.Add(ctx, r.tx, e)
	return err
}
