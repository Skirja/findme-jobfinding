//go:build integration

package grpctransport_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/grpc"
)

// TC-UX-603 (H-12, FR-711, FR-712): the moderation rows and the decision
// answer carry the job content (description, requirements) and the
// organization slug, so the moderator reads what is moderated.
func TestTC_UX_603_ModerationPreviewContent(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	withReq := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Backend Intern")
	noReq := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Frontend Intern")
	s.exec(t, `UPDATE jobs SET description = 'Bangun API untuk tim produk.', requirements = 'Go, SQL' WHERE id = $1`, withReq.ID)
	s.exec(t, `UPDATE jobs SET requirements = NULL WHERE id = $1`, noReq.ID)

	res, err := s.mod["admin"].GetAllJobs(ctx, listJobsReq(s.admin, "pending", "", page("", 10)))
	if err != nil || len(res.GetJobs()) != 2 {
		t.Fatalf("list = %v, %v", res, err)
	}
	rows := map[string]*jobv1.AdminJob{}
	for _, j := range res.GetJobs() {
		rows[j.GetJobId()] = j
	}
	got := rows[withReq.ID.String()]
	if got.GetDescription() != "Bangun API untuk tim produk." || got.GetRequirements() != "Go, SQL" || got.GetOrganizationSlug() != org.Org.Slug || org.Org.Slug == "" {
		t.Fatalf("row = %v, want the content and organization slug %q", got, org.Org.Slug)
	}
	if r := rows[noReq.ID.String()]; r.GetDescription() == "" || r.HasRequirements() {
		t.Fatalf("row without requirements = %v", r)
	}

	mod, err := s.mod["admin"].ModerateJob(ctx, moderateReq(s.admin, withReq.ID.String(), jobv1.ModerationAction_MODERATION_ACTION_APPROVE, "", false))
	if err != nil {
		t.Fatal(err)
	}
	if j := mod.GetJob(); j.GetDescription() != "Bangun API untuk tim produk." || j.GetRequirements() != "Go, SQL" || j.GetOrganizationSlug() != org.Org.Slug {
		t.Fatalf("moderated job = %v", j)
	}
}

// TC-UX-603 (Q2): the job content is served to the Admin service for an
// admin actor only; another caller or another role gets PermissionDenied.
func TestTC_UX_603_ModerationContentAdminOnly(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Backend Intern")
	for _, c := range []struct {
		caller string
		actor  *commonv1.ActorContext
	}{
		{"chat", s.admin}, {"payment", s.admin},
		{"admin", actor(org.Org.OwnerUserID, "employer")}, {"admin", actor(uuid.Must(uuid.NewV7()), "campus")}, {"admin", actor(uuid.Must(uuid.NewV7()), "seeker")},
	} {
		res, err := s.mod[c.caller].GetAllJobs(ctx, listJobsReq(c.actor, "", "", nil))
		if code(err) != codes.PermissionDenied || res != nil {
			t.Fatalf("%s as %s = %v, %v; want PermissionDenied", c.caller, c.actor.GetRole(), res, err)
		}
	}
}

// dialSummaries serves JobService and OrganizationService with the real
// allowlist and returns a client pair per caller.
func dialSummaries(t *testing.T, s *jobStack) (map[string]jobv1.JobServiceClient, map[string]jobv1.OrganizationServiceClient) {
	t.Helper()
	tokens := map[string]string{"admin": "admin-token", "chat": "chat-token", "payment": "payment-token"}
	callers := map[string]string{}
	for c, tok := range tokens {
		callers[tok] = c
	}
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: callers, Allowlist: grpctransport.Allowlist, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	jobv1.RegisterJobServiceServer(srv, grpctransport.NewJobServer(s.jobs))
	jobv1.RegisterOrganizationServiceServer(srv, grpctransport.NewOrganizationServer(s.org))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	jobsOut, orgsOut := map[string]jobv1.JobServiceClient{}, map[string]jobv1.OrganizationServiceClient{}
	for caller, tok := range tokens {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		jobsOut[caller], orgsOut[caller] = jobv1.NewJobServiceClient(conn), jobv1.NewOrganizationServiceClient(conn)
	}
	return jobsOut, orgsOut
}

// TC-UX-602 (H-11, TDD §4.2): Admin may call GetJobSummaries and
// GetOrganizationSummaries to label report targets; the organization
// summary carries the slug of its public page; Payment stays refused.
func TestTC_UX_602_AdminReadsTargetSummaries(t *testing.T) {
	s := newAdminStack(t)
	ctx := t.Context()
	org := s.pendingOrg(t, domain.TypeCompany, "Tech Startup")
	job := s.publishedJob(t, org.Org.ID, org.Org.OwnerUserID, "Backend Intern")
	jobsC, orgsC := dialSummaries(t, s.jobStack)

	jreq := &jobv1.GetJobSummariesRequest{}
	jreq.SetJobIds([]string{job.ID.String(), uuid.Must(uuid.NewV7()).String()})
	jres, err := jobsC["admin"].GetJobSummaries(ctx, jreq)
	if err != nil || len(jres.GetJobs()) != 1 {
		t.Fatalf("admin job summaries = %v, %v", jres, err)
	}
	if j := jres.GetJobs()[0]; j.GetTitle() != "Backend Intern" || j.GetSlug() != job.Slug || !j.GetListed() {
		t.Fatalf("summary = %v", j)
	}
	oreq := &jobv1.GetOrganizationSummariesRequest{}
	oreq.SetOrganizationIds([]string{org.Org.ID.String()})
	ores, err := orgsC["admin"].GetOrganizationSummaries(ctx, oreq)
	if err != nil || len(ores.GetOrganizations()) != 1 {
		t.Fatalf("admin organization summaries = %v, %v", ores, err)
	}
	if o := ores.GetOrganizations()[0]; o.GetName() != "Tech Startup" || o.GetSlug() != org.Org.Slug || o.GetSlug() == "" {
		t.Fatalf("summary = %v, want slug %q", o, org.Org.Slug)
	}
	// Chat keeps the slug too, and Payment is still refused.
	if ores, err := orgsC["chat"].GetOrganizationSummaries(ctx, oreq); err != nil || ores.GetOrganizations()[0].GetSlug() != org.Org.Slug {
		t.Fatalf("chat = %v, %v", ores, err)
	}
	if _, err := jobsC["payment"].GetJobSummaries(ctx, jreq); code(err) != codes.PermissionDenied {
		t.Fatalf("payment job summaries = %v, want PermissionDenied", err)
	}
	if _, err := orgsC["payment"].GetOrganizationSummaries(ctx, oreq); code(err) != codes.PermissionDenied {
		t.Fatalf("payment organization summaries = %v, want PermissionDenied", err)
	}
}
