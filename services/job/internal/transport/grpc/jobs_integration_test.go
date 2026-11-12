//go:build integration

package grpctransport_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization/organizationtest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/config"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/grpc"
	"github.com/Skirja/findme-jobfinding/services/job/migrations"
)

type jobStack struct {
	org  *organization.Service
	jobs *jobs.Service
	ents *jobstest.Entitlements
	pool *pgxpool.Pool
}

func newJobStack(t *testing.T) *jobStack {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	s := &jobStack{ents: jobstest.NewEntitlements(), pool: pool}
	s.org = organization.New(organization.DefaultConfig(), organization.Deps{
		Store: postgres.NewStore(pool), Objects: organizationtest.NewObjects(), Tickets: organizationtest.NewTickets(),
		Mailer: &organizationtest.Mailer{}, Clock: time.Now, Background: func(f func()) { f() },
	})
	s.jobs = jobs.New(jobs.DefaultConfig(), jobs.Deps{
		Store: postgres.NewJobStore(pool), Entitlements: s.ents, Skills: jobstest.NewSkills(nil),
		Clock: time.Now, Background: func(f func()) { f() },
	})
	return s
}

func dialJobs(t *testing.T, svc *jobs.Service) map[string]jobv1.JobServiceClient {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"chat-token": "chat", "ai-token": "ai", "payment-token": "payment"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       logger,
	})
	jobv1.RegisterJobServiceServer(srv, grpctransport.NewJobServer(svc))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	out := map[string]jobv1.JobServiceClient{}
	for caller, tok := range map[string]string{"chat": "chat-token", "ai": "ai-token", "payment": "payment-token"} {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		out[caller] = jobv1.NewJobServiceClient(conn)
	}
	return out
}

func draft(title string) jobs.CreateInput {
	return jobs.CreateInput{Job: domain.Job{
		Title: title, Description: strings.Repeat("Deskripsi pekerjaan yang cukup panjang. ", 3),
		EmploymentType: domain.EmploymentInternship, ExperienceLevel: domain.LevelInternship,
		Currency: "IDR", Visibility: domain.VisibilityPublic,
	}}
}

// TC-JOB-304, FR-601: AI pages through the active public jobs; drafts,
// closed and campus-only jobs are left out; GetApplications lists the
// seeker's applications (S8); only AI may call.
func TestTC_JOB_304_ListActiveJobsRPC(t *testing.T) {
	s := newJobStack(t)
	c := dialJobs(t, s.jobs)
	ctx := t.Context()
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer}
	org, err := s.org.Create(ctx, owner, organization.CreateInput{Type: domain.TypeCompany, Name: "Tech Startup"})
	if err != nil {
		t.Fatal(err)
	}
	s.ents.SetPlan(org.Org.ID, jobstest.Plan{Name: "Pro", Posts: 10})
	a := jobs.Actor{UserID: owner.UserID, Role: domain.RoleEmployer}
	var active []uuid.UUID
	for i, title := range []string{"Frontend Intern", "Backend Intern", "Data Intern", "Draft Only", "Closed Role"} {
		v, err := s.jobs.Create(ctx, a, draft(title))
		if err != nil {
			t.Fatal(err)
		}
		if i == 3 {
			continue
		}
		if _, err := s.jobs.Publish(ctx, a, v.Job.ID); err != nil {
			t.Fatal(err)
		}
		if i == 4 {
			if _, err := s.jobs.Close(ctx, a, v.Job.ID); err != nil {
				t.Fatal(err)
			}
			continue
		}
		active = append(active, v.Job.ID)
	}

	seen := map[string]bool{}
	req := &jobv1.ListActiveJobsRequest{}
	page := &commonv1.PageRequest{}
	page.SetPageSize(2)
	req.SetPage(page)
	for range 5 {
		res, err := c["ai"].ListActiveJobs(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		for _, j := range res.GetJobs() {
			if seen[j.GetJobId()] || j.GetEmploymentType() != "internship" || !j.HasPostedAt() {
				t.Fatalf("job = %v", j)
			}
			seen[j.GetJobId()] = true
		}
		next := res.GetPage().GetNextPageToken()
		if next == "" {
			break
		}
		page.SetPageToken(next)
	}
	if len(seen) != len(active) {
		t.Fatalf("listed %v, want %v", seen, active)
	}
	for _, id := range active {
		if !seen[id.String()] {
			t.Fatalf("missing %s", id)
		}
	}
	// Jobs of a soft-deleted organization are not listed.
	if _, err := s.pool.Exec(ctx, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, org.Org.ID); err != nil {
		t.Fatal(err)
	}
	page.SetPageToken("")
	if res, err := c["ai"].ListActiveJobs(ctx, req); err != nil || len(res.GetJobs()) != 0 {
		t.Fatalf("deleted organization = %v %v", res.GetJobs(), err)
	}
	page.SetPageToken("not-a-token")
	if _, err := c["ai"].ListActiveJobs(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad token = %v", err)
	}

	areq := &jobv1.GetApplicationsRequest{}
	areq.SetUserId(uuid.NewString())
	if res, err := c["ai"].GetApplications(ctx, areq); err != nil || len(res.GetApplications()) != 0 {
		t.Fatalf("applications = %v %v", res, err)
	}
	// A seeker's applications (S8) are listed for AI.
	seeker := uuid.Must(uuid.NewV7())
	if _, err := s.pool.Exec(ctx, `INSERT INTO applications (job_id, user_id, resume_id, resume_object_key, resume_file_name,
		resume_content_type, resume_checksum_sha256, resume_url) VALUES ($1, $2, $3, 'k', 'cv.pdf', 'application/pdf', repeat('a', 64), '/x')`,
		active[0], seeker, uuid.New()); err != nil {
		t.Fatal(err)
	}
	areq.SetUserId(seeker.String())
	if res, err := c["ai"].GetApplications(ctx, areq); err != nil || len(res.GetApplications()) != 1 ||
		res.GetApplications()[0].GetJobId() != active[0].String() || res.GetApplications()[0].GetStatus() != "submitted" {
		t.Fatalf("seeker applications = %v %v", res, err)
	}
	areq.SetUserId("nope")
	if _, err := c["ai"].GetApplications(ctx, areq); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad user = %v", err)
	}
	if _, err := c["chat"].ListActiveJobs(ctx, &jobv1.ListActiveJobsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("chat = %v", err)
	}
}

// TC-CHAT-403: GetJobSummaries names a batch of jobs with their
// organization for Chat; deleted and unknown jobs are omitted; only Chat
// may call (ADR-0023).
func TestTC_CHAT_403_GetJobSummariesRPC(t *testing.T) {
	s := newJobStack(t)
	c := dialJobs(t, s.jobs)
	ctx := t.Context()
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer}
	org, err := s.org.Create(ctx, owner, organization.CreateInput{Type: domain.TypeCompany, Name: "Chat Co"})
	if err != nil {
		t.Fatal(err)
	}
	a := jobs.Actor{UserID: owner.UserID, Role: domain.RoleEmployer}
	kept, err := s.jobs.Create(ctx, a, draft("Frontend Intern"))
	if err != nil {
		t.Fatal(err)
	}
	gone, err := s.jobs.Create(ctx, a, draft("Removed Role"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.jobs.Delete(ctx, a, gone.Job.ID); err != nil {
		t.Fatal(err)
	}
	skill := uuid.Must(uuid.NewV7())
	if _, err := s.pool.Exec(ctx, `UPDATE jobs SET required_skills = jsonb_build_array($2::text) WHERE id = $1`, kept.Job.ID, skill.String()); err != nil {
		t.Fatal(err)
	}
	req := &jobv1.GetJobSummariesRequest{}
	req.SetJobIds([]string{kept.Job.ID.String(), gone.Job.ID.String(), uuid.NewString()})
	res, err := c["chat"].GetJobSummaries(ctx, req)
	if err != nil || len(res.GetJobs()) != 1 {
		t.Fatalf("summaries = %v %v", res, err)
	}
	j := res.GetJobs()[0]
	if j.GetJobId() != kept.Job.ID.String() || j.GetOrganizationId() != org.Org.ID.String() || j.GetTitle() != "Frontend Intern" || j.GetStatus() != "draft" || j.GetSlug() == "" {
		t.Fatalf("summary = %v", j)
	}
	// AI's skill gap against a job reads the skills and visibility (S13).
	if !slices.Equal(j.GetRequiredSkillIds(), []string{skill.String()}) || len(j.GetNiceToHaveSkillIds()) != 0 ||
		j.GetVisibility() != "public" || j.GetAudienceOrganizationId() != "" || j.GetListed() {
		t.Fatalf("summary skills = %v (a draft is not listed)", j)
	}
	// AI reads summaries for recommendation liveness (S13, ADR-0025 §9).
	if res, err := c["ai"].GetJobSummaries(ctx, req); err != nil || len(res.GetJobs()) != 1 {
		t.Fatalf("ai caller = %v %v", res, err)
	}
	if _, err := c["payment"].GetJobSummaries(ctx, req); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("payment caller = %v", err)
	}
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.NewString()
	}
	req.SetJobIds(many)
	if _, err := c["chat"].GetJobSummaries(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("101 ids = %v", err)
	}
}

// TC-JOB-304, FR-601 (S13, ADR-0025): campus-only jobs are listed only for
// the campus organizations the request names, with their visibility and
// audience.
func TestTC_JOB_304_ListActiveJobsCampusOnly(t *testing.T) {
	s := newJobStack(t)
	c := dialJobs(t, s.jobs)
	ctx := t.Context()
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer}
	org, err := s.org.Create(ctx, owner, organization.CreateInput{Type: domain.TypeCompany, Name: "Tech Startup"})
	if err != nil {
		t.Fatal(err)
	}
	s.ents.SetPlan(org.Org.ID, jobstest.Plan{Name: "Pro", Posts: 10})
	a := jobs.Actor{UserID: owner.UserID, Role: domain.RoleEmployer}
	var ids []uuid.UUID
	for _, title := range []string{"Public Intern", "Campus Intern"} {
		v, err := s.jobs.Create(ctx, a, draft(title))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.jobs.Publish(ctx, a, v.Job.ID); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, v.Job.ID)
	}
	uni, err := s.org.Create(ctx, organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleCampus},
		organization.CreateInput{Type: domain.TypeCampus, Name: "Universitas Contoh"})
	if err != nil {
		t.Fatal(err)
	}
	campus := uni.Org.ID
	if _, err := s.pool.Exec(ctx, `UPDATE jobs SET visibility = 'campus_only', audience_organization_id = $2 WHERE id = $1`, ids[1], campus); err != nil {
		t.Fatal(err)
	}
	list := func(campuses ...string) []*jobv1.ActiveJob {
		t.Helper()
		req := &jobv1.ListActiveJobsRequest{}
		req.SetCampusOrganizationIds(campuses)
		res, err := c["ai"].ListActiveJobs(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		return res.GetJobs()
	}
	if got := list(); len(got) != 1 || got[0].GetJobId() != ids[0].String() || got[0].GetVisibility() != "public" || got[0].GetAudienceOrganizationId() != "" {
		t.Fatalf("public only = %v", got)
	}
	if got := list(uuid.NewString()); len(got) != 1 {
		t.Fatalf("another campus = %v", got)
	}
	got := list(campus.String())
	if len(got) != 2 {
		t.Fatalf("with campus = %v", got)
	}
	for _, j := range got {
		if j.GetJobId() == ids[1].String() && (j.GetVisibility() != "campus_only" || j.GetAudienceOrganizationId() != campus.String()) {
			t.Fatalf("campus job = %v", j)
		}
	}
	req := &jobv1.ListActiveJobsRequest{}
	req.SetCampusOrganizationIds([]string{"not-a-uuid"})
	if _, err := c["ai"].ListActiveJobs(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad campus id = %v", err)
	}
	many := make([]string, 51)
	for i := range many {
		many[i] = uuid.NewString()
	}
	req.SetCampusOrganizationIds(many)
	if _, err := c["ai"].ListActiveJobs(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("51 campuses = %v", err)
	}
}
