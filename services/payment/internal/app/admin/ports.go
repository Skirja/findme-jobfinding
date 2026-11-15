// Package admin holds the billing administration use cases of Payment
// (SRS FR-717–FR-719, FR-722; ADR-0030 §7): the subscription and
// transaction tables, the plan editor and the daily billing counters. Its
// only caller is the Admin service over gRPC, which is trusted for the role
// check (TDD §4.2).
package admin

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Organizations reads organization names from Job over gRPC.
type Organizations interface {
	// BillingInfo returns the billing identity; domain.ErrNotFound when
	// the organization does not exist.
	BillingInfo(ctx context.Context, orgID uuid.UUID) (domain.BillingInfo, error)
}

// SubscriptionFilter narrows the subscription table; nil means any.
type SubscriptionFilter struct {
	Status         *domain.SubscriptionStatus
	PlanID         *uuid.UUID
	OrganizationID *uuid.UUID
}

// TransactionFilter narrows the transaction table; nil means any. From and
// Before bound created_at: From inclusive, Before exclusive.
type TransactionFilter struct {
	Status         *string
	PaymentMethod  *string
	OrganizationID *uuid.UUID
	From           *time.Time
	Before         *time.Time
}

// TransactionRow is one row of the admin transaction table.
type TransactionRow struct {
	ID             uuid.UUID
	InvoiceID      uuid.UUID
	InvoiceNumber  string
	OrganizationID uuid.UUID
	// OrganizationName is filled from Job; empty when Job cannot answer.
	OrganizationName string
	Purpose          domain.Purpose
	// PlanName is set for a subscription invoice.
	PlanName      *string
	AmountIDR     int64
	PaymentMethod string
	Status        string
	ProcessedAt   *time.Time
	CreatedAt     time.Time
}

// PlanRow is a plan with its number of active subscriptions.
type PlanRow struct {
	Plan                domain.Plan
	ActiveSubscriptions int64
}

// Usage counts the subscriptions of a plan: Open are pending, active or
// suspended; Total is every subscription that references the plan.
type Usage struct {
	Open  int64
	Total int64
}

// PlanCount is a number of subscriptions of one plan.
type PlanCount struct {
	Slug  string
	Count int64
}

// Stats are the billing counters of one UTC day (ADR-0030 §7).
type Stats struct {
	RevenueIDR          int64
	CompletedPayments   int64
	NewSubscriptions    int64
	ActiveSubscriptions int64
	ActiveByPlan        []PlanCount
	PostCreditsSold     int64
}

// Tx is the unit of work over the payment schema.
type Tx interface {
	// ListSubscriptions returns a page of subscriptions with their plan,
	// newest first, and the number matching the filter.
	ListSubscriptions(ctx context.Context, f SubscriptionFilter, p Page) ([]domain.Subscription, int64, error)
	// ListTransactions returns a page of transactions, newest first, and
	// the number matching the filter.
	ListTransactions(ctx context.Context, f TransactionFilter, p Page) ([]TransactionRow, int64, error)
	// ListPlans returns every plan by price then name.
	ListPlans(ctx context.Context) ([]PlanRow, error)
	// ActiveSubscriptions counts the active subscriptions of a plan.
	ActiveSubscriptions(ctx context.Context, planID uuid.UUID) (int64, error)
	// LockPlan locks a plan until the transaction ends; domain.ErrNotFound
	// when it does not exist.
	LockPlan(ctx context.Context, id uuid.UUID) (domain.Plan, error)
	// InsertPlan and UpdatePlan return domain.ErrSlugTaken when another
	// plan has the slug.
	InsertPlan(ctx context.Context, p domain.Plan, at time.Time) (domain.Plan, error)
	UpdatePlan(ctx context.Context, p domain.Plan, at time.Time) (domain.Plan, error)
	PlanUsage(ctx context.Context, id uuid.UUID) (Usage, error)
	DeletePlan(ctx context.Context, id uuid.UUID) error
	// DailyStats counts the day [from, to) and the subscriptions live on
	// today.
	DailyStats(ctx context.Context, from, to, today time.Time) (Stats, error)
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}
