// Package domain holds the Payment model (ERD §8; SRS FR-501–FR-522):
// plans, subscriptions, post purchases, invoices, transactions and
// job-publish reservations, with the rules that need no storage.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Errors of the use cases. Transports map them to HTTP and gRPC statuses.
var (
	ErrNotFound             = errors.New("not found")
	ErrOrganizationNotFound = errors.New("organization not found")
	ErrRoleNotAllowed       = errors.New("role not allowed")
	ErrForbidden            = errors.New("forbidden")
	ErrInvalidState         = errors.New("invalid state")
	ErrDuplicate            = errors.New("duplicate resource")
	ErrIdempotencyKeyReused = errors.New("idempotency key reused with another request")
	ErrRequestInProgress    = errors.New("request still in progress")
	// ErrGateway is a provider failure; the attempt is failed or reconciling.
	ErrGateway = errors.New("payment gateway error")
	// ErrWebhookConflict is a webhook-id replayed with another payload.
	ErrWebhookConflict = errors.New("webhook replay conflict")
	// ErrUnknownReference is a webhook for no invoice of FINDME.
	ErrUnknownReference = errors.New("unknown payment reference")
	// ErrWebhookMismatch is a webhook whose amount, currency, status or
	// provider IDs do not match the invoice.
	ErrWebhookMismatch = errors.New("webhook does not match the invoice")
	// ErrNoEntitlement means the organization has no post left.
	ErrNoEntitlement = errors.New("no job-post entitlement left")
	// ErrStaleGeneration is a commit or release of an older generation.
	ErrStaleGeneration = errors.New("stale reservation generation")
	// ErrRequestKeyReused is an entitlement request key sent with another
	// request.
	ErrRequestKeyReused = errors.New("request key reused with another request")
	ErrInvalidArgument  = errors.New("invalid argument")
)

// FieldError is a semantic validation failure of one request field (422).
type FieldError struct {
	Field, Code, Message string
}

func (e *FieldError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

// Role is the account role carried by the access token.
type Role string

// Account roles.
const (
	RoleSeeker   Role = "seeker"
	RoleEmployer Role = "employer"
	RoleCampus   Role = "campus"
	RoleAdmin    Role = "admin"
)

// OrgType is company or campus.
type OrgType string

// Organization types.
const (
	OrgCompany OrgType = "company"
	OrgCampus  OrgType = "campus"
)

// Membership is the caller's place in an organization, read from Job.
type Membership struct {
	OrganizationID uuid.UUID
	Type           OrgType
	// CanManage is the billing permission: owner or hr of a company.
	CanManage bool
}

// BillingInfo is the billing identity of an organization, read from Job.
type BillingInfo struct {
	OrganizationID       uuid.UUID
	Name                 string
	Type                 OrgType
	BillingContactUserID uuid.UUID
}

// CampusPlanSlug is the campus partnership plan (FR-517, ERD §8.1): no
// payment, no post limit, never on the pricing page.
const CampusPlanSlug = "campus-partnership"

// Trial terms (FR-512).
const (
	TrialDays      = 14
	TrialPostLimit = 3
)

// Plan is a subscription plan (ERD §8.1).
type Plan struct {
	ID               uuid.UUID
	Name             string
	Slug             string
	PriceIDR         int64
	DurationDays     int32
	PostLimit        int32
	FeaturedAllowed  bool
	SponsoredAllowed bool
	HasAnalytics     bool
	HasTalentPool    bool
	Features         []string
	Active           bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Unlimited reports whether the plan's post limit is not enforced.
func (p Plan) Unlimited() bool { return p.Slug == CampusPlanSlug }

// Purchasable reports whether an employer may subscribe to, or trial, p.
func (p Plan) Purchasable() bool { return p.Active && p.Slug != CampusPlanSlug && p.PriceIDR > 0 }

// SubscriptionStatus is the stored lifecycle state (ERD §8.2).
type SubscriptionStatus string

// Subscription states. The API adds the derived `trial`.
const (
	SubPending   SubscriptionStatus = "pending"
	SubActive    SubscriptionStatus = "active"
	SubSuspended SubscriptionStatus = "suspended"
	SubExpired   SubscriptionStatus = "expired"
	SubCancelled SubscriptionStatus = "cancelled"
	// SubTrial is the API status of an active subscription that carries a
	// free trial; it is never stored.
	SubTrial SubscriptionStatus = "trial"
)

// Subscription is one subscription of an organization, with its plan.
type Subscription struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Plan           Plan
	Status         SubscriptionStatus
	StartDate      *time.Time
	EndDate        *time.Time
	PostsUsed      int32
	PostsLimit     int32
	ActivatedAt    *time.Time
	ExpiredAt      *time.Time
	CancelledAt    *time.Time
	// ReminderSentAt is when the FR-515 expiry reminder was emitted.
	ReminderSentAt *time.Time
	// Trial is set when the subscription carries the organization's free
	// trial.
	Trial     bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// LiveOn reports whether the subscription grants access on day (a UTC
// date): active and before its end date. EndDate is exclusive: a 30-day
// plan started on 1 July has end date 31 July and grants access through
// 30 July. A campus partnership has no end.
func (s Subscription) LiveOn(day time.Time) bool {
	return s.Status == SubActive && (s.EndDate == nil || day.Before(*s.EndDate))
}

// APIStatus is the status shown to the employer (API.md §8.2): an active
// trial is `trial`, and an active subscription past its end date is already
// `expired` even before the scheduler records it.
func (s Subscription) APIStatus(day time.Time) SubscriptionStatus {
	if s.Status == SubActive && !s.LiveOn(day) {
		return SubExpired
	}
	if s.Status == SubActive && s.Trial {
		return SubTrial
	}
	return s.Status
}

// PostsRemaining is the quota left in the period.
func (s Subscription) PostsRemaining() int32 { return max(s.PostsLimit-s.PostsUsed, 0) }

// HasQuota reports whether one more post can be held.
func (s Subscription) HasQuota() bool { return s.Plan.Unlimited() || s.PostsUsed < s.PostsLimit }

// PurchaseStatus is the entitlement state of a post purchase (ERD §8.3).
type PurchaseStatus string

// Post purchase states.
const (
	PurchasePending   PurchaseStatus = "pending"
	PurchaseActive    PurchaseStatus = "active"
	PurchaseExhausted PurchaseStatus = "exhausted"
	PurchaseCancelled PurchaseStatus = "cancelled"
	PurchaseRefunded  PurchaseStatus = "refunded"
)

// PostPurchase is a one-time purchase of post credits.
type PostPurchase struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Quantity       int32
	PostsUsed      int32
	UnitPriceIDR   int64
	TotalIDR       int64
	Status         PurchaseStatus
	ActivatedAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Remaining is the number of unused credits.
func (p PostPurchase) Remaining() int32 { return max(p.Quantity-p.PostsUsed, 0) }

// Post credit purchase bounds (FR-519, contract PostPurchaseRequest).
const (
	MinCredits = 1
	MaxCredits = 50
)

// InvoiceStatus is the state of an invoice (ERD §8.4).
type InvoiceStatus string

// Invoice states. `paid` is terminal (ADR-0015).
const (
	InvoicePending InvoiceStatus = "pending"
	InvoicePaid    InvoiceStatus = "paid"
	InvoiceFailed  InvoiceStatus = "failed"
	InvoiceVoid    InvoiceStatus = "void"
)

// Purpose is what an invoice pays for.
type Purpose string

// Invoice purposes.
const (
	PurposeSubscription Purpose = "subscription"
	PurposePostPurchase Purpose = "post_purchase"
)

// Invoice is FINDME's own invoice (FR-503).
type Invoice struct {
	ID                       uuid.UUID
	OrganizationID           uuid.UUID
	SubscriptionID           *uuid.UUID
	PostPurchaseID           *uuid.UUID
	Number                   string
	AmountIDR                int64
	Currency                 string
	Status                   InvoiceStatus
	ProviderPaymentRequestID *string
	CheckoutURL              *string
	DueDate                  *time.Time
	PaidAt                   *time.Time
	CreatedAt                time.Time
	UpdatedAt                time.Time
	// PlanName is set for a subscription invoice, Quantity for credits.
	PlanName *string
	Quantity *int32
}

// Purpose reports what the invoice pays for.
func (i Invoice) Purpose() Purpose {
	if i.SubscriptionID != nil {
		return PurposeSubscription
	}
	return PurposePostPurchase
}

// PublicCheckoutURL is the checkout page while the invoice can still be
// paid; it is hidden afterwards.
func (i Invoice) PublicCheckoutURL() *string {
	if i.Status != InvoicePending {
		return nil
	}
	return i.CheckoutURL
}

// Currency is the only currency FINDME bills in (ERD §1.7).
const Currency = "IDR"

// InvoiceNumber formats the n-th invoice of a year: INV-2026-000001.
func InvoiceNumber(year int, n int64) string { return fmt.Sprintf("INV-%d-%06d", year, n) }

// Transaction is one provider payment attempt of an invoice (ERD §8.5).
type Transaction struct {
	ID                uuid.UUID
	InvoiceID         uuid.UUID
	ProviderPaymentID *string
	AmountIDR         int64
	Method            string
	Status            string
	ProcessedAt       *time.Time
	CreatedAt         time.Time
}

// Transaction statuses.
const (
	TxSuccess = "success"
	TxFailed  = "failed"
)

// PaymentMethod maps a provider channel code to the stored method
// (`qris`, `va`, `card`, `ewallet`). An unknown or empty code is an
// e-wallet, the only remaining Payments API v3 family.
func PaymentMethod(channelCode string) string {
	c := strings.ToUpper(strings.TrimSpace(channelCode))
	switch {
	case c == "QRIS" || strings.HasPrefix(c, "QRIS"):
		return "qris"
	case strings.HasSuffix(c, "_VIRTUAL_ACCOUNT") || strings.HasSuffix(c, "_VA") || strings.Contains(c, "VIRTUAL_ACCOUNT"):
		return "va"
	case c == "CARDS" || c == "CARD" || strings.Contains(c, "CREDIT_CARD") || strings.Contains(c, "DEBIT_CARD"):
		return "card"
	}
	return "ewallet"
}

// Date truncates t to its UTC calendar day.
func Date(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
