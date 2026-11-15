package grpctransport

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
)

// CompanyReviewModerationServer implements
// jobv1.CompanyReviewModerationServiceServer (FR-1104, ADR-0032 §5;
// caller: Admin).
type CompanyReviewModerationServer struct {
	jobv1.UnimplementedCompanyReviewModerationServiceServer
	reviews *reviews.Service
}

// NewCompanyReviewModerationServer builds the
// CompanyReviewModerationService server.
func NewCompanyReviewModerationServer(svc *reviews.Service) *CompanyReviewModerationServer {
	return &CompanyReviewModerationServer{reviews: svc}
}

// reviewActor reads the acting admin with the same rules as the other
// admin RPCs.
func reviewActor(a *commonv1.ActorContext) (reviews.Actor, error) {
	x, err := adminActor(a)
	if err != nil {
		return reviews.Actor{}, err
	}
	return reviews.Actor{UserID: x.UserID, Role: x.Role}, nil
}

// rating32 narrows a 1-5 rating for the message.
func rating32(v int) int32 {
	switch {
	case v < 0:
		return 0
	case v > 5:
		return 5
	}
	return int32(v)
}

func toAdminCompanyReview(r reviews.AdminReview) *jobv1.AdminCompanyReview {
	m := &jobv1.AdminCompanyReview{}
	m.SetReviewId(r.ID.String())
	m.SetOrganizationId(r.OrganizationID.String())
	m.SetOrganizationName(r.OrganizationName)
	m.SetOrganizationSlug(r.OrganizationSlug)
	m.SetUserId(r.UserID.String())
	if r.ApplicationID != nil {
		m.SetApplicationId(r.ApplicationID.String())
	}
	m.SetRatingOverall(rating32(r.Ratings.Overall))
	m.SetRatingCulture(rating32(r.Ratings.Culture))
	m.SetRatingCompensation(rating32(r.Ratings.Compensation))
	m.SetRatingWorkLifeBalance(rating32(r.Ratings.WorkLifeBalance))
	setString(m.SetTitle, r.Title)
	m.SetBody(r.Body)
	m.SetStatus(string(r.Status))
	if r.ModeratedBy != nil {
		m.SetModeratedBy(r.ModeratedBy.String())
	}
	if r.ModeratedAt != nil {
		m.SetModeratedAt(timestamppb.New(*r.ModeratedAt))
	}
	m.SetCreatedAt(timestamppb.New(r.CreatedAt))
	return m
}

// ListCompanyReviewsForModeration lists reviews for the moderation queue,
// oldest first (FR-1104).
func (s *CompanyReviewModerationServer) ListCompanyReviewsForModeration(ctx context.Context, req *jobv1.ListCompanyReviewsForModerationRequest) (*jobv1.ListCompanyReviewsForModerationResponse, error) {
	a, err := reviewActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	p, err := adminPage(req.GetPage())
	if err != nil {
		return nil, err
	}
	f := reviews.Filter{Status: reviews.Status(req.GetStatus())}
	if raw := req.GetOrganizationId(); raw != "" {
		id, err := parseID(raw)
		if err != nil {
			return nil, err
		}
		f.OrganizationID = &id
	}
	page, err := s.reviews.ListForModeration(ctx, a, f, reviews.Page{Offset: p.Offset, Limit: p.Limit})
	if err != nil {
		return nil, adminStatus(err)
	}
	out := make([]*jobv1.AdminCompanyReview, len(page.Items))
	for i, r := range page.Items {
		out[i] = toAdminCompanyReview(r)
	}
	res := &jobv1.ListCompanyReviewsForModerationResponse{}
	res.SetReviews(out)
	res.SetPage(pageResponse(page.Next))
	res.SetTotal(page.Total)
	return res, nil
}

// ModerateCompanyReview approves or rejects a review (FR-1104).
func (s *CompanyReviewModerationServer) ModerateCompanyReview(ctx context.Context, req *jobv1.ModerateCompanyReviewRequest) (*jobv1.ModerateCompanyReviewResponse, error) {
	a, err := reviewActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.GetReviewId())
	if err != nil {
		return nil, err
	}
	var d reviews.Decision
	switch req.GetDecision() {
	case jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_APPROVE:
		d = reviews.DecisionApprove
	case jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_REJECT:
		d = reviews.DecisionReject
	}
	r, prev, err := s.reviews.Moderate(ctx, a, id, d, req.GetReason())
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &jobv1.ModerateCompanyReviewResponse{}
	res.SetReview(toAdminCompanyReview(r))
	res.SetPreviousStatus(string(prev))
	return res, nil
}
