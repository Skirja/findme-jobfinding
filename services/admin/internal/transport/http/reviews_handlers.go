package httptransport

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// AdminListCompanyReviews implements the FR-1104 moderation queue.
func (s *Server) AdminListCompanyReviews(ctx context.Context, req gen.AdminListCompanyReviewsRequestObject) (gen.AdminListCompanyReviewsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	f := domain.CompanyReviewFilter{Status: str(p.Status)}
	if p.OrganizationId != nil {
		id := *p.OrganizationId
		f.OrganizationID = &id
	}
	res, err := s.svc.ListCompanyReviews(ctx, a, f, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminCompanyReview, len(res.Items))
	for i, r := range res.Items {
		data[i] = companyReview(r)
	}
	return gen.AdminListCompanyReviews200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminApproveCompanyReview implements FR-1104 approve.
func (s *Server) AdminApproveCompanyReview(ctx context.Context, req gen.AdminApproveCompanyReviewRequestObject) (gen.AdminApproveCompanyReviewResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	r, err := s.svc.ApproveCompanyReview(ctx, a, req.ReviewId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminApproveCompanyReview200JSONResponse{Success: true, Data: companyReview(r)}, nil
}

// AdminRejectCompanyReview implements FR-1104 reject.
func (s *Server) AdminRejectCompanyReview(ctx context.Context, req gen.AdminRejectCompanyReviewRequestObject) (gen.AdminRejectCompanyReviewResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	var reason string
	if req.Body != nil {
		reason = req.Body.Reason
	}
	r, err := s.svc.RejectCompanyReview(ctx, a, req.ReviewId, reason)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminRejectCompanyReview200JSONResponse{Success: true, Data: companyReview(r)}, nil
}

func companyReview(r domain.CompanyReview) gen.AdminCompanyReview {
	return gen.AdminCompanyReview{
		Id: r.ID, OrganizationId: r.OrganizationID, OrganizationName: r.OrganizationName, OrganizationSlug: r.OrganizationSlug,
		UserId: r.UserID, ApplicationId: optID(r.ApplicationID), RatingOverall: r.RatingOverall, RatingCulture: r.RatingCulture,
		RatingCompensation: r.RatingCompensation, RatingWorkLifeBalance: r.RatingWorkLifeBalance, Title: r.Title, Body: r.Body,
		Status: gen.AdminCompanyReviewStatus(r.Status), ModeratedBy: optID(r.ModeratedBy), ModeratedAt: r.ModeratedAt,
		CreatedAt: r.CreatedAt,
	}
}

// optID copies an optional id, so the response never aliases the domain
// value.
func optID(id *uuid.UUID) *uuid.UUID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}
