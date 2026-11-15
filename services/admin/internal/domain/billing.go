package domain

import (
	"time"

	"github.com/google/uuid"
)

// BillingStats are the billing counters of one UTC day from Payment
// GetDailyStats (ADR-0030 §7).
type BillingStats struct {
	RevenueIDR                int64
	CompletedPayments         int64
	NewSubscriptions          int64
	ActiveSubscriptions       int64
	ActiveSubscriptionsByPlan map[string]int64
	PostCreditsSold           int64
}

// Subscription is one row of the admin subscription table (FR-717).
type Subscription struct {
	ID               uuid.UUID
	OrganizationID   uuid.UUID
	OrganizationName *string
	PlanID           uuid.UUID
	PlanName         string
	PlanSlug         string
	Status           string
	// StartDate and EndDate are UTC days; nil when not set.
	StartDate   *time.Time
	EndDate     *time.Time
	PostsUsed   int32
	PostsLimit  int32
	ActivatedAt *time.Time
	CancelledAt *time.Time
	CreatedAt   time.Time
}

// SubscriptionFilter filters the subscription table; empty means any.
type SubscriptionFilter struct {
	Status         string
	PlanID         *uuid.UUID
	OrganizationID *uuid.UUID
}

// Transaction is one row of the admin transaction table (FR-718).
type Transaction struct {
	ID               uuid.UUID
	InvoiceID        uuid.UUID
	InvoiceNumber    string
	OrganizationID   uuid.UUID
	OrganizationName *string
	Purpose          string
	PlanName         *string
	AmountIDR        int64
	PaymentMethod    string
	Status           string
	ProcessedAt      *time.Time
	CreatedAt        time.Time
}

// TransactionFilter filters the transaction table; From and To are
// inclusive UTC days on created_at, nil means open.
type TransactionFilter struct {
	Status         string
	PaymentMethod  string
	OrganizationID *uuid.UUID
	From           *time.Time
	To             *time.Time
}

// Plan is a subscription plan as the admin plan editor sees it (FR-719).
type Plan struct {
	ID                  uuid.UUID
	Name                string
	Slug                string
	PriceIDR            int64
	DurationDays        int32
	PostLimit           int32
	IsFeaturedAllowed   bool
	IsSponsoredAllowed  bool
	HasAnalytics        bool
	HasTalentPool       bool
	Features            []string
	IsActive            bool
	ActiveSubscriptions int64
}

// PlanInput is a plan to create (Create) or the fields to change (Update,
// nil means unchanged).
type PlanInput struct {
	Name               *string
	Slug               *string
	PriceIDR           *int64
	DurationDays       *int32
	PostLimit          *int32
	IsFeaturedAllowed  *bool
	IsSponsoredAllowed *bool
	HasAnalytics       *bool
	HasTalentPool      *bool
	Features           *[]string
	IsActive           *bool
}

// PlanDeletion is the result of a plan delete: Deleted is false when the
// plan was deactivated instead.
type PlanDeletion struct {
	ID       uuid.UUID
	Deleted  bool
	IsActive bool
}
