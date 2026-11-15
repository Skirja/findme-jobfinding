//go:build integration

package grpctransport_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/grpc"
)

// reviewStack serves CompanyReviewModerationService over a real database.
type reviewStack struct {
	*jobStack
	reviews *reviews.Service
	mod     map[string]jobv1.CompanyReviewModerationServiceClient
	admin   *commonv1.ActorContext
	adminID uuid.UUID
}

func newReviewStack(t *testing.T) *reviewStack {
	t.Helper()
	s := &reviewStack{jobStack: newJobStack(t)}
	s.reviews = reviews.New(reviews.Deps{Store: postgres.NewReviewStore(s.pool), Clock: time.Now})
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"admin-token": "admin", "chat-token": "chat", "user-token": "user"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	jobv1.RegisterCompanyReviewModerationServiceServer(srv, grpctransport.NewCompanyReviewModerationServer(s.reviews))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	s.mod = map[string]jobv1.CompanyReviewModerationServiceClient{}
	for caller, tok := range map[string]string{"admin": "admin-token", "chat": "chat-token", "user": "user-token"} {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		s.mod[caller] = jobv1.NewCompanyReviewModerationServiceClient(conn)
	}
	s.adminID = uuid.Must(uuid.NewV7())
	s.admin = actor(s.adminID, "admin")
	return s
}

// company creates a company with one published job and returns the
// organization and the job.
func (s *reviewStack) company(t *testing.T, name string) (domain.Organization, uuid.UUID) {
	t.Helper()
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer}
	v, err := s.org.Create(t.Context(), owner, organization.CreateInput{Type: domain.TypeCompany, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	s.ents.SetPlan(v.Org.ID, jobstest.Plan{Name: "Pro", Posts: 50})
	a := jobs.Actor{UserID: owner.UserID, Role: domain.RoleEmployer}
	j, err := s.jobs.Create(t.Context(), a, draft("Frontend Intern"))
	if err != nil {
		t.Fatal(err)
	}
	if j, err = s.jobs.Publish(t.Context(), a, j.Job.ID); err != nil {
		t.Fatal(err)
	}
	return v.Org, j.Job.ID
}

// review writes a pending review of a new seeker with an offered
// application to job.
func (s *reviewStack) review(t *testing.T, org, job uuid.UUID, title string) reviews.Review {
	t.Helper()
	user := uuid.Must(uuid.NewV7())
	app := uuid.Must(uuid.NewV7())
	if _, err := s.pool.Exec(t.Context(), `INSERT INTO applications (id, job_id, user_id, status, resume_id, resume_object_key,
		resume_file_name, resume_content_type, resume_checksum_sha256, resume_url)
		VALUES ($1, $2, $3, 'offered', $4, 'k', 'cv.pdf', 'application/pdf', repeat('0', 64), '/r')`,
		app, job, user, uuid.Must(uuid.NewV7())); err != nil {
		t.Fatal(err)
	}
	r, err := s.reviews.Create(t.Context(), reviews.Actor{UserID: user, Role: domain.RoleSeeker}, org, reviews.CreateInput{
		Ratings: reviews.Ratings{Overall: 4, Culture: 5, Compensation: 3, WorkLifeBalance: 2},
		Title:   &title, Body: "Mentor sabar dan proyeknya nyata, banyak belajar.",
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	return r
}

func listReviewsReq(a *commonv1.ActorContext, status, org string, p *commonv1.PageRequest) *jobv1.ListCompanyReviewsForModerationRequest {
	r := &jobv1.ListCompanyReviewsForModerationRequest{}
	r.SetActor(a)
	r.SetStatus(status)
	r.SetOrganizationId(org)
	r.SetPage(p)
	return r
}

func moderateReviewReq(a *commonv1.ActorContext, id string, d jobv1.CompanyReviewDecision, reason string) *jobv1.ModerateCompanyReviewRequest {
	r := &jobv1.ModerateCompanyReviewRequest{}
	r.SetActor(a)
	r.SetReviewId(id)
	r.SetDecision(d)
	r.SetReason(reason)
	return r
}

const (
	approve = jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_APPROVE
	reject  = jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_REJECT
)

// TC-REVIEW-1104 (TDD §4.2): only the Admin service may call the review
// moderation RPCs, and only for an actor with the admin role.
func TestTC_REVIEW_1104_ModerationRPCAllowlist(t *testing.T) {
	s := newReviewStack(t)
	ctx := t.Context()
	org, job := s.company(t, "Allowlist Corp")
	r := s.review(t, org.ID, job, "Bagus")
	call := func(caller string, a *commonv1.ActorContext) []error {
		_, e1 := s.mod[caller].ListCompanyReviewsForModeration(ctx, listReviewsReq(a, "", "", nil))
		_, e2 := s.mod[caller].ModerateCompanyReview(ctx, moderateReviewReq(a, r.ID.String(), approve, ""))
		return []error{e1, e2}
	}
	for _, caller := range []string{"chat", "user"} {
		for i, err := range call(caller, s.admin) {
			if code(err) != codes.PermissionDenied {
				t.Fatalf("%s rpc %d = %v, want PermissionDenied", caller, i, err)
			}
		}
	}
	for _, a := range []*commonv1.ActorContext{actor(r.UserID, "seeker"), actor(org.OwnerUserID, "employer"), actor(uuid.Nil, "admin"), {}} {
		for i, err := range call("admin", a) {
			if code(err) != codes.PermissionDenied {
				t.Fatalf("actor %v rpc %d = %v, want PermissionDenied", a, i, err)
			}
		}
	}
	var status string
	if err := s.pool.QueryRow(ctx, `SELECT status FROM company_reviews WHERE id = $1`, r.ID).Scan(&status); err != nil || status != "pending" {
		t.Fatalf("a refused call changed the review: %s %v", status, err)
	}
}

// TC-REVIEW-1104: the queue lists pending reviews oldest first by default,
// filters by status and organization, pages by offset with a total, and
// carries the organization, the author and the evidence.
func TestTC_REVIEW_1104_ListForModeration(t *testing.T) {
	s := newReviewStack(t)
	ctx := t.Context()
	a, jobA := s.company(t, "Alpha Corp")
	b, jobB := s.company(t, "Beta Corp")
	r1 := s.review(t, a.ID, jobA, "Satu")
	r2 := s.review(t, b.ID, jobB, "Dua")
	r3 := s.review(t, a.ID, jobA, "Tiga")
	if _, err := s.mod["admin"].ModerateCompanyReview(ctx, moderateReviewReq(s.admin, r3.ID.String(), approve, "")); err != nil {
		t.Fatal(err)
	}

	res, err := s.mod["admin"].ListCompanyReviewsForModeration(ctx, listReviewsReq(s.admin, "", "", page("", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if res.GetTotal() != 2 || len(res.GetReviews()) != 1 || res.GetReviews()[0].GetReviewId() != r1.ID.String() ||
		res.GetPage().GetNextPageToken() != "1" {
		t.Fatalf("default queue = %v", res)
	}
	row := res.GetReviews()[0]
	if row.GetOrganizationId() != a.ID.String() || row.GetOrganizationName() != "Alpha Corp" || row.GetOrganizationSlug() != a.Slug ||
		row.GetUserId() != r1.UserID.String() || row.GetApplicationId() != r1.ApplicationID.String() ||
		row.GetRatingOverall() != 4 || row.GetRatingCulture() != 5 || row.GetRatingCompensation() != 3 || row.GetRatingWorkLifeBalance() != 2 ||
		row.GetTitle() != "Satu" || !strings.HasPrefix(row.GetBody(), "Mentor sabar") || row.GetStatus() != "pending" ||
		row.GetModeratedBy() != "" || row.HasModeratedAt() || !row.HasCreatedAt() {
		t.Fatalf("queue row = %v", row)
	}
	res, err = s.mod["admin"].ListCompanyReviewsForModeration(ctx, listReviewsReq(s.admin, "pending", "", page("1", 1)))
	if err != nil || len(res.GetReviews()) != 1 || res.GetReviews()[0].GetReviewId() != r2.ID.String() || res.GetPage().GetNextPageToken() != "" {
		t.Fatalf("second page = %v %v", res, err)
	}
	res, err = s.mod["admin"].ListCompanyReviewsForModeration(ctx, listReviewsReq(s.admin, "approved", "", nil))
	if err != nil || res.GetTotal() != 1 || res.GetReviews()[0].GetReviewId() != r3.ID.String() ||
		res.GetReviews()[0].GetModeratedBy() != s.adminID.String() || !res.GetReviews()[0].HasModeratedAt() {
		t.Fatalf("approved = %v %v", res, err)
	}
	res, err = s.mod["admin"].ListCompanyReviewsForModeration(ctx, listReviewsReq(s.admin, "", b.ID.String(), nil))
	if err != nil || res.GetTotal() != 1 || res.GetReviews()[0].GetReviewId() != r2.ID.String() {
		t.Fatalf("by organization = %v %v", res, err)
	}
	res, err = s.mod["admin"].ListCompanyReviewsForModeration(ctx, listReviewsReq(s.admin, "rejected", "", nil))
	if err != nil || res.GetTotal() != 0 || len(res.GetReviews()) != 0 {
		t.Fatalf("rejected = %v %v", res, err)
	}
	for _, bad := range []*jobv1.ListCompanyReviewsForModerationRequest{
		listReviewsReq(s.admin, "deleted", "", nil),
		listReviewsReq(s.admin, "", "not-a-uuid", nil),
		listReviewsReq(s.admin, "", "", page("x", 0)),
	} {
		if _, err := s.mod["admin"].ListCompanyReviewsForModeration(ctx, bad); code(err) != codes.InvalidArgument {
			t.Fatalf("%v = %v, want InvalidArgument", bad, err)
		}
	}
}

// TC-REVIEW-1104: approve and reject follow the allowed transitions,
// return the previous status, store the moderator and time, and change
// the public list at once; the reason is required for reject and not
// stored.
func TestTC_REVIEW_1104_ModerateReview(t *testing.T) {
	s := newReviewStack(t)
	ctx := t.Context()
	org, job := s.company(t, "Moderate Corp")
	r := s.review(t, org.ID, job, "Judul")
	id := r.ID.String()
	mod := s.mod["admin"]

	if _, err := mod.ModerateCompanyReview(ctx, moderateReviewReq(s.admin, uuid.NewString(), approve, "")); code(err) != codes.NotFound {
		t.Fatalf("unknown review = %v, want NotFound", err)
	}
	if _, err := mod.ModerateCompanyReview(ctx, moderateReviewReq(s.admin, "nope", approve, "")); code(err) != codes.InvalidArgument {
		t.Fatalf("malformed id = %v, want InvalidArgument", err)
	}
	if _, err := mod.ModerateCompanyReview(ctx, moderateReviewReq(s.admin, id, jobv1.CompanyReviewDecision_COMPANY_REVIEW_DECISION_UNSPECIFIED, "")); code(err) != codes.InvalidArgument {
		t.Fatalf("unspecified decision = %v, want InvalidArgument", err)
	}
	if _, err := mod.ModerateCompanyReview(ctx, moderateReviewReq(s.admin, id, reject, "  ")); code(err) != codes.InvalidArgument {
		t.Fatalf("reject without reason = %v, want InvalidArgument", err)
	}
	if _, err := mod.ModerateCompanyReview(ctx, moderateReviewReq(s.admin, id, reject, strings.Repeat("x", 501))); code(err) != codes.InvalidArgument {
		t.Fatalf("reject with a 501-character reason = %v, want InvalidArgument", err)
	}

	public := func() int {
		p, err := s.reviews.List(ctx, org.ID, 10, 0)
		if err != nil {
			t.Fatal(err)
		}
		if int64(len(p.Reviews)) != p.Summary.Count {
			t.Fatalf("list %d vs summary %d", len(p.Reviews), p.Summary.Count)
		}
		return len(p.Reviews)
	}
	if public() != 0 {
		t.Fatal("a pending review is public")
	}
	steps := []struct {
		d      jobv1.CompanyReviewDecision
		prev   string
		next   string
		ok     bool
		public int
	}{
		{approve, "pending", "approved", true, 1},
		{approve, "approved", "", false, 1},
		{reject, "approved", "rejected", true, 0},
		{reject, "rejected", "", false, 0},
		{approve, "rejected", "approved", true, 1},
	}
	for i, st := range steps {
		before := time.Now().Add(-time.Second)
		res, err := mod.ModerateCompanyReview(ctx, moderateReviewReq(s.admin, id, st.d, "Melanggar pedoman komunitas"))
		if !st.ok {
			if code(err) != codes.FailedPrecondition {
				t.Fatalf("step %d = %v, want FailedPrecondition", i, err)
			}
		} else {
			if err != nil {
				t.Fatalf("step %d: %v", i, err)
			}
			rv := res.GetReview()
			if res.GetPreviousStatus() != st.prev || rv.GetStatus() != st.next || rv.GetModeratedBy() != s.adminID.String() ||
				!rv.HasModeratedAt() || rv.GetModeratedAt().AsTime().Before(before) || rv.GetReviewId() != id {
				t.Fatalf("step %d = %v", i, res)
			}
		}
		if got := public(); got != st.public {
			t.Fatalf("step %d: %d public reviews, want %d", i, got, st.public)
		}
	}
	var (
		status string
		by     *uuid.UUID
		at     *time.Time
	)
	if err := s.pool.QueryRow(ctx, `SELECT status, moderated_by, moderated_at FROM company_reviews WHERE id = $1`, r.ID).
		Scan(&status, &by, &at); err != nil {
		t.Fatal(err)
	}
	if status != "approved" || by == nil || *by != s.adminID || at == nil {
		t.Fatalf("stored %s %v %v", status, by, at)
	}
}
