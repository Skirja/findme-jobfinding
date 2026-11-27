// Package grpctransport is the gRPC transport of Job. OrganizationService
// serves the organization reads Chat and Payment make (API.md §13.3, TDD
// §4.2); its admin RPCs and JobModerationService serve Admin (S17,
// admin.go).
package grpctransport

import (
	"context"
	"errors"

	"github.com/google/uuid"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Allowlist maps each implemented RPC to its allowed callers (TDD §4.2).
// AI reads organization and job summaries for recommendations (S13,
// ADR-0025 §9); Admin reads them to label report targets (U6, H-11). Only
// Admin calls the admin RPCs (S17, ADR-0029 §1) and the company review
// moderation RPCs (S20, ADR-0032 §5).
var Allowlist = grpcx.Allowlist{
	jobv1.OrganizationService_GetOrganizationSummaries_FullMethodName:                   {"chat", "user", "ai", "admin"},
	jobv1.OrganizationService_GetOrganizationBillingInfo_FullMethodName:                 {"payment"},
	jobv1.OrganizationService_GetMemberOrganization_FullMethodName:                      {"payment", "user", "chat"},
	jobv1.JobService_ListActiveJobs_FullMethodName:                                      {"ai"},
	jobv1.JobService_GetApplications_FullMethodName:                                     {"ai"},
	jobv1.JobService_GetJobSummaries_FullMethodName:                                     {"chat", "ai", "admin"},
	jobv1.OrganizationService_ListOrganizationsForAdmin_FullMethodName:                  {"admin"},
	jobv1.OrganizationService_ReviewOrganization_FullMethodName:                         {"admin"},
	jobv1.JobModerationService_GetAllJobs_FullMethodName:                                {"admin"},
	jobv1.JobModerationService_ModerateJob_FullMethodName:                               {"admin"},
	jobv1.JobModerationService_GetDailyStats_FullMethodName:                             {"admin"},
	jobv1.CompanyReviewModerationService_ListCompanyReviewsForModeration_FullMethodName: {"admin"},
	jobv1.CompanyReviewModerationService_ModerateCompanyReview_FullMethodName:           {"admin"},
}

// OrganizationServer implements jobv1.OrganizationServiceServer.
type OrganizationServer struct {
	jobv1.UnimplementedOrganizationServiceServer
	svc *organization.Service
}

// NewOrganizationServer builds the OrganizationService server.
func NewOrganizationServer(svc *organization.Service) *OrganizationServer {
	return &OrganizationServer{svc: svc}
}

func parseID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	return id, nil
}

// GetOrganizationSummaries returns display data for at most 100
// organizations; unknown ids are omitted.
func (s *OrganizationServer) GetOrganizationSummaries(ctx context.Context, req *jobv1.GetOrganizationSummariesRequest) (*jobv1.GetOrganizationSummariesResponse, error) {
	raw := req.GetOrganizationIds()
	if len(raw) > organization.MaxSummaries {
		return nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	ids := make([]uuid.UUID, len(raw))
	for i, r := range raw {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	list, err := s.svc.Summaries(ctx, ids)
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	out := make([]*jobv1.OrganizationSummary, len(list))
	for i, o := range list {
		m := &jobv1.OrganizationSummary{}
		m.SetOrganizationId(o.ID.String())
		m.SetName(o.Name)
		m.SetType(string(o.Type))
		if o.LogoKey != nil {
			m.SetLogoObjectKey(*o.LogoKey)
		}
		m.SetVerified(o.Verified)
		m.SetSlug(o.Slug)
		out[i] = m
	}
	res := &jobv1.GetOrganizationSummariesResponse{}
	res.SetOrganizations(out)
	return res, nil
}

// GetOrganizationBillingInfo returns the billing identity of one
// organization; an unknown or deleted one is NotFound.
func (s *OrganizationServer) GetOrganizationBillingInfo(ctx context.Context, req *jobv1.GetOrganizationBillingInfoRequest) (*jobv1.GetOrganizationBillingInfoResponse, error) {
	id, err := parseID(req.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	o, err := s.svc.BillingInfo(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, grpcx.ToStatus(grpcx.ErrNotFound)
	}
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	res := &jobv1.GetOrganizationBillingInfoResponse{}
	res.SetOrganizationId(o.ID.String())
	res.SetOrganizationName(o.Name)
	res.SetType(string(o.Type))
	res.SetBillingContactUserId(o.OwnerUserID.String())
	res.SetVerificationStatus(string(o.VerificationStatus))
	return res, nil
}

// GetMemberOrganization returns the organization a user belongs to and the
// user's role (caller: Payment); a user without a live organization is
// NotFound.
func (s *OrganizationServer) GetMemberOrganization(ctx context.Context, req *jobv1.GetMemberOrganizationRequest) (*jobv1.GetMemberOrganizationResponse, error) {
	id, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}
	m, err := s.svc.MemberOrganization(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, grpcx.ToStatus(grpcx.ErrNotFound)
	}
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	o := m.Organization
	res := &jobv1.GetMemberOrganizationResponse{}
	res.SetOrganizationId(o.ID.String())
	res.SetOrganizationName(o.Name)
	res.SetType(string(o.Type))
	res.SetMemberRole(string(m.Role))
	res.SetCanManage(domain.CanManage(o.Type, m.Role))
	res.SetVerificationStatus(string(o.VerificationStatus))
	return res, nil
}
