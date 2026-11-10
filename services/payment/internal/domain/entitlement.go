package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ReservationStatus is the lifecycle of a job-publish entitlement (ERD §8.8).
type ReservationStatus string

// Reservation states. Commit is final; release and expiry restore quota.
const (
	ResReserved  ReservationStatus = "reserved"
	ResCommitted ReservationStatus = "committed"
	ResReleased  ReservationStatus = "released"
	ResExpired   ReservationStatus = "expired"
)

// Source is where a reserved post comes from.
type Source string

// Entitlement sources, in consumption order (FR-522).
const (
	SourceSubscription Source = "subscription"
	SourcePostCredit   Source = "post_credit"
)

// Entitlement ledger actions (ERD §8.9).
const (
	ActionReserve = "reserve"
	ActionCommit  = "commit"
	ActionRelease = "release"
)

// ReservationTTL is how long an uncommitted reservation holds its post
// before Payment expires it.
const ReservationTTL = 10 * time.Minute

// MaxRequestKey is the longest entitlement request key (ERD §8.9).
const MaxRequestKey = 255

// Reservation is the entitlement of one job.
type Reservation struct {
	ID             uuid.UUID         `json:"id"`
	OrganizationID uuid.UUID         `json:"organization_id"`
	JobID          uuid.UUID         `json:"job_id"`
	SubscriptionID *uuid.UUID        `json:"subscription_id,omitempty"`
	PostPurchaseID *uuid.UUID        `json:"post_purchase_id,omitempty"`
	Status         ReservationStatus `json:"status"`
	Generation     int32             `json:"generation"`
	ExpiresAt      time.Time         `json:"expires_at"`
}

// Source reports where the held post comes from.
func (r Reservation) Source() Source {
	if r.PostPurchaseID != nil {
		return SourcePostCredit
	}
	return SourceSubscription
}

// Holds reports whether the reservation still holds quota.
func (r Reservation) Holds() bool { return r.Status == ResReserved || r.Status == ResCommitted }

// RequestHash is the SHA-256 (hex) of the canonical request parts, used to
// tell a replay from a conflicting reuse of a key.
func RequestHash(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
	return hex.EncodeToString(sum[:])
}

// Entitlements is the plan feature set of an organization (FR-514).
type Entitlements struct {
	OrganizationID             uuid.UUID
	Plan                       *Plan
	Trial                      bool
	ValidUntil                 *time.Time
	SubscriptionPostsRemaining int32
	PostCreditsRemaining       int32
}
