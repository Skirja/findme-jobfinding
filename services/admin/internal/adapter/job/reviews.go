package job

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/rpcerr"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

var _ moderation.CompanyReviews = Client{}

// ListCompanyReviews implements moderation.CompanyReviews through Job
// ListCompanyReviewsForModeration (FR-1104, ADR-0032 §5).
func (c Client) ListCompanyReviews(ctx context.Context, adminID uuid.UUID, f domain.CompanyReviewFilter, offset int64, limit int32) ([]domain.CompanyReview, int64, error) {
	b := jobv1.ListCompanyReviewsForModerationRequest_builder{Actor: actor(adminID), Status: opt(f.Status), Page: page(offset, limit)}
	if f.OrganizationID != nil {
		b.OrganizationId = proto.String(f.OrganizationID.String())
	}
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Reviews.ListCompanyReviewsForModeration(cctx, b.Build())
	if err != nil {
		return nil, 0, rpcerr.Map(err)
	}
	out := make([]domain.CompanyReview, 0, len(res.GetReviews()))
	for _, r := range res.GetReviews() {
		d, err := companyReview(r)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, res.GetTotal(), nil
}

// ModerateCompanyReview implements moderation.CompanyReviews through Job
// ModerateCompanyReview; the reason is sent for reject only.
func (c Client) ModerateCompanyReview(ctx context.Context, adminID, reviewID uuid.UUID, d domain.CompanyReviewDecision, reason string) (domain.CompanyReview, string, error) {
	var decision jobv1.CompanyReviewDecision
	switch d {
	case domain.CompanyReviewApprove:
		decision = jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_APPROVE
	case domain.CompanyReviewReject:
		decision = jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_REJECT
	default:
		return domain.CompanyReview{}, "", fmt.Errorf("%w: review decision %q", domain.ErrInvalidArgument, d)
	}
	req := jobv1.ModerateCompanyReviewRequest_builder{
		Actor: actor(adminID), ReviewId: proto.String(reviewID.String()), Decision: decision.Enum(), Reason: opt(reason),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Reviews.ModerateCompanyReview(cctx, req)
	if err != nil {
		return domain.CompanyReview{}, "", rpcerr.Map(err)
	}
	r, err := companyReview(res.GetReview())
	if err != nil {
		return domain.CompanyReview{}, "", err
	}
	return r, res.GetPreviousStatus(), nil
}

func companyReview(r *jobv1.AdminCompanyReview) (domain.CompanyReview, error) {
	id, err := uuid.Parse(r.GetReviewId())
	if err != nil {
		return domain.CompanyReview{}, rpcerr.BadResponse("review id")
	}
	org, err := uuid.Parse(r.GetOrganizationId())
	if err != nil {
		return domain.CompanyReview{}, rpcerr.BadResponse("organization id")
	}
	author, err := uuid.Parse(r.GetUserId())
	if err != nil {
		return domain.CompanyReview{}, rpcerr.BadResponse("user id")
	}
	app, err := optUUID(r.GetApplicationId(), "application id")
	if err != nil {
		return domain.CompanyReview{}, err
	}
	by, err := optUUID(r.GetModeratedBy(), "moderated_by")
	if err != nil {
		return domain.CompanyReview{}, err
	}
	out := domain.CompanyReview{
		ID: id, OrganizationID: org, OrganizationName: r.GetOrganizationName(), OrganizationSlug: r.GetOrganizationSlug(),
		UserID: author, ApplicationID: app, RatingOverall: r.GetRatingOverall(), RatingCulture: r.GetRatingCulture(),
		RatingCompensation: r.GetRatingCompensation(), RatingWorkLifeBalance: r.GetRatingWorkLifeBalance(),
		Title: opt(r.GetTitle()), Body: r.GetBody(), Status: r.GetStatus(), ModeratedBy: by, ModeratedAt: ts(r.GetModeratedAt()),
	}
	if t := ts(r.GetCreatedAt()); t != nil {
		out.CreatedAt = *t
	}
	return out, nil
}

// optUUID parses an optional id; empty means unset.
func optUUID(s, what string) (*uuid.UUID, error) {
	if s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, rpcerr.BadResponse(what)
	}
	return &id, nil
}
