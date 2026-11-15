//go:build integration

package grpctransport_test

import (
	"context"
	"encoding/json"
	"errors"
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
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization/organizationtest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/grpc"
)

// adminStack serves the admin RPCs over a real database; public is a jobs
// service with the public search wired, to check what moderation hides.
type adminStack struct {
	*jobStack
	public *jobs.Service
	orgs   map[string]jobv1.OrganizationServiceClient
	mod    map[string]jobv1.JobModerationServiceClient
	admin  *commonv1.ActorContext
}

func newAdminStack(t *testing.T) *adminStack {
	t.Helper()
	s := &adminStack{jobStack: newJobStack(t)}
	s.public = jobs.New(jobs.DefaultConfig(), jobs.Deps{
		Store: postgres.NewJobStore(s.pool), Search: postgres.NewJobStore(s.pool), Views: jobstest.NewViews(), Logos: jobstest.Logos{},
		Entitlements: s.ents, Skills: jobstest.NewSkills(nil), Clock: time.Now, Background: func(f func()) { f() },
	})
	svc := admin.New(admin.Deps{Store: postgres.NewAdminStore(s.pool), Media: organizationtest.NewObjects(), Clock: time.Now})
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"admin-token": "admin", "chat-token": "chat", "payment-token": "payment"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	jobv1.RegisterOrganizationServiceServer(srv, grpctransport.NewAdminOrganizationServer(s.org, svc))
	jobv1.RegisterJobModerationServiceServer(srv, grpctransport.NewJobModerationServer(svc))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	s.orgs, s.mod = map[string]jobv1.OrganizationServiceClient{}, map[string]jobv1.JobModerationServiceClient{}
	for caller, tok := range map[string]string{"admin": "admin-token", "chat": "chat-token", "payment": "payment-token"} {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		s.orgs[caller] = jobv1.NewOrganizationServiceClient(conn)
		s.mod[caller] = jobv1.NewJobModerationServiceClient(conn)
	}
	s.admin = actor(uuid.Must(uuid.NewV7()), "admin")
	return s
}

func actor(id uuid.UUID, role string) *commonv1.ActorContext {
	a := &commonv1.ActorContext{}
	a.SetUserId(id.String())
	a.SetRole(role)
	return a
}

func page(token string, size int32) *commonv1.PageRequest {
	p := &commonv1.PageRequest{}
	p.SetPageToken(token)
	p.SetPageSize(size)
	return p
}

// pendingOrg creates an organization whose owner asked for verification.
func (s *adminStack) pendingOrg(t *testing.T, typ domain.OrgType, name string) organization.View {
	t.Helper()
	role := domain.RoleEmployer
	if typ == domain.TypeCampus {
		role = domain.RoleCampus
	}
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}
	if _, err := s.org.Create(t.Context(), owner, organization.CreateInput{Type: typ, Name: name}); err != nil {
		t.Fatal(err)
	}
	v, err := s.org.RequestVerification(t.Context(), owner)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (s *adminStack) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := s.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (s *adminStack) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// event returns the only outbox payload of subject for aggregate and
// checks it against its contract.
func (s *adminStack) event(t *testing.T, subject string, aggregate uuid.UUID) map[string]any {
	t.Helper()
	var payload []byte
	if err := s.pool.QueryRow(t.Context(), `SELECT payload FROM outbox_events WHERE subject = $1 AND aggregate_id = $2`,
		subject, aggregate).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	eventschema.RequireValidEvent(t, payload)
	var env struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		t.Fatal(err)
	}
	return env.Data
}

// publishedJob publishes a public internship of the organization owned by
// owner.
func (s *adminStack) publishedJob(t *testing.T, orgID, owner uuid.UUID, title string) domain.Job {
	t.Helper()
	s.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 50})
	a := jobs.Actor{UserID: owner, Role: domain.RoleEmployer}
	v, err := s.jobs.Create(t.Context(), a, draft(title))
	if err != nil {
		t.Fatal(err)
	}
	if v, err = s.jobs.Publish(t.Context(), a, v.Job.ID); err != nil {
		t.Fatal(err)
	}
	return v.Job
}

func code(err error) codes.Code { return status.Code(err) }

func listOrgsReq(a *commonv1.ActorContext, st, typ string, p *commonv1.PageRequest) *jobv1.ListOrganizationsForAdminRequest {
	r := &jobv1.ListOrganizationsForAdminRequest{}
	r.SetActor(a)
	r.SetVerificationStatus(st)
	r.SetType(typ)
	r.SetPage(p)
	return r
}

func reviewReq(a *commonv1.ActorContext, id string, d jobv1.ReviewDecision, note string) *jobv1.ReviewOrganizationRequest {
	r := &jobv1.ReviewOrganizationRequest{}
	r.SetActor(a)
	r.SetOrganizationId(id)
	r.SetDecision(d)
	r.SetNote(note)
	return r
}

func listJobsReq(a *commonv1.ActorContext, mod, org string, p *commonv1.PageRequest) *jobv1.GetAllJobsRequest {
	r := &jobv1.GetAllJobsRequest{}
	r.SetActor(a)
	r.SetModerationStatus(mod)
	r.SetOrganizationId(org)
	r.SetPage(p)
	return r
}

func moderateReq(a *commonv1.ActorContext, id string, act jobv1.ModerationAction, reason string, notify bool) *jobv1.ModerateJobRequest {
	r := &jobv1.ModerateJobRequest{}
	r.SetActor(a)
	r.SetJobId(id)
	r.SetAction(act)
	r.SetReason(reason)
	r.SetNotifyEmployer(notify)
	return r
}

func statsReq(a *commonv1.ActorContext, date string) *jobv1.GetDailyStatsRequest {
	r := &jobv1.GetDailyStatsRequest{}
	r.SetActor(a)
	r.SetDate(date)
	return r
}

// TC-ADMIN-708 (TDD §4.2): only the Admin service may call the admin RPCs,
// and only for an actor with the admin role.
func TestTC_ADMIN_708_AdminRPCAllowlist(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	job := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	call := func(caller string, a *commonv1.ActorContext) []error {
		_, e1 := s.orgs[caller].ListOrganizationsForAdmin(ctx, listOrgsReq(a, "pending", "", nil))
		_, e2 := s.orgs[caller].ReviewOrganization(ctx, reviewReq(a, org.Org.ID.String(), jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, ""))
		_, e3 := s.mod[caller].GetAllJobs(ctx, listJobsReq(a, "", "", nil))
		_, e4 := s.mod[caller].ModerateJob(ctx, moderateReq(a, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_APPROVE, "", false))
		_, e5 := s.mod[caller].GetDailyStats(ctx, statsReq(a, "2026-11-13"))
		return []error{e1, e2, e3, e4, e5}
	}
	for _, caller := range []string{"chat", "payment"} {
		for i, err := range call(caller, s.admin) {
			if code(err) != codes.PermissionDenied {
				t.Fatalf("%s rpc %d = %v, want PermissionDenied", caller, i, err)
			}
		}
	}
	for _, a := range []*commonv1.ActorContext{actor(org.Org.OwnerUserID, "employer"), actor(uuid.Must(uuid.NewV7()), "seeker"), {}} {
		for i, err := range call("admin", a) {
			if code(err) != codes.PermissionDenied {
				t.Fatalf("actor %v rpc %d = %v, want PermissionDenied", a, i, err)
			}
		}
	}
	if s.count(t, `SELECT count(*) FROM organizations WHERE verification_status = 'pending'`) != 1 ||
		s.count(t, `SELECT count(*) FROM jobs WHERE moderation_status = 'pending'`) != 1 {
		t.Fatal("a refused call changed state")
	}
	// Chat keeps its organization reads.
	sreq := &jobv1.GetOrganizationSummariesRequest{}
	sreq.SetOrganizationIds([]string{org.Org.ID.String()})
	if res, err := s.orgs["chat"].GetOrganizationSummaries(ctx, sreq); err != nil || len(res.GetOrganizations()) != 1 {
		t.Fatalf("chat summaries = %v %v", res, err)
	}
}

// TC-ADMIN-708: the verification queue lists pending organizations oldest
// request first, filters by type, pages by offset with a total, leaves out
// deleted organizations and carries the review material with signed URLs.
func TestTC_ADMIN_708_ListPendingOrganizations(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	a := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	b := s.pendingOrg(t, domain.TypeCampus, "Universitas Contoh")
	c := s.pendingOrg(t, domain.TypeCompany, "Gone Company")
	if _, err := s.org.Create(ctx, organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer},
		organization.CreateInput{Type: domain.TypeCompany, Name: "Not Asking"}); err != nil {
		t.Fatal(err)
	}
	s.exec(t, `UPDATE organizations SET updated_at = now() - interval '3 hours', logo_url = 'organizations/a/logo.png',
		photos = '[{"id":"01990000-0000-7000-8000-00000000a001","key":"organizations/a/1.jpg"}]', description = 'Startup demo',
		industry = 'Teknologi', website = 'https://example.com', location_city = 'Jakarta', location_province = 'DKI Jakarta',
		employee_count = 40 WHERE id = $1`, a.Org.ID)
	s.exec(t, `UPDATE organizations SET updated_at = now() - interval '2 hours',
		academic_metadata = '{"accreditation":"Unggul","faculties":["Teknik"],"study_programs":["Informatika"],"student_count":9000}'
		WHERE id = $1`, b.Org.ID)
	s.exec(t, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, c.Org.ID)

	res, err := s.orgs["admin"].ListOrganizationsForAdmin(ctx, listOrgsReq(s.admin, "pending", "", page("", 1)))
	if err != nil || res.GetTotal() != 2 || len(res.GetOrganizations()) != 1 || res.GetPage().GetNextPageToken() != "1" {
		t.Fatalf("first page = %v, %v", res, err)
	}
	got := res.GetOrganizations()[0]
	logo, _ := organizationtest.NewObjects().PresignGet(ctx, organization.UploadLogo, "organizations/a/logo.png")
	photo, _ := organizationtest.NewObjects().PresignGet(ctx, organization.UploadPhoto, "organizations/a/1.jpg")
	if got.GetOrganizationId() != a.Org.ID.String() || got.GetName() != "Tech Startup" || got.GetType() != "company" ||
		got.GetOwnerUserId() != a.Org.OwnerUserID.String() || got.GetVerificationStatus() != "pending" ||
		got.GetDescription() != "Startup demo" || got.GetIndustry() != "Teknologi" || got.GetWebsite() != "https://example.com" ||
		got.GetLocationCity() != "Jakarta" || got.GetLocationProvince() != "DKI Jakarta" || got.GetEmployeeCount() != 40 ||
		got.GetLogoUrl() != logo.URL || len(got.GetPhotoUrls()) != 1 || got.GetPhotoUrls()[0] != photo.URL ||
		got.GetAcademicMetadataJson() != "" || got.GetSlug() == "" || got.GetCreatedAt() == nil || got.GetUpdatedAt() == nil || got.HasVerifiedAt() {
		t.Fatalf("company row = %v", got)
	}
	res, err = s.orgs["admin"].ListOrganizationsForAdmin(ctx, listOrgsReq(s.admin, "pending", "", page("1", 1)))
	if err != nil || len(res.GetOrganizations()) != 1 || res.GetPage().GetNextPageToken() != "" {
		t.Fatalf("last page = %v, %v", res, err)
	}
	campus := res.GetOrganizations()[0]
	var meta domain.AcademicMetadata
	if campus.GetOrganizationId() != b.Org.ID.String() || campus.GetLogoUrl() != "" || len(campus.GetPhotoUrls()) != 0 ||
		json.Unmarshal([]byte(campus.GetAcademicMetadataJson()), &meta) != nil || len(meta.Faculties) != 1 || meta.Faculties[0] != "Teknik" {
		t.Fatalf("campus row = %v", campus)
	}
	res, err = s.orgs["admin"].ListOrganizationsForAdmin(ctx, listOrgsReq(s.admin, "pending", "campus", page("", 20)))
	if err != nil || res.GetTotal() != 1 || res.GetOrganizations()[0].GetOrganizationId() != b.Org.ID.String() {
		t.Fatalf("campus filter = %v, %v", res, err)
	}
	if res, err = s.orgs["admin"].ListOrganizationsForAdmin(ctx, listOrgsReq(s.admin, "", "", page("", 0))); err != nil || res.GetTotal() != 3 {
		t.Fatalf("any status = %v, %v", res, err)
	}
	if res, err = s.orgs["admin"].ListOrganizationsForAdmin(ctx, listOrgsReq(s.admin, "pending", "", page("10", 5))); err != nil ||
		len(res.GetOrganizations()) != 0 || res.GetTotal() != 2 || res.GetPage().GetNextPageToken() != "" {
		t.Fatalf("past the end = %v, %v", res, err)
	}
	for _, r := range []*jobv1.ListOrganizationsForAdminRequest{
		listOrgsReq(s.admin, "waiting", "", nil), listOrgsReq(s.admin, "", "school", nil),
		listOrgsReq(s.admin, "", "", page("abc", 10)), listOrgsReq(s.admin, "", "", page("-5", 10)), listOrgsReq(s.admin, "", "", page("", -1)),
	} {
		if _, err := s.orgs["admin"].ListOrganizationsForAdmin(ctx, r); code(err) != codes.InvalidArgument {
			t.Fatalf("%v = %v, want InvalidArgument", r, err)
		}
	}
}

// TC-ADMIN-709: verifying a pending organization sets verified_at and the
// note and writes findme.organization.verification_updated.v1 in the same
// transaction; a second review is FailedPrecondition.
func TestTC_ADMIN_709_VerifyOrganization(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	id := org.Org.ID.String()
	for _, r := range []*jobv1.ReviewOrganizationRequest{
		reviewReq(s.admin, "not-a-uuid", jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, ""),
		reviewReq(s.admin, id, jobv1.ReviewDecision_REVIEW_DECISION_UNSPECIFIED, ""),
		reviewReq(s.admin, id, jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, strings.Repeat("n", 501)),
	} {
		if _, err := s.orgs["admin"].ReviewOrganization(ctx, r); code(err) != codes.InvalidArgument {
			t.Fatalf("%v = %v, want InvalidArgument", r, err)
		}
	}
	res, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, id, jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, "Dokumen lengkap"))
	if err != nil {
		t.Fatal(err)
	}
	got := res.GetOrganization()
	if got.GetVerificationStatus() != "verified" || got.GetVerificationNote() != "Dokumen lengkap" || !got.HasVerifiedAt() {
		t.Fatalf("verified = %v", got)
	}
	var stored string
	var verifiedAt *time.Time
	if err := s.pool.QueryRow(ctx, `SELECT verification_status, verified_at FROM organizations WHERE id = $1`, org.Org.ID).Scan(&stored, &verifiedAt); err != nil ||
		stored != "verified" || verifiedAt == nil {
		t.Fatalf("stored = %s %v, %v", stored, verifiedAt, err)
	}
	data := s.event(t, admin.SubjectOrganizationVerificationUpdated, org.Org.ID)
	if data["status"] != "verified" || data["owner_user_id"] != org.Org.OwnerUserID.String() || data["type"] != "company" || data["organization_id"] != id {
		t.Fatalf("event = %v", data)
	}
	if _, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, id, jobv1.ReviewDecision_REVIEW_DECISION_REJECT, "x")); code(err) != codes.FailedPrecondition {
		t.Fatalf("review twice = %v", err)
	}
	if _, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, uuid.NewString(), jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, "")); code(err) != codes.NotFound {
		t.Fatalf("unknown = %v", err)
	}
	if n := s.count(t, `SELECT count(*) FROM outbox_events WHERE subject = $1`, admin.SubjectOrganizationVerificationUpdated); n != 1 {
		t.Fatalf("verification events = %d", n)
	}
}

// TC-ADMIN-710: rejecting needs a reason (1-500), stores it as the note
// and publishes it; an unverified or deleted organization cannot be
// reviewed.
func TestTC_ADMIN_710_RejectOrganization(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCampus, "Universitas Contoh")
	id := org.Org.ID.String()
	for _, reason := range []string{"", "   ", strings.Repeat("r", 501)} {
		if _, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, id, jobv1.ReviewDecision_REVIEW_DECISION_REJECT, reason)); code(err) != codes.InvalidArgument {
			t.Fatalf("reason %q = %v", reason, err)
		}
	}
	res, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, id, jobv1.ReviewDecision_REVIEW_DECISION_REJECT, "Data akreditasi tidak cocok"))
	if err != nil || res.GetOrganization().GetVerificationStatus() != "rejected" || res.GetOrganization().GetVerificationNote() != "Data akreditasi tidak cocok" ||
		res.GetOrganization().HasVerifiedAt() {
		t.Fatalf("rejected = %v, %v", res, err)
	}
	data := s.event(t, admin.SubjectOrganizationVerificationUpdated, org.Org.ID)
	if data["status"] != "rejected" || data["reason"] != "Data akreditasi tidak cocok" || data["type"] != "campus" {
		t.Fatalf("event = %v", data)
	}
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer}
	fresh, err := s.org.Create(ctx, owner, organization.CreateInput{Type: domain.TypeCompany, Name: "Belum Mengajukan"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, fresh.Org.ID.String(), jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, "")); code(err) != codes.FailedPrecondition {
		t.Fatalf("unverified = %v", err)
	}
	gone := s.pendingOrg(t, domain.TypeCompany, "Gone Company")
	s.exec(t, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, gone.Org.ID)
	if _, err := s.orgs["admin"].ReviewOrganization(ctx, reviewReq(s.admin, gone.Org.ID.String(), jobv1.ReviewDecision_REVIEW_DECISION_VERIFY, "")); code(err) != codes.NotFound {
		t.Fatalf("deleted = %v", err)
	}
}

// TC-ADMIN-711: the moderation list leaves out drafts and deleted jobs,
// filters by moderation status and organization, is newest first and
// pages by offset with a total and the organization name.
func TestTC_ADMIN_711_ListJobsForModeration(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	other := s.pendingOrg(t, domain.TypeCompany, "Other Company")
	first := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	second := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Backend Intern")
	deleted := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Deleted Intern")
	otherJob := s.publishedJob(t, other.Org.ID, other.Org.OwnerUserID, "Data Intern")
	if _, err := s.jobs.Create(ctx, jobs.Actor{UserID: org.Org.OwnerUserID, Role: domain.RoleEmployer}, draft("Draft Only")); err != nil {
		t.Fatal(err)
	}
	s.exec(t, `UPDATE jobs SET deleted_at = now() WHERE id = $1`, deleted.ID)
	s.exec(t, `UPDATE jobs SET created_at = now() - interval '1 hour' WHERE id = $1`, first.ID)
	// Newest first means by created_at: second was created after first but posted before it.
	s.exec(t, `UPDATE jobs SET posted_at = now() - interval '2 hours' WHERE id = $1`, second.ID)
	s.exec(t, `UPDATE jobs SET moderation_status = 'approved' WHERE id = $1`, otherJob.ID)

	res, err := s.mod["admin"].GetAllJobs(ctx, listJobsReq(s.admin, "", "", page("", 2)))
	if err != nil || res.GetTotal() != 3 || len(res.GetJobs()) != 2 || res.GetPage().GetNextPageToken() != "2" {
		t.Fatalf("all = %v, %v", res, err)
	}
	if res.GetJobs()[0].GetJobId() != otherJob.ID.String() || res.GetJobs()[1].GetJobId() != second.ID.String() {
		t.Fatalf("order = %v", res.GetJobs())
	}
	res, err = s.mod["admin"].GetAllJobs(ctx, listJobsReq(s.admin, "pending", org.Org.ID.String(), page("", 10)))
	if err != nil || res.GetTotal() != 2 || len(res.GetJobs()) != 2 || res.GetPage().GetNextPageToken() != "" {
		t.Fatalf("pending of org = %v, %v", res, err)
	}
	newest, oldest := res.GetJobs()[0], res.GetJobs()[1]
	if newest.GetJobId() != second.ID.String() || oldest.GetJobId() != first.ID.String() {
		t.Fatalf("newest first = %v", res.GetJobs())
	}
	if newest.GetOrganizationName() != "Tech Startup" || newest.GetOrganizationId() != org.Org.ID.String() || newest.GetTitle() != "Backend Intern" ||
		newest.GetStatus() != "active" || newest.GetModerationStatus() != "pending" || newest.GetEmploymentType() != "internship" ||
		newest.GetSlug() == "" || !newest.HasPostedAt() || !newest.HasCreatedAt() || newest.HasModeratedAt() || newest.GetModerationReason() != "" {
		t.Fatalf("row = %v", newest)
	}
	res, err = s.mod["admin"].GetAllJobs(ctx, listJobsReq(s.admin, "approved", "", nil))
	if err != nil || res.GetTotal() != 1 || res.GetJobs()[0].GetOrganizationName() != "Other Company" {
		t.Fatalf("approved = %v, %v", res, err)
	}
	for _, r := range []*jobv1.GetAllJobsRequest{
		listJobsReq(s.admin, "hidden", "", nil), listJobsReq(s.admin, "", "not-a-uuid", nil), listJobsReq(s.admin, "", "", page("x", 10)),
	} {
		if _, err := s.mod["admin"].GetAllJobs(ctx, r); code(err) != codes.InvalidArgument {
			t.Fatalf("%v = %v, want InvalidArgument", r, err)
		}
	}
}

// TC-ADMIN-712: approve applies to a pending or flagged job, records the
// admin and time, and sends nothing.
func TestTC_ADMIN_712_ApproveJob(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	job := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	approve := moderateReq(s.admin, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_APPROVE, "", true)
	res, err := s.mod["admin"].ModerateJob(ctx, approve)
	if err != nil || res.GetJob().GetModerationStatus() != "approved" || res.GetPreviousModerationStatus() != "pending" ||
		!res.GetJob().HasModeratedAt() || res.GetJob().GetOrganizationName() != "Tech Startup" {
		t.Fatalf("approve = %v, %v", res, err)
	}
	var by *uuid.UUID
	if err := s.pool.QueryRow(ctx, `SELECT moderated_by FROM jobs WHERE id = $1`, job.ID).Scan(&by); err != nil || by == nil || by.String() != s.admin.GetUserId() {
		t.Fatalf("moderated_by = %v, %v", by, err)
	}
	if _, err := s.mod["admin"].ModerateJob(ctx, approve); code(err) != codes.FailedPrecondition {
		t.Fatalf("approve twice = %v", err)
	}
	flag, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_FLAG, "Gaji tidak wajar", false))
	if err != nil || flag.GetPreviousModerationStatus() != "approved" {
		t.Fatalf("flag approved = %v, %v", flag, err)
	}
	if res, err = s.mod["admin"].ModerateJob(ctx, approve); err != nil || res.GetJob().GetModerationStatus() != "approved" ||
		res.GetPreviousModerationStatus() != "flagged" || res.GetJob().GetModerationReason() != "" {
		t.Fatalf("approve flagged = %v, %v", res, err)
	}
	if n := s.count(t, `SELECT count(*) FROM outbox_events WHERE subject = $1`, admin.SubjectJobModerated); n != 0 {
		t.Fatalf("moderation events = %d", n)
	}
	for _, r := range []*jobv1.ModerateJobRequest{
		moderateReq(s.admin, "not-a-uuid", jobv1.ModerationAction_MODERATION_ACTION_APPROVE, "", false),
		moderateReq(s.admin, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_UNSPECIFIED, "x", false),
	} {
		if _, err := s.mod["admin"].ModerateJob(ctx, r); code(err) != codes.InvalidArgument {
			t.Fatalf("%v = %v, want InvalidArgument", r, err)
		}
	}
	if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, uuid.NewString(), jobv1.ModerationAction_MODERATION_ACTION_APPROVE, "", false)); code(err) != codes.NotFound {
		t.Fatalf("unknown = %v", err)
	}
}

// TC-ADMIN-713: remove rejects the job (hidden from the public search and
// detail), stores the reason and, with notify_employer, writes
// findme.job.moderated.v1 for the organization owner; a rejected job cannot
// be moderated again.
func TestTC_ADMIN_713_RemoveJobNotifiesEmployer(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	job := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	if p, err := s.public.Search(ctx, nil, jobs.SearchQuery{}); err != nil || p.Total != 1 {
		t.Fatalf("search before = %v, %v", p, err)
	}
	for _, reason := range []string{"", strings.Repeat("x", 501)} {
		if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_REMOVE, reason, true)); code(err) != codes.InvalidArgument {
			t.Fatalf("reason %q = %v", reason, err)
		}
	}
	res, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_REMOVE, "Lowongan palsu", true))
	if err != nil || res.GetJob().GetModerationStatus() != "rejected" || res.GetPreviousModerationStatus() != "pending" ||
		res.GetJob().GetModerationReason() != "Lowongan palsu" {
		t.Fatalf("remove = %v, %v", res, err)
	}
	data := s.event(t, admin.SubjectJobModerated, job.ID)
	if data["owner_user_id"] != org.Org.OwnerUserID.String() || data["organization_id"] != org.Org.ID.String() || data["job_id"] != job.ID.String() ||
		data["job_title"] != "Frontend Intern" || data["moderation_status"] != "rejected" || data["reason"] != "Lowongan palsu" {
		t.Fatalf("event = %v", data)
	}
	if p, err := s.public.Search(ctx, nil, jobs.SearchQuery{}); err != nil || p.Total != 0 {
		t.Fatalf("search after = %v, %v", p, err)
	}
	if _, err := s.public.PublicJob(ctx, job.Slug, "", nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("detail after = %v", err)
	}
	for _, act := range []jobv1.ModerationAction{
		jobv1.ModerationAction_MODERATION_ACTION_REMOVE, jobv1.ModerationAction_MODERATION_ACTION_FLAG, jobv1.ModerationAction_MODERATION_ACTION_APPROVE,
	} {
		if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, job.ID.String(), act, "lagi", true)); code(err) != codes.FailedPrecondition {
			t.Fatalf("%v on rejected = %v", act, err)
		}
	}
	if n := s.count(t, `SELECT count(*) FROM outbox_events WHERE subject = $1`, admin.SubjectJobModerated); n != 1 {
		t.Fatalf("moderation events = %d", n)
	}
	// The removed job is still in the admin list, with its reason.
	list, err := s.mod["admin"].GetAllJobs(ctx, listJobsReq(s.admin, "rejected", "", nil))
	if err != nil || list.GetTotal() != 1 || list.GetJobs()[0].GetModerationReason() != "Lowongan palsu" || !list.GetJobs()[0].HasModeratedAt() {
		t.Fatalf("rejected list = %v, %v", list, err)
	}
}

// TC-ADMIN-713: a flagged job stays listed; flag without notify_employer
// publishes nothing, with it publishes moderation_status flagged; drafts and
// deleted jobs cannot be moderated.
func TestTC_ADMIN_713_FlagJobStaysListed(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	job := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, job.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_FLAG, "Cek gaji", false)); err != nil {
		t.Fatal(err)
	}
	if n := s.count(t, `SELECT count(*) FROM outbox_events WHERE subject = $1`, admin.SubjectJobModerated); n != 0 {
		t.Fatalf("flag without notify wrote %d events", n)
	}
	if p, err := s.public.Search(ctx, nil, jobs.SearchQuery{}); err != nil || p.Total != 1 {
		t.Fatalf("flagged search = %v, %v", p, err)
	}
	if _, err := s.public.PublicJob(ctx, job.Slug, "", nil); err != nil {
		t.Fatalf("flagged detail = %v", err)
	}
	other := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Backend Intern")
	if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, other.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_FLAG, "Deskripsi kurang jelas", true)); err != nil {
		t.Fatal(err)
	}
	if data := s.event(t, admin.SubjectJobModerated, other.ID); data["moderation_status"] != "flagged" {
		t.Fatalf("flag event = %v", data)
	}
	// Flagging a flagged job again is a conflict and sends no second notice
	// (ADR-0029 §5); it can still be removed.
	if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, other.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_FLAG, "Lagi", true)); code(err) != codes.FailedPrecondition {
		t.Fatalf("flag a flagged job = %v, want FailedPrecondition", err)
	}
	if n := s.count(t, `SELECT count(*) FROM outbox_events WHERE subject = $1`, admin.SubjectJobModerated); n != 1 {
		t.Fatalf("moderation events after a second flag = %d, want 1", n)
	}
	if res, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, other.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_REMOVE, "Palsu", false)); err != nil ||
		res.GetJob().GetModerationStatus() != "rejected" || res.GetPreviousModerationStatus() != "flagged" {
		t.Fatalf("remove a flagged job = %v, %v", res, err)
	}
	d, err := s.jobs.Create(ctx, jobs.Actor{UserID: org.Org.OwnerUserID, Role: domain.RoleEmployer}, draft("Draft Only"))
	if err != nil {
		t.Fatal(err)
	}
	gone := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Gone Intern")
	s.exec(t, `UPDATE jobs SET deleted_at = now() WHERE id = $1`, gone.ID)
	for _, id := range []uuid.UUID{d.Job.ID, gone.ID} {
		if _, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, id.String(), jobv1.ModerationAction_MODERATION_ACTION_FLAG, "x", false)); code(err) != codes.NotFound {
			t.Fatalf("job %s = %v, want NotFound", id, err)
		}
	}
}

// TC-ADMIN-701: GetDailyStats returns the live totals and the counters of
// the requested UTC day.
func TestTC_ADMIN_701_GetDailyStats(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	s.pendingOrg(t, domain.TypeCampus, "Universitas Contoh")
	verified := s.pendingOrg(t, domain.TypeCompany, "Verified Co")
	s.exec(t, `UPDATE organizations SET verification_status = 'verified', verified_at = now() WHERE id = $1`, verified.Org.ID)
	gone := s.pendingOrg(t, domain.TypeCompany, "Gone Co")
	s.exec(t, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, gone.Org.ID)
	a := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	b := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Backend Intern")
	c := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Data Intern")
	if _, err := s.jobs.Create(ctx, jobs.Actor{UserID: org.Org.OwnerUserID, Role: domain.RoleEmployer}, draft("Draft Only")); err != nil {
		t.Fatal(err)
	}
	s.exec(t, `UPDATE jobs SET moderation_status = 'rejected' WHERE id = $1`, b.ID)
	s.exec(t, `UPDATE jobs SET status = 'closed', closed_at = now() WHERE id = $1`, c.ID)
	yesterday := time.Now().UTC().AddDate(0, 0, -1)
	s.exec(t, `UPDATE jobs SET posted_at = $2, created_at = $2 WHERE id = $1`, c.ID, yesterday)
	for i, job := range []uuid.UUID{a.ID, a.ID, c.ID} {
		at := time.Now().UTC()
		if i == 2 {
			at = yesterday
		}
		s.exec(t, `INSERT INTO applications (job_id, user_id, resume_id, resume_object_key, resume_file_name, resume_content_type,
			resume_checksum_sha256, resume_url, applied_at, status_updated_at)
			VALUES ($1, $2, $3, 'snap/cv.pdf', 'cv.pdf', 'application/pdf', repeat('a', 64), 'snap/cv.pdf', $4, $4)`,
			job, uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), at)
	}
	today := time.Now().UTC().Format(time.DateOnly)
	res, err := s.mod["admin"].GetDailyStats(ctx, statsReq(s.admin, today))
	if err != nil {
		t.Fatal(err)
	}
	if res.GetTotalJobs() != 3 || res.GetActiveJobs() != 1 || res.GetTotalApplications() != 3 || res.GetTotalOrganizations() != 3 ||
		res.GetPendingVerifications() != 2 || res.GetJobsPosted() != 2 || res.GetApplicationsSubmitted() != 2 || res.GetOrganizationsCreated() != 4 {
		t.Fatalf("today = %v", res)
	}
	res, err = s.mod["admin"].GetDailyStats(ctx, statsReq(s.admin, yesterday.Format(time.DateOnly)))
	if err != nil || res.GetJobsPosted() != 1 || res.GetApplicationsSubmitted() != 1 || res.GetOrganizationsCreated() != 0 || res.GetTotalJobs() != 3 {
		t.Fatalf("yesterday = %v, %v", res, err)
	}
	// TC-ADMIN-722: the Admin aggregator's scheduled run sends the nil UUID
	// with the admin role (ADR-0030 §4).
	res, err = s.mod["admin"].GetDailyStats(ctx, statsReq(actor(uuid.Nil, "admin"), today))
	if err != nil || res.GetTotalJobs() != 3 || res.GetJobsPosted() != 2 {
		t.Fatalf("scheduled run = %v, %v", res, err)
	}
	for _, d := range []string{"", "13-11-2026", "2026-02-30"} {
		if _, err := s.mod["admin"].GetDailyStats(ctx, statsReq(s.admin, d)); code(err) != codes.InvalidArgument {
			t.Fatalf("date %q = %v", d, err)
		}
	}
}
