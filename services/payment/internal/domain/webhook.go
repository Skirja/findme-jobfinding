package domain

import (
	"math"
	"time"

	"github.com/google/uuid"
)

// Webhook events handled (API.md §8.8).
const (
	EventCapture = "payment.capture"
	EventFailure = "payment.failure"
	EventExpiry  = "payment_request.expiry"
)

// ProviderXendit names the webhook provider in webhook_receipts.
const ProviderXendit = "xendit"

// Webhook is one validated-shape provider delivery.
type Webhook struct {
	// ID is the provider `webhook-id` header; Hash the SHA-256 (hex) of the
	// raw body.
	ID   string
	Hash string

	Event            string
	PaymentID        string
	PaymentRequestID string
	ReferenceID      string
	RequestAmount    float64
	Currency         string
	Status           string
	FailureCode      string
	ChannelCode      string
	Created          time.Time
}

// Receipt outcomes stored in webhook_receipts.failure_reason, so a replay
// answers what the first delivery answered.
const (
	ReasonUnknownReference = "unknown_reference"
	ReasonMismatch         = "mismatch"
)

// Receipt states (ERD §8.10).
const (
	ReceiptProcessed = "processed"
	ReceiptRejected  = "rejected"
)

// Receipt is a stored webhook delivery.
type Receipt struct {
	ID            uuid.UUID
	WebhookID     string
	EventType     string
	PayloadHash   string
	Status        string
	FailureReason *string
}

// Outcome is the error a stored receipt replays: nil for a processed one.
func (r Receipt) Outcome() error {
	if r.Status != ReceiptRejected {
		return nil
	}
	if r.FailureReason != nil && *r.FailureReason == ReasonUnknownReference {
		return ErrUnknownReference
	}
	return ErrWebhookMismatch
}

var expectedStatus = map[string]string{
	EventCapture: "SUCCEEDED",
	EventFailure: "FAILED",
	EventExpiry:  "EXPIRED",
}

// Match checks the delivery against the invoice before any mutation
// (API.md §8.8 rule 1): event and status agree, the event carries its
// required fields, and the amount, currency and provider Payment Request ID
// equal the invoice's. It reports whether everything matches.
func (w Webhook) Match(inv Invoice) bool {
	if expectedStatus[w.Event] != w.Status {
		return false
	}
	if (w.Event == EventCapture || w.Event == EventFailure) && w.PaymentID == "" {
		return false
	}
	if w.Event == EventFailure && w.FailureCode == "" {
		return false
	}
	if w.Currency != inv.Currency || w.RequestAmount != math.Trunc(w.RequestAmount) || int64(w.RequestAmount) != inv.AmountIDR {
		return false
	}
	if inv.ProviderPaymentRequestID != nil && *inv.ProviderPaymentRequestID != w.PaymentRequestID {
		return false
	}
	return true
}
