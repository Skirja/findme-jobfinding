package job_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

type fakeSummaries struct {
	jobv1.JobServiceClient
	asked []string
	jobs  []*jobv1.JobSummary
	err   error
	dead  bool
}

func (f *fakeSummaries) GetJobSummaries(ctx context.Context, in *jobv1.GetJobSummariesRequest, _ ...grpc.CallOption) (*jobv1.GetJobSummariesResponse, error) {
	_, f.dead = ctx.Deadline()
	f.asked = in.GetJobIds()
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.GetJobSummariesResponse_builder{Jobs: f.jobs}.Build(), nil
}

type fakeOrgSummaries struct {
	jobv1.OrganizationServiceClient
	asked []string
	orgs  []*jobv1.OrganizationSummary
	err   error
}

func (f *fakeOrgSummaries) GetOrganizationSummaries(_ context.Context, in *jobv1.GetOrganizationSummariesRequest, _ ...grpc.CallOption) (*jobv1.GetOrganizationSummariesResponse, error) {
	f.asked = in.GetOrganizationIds()
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.GetOrganizationSummariesResponse_builder{Organizations: f.orgs}.Build(), nil
}

// TestTC_UX_602_JobTargetClient (H-11): the report target lookups call Job
// GetJobSummaries and GetOrganizationSummaries with the ids and map the
// display data; a malformed id in the answer is ErrUnavailable.
func TestTC_UX_602_JobTargetClient(t *testing.T) {
	a, b, org := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	sums := &fakeSummaries{jobs: []*jobv1.JobSummary{jobv1.JobSummary_builder{
		JobId: proto.String(a.String()), Title: proto.String("Backend Intern"), Slug: proto.String("backend-intern"),
		Status: proto.String("active"), Listed: proto.Bool(true), Visibility: proto.String("public"),
	}.Build()}}
	orgs := &fakeOrgSummaries{orgs: []*jobv1.OrganizationSummary{jobv1.OrganizationSummary_builder{
		OrganizationId: proto.String(org.String()), Name: proto.String("Acme"), Slug: proto.String("acme"), Type: proto.String("company"),
	}.Build()}}
	c := job.Client{Summaries: sums, Orgs: orgs}
	got, err := c.JobSummaries(context.Background(), []uuid.UUID{a, b})
	if err != nil || len(got) != 1 || got[0] != (domain.JobSummary{ID: a, Title: "Backend Intern", Slug: "backend-intern", Listed: true, Visibility: "public"}) {
		t.Fatalf("jobs = %+v %v", got, err)
	}
	if len(sums.asked) != 2 || sums.asked[0] != a.String() || sums.asked[1] != b.String() || !sums.dead {
		t.Fatalf("request ids = %v, deadline %v", sums.asked, sums.dead)
	}
	o, err := c.OrganizationSummaries(context.Background(), []uuid.UUID{org})
	if err != nil || len(o) != 1 || o[0] != (domain.OrganizationSummary{ID: org, Name: "Acme", Slug: "acme"}) {
		t.Fatalf("orgs = %+v %v", o, err)
	}
	if len(orgs.asked) != 1 || orgs.asked[0] != org.String() {
		t.Fatalf("request ids = %v", orgs.asked)
	}

	sums.err = status.Error(codes.Unavailable, "down")
	if _, err := c.JobSummaries(context.Background(), []uuid.UUID{a}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	sums.err = nil
	sums.jobs = []*jobv1.JobSummary{jobv1.JobSummary_builder{JobId: proto.String("nope")}.Build()}
	if _, err := c.JobSummaries(context.Background(), []uuid.UUID{a}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("bad id err = %v", err)
	}
	orgs.err = status.Error(codes.PermissionDenied, "not allowed")
	if _, err := c.OrganizationSummaries(context.Background(), []uuid.UUID{org}); err == nil {
		t.Fatal("a refused call must fail")
	}
}

// TestTC_UX_603_JobClientContent (H-12): the moderation rows map the job
// content and the organization slug.
func TestTC_UX_603_JobClientContent(t *testing.T) {
	id, org := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	jobs := &fakeJobs{job: jobv1.AdminJob_builder{
		JobId: proto.String(id.String()), OrganizationId: proto.String(org.String()), OrganizationName: proto.String("Acme"),
		OrganizationSlug: proto.String("acme"), Title: proto.String("Intern"), Slug: proto.String("intern-acme"),
		Description: proto.String("Bangun API."), Requirements: proto.String("Go"), Status: proto.String("active"),
		ModerationStatus: proto.String("pending"), EmploymentType: proto.String("internship"), CreatedAt: timestamppb.New(created),
	}.Build()}
	c := job.Client{Jobs: jobs}
	got, _, err := c.List(context.Background(), uuid.Must(uuid.NewV7()), "", nil, 0, 20)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v %v", got, err)
	}
	if j := got[0]; j.OrganizationSlug != "acme" || j.Description != "Bangun API." || j.Requirements == nil || *j.Requirements != "Go" {
		t.Fatalf("job = %+v", j)
	}
	jobs.job.ClearRequirements()
	got, _, err = c.List(context.Background(), uuid.Must(uuid.NewV7()), "", nil, 0, 20)
	if err != nil || got[0].Requirements != nil {
		t.Fatalf("empty requirements must be nil: %+v %v", got, err)
	}
	j, _, err := c.Moderate(context.Background(), uuid.Must(uuid.NewV7()), id, domain.JobApprove, "", false)
	if err != nil || j.Description != "Bangun API." || j.OrganizationSlug != "acme" {
		t.Fatalf("moderated job = %+v %v", j, err)
	}
}
