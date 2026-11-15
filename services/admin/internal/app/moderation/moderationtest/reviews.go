package moderationtest

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// CompanyReviews is a fake Job CompanyReviewModerationService. It applies
// the transitions of ADR-0032 §5: approve from pending or rejected, reject
// from pending or approved, anything else domain.ErrInvalidState.
type CompanyReviews struct {
	Recorder
	Items map[uuid.UUID]domain.CompanyReview
	Total int64
	Err   map[string]error
}

var _ moderation.CompanyReviews = (*CompanyReviews)(nil)

// NewCompanyReviews returns an empty fake.
func NewCompanyReviews() *CompanyReviews {
	return &CompanyReviews{Items: map[uuid.UUID]domain.CompanyReview{}, Err: map[string]error{}}
}

// ListCompanyReviews implements moderation.CompanyReviews.
func (f *CompanyReviews) ListCompanyReviews(_ context.Context, adminID uuid.UUID, flt domain.CompanyReviewFilter, offset int64, limit int32) ([]domain.CompanyReview, int64, error) {
	f.add(Call{Method: "ListCompanyReviews", AdminID: adminID, Filter: flt, Offset: offset, Limit: limit})
	if err := f.Err["ListCompanyReviews"]; err != nil {
		return nil, 0, err
	}
	out := make([]domain.CompanyReview, 0, len(f.Items))
	for _, r := range f.Items {
		if r.Status == flt.Status && (flt.OrganizationID == nil || r.OrganizationID == *flt.OrganizationID) {
			out = append(out, r)
		}
	}
	return out, f.Total, nil
}

// ModerateCompanyReview implements moderation.CompanyReviews.
func (f *CompanyReviews) ModerateCompanyReview(ctx context.Context, adminID, reviewID uuid.UUID, d domain.CompanyReviewDecision, reason string) (domain.CompanyReview, string, error) {
	deadline, cerr := ctxState(ctx)
	f.add(Call{Method: "ModerateCompanyReview", AdminID: adminID, ID: reviewID, Action: string(d), Reason: reason, CtxErr: cerr, Deadline: deadline})
	if err := f.Err["ModerateCompanyReview"]; err != nil {
		return domain.CompanyReview{}, "", err
	}
	r, ok := f.Items[reviewID]
	if !ok {
		return domain.CompanyReview{}, "", domain.ErrNotFound
	}
	prev := r.Status
	switch {
	case d == domain.CompanyReviewApprove && prev != domain.CompanyReviewApproved:
		r.Status = domain.CompanyReviewApproved
	case d == domain.CompanyReviewReject && prev != domain.CompanyReviewRejected:
		r.Status = domain.CompanyReviewRejected
	default:
		return domain.CompanyReview{}, "", domain.ErrInvalidState
	}
	at := r.CreatedAt
	r.ModeratedBy, r.ModeratedAt = &adminID, &at
	f.Items[reviewID] = r
	return r, prev, nil
}
