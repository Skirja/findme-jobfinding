// Package billing holds the use cases of the Payment service (SRS
// FR-501–FR-522, ADR-0015): plans, subscriptions, the free trial, post
// credits, invoices, the provider webhook, job-publish entitlements and the
// schedulers. Adapters implement the ports in this file.
package billing

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Organizations reads organizations from Job over gRPC.
type Organizations interface {
	// Member returns the user's organization and billing permission;
	// domain.ErrOrganizationNotFound when the user has none.
	Member(ctx context.Context, userID uuid.UUID) (domain.Membership, error)
	// BillingInfo returns the billing identity; domain.ErrNotFound when the
	// organization does not exist.
	BillingInfo(ctx context.Context, orgID uuid.UUID) (domain.BillingInfo, error)
}

// PaymentRequest asks the provider for a checkout of one invoice.
type PaymentRequest struct {
	// ReferenceID is the stable reference persisted before the call: the
	// invoice number.
	ReferenceID string
	AmountIDR   int64
	Description string
	// ReturnURL is where the provider sends the browser after checkout.
	ReturnURL string
}

// PaymentRequestResult is the provider's answer.
type PaymentRequestResult struct {
	ProviderID  string
	CheckoutURL string
}

// Provider errors. A rejected request created nothing at the provider; an
// ambiguous one may have (timeout, connection loss, 5xx) and must never be
// retried automatically (ADR-0015).
var (
	ErrProviderRejected  = errors.New("payment provider rejected the request")
	ErrProviderAmbiguous = errors.New("payment provider result unknown")
)

// Provider creates Payment Requests (Xendit Payments API v3 or the stub).
type Provider interface {
	CreatePaymentRequest(ctx context.Context, r PaymentRequest) (PaymentRequestResult, error)
}

// IdempotencyRecord is the replay state of one mutating request (ERD §8.7).
type IdempotencyRecord struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Operation      string
	Key            string
	RequestHash    string
	ReferenceID    *string
	AttemptStatus  string
	ResourceType   *string
	ResourceID     *uuid.UUID
	ResponseStatus *int16
	ResponseBody   []byte
	CreatedAt      time.Time
}

// Provider attempt states (ERD §8.7).
const (
	AttemptNotStarted  = "not_started"
	AttemptInFlight    = "in_flight"
	AttemptReconciling = "reconciling"
	AttemptResolved    = "resolved"
	AttemptFailed      = "failed"
)

// Page is a page of a list.
type Page[T any] struct {
	Items   []T
	Total   int64
	Page    int
	PerPage int
}

// Tx is the unit of work over the payment schema.
type Tx interface {
	// Plans
	ListPublicPlans(ctx context.Context) ([]domain.Plan, error)
	Plan(ctx context.Context, id uuid.UUID) (domain.Plan, error)
	PlanBySlug(ctx context.Context, slug string) (domain.Plan, error)

	// Subscriptions. LockLiveSubscription locks the organization's active
	// subscription live on day; domain.ErrNotFound when there is none.
	LockLiveSubscription(ctx context.Context, orgID uuid.UUID, day time.Time) (domain.Subscription, error)
	LockSubscription(ctx context.Context, id uuid.UUID) (domain.Subscription, error)
	// CurrentSubscription is the live one, else the most recently ended.
	CurrentSubscription(ctx context.Context, orgID uuid.UUID, day time.Time) (domain.Subscription, error)
	InsertSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error)
	// ActivateSubscription makes s active from start to end (nil: no end).
	ActivateSubscription(ctx context.Context, id uuid.UUID, start time.Time, end *time.Time, at time.Time) error
	CancelSubscription(ctx context.Context, id uuid.UUID, at time.Time) error
	ExpireSubscription(ctx context.Context, id uuid.UUID, at time.Time) error
	MarkReminderSent(ctx context.Context, id uuid.UUID, at time.Time) error
	// AddSubscriptionPosts adds delta (+1 hold, -1 restore) to posts_used,
	// never below zero, and to the linked free trial.
	AddSubscriptionPosts(ctx context.Context, id uuid.UUID, delta int32) error
	// ExpiringSubscriptions lists live subscriptions ending in [from, to]
	// whose reminder was not sent; EndedSubscriptions active ones ended
	// before day.
	ExpiringSubscriptions(ctx context.Context, from, to time.Time, limit int) ([]domain.Subscription, error)
	EndedSubscriptions(ctx context.Context, day time.Time, limit int) ([]domain.Subscription, error)

	// Free trials
	TrialExists(ctx context.Context, orgID uuid.UUID) (bool, error)
	InsertTrial(ctx context.Context, orgID, subscriptionID uuid.UUID, start, end time.Time, limit int32) (uuid.UUID, error)
	EndTrial(ctx context.Context, subscriptionID uuid.UUID, at time.Time) error

	// Post purchases
	InsertPostPurchase(ctx context.Context, p domain.PostPurchase) (domain.PostPurchase, error)
	LockPostPurchase(ctx context.Context, id uuid.UUID) (domain.PostPurchase, error)
	ActivatePostPurchase(ctx context.Context, id uuid.UUID, at time.Time) error
	CancelPostPurchase(ctx context.Context, id uuid.UUID, at time.Time) error
	// LockUsableCredit locks the oldest active purchase with a credit left.
	LockUsableCredit(ctx context.Context, orgID uuid.UUID) (domain.PostPurchase, error)
	// AddPurchasePosts adds delta to posts_used and moves the purchase
	// between active and exhausted.
	AddPurchasePosts(ctx context.Context, id uuid.UUID, delta int32, at time.Time) error
	ListPostPurchases(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]domain.PostPurchase, int64, error)
	CreditsRemaining(ctx context.Context, orgID uuid.UUID) (int64, error)

	// Invoices
	NextInvoiceNumber(ctx context.Context) (int64, error)
	InsertInvoice(ctx context.Context, inv domain.Invoice) (domain.Invoice, error)
	SetInvoiceCheckout(ctx context.Context, id uuid.UUID, providerID, checkoutURL string, at time.Time) error
	SetInvoiceProviderID(ctx context.Context, id uuid.UUID, providerID string, at time.Time) error
	SetInvoiceStatus(ctx context.Context, id uuid.UUID, status domain.InvoiceStatus, paidAt *time.Time, at time.Time) error
	// LockInvoiceByNumber locks an invoice by its number (the provider
	// reference); InvoiceByNumber reads it without a lock.
	LockInvoiceByNumber(ctx context.Context, number string) (domain.Invoice, error)
	InvoiceByNumber(ctx context.Context, number string) (domain.Invoice, error)
	// Invoice returns an invoice of orgID; another organization's is
	// domain.ErrNotFound.
	Invoice(ctx context.Context, orgID, id uuid.UUID) (domain.Invoice, error)
	ListInvoices(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]domain.Invoice, int64, error)
	Transactions(ctx context.Context, invoiceID uuid.UUID) ([]domain.Transaction, error)
	// InsertTransaction stores a provider payment; false when that provider
	// payment ID is already recorded.
	InsertTransaction(ctx context.Context, t domain.Transaction, providerResponse []byte) (bool, error)

	// Idempotency (ERD §8.7). ClaimIdempotency inserts a not_started record
	// or locks the existing one; created reports which.
	ClaimIdempotency(ctx context.Context, r IdempotencyRecord, expires time.Time) (rec IdempotencyRecord, created bool, err error)
	StartAttempt(ctx context.Context, id uuid.UUID, reference, resourceType string, resourceID uuid.UUID) error
	FinishAttempt(ctx context.Context, id uuid.UUID, status string, responseStatus int16, body []byte) error
	SetAttemptStatus(ctx context.Context, id uuid.UUID, status string) error
	// LockAttemptByReference locks the record of a provider reference;
	// domain.ErrNotFound when there is none.
	LockAttemptByReference(ctx context.Context, reference string) (IdempotencyRecord, error)

	// Webhook receipts (ERD §8.10). InsertReceipt reports false when the
	// webhook-id is already stored; Receipt then returns it.
	InsertReceipt(ctx context.Context, w domain.Webhook, at time.Time) (uuid.UUID, bool, error)
	Receipt(ctx context.Context, webhookID string) (domain.Receipt, error)
	FinishReceipt(ctx context.Context, id uuid.UUID, status string, reason *string, at time.Time) error

	// LockOrganization serializes, until the transaction ends, every
	// entitlement and subscription change of the organization: reserves of
	// different jobs, captures, trials and cancellations.
	LockOrganization(ctx context.Context, orgID uuid.UUID) error

	// Entitlement reservations (ERD §8.8–§8.9).
	LockReservation(ctx context.Context, orgID, jobID uuid.UUID) (domain.Reservation, error)
	InsertReservation(ctx context.Context, r domain.Reservation, key string, at time.Time) (domain.Reservation, error)
	// RenewReservation starts generation r.Generation on the row.
	RenewReservation(ctx context.Context, r domain.Reservation, at time.Time) (domain.Reservation, error)
	SetReservationStatus(ctx context.Context, id uuid.UUID, status domain.ReservationStatus, at time.Time) (domain.Reservation, error)
	// LedgerEntry returns the stored request of key; domain.ErrNotFound
	// when there is none.
	LedgerEntry(ctx context.Context, key string) (hash string, response []byte, err error)
	// AddLedgerEntry stores a request; false when (reservation, generation,
	// action) or the key is already recorded.
	AddLedgerEntry(ctx context.Context, reservationID uuid.UUID, generation int32, action, key, hash string, response []byte) (bool, error)
	// LockExpiredReservations locks held reservations past their deadline.
	LockExpiredReservations(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error)

	// ProvisionCampusPlan gives a campus organization its active campus
	// partnership subscription unless it has an active one (FR-517).
	ProvisionCampusPlan(ctx context.Context, orgID, planID uuid.UUID, day, at time.Time) error

	// AddEvent writes an event to the transactional outbox.
	AddEvent(ctx context.Context, e outbox.Event) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil, and runs the retention and housekeeping statements.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
	// MarkStaleAttempts moves in-flight attempts started before cutoff to
	// reconciling: the process died during the provider call.
	MarkStaleAttempts(ctx context.Context, cutoff time.Time) (int64, error)
	// PurgeIdempotency removes finished records that expired before now.
	PurgeIdempotency(ctx context.Context, now time.Time) (int64, error)
}
