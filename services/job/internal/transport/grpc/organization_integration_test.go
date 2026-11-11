//go:build integration

package grpctransport_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization/organizationtest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/config"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/grpc"
	"github.com/Skirja/findme-jobfinding/services/job/migrations"
)

func newService(t *testing.T) *organization.Service {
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
	return organization.New(organization.DefaultConfig(), organization.Deps{
		Store: postgres.NewStore(pool), Objects: organizationtest.NewObjects(), Tickets: organizationtest.NewTickets(),
		Mailer: &organizationtest.Mailer{}, Clock: time.Now, Background: func(f func()) { f() },
	})
}

// dial serves OrganizationService through the real grpcx chain and returns
// a client for each caller.
func dial(t *testing.T, svc *organization.Service) map[string]jobv1.OrganizationServiceClient {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"chat-token": "chat", "payment-token": "payment", "ai-token": "ai", "admin-token": "admin"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       logger,
	})
	jobv1.RegisterOrganizationServiceServer(srv, grpctransport.NewOrganizationServer(svc))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	out := map[string]jobv1.OrganizationServiceClient{}
	for caller, tok := range map[string]string{"chat": "chat-token", "payment": "payment-token", "ai": "ai-token", "admin": "admin-token"} {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		out[caller] = jobv1.NewOrganizationServiceClient(conn)
	}
	return out
}

// TC-ORG-221: Chat reads organization summaries and Payment reads billing
// info; every other caller or RPC is refused.
func TestTC_ORG_221_OrganizationRPCs(t *testing.T) {
	svc := newService(t)
	c := dial(t, svc)
	ctx := t.Context()
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleCampus}
	v, err := svc.Create(ctx, owner, organization.CreateInput{Type: domain.TypeCampus, Name: "Universitas Indonesia"})
	if err != nil {
		t.Fatal(err)
	}

	sreq := &jobv1.GetOrganizationSummariesRequest{}
	sreq.SetOrganizationIds([]string{v.Org.ID.String(), uuid.NewString()})
	sres, err := c["chat"].GetOrganizationSummaries(ctx, sreq)
	if err != nil || len(sres.GetOrganizations()) != 1 {
		t.Fatalf("summaries = %v %v", sres, err)
	}
	got := sres.GetOrganizations()[0]
	if got.GetName() != "Universitas Indonesia" || got.GetType() != "campus" || got.GetVerified() || got.GetLogoObjectKey() != "" {
		t.Fatalf("summary = %v", got)
	}
	bad := &jobv1.GetOrganizationSummariesRequest{}
	bad.SetOrganizationIds([]string{"not-a-uuid"})
	if _, err := c["chat"].GetOrganizationSummaries(ctx, bad); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id = %v", err)
	}
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.NewString()
	}
	bad.SetOrganizationIds(many)
	if _, err := c["chat"].GetOrganizationSummaries(ctx, bad); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("101 ids = %v", err)
	}

	breq := &jobv1.GetOrganizationBillingInfoRequest{}
	breq.SetOrganizationId(v.Org.ID.String())
	bres, err := c["payment"].GetOrganizationBillingInfo(ctx, breq)
	if err != nil || bres.GetBillingContactUserId() != owner.UserID.String() || bres.GetType() != "campus" ||
		bres.GetOrganizationName() != "Universitas Indonesia" || bres.GetVerificationStatus() != "unverified" {
		t.Fatalf("billing = %v %v", bres, err)
	}
	breq.SetOrganizationId(uuid.NewString())
	if _, err := c["payment"].GetOrganizationBillingInfo(ctx, breq); status.Code(err) != codes.NotFound {
		t.Fatalf("unknown = %v", err)
	}

	// Allowlist (TDD §4.2).
	breq.SetOrganizationId(v.Org.ID.String())
	if _, err := c["chat"].GetOrganizationBillingInfo(ctx, breq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("chat billing = %v", err)
	}
	// AI reads organization display data for recommendations (S13,
	// ADR-0025 §9); Payment is not allowed.
	if res, err := c["ai"].GetOrganizationSummaries(ctx, sreq); err != nil || len(res.GetOrganizations()) == 0 {
		t.Fatalf("ai summaries = %v %v", res, err)
	}
	if _, err := c["payment"].GetOrganizationSummaries(ctx, sreq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("payment summaries = %v", err)
	}
	// Admin RPCs are defined but implemented in S17.
	if _, err := c["admin"].ListOrganizationsForAdmin(ctx, &jobv1.ListOrganizationsForAdminRequest{}); status.Code(err) == codes.OK {
		t.Fatal("ListOrganizationsForAdmin answered before S17")
	}
}

// TC-PAY-508: Payment resolves a billing caller's organization and role
// through GetMemberOrganization (S5). The allowlist is Payment, User (S10)
// and Chat (S11, ADR-0023); other callers are denied.
func TestTC_PAY_508_GetMemberOrganization(t *testing.T) {
	svc := newService(t)
	c := dial(t, svc)
	ctx := t.Context()
	owner := organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer}
	v, err := svc.Create(ctx, owner, organization.CreateInput{Type: domain.TypeCompany, Name: "Tech Startup"})
	if err != nil {
		t.Fatal(err)
	}
	req := &jobv1.GetMemberOrganizationRequest{}
	req.SetUserId(owner.UserID.String())
	res, err := c["payment"].GetMemberOrganization(ctx, req)
	if err != nil || res.GetOrganizationId() != v.Org.ID.String() || res.GetType() != "company" ||
		res.GetMemberRole() != "owner" || !res.GetCanManage() || res.GetOrganizationName() != "Tech Startup" {
		t.Fatalf("member = %v %v", res, err)
	}
	req.SetUserId(uuid.NewString())
	if _, err := c["payment"].GetMemberOrganization(ctx, req); status.Code(err) != codes.NotFound {
		t.Fatalf("no organization = %v", err)
	}
	req.SetUserId("not-a-uuid")
	if _, err := c["payment"].GetMemberOrganization(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id = %v", err)
	}
	req.SetUserId(owner.UserID.String())
	if res, err := c["chat"].GetMemberOrganization(ctx, req); err != nil || res.GetOrganizationId() != v.Org.ID.String() {
		t.Fatalf("chat = %v %v", res, err)
	}
	if _, err := c["ai"].GetMemberOrganization(ctx, req); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("ai = %v", err)
	}
}
