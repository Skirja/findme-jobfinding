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

type fakeReviews struct {
	jobv1.CompanyReviewModerationServiceClient
	list     *jobv1.ListCompanyReviewsForModerationRequest
	moderate *jobv1.ModerateCompanyReviewRequest
	review   *jobv1.AdminCompanyReview
	err      error
}

func (f *fakeReviews) ListCompanyReviewsForModeration(_ context.Context, in *jobv1.ListCompanyReviewsForModerationRequest, _ ...grpc.CallOption) (*jobv1.ListCompanyReviewsForModerationResponse, error) {
	f.list = in
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.ListCompanyReviewsForModerationResponse_builder{
		Reviews: []*jobv1.AdminCompanyReview{f.review}, Total: proto.Int64(12),
	}.Build(), nil
}

func (f *fakeReviews) ModerateCompanyReview(_ context.Context, in *jobv1.ModerateCompanyReviewRequest, _ ...grpc.CallOption) (*jobv1.ModerateCompanyReviewResponse, error) {
	f.moderate = in
	if f.err != nil {
		return nil, f.err
	}
	return jobv1.ModerateCompanyReviewResponse_builder{Review: f.review, PreviousStatus: proto.String("pending")}.Build(), nil
}

// TestTC_REVIEW_1104_ReviewClient maps the Job CompanyReviewModerationService
// requests, rows and gRPC codes (API.md §13.2, ADR-0032 §5).
func TestTC_REVIEW_1104_ReviewClient(t *testing.T) {
	admin, id, org, author, app := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	rv := &fakeReviews{review: jobv1.AdminCompanyReview_builder{
		ReviewId: proto.String(id.String()), OrganizationId: proto.String(org.String()), OrganizationName: proto.String("Acme"),
		OrganizationSlug: proto.String("acme"), UserId: proto.String(author.String()), ApplicationId: proto.String(app.String()),
		RatingOverall: proto.Int32(4), RatingCulture: proto.Int32(5), RatingCompensation: proto.Int32(3), RatingWorkLifeBalance: proto.Int32(2),
		Body: proto.String("Helpful mentors and real tasks."), Status: proto.String("pending"), CreatedAt: timestamppb.New(created),
	}.Build()}
	c := job.Client{Reviews: rv}
	got, total, err := c.ListCompanyReviews(context.Background(), admin, domain.CompanyReviewFilter{Status: "pending"}, 20, 10)
	if err != nil || total != 12 || len(got) != 1 {
		t.Fatalf("got %+v total %d err %v", got, total, err)
	}
	wantActor(t, rv.list.GetActor(), admin)
	if rv.list.GetStatus() != "pending" || rv.list.HasOrganizationId() || rv.list.GetPage().GetPageToken() != "20" ||
		rv.list.GetPage().GetPageSize() != 10 {
		t.Fatalf("request = %v", rv.list)
	}
	r := got[0]
	if r.ID != id || r.OrganizationID != org || r.OrganizationName != "Acme" || r.OrganizationSlug != "acme" || r.UserID != author ||
		r.ApplicationID == nil || *r.ApplicationID != app || r.RatingOverall != 4 || r.RatingCulture != 5 ||
		r.RatingCompensation != 3 || r.RatingWorkLifeBalance != 2 || r.Title != nil || r.Body != "Helpful mentors and real tasks." ||
		r.Status != "pending" || r.ModeratedBy != nil || r.ModeratedAt != nil || !r.CreatedAt.Equal(created) {
		t.Fatalf("review = %+v", r)
	}
	if _, _, err := c.ListCompanyReviews(context.Background(), admin, domain.CompanyReviewFilter{Status: "approved", OrganizationID: &org}, 0, 20); err != nil ||
		rv.list.GetOrganizationId() != org.String() || rv.list.GetStatus() != "approved" {
		t.Fatalf("organization filter = %v %v", rv.list, err)
	}

	// After a decision the row carries the admin and the time; a review
	// whose application retention removed has no application_id.
	rv.review.SetStatus("rejected")
	rv.review.SetModeratedBy(admin.String())
	rv.review.SetModeratedAt(timestamppb.New(created))
	rv.review.SetApplicationId("")
	rv.review.SetTitle("Fine")
	r, prev, err := c.ModerateCompanyReview(context.Background(), admin, id, domain.CompanyReviewReject, "Contains personal data")
	if err != nil || prev != "pending" || r.Status != "rejected" || r.ModeratedBy == nil || *r.ModeratedBy != admin ||
		r.ModeratedAt == nil || r.ApplicationID != nil || r.Title == nil || *r.Title != "Fine" {
		t.Fatalf("r = %+v prev = %q err = %v", r, prev, err)
	}
	wantActor(t, rv.moderate.GetActor(), admin)
	if rv.moderate.GetReviewId() != id.String() || rv.moderate.GetDecision() != jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_REJECT ||
		rv.moderate.GetReason() != "Contains personal data" {
		t.Fatalf("moderate = %v", rv.moderate)
	}
	if _, _, err := c.ModerateCompanyReview(context.Background(), admin, id, domain.CompanyReviewApprove, ""); err != nil ||
		rv.moderate.GetDecision() != jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_APPROVE || rv.moderate.HasReason() {
		t.Fatalf("approve = %v %v", rv.moderate, err)
	}
	if _, _, err := c.ModerateCompanyReview(context.Background(), admin, id, "erase", ""); !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("unknown decision: %v", err)
	}

	for code, want := range map[codes.Code]error{
		codes.NotFound: domain.ErrNotFound, codes.FailedPrecondition: domain.ErrInvalidState,
		codes.InvalidArgument: domain.ErrInvalidArgument, codes.PermissionDenied: domain.ErrForbidden,
		codes.Unavailable: domain.ErrUnavailable, codes.DeadlineExceeded: domain.ErrUnavailable,
	} {
		rv.err = status.Error(code, "x")
		if _, _, err := c.ModerateCompanyReview(context.Background(), admin, id, domain.CompanyReviewApprove, ""); !errors.Is(err, want) {
			t.Errorf("moderate %s: err = %v, want %v", code, err, want)
		}
		if _, _, err := c.ListCompanyReviews(context.Background(), admin, domain.CompanyReviewFilter{Status: "pending"}, 0, 20); !errors.Is(err, want) {
			t.Errorf("list %s: err = %v, want %v", code, err, want)
		}
	}

	rv.err = nil
	rv.review.SetReviewId("not-a-uuid")
	if _, _, err := c.ListCompanyReviews(context.Background(), admin, domain.CompanyReviewFilter{Status: "pending"}, 0, 20); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("bad id in response: %v", err)
	}
}
