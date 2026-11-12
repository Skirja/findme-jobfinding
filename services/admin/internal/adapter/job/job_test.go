package job_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

type fakeOrgs struct {
	jobv1.OrganizationServiceClient
	list   *jobv1.ListOrganizationsForAdminRequest
	review *jobv1.ReviewOrganizationRequest
	org    *jobv1.AdminOrganization
	err    error
}

func (f *fakeOrgs) ListOrganizationsForAdmin(_ context.Context, in *jobv1.ListOrganizationsForAdminRequest, _ ...grpc.CallOption) (*jobv1.ListOrganizationsForAdminResponse, error) {
	f.list = in
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.ListOrganizationsForAdminResponse_builder{Organizations: []*jobv1.AdminOrganization{f.org}, Total: proto.Int64(31)}.Build(), nil
}

func (f *fakeOrgs) ReviewOrganization(_ context.Context, in *jobv1.ReviewOrganizationRequest, _ ...grpc.CallOption) (*jobv1.ReviewOrganizationResponse, error) {
	f.review = in
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.ReviewOrganizationResponse_builder{Organization: f.org}.Build(), nil
}

type fakeJobs struct {
	jobv1.JobModerationServiceClient
	list     *jobv1.GetAllJobsRequest
	moderate *jobv1.ModerateJobRequest
	job      *jobv1.AdminJob
	err      error
}

func (f *fakeJobs) GetAllJobs(_ context.Context, in *jobv1.GetAllJobsRequest, _ ...grpc.CallOption) (*jobv1.GetAllJobsResponse, error) {
	f.list = in
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.GetAllJobsResponse_builder{Jobs: []*jobv1.AdminJob{f.job}, Total: proto.Int64(3)}.Build(), nil
}

func (f *fakeJobs) ModerateJob(_ context.Context, in *jobv1.ModerateJobRequest, _ ...grpc.CallOption) (*jobv1.ModerateJobResponse, error) {
	f.moderate = in
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.ModerateJobResponse_builder{Job: f.job, PreviousModerationStatus: proto.String("pending")}.Build(), nil
}

func (f *fakeJobs) GetDailyStats(_ context.Context, in *jobv1.GetDailyStatsRequest, _ ...grpc.CallOption) (*jobv1.GetDailyStatsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	if in.GetDate() != "2026-11-13" || in.GetActor().GetRole() != "admin" {
		return nil, status.Error(codes.InvalidArgument, "bad")
	}
	return jobv1.GetDailyStatsResponse_builder{
		TotalJobs: proto.Int64(9), ActiveJobs: proto.Int64(6), TotalApplications: proto.Int64(50),
		TotalOrganizations: proto.Int64(4), PendingVerifications: proto.Int64(2),
	}.Build(), nil
}

func wantActor(t *testing.T, a *commonv1.ActorContext, admin uuid.UUID) {
	t.Helper()
	if a.GetUserId() != admin.String() || a.GetRole() != "admin" {
		t.Fatalf("actor = %v, want %s/admin", a, admin)
	}
}

var created = time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)

func TestTC_ADMIN_708_OrganizationClient(t *testing.T) {
	admin, id, owner := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	orgs := &fakeOrgs{org: jobv1.AdminOrganization_builder{
		OrganizationId: proto.String(id.String()), Name: proto.String("Kampus"), Slug: proto.String("kampus"),
		Type: proto.String("campus"), OwnerUserId: proto.String(owner.String()), VerificationStatus: proto.String("pending"),
		CreatedAt: timestamppb.New(created), UpdatedAt: timestamppb.New(created),
		AcademicMetadataJson: proto.String(`{"accreditation":"Unggul","faculties":["Teknik"],"study_programs":["Ilmu Komputer"],"student_count":12000}`),
		PhotoUrls:            []string{"https://cdn/p1"},
	}.Build()}
	c := job.Client{Orgs: orgs}
	got, total, err := c.ListPending(context.Background(), admin, "campus", 40, 20)
	if err != nil || total != 31 || len(got) != 1 {
		t.Fatalf("got %+v total %d err %v", got, total, err)
	}
	wantActor(t, orgs.list.GetActor(), admin)
	if orgs.list.GetVerificationStatus() != "pending" || orgs.list.GetType() != "campus" ||
		orgs.list.GetPage().GetPageToken() != "40" || orgs.list.GetPage().GetPageSize() != 20 {
		t.Fatalf("request = %v", orgs.list)
	}
	o := got[0]
	if o.ID != id || o.OwnerUserID != owner || o.Description != nil || o.EmployeeCount != nil || o.LogoURL != nil ||
		o.AcademicMetadata == nil || *o.AcademicMetadata.StudentCount != 12000 || o.AcademicMetadata.Faculties[0] != "Teknik" ||
		!o.CreatedAt.Equal(created) || o.VerifiedAt != nil {
		t.Fatalf("organization = %+v", o)
	}
	if _, _, err := c.ListPending(context.Background(), admin, "", 0, 20); err != nil || orgs.list.HasType() {
		t.Fatalf("an empty type must stay unset: %v %v", orgs.list, err)
	}

	if _, err := c.Review(context.Background(), admin, id, domain.ReviewReject, "Invalid registration"); err != nil {
		t.Fatal(err)
	}
	wantActor(t, orgs.review.GetActor(), admin)
	if orgs.review.GetDecision() != jobv1.ReviewDecision_REVIEW_DECISION_REJECT || orgs.review.GetNote() != "Invalid registration" ||
		orgs.review.GetOrganizationId() != id.String() {
		t.Fatalf("review = %v", orgs.review)
	}
	if _, err := c.Review(context.Background(), admin, id, domain.ReviewVerify, ""); err != nil ||
		orgs.review.GetDecision() != jobv1.ReviewDecision_REVIEW_DECISION_VERIFY || orgs.review.HasNote() {
		t.Fatalf("verify without note = %v %v", orgs.review, err)
	}

	orgs.err = status.Error(codes.FailedPrecondition, "not pending")
	if _, err := c.Review(context.Background(), admin, id, domain.ReviewVerify, ""); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("err = %v", err)
	}
}

func TestTC_ADMIN_711_JobClient(t *testing.T) {
	admin, id, org := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	jobs := &fakeJobs{job: jobv1.AdminJob_builder{
		JobId: proto.String(id.String()), OrganizationId: proto.String(org.String()), OrganizationName: proto.String("Acme"),
		Title: proto.String("Intern"), Slug: proto.String("intern-acme"), Status: proto.String("active"),
		ModerationStatus: proto.String("rejected"), ModerationReason: proto.String("spam"),
		EmploymentType: proto.String("internship"), CreatedAt: timestamppb.New(created), ModeratedAt: timestamppb.New(created),
	}.Build()}
	c := job.Client{Jobs: jobs}
	got, total, err := c.List(context.Background(), admin, "flagged", &org, 100, 50)
	if err != nil || total != 3 || len(got) != 1 {
		t.Fatalf("got %+v total %d err %v", got, total, err)
	}
	wantActor(t, jobs.list.GetActor(), admin)
	if jobs.list.GetModerationStatus() != "flagged" || jobs.list.GetOrganizationId() != org.String() || jobs.list.GetPage().GetPageToken() != "100" {
		t.Fatalf("request = %v", jobs.list)
	}
	j := got[0]
	if j.ID != id || j.OrganizationID != org || *j.ModerationReason != "spam" || j.LocationCity != nil || j.PostedAt != nil || j.ModeratedAt == nil {
		t.Fatalf("job = %+v", j)
	}
	if _, _, err := c.List(context.Background(), admin, "", nil, 0, 20); err != nil || jobs.list.HasModerationStatus() || jobs.list.HasOrganizationId() {
		t.Fatalf("empty filters must stay unset: %v %v", jobs.list, err)
	}

	for a, want := range map[domain.JobAction]jobv1.ModerationAction{
		domain.JobApprove: jobv1.ModerationAction_MODERATION_ACTION_APPROVE,
		domain.JobFlag:    jobv1.ModerationAction_MODERATION_ACTION_FLAG,
		domain.JobRemove:  jobv1.ModerationAction_MODERATION_ACTION_REMOVE,
	} {
		if _, prev, err := c.Moderate(context.Background(), admin, id, a, "spam", true); err != nil || prev != "pending" {
			t.Fatalf("%s: previous = %q, %v", a, prev, err)
		}
		wantActor(t, jobs.moderate.GetActor(), admin)
		if jobs.moderate.GetAction() != want || jobs.moderate.GetJobId() != id.String() || !jobs.moderate.GetNotifyEmployer() || jobs.moderate.GetReason() != "spam" {
			t.Fatalf("%s: request = %v", a, jobs.moderate)
		}
	}

	s, err := c.Stats(context.Background(), admin, "2026-11-13")
	if err != nil || s != (domain.JobStats{TotalJobs: 9, ActiveJobs: 6, TotalApplications: 50, TotalOrganizations: 4, PendingVerifications: 2}) {
		t.Fatalf("stats = %+v err = %v", s, err)
	}

	jobs.err = status.Error(codes.Unavailable, "down")
	if _, err := c.Stats(context.Background(), admin, "2026-11-13"); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	jobs.err = status.Error(codes.NotFound, "gone")
	if _, _, err := c.Moderate(context.Background(), admin, id, domain.JobApprove, "", false); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}

func TestTC_ADMIN_711_BadResponseIsUnavailable(t *testing.T) {
	jobs := &fakeJobs{job: jobv1.AdminJob_builder{JobId: proto.String("not-a-uuid")}.Build()}
	if _, _, err := (job.Client{Jobs: jobs}).List(context.Background(), uuid.Must(uuid.NewV7()), "", nil, 0, 20); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
}
