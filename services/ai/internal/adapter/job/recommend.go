// Package job is the client of the Job service for recommendations
// (TDD §4.2, ADR-0025 §1, §6, §7): active jobs, the seeker's
// applications, the live state of cached jobs and organization display
// data.
package job

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Deadlines of one call (TDD §4.2): a page of active jobs carries up to
// 500 descriptions, so it gets more time than the small reads.
const (
	deadline     = 2 * time.Second
	pageDeadline = 5 * time.Second
	pageSize     = 500
	batchSize    = 100
)

// Client implements recommend.Jobs.
type Client struct {
	Jobs jobv1.JobServiceClient
	Orgs jobv1.OrganizationServiceClient
}

var _ recommend.Jobs = Client{}

func unavailable(err error) error { return fmt.Errorf("%w: %w", domain.ErrUnavailable, err) }

func ids(raw []string) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(raw))
	for _, r := range raw {
		if id, err := uuid.Parse(r); err == nil {
			out = append(out, id)
		}
	}
	return out
}

func toJob(j *jobv1.ActiveJob) (recommend.Job, bool) {
	id, err := uuid.Parse(j.GetJobId())
	if err != nil {
		return recommend.Job{}, false
	}
	org, err := uuid.Parse(j.GetOrganizationId())
	if err != nil {
		return recommend.Job{}, false
	}
	var audience uuid.UUID
	if a := j.GetAudienceOrganizationId(); a != "" {
		if audience, err = uuid.Parse(a); err != nil {
			return recommend.Job{}, false
		}
	}
	return recommend.Job{
		ID: id, OrganizationID: org, Slug: j.GetSlug(), Title: j.GetTitle(), Description: j.GetDescription(),
		Requirements: j.GetRequirements(), EmploymentType: j.GetEmploymentType(), ExperienceLevel: j.GetExperienceLevel(),
		City: j.GetLocationCity(), Province: j.GetLocationProvince(), IsRemote: j.GetIsRemote(),
		SalaryMin: j.GetSalaryMin(), SalaryMax: j.GetSalaryMax(), ExperienceYearsMin: int(j.GetExperienceYearsMin()),
		RequiredSkills: ids(j.GetRequiredSkillIds()), NiceSkills: ids(j.GetNiceToHaveSkillIds()),
		Visibility: j.GetVisibility(), AudienceOrgID: audience,
	}, true
}

// ActiveJobs implements recommend.Jobs: it pages through ListActiveJobs,
// newest first, until the last page or max jobs.
func (c Client) ActiveJobs(ctx context.Context, maxJobs int, campuses []uuid.UUID) ([]recommend.Job, error) {
	var out []recommend.Job
	token := ""
	for len(out) < maxJobs {
		page := &commonv1.PageRequest{}
		page.SetPageSize(int32(min(max(maxJobs-len(out), 1), pageSize)))
		page.SetPageToken(token)
		req := &jobv1.ListActiveJobsRequest{}
		req.SetPage(page)
		req.SetCampusOrganizationIds(strs(campuses))
		cctx, cancel := context.WithTimeout(ctx, pageDeadline)
		res, err := c.Jobs.ListActiveJobs(cctx, req)
		cancel()
		if err != nil {
			return nil, unavailable(err)
		}
		for _, j := range res.GetJobs() {
			if job, ok := toJob(j); ok && len(out) < maxJobs {
				out = append(out, job)
			}
		}
		token = res.GetPage().GetNextPageToken()
		if token == "" || len(res.GetJobs()) == 0 {
			break
		}
	}
	return out, nil
}

// AppliedJobIDs implements recommend.Jobs.
func (c Client) AppliedJobIDs(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]bool, error) {
	req := &jobv1.GetApplicationsRequest{}
	req.SetUserId(userID.String())
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := c.Jobs.GetApplications(cctx, req)
	cancel()
	if err != nil {
		return nil, unavailable(err)
	}
	out := make(map[uuid.UUID]bool, len(res.GetApplications()))
	for _, a := range res.GetApplications() {
		if id, err := uuid.Parse(a.GetJobId()); err == nil {
			out[id] = true
		}
	}
	return out, nil
}

func strs(list []uuid.UUID) []string {
	out := make([]string, len(list))
	for i, id := range list {
		out[i] = id.String()
	}
	return out
}

// LiveJobs implements recommend.Jobs with GetJobSummaries, in batches of
// at most 100 ids.
func (c Client) LiveJobs(ctx context.Context, jobIDs []uuid.UUID) (map[uuid.UUID]recommend.LiveJob, error) {
	out := make(map[uuid.UUID]recommend.LiveJob, len(jobIDs))
	for start := 0; start < len(jobIDs); start += batchSize {
		req := &jobv1.GetJobSummariesRequest{}
		req.SetJobIds(strs(jobIDs[start:min(start+batchSize, len(jobIDs))]))
		cctx, cancel := context.WithTimeout(ctx, deadline)
		res, err := c.Jobs.GetJobSummaries(cctx, req)
		cancel()
		if err != nil {
			return nil, unavailable(err)
		}
		for _, s := range res.GetJobs() {
			if id, err := uuid.Parse(s.GetJobId()); err == nil {
				out[id] = recommend.LiveJob{Title: s.GetTitle(), Slug: s.GetSlug(), Status: listedStatus(s)}
			}
		}
	}
	return out, nil
}

// Organizations implements recommend.Jobs with GetOrganizationSummaries, in
// batches of at most 100 ids.
func (c Client) Organizations(ctx context.Context, orgIDs []uuid.UUID) (map[uuid.UUID]domain.JobOrganization, error) {
	out := make(map[uuid.UUID]domain.JobOrganization, len(orgIDs))
	for start := 0; start < len(orgIDs); start += batchSize {
		req := &jobv1.GetOrganizationSummariesRequest{}
		req.SetOrganizationIds(strs(orgIDs[start:min(start+batchSize, len(orgIDs))]))
		cctx, cancel := context.WithTimeout(ctx, deadline)
		res, err := c.Orgs.GetOrganizationSummaries(cctx, req)
		cancel()
		if err != nil {
			return nil, unavailable(err)
		}
		for _, o := range res.GetOrganizations() {
			if id, err := uuid.Parse(o.GetOrganizationId()); err == nil {
				out[id] = domain.JobOrganization{
					ID: id, Type: o.GetType(), Name: o.GetName(), LogoKey: o.GetLogoObjectKey(), Verified: o.GetVerified(),
				}
			}
		}
	}
	return out, nil
}

// CareerJobs implements career.Jobs over the same client.
type CareerJobs struct{ Client Client }

var _ career.Jobs = CareerJobs{}

// TargetJob implements career.Jobs with GetJobSummaries; an unknown or
// deleted job is domain.ErrNotFound.
func (c CareerJobs) TargetJob(ctx context.Context, id uuid.UUID) (career.TargetJob, error) {
	req := &jobv1.GetJobSummariesRequest{}
	req.SetJobIds([]string{id.String()})
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := c.Client.Jobs.GetJobSummaries(cctx, req)
	cancel()
	if err != nil {
		return career.TargetJob{}, unavailable(err)
	}
	for _, s := range res.GetJobs() {
		if s.GetJobId() != id.String() {
			continue
		}
		t := career.TargetJob{
			Title: s.GetTitle(), Status: listedStatus(s), Visibility: s.GetVisibility(),
			Required: ids(s.GetRequiredSkillIds()), Nice: ids(s.GetNiceToHaveSkillIds()),
		}
		if a := s.GetAudienceOrganizationId(); a != "" {
			if t.Audience, err = uuid.Parse(a); err != nil {
				return career.TargetJob{}, unavailable(err)
			}
		}
		return t, nil
	}
	return career.TargetJob{}, domain.ErrNotFound
}

// listedStatus is the job's status, except that a job Job does not list
// (rejected by moderation, organization deleted) is never "active" for AI.
func listedStatus(s *jobv1.JobSummary) string {
	if s.GetStatus() == recommend.JobStatusActive && !s.GetListed() {
		return "unlisted"
	}
	return s.GetStatus()
}
