package job_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// fakeJobService pages through n generated jobs, size per page.
type fakeJobService struct {
	jobv1.JobServiceClient
	n, size  int
	calls    int
	campuses []string
	err      error
	summary  [][]string
	appsUser string
}

func (f *fakeJobService) ListActiveJobs(_ context.Context, req *jobv1.ListActiveJobsRequest, _ ...grpc.CallOption) (*jobv1.ListActiveJobsResponse, error) {
	f.calls++
	f.campuses = req.GetCampusOrganizationIds()
	if f.err != nil {
		return nil, f.err
	}
	start := 0
	if tok := req.GetPage().GetPageToken(); tok != "" {
		_, _ = fmt.Sscanf(tok, "%d", &start)
	}
	var jobs []*jobv1.ActiveJob
	for i := start; i < f.n && i < start+f.size; i++ {
		j := &jobv1.ActiveJob{}
		j.SetJobId(uuid.NewSHA1(uuid.Nil, fmt.Appendf(nil, "job-%d", i)).String())
		j.SetOrganizationId(uuid.Nil.String())
		j.SetTitle(fmt.Sprintf("Job %d", i))
		j.SetEmploymentType("internship")
		j.SetRequiredSkillIds([]string{uuid.Nil.String()})
		j.SetSalaryMax(5_000_000)
		j.SetVisibility("public")
		if i == 0 {
			j.SetVisibility("campus_only")
			j.SetAudienceOrganizationId(uuid.Nil.String())
		}
		jobs = append(jobs, j)
	}
	page := &commonv1.PageResponse{}
	if start+f.size < f.n {
		page.SetNextPageToken(fmt.Sprint(start + f.size))
	}
	res := &jobv1.ListActiveJobsResponse{}
	res.SetJobs(jobs)
	res.SetPage(page)
	return res, nil
}

func (f *fakeJobService) GetApplications(_ context.Context, req *jobv1.GetApplicationsRequest, _ ...grpc.CallOption) (*jobv1.GetApplicationsResponse, error) {
	f.appsUser = req.GetUserId()
	a := &jobv1.ApplicationRef{}
	a.SetJobId(uuid.Nil.String())
	res := &jobv1.GetApplicationsResponse{}
	res.SetApplications([]*jobv1.ApplicationRef{a})
	return res, f.err
}

func (f *fakeJobService) GetJobSummaries(_ context.Context, req *jobv1.GetJobSummariesRequest, _ ...grpc.CallOption) (*jobv1.GetJobSummariesResponse, error) {
	f.summary = append(f.summary, req.GetJobIds())
	var out []*jobv1.JobSummary
	for _, id := range req.GetJobIds() {
		s := &jobv1.JobSummary{}
		s.SetJobId(id)
		s.SetTitle("T")
		s.SetSlug("s")
		s.SetStatus("closed")
		if len(out) == 0 {
			// The first job is active but not listed (rejected or its
			// organization deleted).
			s.SetStatus("active")
		}
		out = append(out, s)
	}
	res := &jobv1.GetJobSummariesResponse{}
	res.SetJobs(out)
	return res, nil
}

type fakeOrgService struct {
	jobv1.OrganizationServiceClient
}

func (fakeOrgService) GetOrganizationSummaries(_ context.Context, req *jobv1.GetOrganizationSummariesRequest, _ ...grpc.CallOption) (*jobv1.GetOrganizationSummariesResponse, error) {
	var out []*jobv1.OrganizationSummary
	for _, id := range req.GetOrganizationIds() {
		o := &jobv1.OrganizationSummary{}
		o.SetOrganizationId(id)
		o.SetName("Acme")
		o.SetType("company")
		o.SetLogoObjectKey("orgs/logo.png")
		o.SetVerified(true)
		out = append(out, o)
	}
	res := &jobv1.GetOrganizationSummariesResponse{}
	res.SetOrganizations(out)
	return res, nil
}

// TC-AI-601: active jobs are paged until the last page or the cap.
func TestTC_AI_601_ActiveJobsPaging(t *testing.T) {
	f := &fakeJobService{n: 1200, size: 500}
	c := job.Client{Jobs: f, Orgs: fakeOrgService{}}
	jobs, err := c.ActiveJobs(t.Context(), 2000, nil)
	if err != nil || len(jobs) != 1200 || f.calls != 3 {
		t.Fatalf("jobs %d calls %d err %v", len(jobs), f.calls, err)
	}
	j := jobs[0]
	if j.Title != "Job 0" || j.EmploymentType != "internship" || j.SalaryMax != 5_000_000 || len(j.RequiredSkills) != 1 {
		t.Fatalf("mapped %+v", j)
	}
	f.calls = 0
	if jobs, _ := c.ActiveJobs(t.Context(), 600, nil); len(jobs) != 600 || f.calls != 2 {
		t.Fatalf("cap: %d jobs, %d calls", len(jobs), f.calls)
	}
}

// TC-AI-606: an unreachable Job is domain.ErrUnavailable.
func TestTC_AI_606_JobUnavailable(t *testing.T) {
	f := &fakeJobService{err: status.Error(codes.Unavailable, "down")}
	c := job.Client{Jobs: f, Orgs: fakeOrgService{}}
	if _, err := c.ActiveJobs(t.Context(), 10, nil); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("active: %v", err)
	}
	if _, err := c.AppliedJobIDs(t.Context(), uuid.New()); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("applied: %v", err)
	}
}

// TC-AI-601, TC-AI-606: applications, live states and organizations are
// mapped, and summaries are read in batches of at most 100.
func TestTC_AI_606_Reads(t *testing.T) {
	f := &fakeJobService{}
	c := job.Client{Jobs: f, Orgs: fakeOrgService{}}
	u := uuid.New()
	applied, err := c.AppliedJobIDs(t.Context(), u)
	if err != nil || !applied[uuid.Nil] || f.appsUser != u.String() {
		t.Fatalf("applied %v %v", applied, err)
	}
	ids := make([]uuid.UUID, 150)
	for i := range ids {
		ids[i] = uuid.New()
	}
	live, err := c.LiveJobs(t.Context(), ids)
	if err != nil || len(live) != 150 || live[ids[0]].Status == "active" || live[ids[1]].Status != "closed" || len(f.summary) != 2 || len(f.summary[0]) != 100 {
		t.Fatalf("live %d batches %d err %v", len(live), len(f.summary), err)
	}
	orgs, err := c.Organizations(t.Context(), ids[:2])
	if err != nil || orgs[ids[0]].Name != "Acme" || orgs[ids[0]].LogoKey != "orgs/logo.png" || !orgs[ids[0]].Verified {
		t.Fatalf("orgs %+v %v", orgs, err)
	}
}

// TC-AI-601 (ADR-0025 §12): the seeker's campuses are sent with every page,
// and the visibility and audience are mapped.
func TestTC_AI_601_ActiveJobsCampuses(t *testing.T) {
	f := &fakeJobService{n: 2, size: 500}
	c := job.Client{Jobs: f, Orgs: fakeOrgService{}}
	campus := uuid.New()
	jobs, err := c.ActiveJobs(t.Context(), 10, []uuid.UUID{campus})
	if err != nil || len(jobs) != 2 {
		t.Fatalf("jobs %v %v", jobs, err)
	}
	if len(f.campuses) != 1 || f.campuses[0] != campus.String() {
		t.Fatalf("campuses sent %v", f.campuses)
	}
	if jobs[0].Visibility != "campus_only" || jobs[0].AudienceOrgID != uuid.Nil || jobs[1].Visibility != "public" {
		t.Fatalf("visibility %+v / %+v", jobs[0], jobs[1])
	}
}
