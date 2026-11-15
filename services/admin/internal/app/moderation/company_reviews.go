package moderation

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// ListCompanyReviews implements the FR-1104 moderation queue: an empty
// status means pending (ADR-0032 §5).
func (s *Service) ListCompanyReviews(ctx context.Context, a domain.Actor, f domain.CompanyReviewFilter, p domain.PageRequest) (domain.Page[domain.CompanyReview], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.CompanyReview]{}, err
	}
	if f.Status == "" {
		f.Status = domain.CompanyReviewPending
	}
	if !domain.ValidCompanyReviewStatus(f.Status) {
		return domain.Page[domain.CompanyReview]{}, &domain.FieldError{Field: "status", Code: domain.CodeInvalid}
	}
	p = p.Normalize()
	items, total, err := s.d.CompanyReviews.ListCompanyReviews(ctx, a.UserID, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.CompanyReview]{}, err
	}
	return domain.Page[domain.CompanyReview]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// ApproveCompanyReview implements FR-1104 approve: Job moves a pending or
// rejected review to approved.
func (s *Service) ApproveCompanyReview(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.CompanyReview, error) {
	if err := authorize(a); err != nil {
		return domain.CompanyReview{}, err
	}
	return s.moderateReview(ctx, a, id, domain.CompanyReviewApprove, "")
}

// RejectCompanyReview implements FR-1104 reject: Job moves a pending or
// approved review to rejected; the required reason is kept only in the
// moderation log (ADR-0032 §5).
func (s *Service) RejectCompanyReview(ctx context.Context, a domain.Actor, id uuid.UUID, reason string) (domain.CompanyReview, error) {
	if err := authorize(a); err != nil {
		return domain.CompanyReview{}, err
	}
	r, err := requiredReason("reason", reason)
	if err != nil {
		return domain.CompanyReview{}, err
	}
	return s.moderateReview(ctx, a, id, domain.CompanyReviewReject, r)
}

// reviewLogAction maps a review decision to its log action.
var reviewLogAction = map[domain.CompanyReviewDecision]string{
	domain.CompanyReviewApprove: domain.ActionApprove,
	domain.CompanyReviewReject:  domain.ActionReject,
}

// moderateReview runs Job ModerateCompanyReview on a mutation context and
// logs the decision. Job returns the status before the change, read in the
// same transaction as the update; it becomes old_value.
func (s *Service) moderateReview(ctx context.Context, a domain.Actor, id uuid.UUID, d domain.CompanyReviewDecision, reason string) (domain.CompanyReview, error) {
	mctx, cancel := mutationContext(ctx)
	defer cancel()
	r, prev, err := s.d.CompanyReviews.ModerateCompanyReview(mctx, a.UserID, id, d, reason)
	if err != nil {
		return domain.CompanyReview{}, err
	}
	err = s.log(ctx, domain.NewLog{
		AdminID: a.UserID, Action: reviewLogAction[d], EntityType: domain.EntityCompanyReview, EntityID: id,
		OldValue: map[string]any{"status": prev},
		NewValue: map[string]any{"status": r.Status},
		Note:     optional(reason),
	})
	return r, err
}
