package grpctransport

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// JobServer implements jobv1.JobServiceServer (FR-601; callers: AI, Chat).
type JobServer struct {
	jobv1.UnimplementedJobServiceServer
	svc *jobs.Service
}

// NewJobServer builds the JobService server.
func NewJobServer(svc *jobs.Service) *JobServer {
	return &JobServer{svc: svc}
}

func idStrings[T interface{ String() string }](ids []T) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func toActiveJob(j domain.Job) *jobv1.ActiveJob {
	m := &jobv1.ActiveJob{}
	m.SetJobId(j.ID.String())
	m.SetOrganizationId(j.OrganizationID.String())
	m.SetSlug(j.Slug)
	m.SetTitle(j.Title)
	m.SetDescription(j.Description)
	if j.Requirements != nil {
		m.SetRequirements(*j.Requirements)
	}
	m.SetEmploymentType(string(j.EmploymentType))
	m.SetExperienceLevel(string(j.ExperienceLevel))
	if j.City != nil {
		m.SetLocationCity(*j.City)
	}
	if j.Province != nil {
		m.SetLocationProvince(*j.Province)
	}
	m.SetIsRemote(j.IsRemote)
	if j.SalaryMin != nil {
		m.SetSalaryMin(*j.SalaryMin)
	}
	if j.SalaryMax != nil {
		m.SetSalaryMax(*j.SalaryMax)
	}
	m.SetCurrency(j.Currency)
	m.SetExperienceYearsMin(j.ExperienceYearsMin)
	if j.CategoryID != nil {
		m.SetCategoryId(j.CategoryID.String())
	}
	m.SetRequiredSkillIds(idStrings(j.RequiredSkills))
	m.SetNiceToHaveSkillIds(idStrings(j.NiceSkills))
	m.SetIsFeatured(j.IsFeatured)
	if j.PostedAt != nil {
		m.SetPostedAt(timestamppb.New(*j.PostedAt))
	}
	if j.Deadline != nil {
		m.SetApplicationDeadline(timestamppb.New(*j.Deadline))
	}
	m.SetVisibility(string(j.Visibility))
	if j.AudienceOrgID != nil {
		m.SetAudienceOrganizationId(j.AudienceOrgID.String())
	}
	return m
}

// ListActiveJobs pages through the active public jobs, newest first.
func (s *JobServer) ListActiveJobs(ctx context.Context, req *jobv1.ListActiveJobsRequest) (*jobv1.ListActiveJobsResponse, error) {
	var since *time.Time
	if req.HasPostedSince() {
		t := req.GetPostedSince().AsTime()
		since = &t
	}
	raw := req.GetCampusOrganizationIds()
	if len(raw) > jobs.MaxActiveCampuses {
		return nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	campuses := make([]uuid.UUID, len(raw))
	for i, r := range raw {
		id, err := parseID(r)
		if err != nil {
			return nil, err
		}
		campuses[i] = id
	}
	list, next, err := s.svc.ListActive(ctx, since, campuses, req.GetPage().GetPageToken(), int(req.GetPage().GetPageSize()))
	if errors.Is(err, jobs.ErrBadPageToken) {
		return nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	out := make([]*jobv1.ActiveJob, len(list))
	for i, j := range list {
		out[i] = toActiveJob(j)
	}
	page := &commonv1.PageResponse{}
	page.SetNextPageToken(next)
	res := &jobv1.ListActiveJobsResponse{}
	res.SetJobs(out)
	res.SetPage(page)
	return res, nil
}

// GetApplications returns the seeker's applications (S8).
func (s *JobServer) GetApplications(ctx context.Context, req *jobv1.GetApplicationsRequest) (*jobv1.GetApplicationsResponse, error) {
	userID, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}
	list, err := s.svc.Applications(ctx, userID)
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	out := make([]*jobv1.ApplicationRef, len(list))
	for i, a := range list {
		m := &jobv1.ApplicationRef{}
		m.SetApplicationId(a.ID.String())
		m.SetJobId(a.JobID.String())
		m.SetStatus(a.Status)
		m.SetAppliedAt(timestamppb.New(a.AppliedAt))
		out[i] = m
	}
	res := &jobv1.GetApplicationsResponse{}
	res.SetApplications(out)
	return res, nil
}

// GetJobSummaries returns the display data of at most 100 jobs (FR-402,
// FR-403; caller: Chat; S11). Unknown and deleted jobs are omitted.
func (s *JobServer) GetJobSummaries(ctx context.Context, req *jobv1.GetJobSummariesRequest) (*jobv1.GetJobSummariesResponse, error) {
	raw := req.GetJobIds()
	if len(raw) > jobs.MaxJobSummaries {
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
	list, err := s.svc.JobSummaries(ctx, ids)
	if err != nil {
		return nil, grpcx.ToStatus(err)
	}
	out := make([]*jobv1.JobSummary, len(list))
	for i, j := range list {
		m := &jobv1.JobSummary{}
		m.SetJobId(j.ID.String())
		m.SetOrganizationId(j.OrganizationID.String())
		m.SetTitle(j.Title)
		m.SetSlug(j.Slug)
		m.SetStatus(j.Status)
		m.SetRequiredSkillIds(idStrings(j.RequiredSkills))
		m.SetNiceToHaveSkillIds(idStrings(j.NiceSkills))
		m.SetVisibility(string(j.Visibility))
		m.SetListed(j.Listed)
		if j.AudienceOrgID != nil {
			m.SetAudienceOrganizationId(j.AudienceOrgID.String())
		}
		out[i] = m
	}
	res := &jobv1.GetJobSummariesResponse{}
	res.SetJobs(out)
	return res, nil
}
