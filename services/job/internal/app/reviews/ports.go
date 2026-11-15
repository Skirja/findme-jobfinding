// Package reviews holds the company review use cases of the Job service
// (SRS FR-1101-FR-1104, ADR-0032): a seeker with an offered application
// writes one review of a company, anyone reads the approved reviews and
// their rating summary, and Admin moderates them over gRPC. Adapters
// implement the ports in this file.
package reviews

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Status is the moderation status of a review (ERD §6.11).
type Status string

// Statuses.
const (
	StatusPending  Status = "pending"
	StatusApproved Status = "approved"
	StatusRejected Status = "rejected"
)

func (s Status) valid() bool {
	return s == StatusPending || s == StatusApproved || s == StatusRejected
}

// Ratings are the four 1-5 ratings of a review (FR-1103).
type Ratings struct {
	Overall, Culture, Compensation, WorkLifeBalance int
}

// Review is one stored company review.
type Review struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	// UserID is the author; it is never shown publicly (ADR-0032 §4).
	UserID uuid.UUID
	// ApplicationID is the offered application kept as evidence; nil when
	// retention removed it.
	ApplicationID *uuid.UUID
	Ratings       Ratings
	Title         *string
	Body          string
	Status        Status
	ModeratedBy   *uuid.UUID
	ModeratedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// AdminReview is a review with its organization, as the moderation queue
// shows it.
type AdminReview struct {
	Review
	OrganizationName string
	OrganizationSlug string
}

// Agg is the sum and number of the stored values of one rating.
type Agg struct {
	Sum, N int64
}

// Add counts one rating.
func (a *Agg) Add(v int) {
	a.Sum += int64(v)
	a.N++
}

// Totals are the raw aggregates of a company's approved reviews.
type Totals struct {
	Count                                           int64
	Overall, Culture, Compensation, WorkLifeBalance Agg
	// Distribution counts the overall ratings 1-5 (index 0 is rating 1).
	Distribution [5]int64
}

// Filter narrows the moderation queue.
type Filter struct {
	// Status is pending when empty.
	Status         Status
	OrganizationID *uuid.UUID
}

// Page is an offset page.
type Page struct {
	Offset, Limit int
}

// Tx is the unit of work over the job schema.
type Tx interface {
	// Company checks that id is a live organization of type company;
	// anything else is domain.ErrNotFound.
	Company(ctx context.Context, id uuid.UUID) error
	// OfferedApplication is the newest offered application of the user to
	// a job of the organization that is not deleted; domain.ErrNotFound
	// when there is none.
	OfferedApplication(ctx context.Context, orgID, userID uuid.UUID) (uuid.UUID, error)
	// HasReview reports whether the user already reviewed the organization,
	// whatever the review's status.
	HasReview(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
	// InsertReview stores a new review and returns it as stored;
	// domain.ErrDuplicate when the user already reviewed the organization.
	InsertReview(ctx context.Context, r Review) (Review, error)
	// ApprovedReviews is one page of the approved reviews of a company,
	// newest first.
	ApprovedReviews(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]Review, error)
	// ApprovedTotals aggregates every approved review of a company.
	ApprovedTotals(ctx context.Context, orgID uuid.UUID) (Totals, error)
	// ListForModeration is one page of the matching reviews, oldest first,
	// and the number of all matches.
	ListForModeration(ctx context.Context, f Filter, p Page) ([]AdminReview, int64, error)
	// LockReview reads a review FOR UPDATE; domain.ErrNotFound when it does
	// not exist.
	LockReview(ctx context.Context, id uuid.UUID) (AdminReview, error)
	// SetStatus writes the status, moderator and moderation time of r.
	SetStatus(ctx context.Context, r Review) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Actor is the caller: from the verified access token over HTTP, or the
// acting admin passed by the Admin service over gRPC.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}
