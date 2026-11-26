package grpctransport

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// adminStatus maps an admin use-case error to its gRPC status (ADR-0029):
// a non-admin actor is PermissionDenied, a malformed request
// InvalidArgument, an unknown or deleted resource NotFound and an action
// the current state does not allow FailedPrecondition.
func adminStatus(err error) error {
	var v *domain.ValidationError
	switch {
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return grpcx.ToStatus(grpcx.ErrPermissionDenied)
	case errors.As(err, &v):
		return status.Error(codes.InvalidArgument, v.Error())
	case errors.Is(err, domain.ErrNotFound):
		return grpcx.ToStatus(grpcx.ErrNotFound)
	case errors.Is(err, domain.ErrConflict):
		return status.Error(codes.FailedPrecondition, "invalid state")
	}
	return grpcx.ToStatus(err)
}

// adminActor reads the acting admin. The role is checked first, so a
// request from a non-admin actor is PermissionDenied whatever else it holds.
func adminActor(a *commonv1.ActorContext) (admin.Actor, error) {
	if a.GetRole() != string(domain.RoleAdmin) {
		return admin.Actor{}, grpcx.ToStatus(grpcx.ErrPermissionDenied)
	}
	id, err := uuid.Parse(a.GetUserId())
	if err != nil {
		return admin.Actor{}, grpcx.ToStatus(grpcx.ErrPermissionDenied)
	}
	return admin.Actor{UserID: id, Role: domain.RoleAdmin}, nil
}

func adminPage(p *commonv1.PageRequest) (admin.Page, error) {
	page, err := admin.ParsePage(p.GetPageToken(), p.GetPageSize())
	if err != nil {
		return admin.Page{}, adminStatus(err)
	}
	return page, nil
}

func pageResponse(next string) *commonv1.PageResponse {
	r := &commonv1.PageResponse{}
	r.SetNextPageToken(next)
	return r
}

// optional is nil for an empty filter value.
func optional[T ~string](s string) *T {
	if s == "" {
		return nil
	}
	v := T(s)
	return &v
}

func setString(set func(string), v *string) {
	if v != nil {
		set(*v)
	}
}

// AdminOrganizationServer serves OrganizationService with the admin RPCs
// (S17) on top of the organization reads of OrganizationServer.
type AdminOrganizationServer struct {
	*OrganizationServer
	admin *admin.Service
}

// NewAdminOrganizationServer builds the full OrganizationService server.
func NewAdminOrganizationServer(org *organization.Service, svc *admin.Service) *AdminOrganizationServer {
	return &AdminOrganizationServer{OrganizationServer: NewOrganizationServer(org), admin: svc}
}

func toAdminOrganization(v admin.OrgView) (*jobv1.AdminOrganization, error) {
	o := v.Org
	m := &jobv1.AdminOrganization{}
	m.SetOrganizationId(o.ID.String())
	m.SetName(o.Name)
	m.SetSlug(o.Slug)
	m.SetType(string(o.Type))
	m.SetOwnerUserId(o.OwnerUserID.String())
	m.SetVerificationStatus(string(o.VerificationStatus))
	setString(m.SetVerificationNote, o.VerificationNote)
	m.SetCreatedAt(timestamppb.New(o.CreatedAt))
	m.SetUpdatedAt(timestamppb.New(o.UpdatedAt))
	if o.VerifiedAt != nil {
		m.SetVerifiedAt(timestamppb.New(*o.VerifiedAt))
	}
	setString(m.SetDescription, o.Description)
	setString(m.SetIndustry, o.Industry)
	setString(m.SetWebsite, o.Website)
	setString(m.SetLocationCity, o.City)
	setString(m.SetLocationProvince, o.Province)
	if o.EmployeeCount != nil {
		m.SetEmployeeCount(*o.EmployeeCount)
	}
	if o.Academic != nil {
		b, err := json.Marshal(o.Academic)
		if err != nil {
			return nil, err
		}
		m.SetAcademicMetadataJson(string(b))
	}
	setString(m.SetLogoUrl, v.LogoURL)
	m.SetPhotoUrls(v.PhotoURLs)
	return m, nil
}

// ListOrganizationsForAdmin lists organizations by verification status and
// type, oldest request first (FR-708).
func (s *AdminOrganizationServer) ListOrganizationsForAdmin(ctx context.Context, req *jobv1.ListOrganizationsForAdminRequest) (*jobv1.ListOrganizationsForAdminResponse, error) {
	a, err := adminActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	p, err := adminPage(req.GetPage())
	if err != nil {
		return nil, err
	}
	f := admin.OrgFilter{
		Status: optional[domain.VerificationStatus](req.GetVerificationStatus()),
		Type:   optional[domain.OrgType](req.GetType()),
	}
	page, err := s.admin.ListOrganizations(ctx, a, f, p)
	if err != nil {
		return nil, adminStatus(err)
	}
	out := make([]*jobv1.AdminOrganization, len(page.Items))
	for i, v := range page.Items {
		if out[i], err = toAdminOrganization(v); err != nil {
			return nil, adminStatus(err)
		}
	}
	res := &jobv1.ListOrganizationsForAdminResponse{}
	res.SetOrganizations(out)
	res.SetPage(pageResponse(page.Next))
	res.SetTotal(page.Total)
	return res, nil
}

// ReviewOrganization verifies or rejects a pending organization (FR-709,
// FR-710).
func (s *AdminOrganizationServer) ReviewOrganization(ctx context.Context, req *jobv1.ReviewOrganizationRequest) (*jobv1.ReviewOrganizationResponse, error) {
	a, err := adminActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	var d admin.Decision
	switch req.GetDecision() {
	case jobv1.ReviewDecision_REVIEW_DECISION_VERIFY:
		d = admin.DecisionVerify
	case jobv1.ReviewDecision_REVIEW_DECISION_REJECT:
		d = admin.DecisionReject
	}
	v, err := s.admin.ReviewOrganization(ctx, a, id, d, req.GetNote())
	if err != nil {
		return nil, adminStatus(err)
	}
	m, err := toAdminOrganization(v)
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &jobv1.ReviewOrganizationResponse{}
	res.SetOrganization(m)
	return res, nil
}

// JobModerationServer implements jobv1.JobModerationServiceServer (FR-701,
// FR-711–FR-713; caller: Admin).
type JobModerationServer struct {
	jobv1.UnimplementedJobModerationServiceServer
	admin *admin.Service
}

// NewJobModerationServer builds the JobModerationService server.
func NewJobModerationServer(svc *admin.Service) *JobModerationServer {
	return &JobModerationServer{admin: svc}
}

func toAdminJob(j admin.Job) *jobv1.AdminJob {
	m := &jobv1.AdminJob{}
	m.SetJobId(j.ID.String())
	m.SetOrganizationId(j.OrganizationID.String())
	m.SetOrganizationName(j.OrganizationName)
	m.SetTitle(j.Title)
	m.SetSlug(j.Slug)
	m.SetStatus(string(j.Status))
	m.SetModerationStatus(string(j.Moderation))
	setString(m.SetModerationReason, j.Reason)
	m.SetEmploymentType(string(j.EmploymentType))
	setString(m.SetLocationCity, j.City)
	if j.PostedAt != nil {
		m.SetPostedAt(timestamppb.New(*j.PostedAt))
	}
	m.SetCreatedAt(timestamppb.New(j.CreatedAt))
	if j.ModeratedAt != nil {
		m.SetModeratedAt(timestamppb.New(*j.ModeratedAt))
	}
	m.SetOrganizationSlug(j.OrganizationSlug)
	m.SetDescription(j.Description)
	setString(m.SetRequirements, j.Requirements)
	return m
}

// GetAllJobs lists jobs for moderation, newest first (FR-711).
func (s *JobModerationServer) GetAllJobs(ctx context.Context, req *jobv1.GetAllJobsRequest) (*jobv1.GetAllJobsResponse, error) {
	a, err := adminActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	p, err := adminPage(req.GetPage())
	if err != nil {
		return nil, err
	}
	f := admin.JobFilter{Moderation: optional[domain.Moderation](req.GetModerationStatus())}
	if raw := req.GetOrganizationId(); raw != "" {
		id, err := parseID(raw)
		if err != nil {
			return nil, err
		}
		f.OrganizationID = &id
	}
	page, err := s.admin.ListJobs(ctx, a, f, p)
	if err != nil {
		return nil, adminStatus(err)
	}
	out := make([]*jobv1.AdminJob, len(page.Items))
	for i, j := range page.Items {
		out[i] = toAdminJob(j)
	}
	res := &jobv1.GetAllJobsResponse{}
	res.SetJobs(out)
	res.SetPage(pageResponse(page.Next))
	res.SetTotal(page.Total)
	return res, nil
}

// ModerateJob approves, flags or removes a job (FR-712, FR-713).
func (s *JobModerationServer) ModerateJob(ctx context.Context, req *jobv1.ModerateJobRequest) (*jobv1.ModerateJobResponse, error) {
	a, err := adminActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.GetJobId())
	if err != nil {
		return nil, err
	}
	in := admin.ModerateInput{Reason: req.GetReason(), Notify: req.GetNotifyEmployer()}
	switch req.GetAction() {
	case jobv1.ModerationAction_MODERATION_ACTION_APPROVE:
		in.Action = admin.ActionApprove
	case jobv1.ModerationAction_MODERATION_ACTION_FLAG:
		in.Action = admin.ActionFlag
	case jobv1.ModerationAction_MODERATION_ACTION_REMOVE:
		in.Action = admin.ActionRemove
	}
	j, prev, err := s.admin.ModerateJob(ctx, a, id, in)
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &jobv1.ModerateJobResponse{}
	res.SetJob(toAdminJob(j))
	res.SetPreviousModerationStatus(string(prev))
	return res, nil
}

// GetDailyStats returns the live totals and the counters of one UTC day
// (FR-701, FR-722).
func (s *JobModerationServer) GetDailyStats(ctx context.Context, req *jobv1.GetDailyStatsRequest) (*jobv1.GetDailyStatsResponse, error) {
	a, err := adminActor(req.GetActor())
	if err != nil {
		return nil, err
	}
	st, err := s.admin.DailyStats(ctx, a, req.GetDate())
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &jobv1.GetDailyStatsResponse{}
	res.SetTotalJobs(st.TotalJobs)
	res.SetActiveJobs(st.ActiveJobs)
	res.SetTotalApplications(st.TotalApplications)
	res.SetTotalOrganizations(st.TotalOrganizations)
	res.SetPendingVerifications(st.PendingVerifications)
	res.SetJobsPosted(st.JobsPosted)
	res.SetApplicationsSubmitted(st.ApplicationsSubmitted)
	res.SetOrganizationsCreated(st.OrganizationsCreated)
	return res, nil
}
