package domain

import (
	"time"

	"github.com/google/uuid"
)

// Company review moderation statuses (ERD §6.11, ADR-0032 §5).
const (
	CompanyReviewPending  = "pending"
	CompanyReviewApproved = "approved"
	CompanyReviewRejected = "rejected"
)

// ValidCompanyReviewStatus reports whether s is a company review status.
func ValidCompanyReviewStatus(s string) bool {
	switch s {
	case CompanyReviewPending, CompanyReviewApproved, CompanyReviewRejected:
		return true
	}
	return false
}

// CompanyReview is one row of the review moderation queue (FR-1104), read
// from Job CompanyReviewModerationService.
type CompanyReview struct {
	ID                    uuid.UUID
	OrganizationID        uuid.UUID
	OrganizationName      string
	OrganizationSlug      string
	UserID                uuid.UUID
	ApplicationID         *uuid.UUID
	RatingOverall         int32
	RatingCulture         int32
	RatingCompensation    int32
	RatingWorkLifeBalance int32
	Title                 *string
	Body                  string
	Status                string
	ModeratedBy           *uuid.UUID
	ModeratedAt           *time.Time
	CreatedAt             time.Time
}

// CompanyReviewFilter filters the review moderation queue; Status is one
// of the review statuses and a nil OrganizationID means every company.
type CompanyReviewFilter struct {
	Status         string
	OrganizationID *uuid.UUID
}

// CompanyReviewDecision is the admin decision on a company review.
type CompanyReviewDecision string

// Company review decisions (ADR-0032 §5).
const (
	CompanyReviewApprove CompanyReviewDecision = "approve"
	CompanyReviewReject  CompanyReviewDecision = "reject"
)
