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

	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing/billingtest"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/config"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/payment/internal/transport/grpc"
	"github.com/Skirja/findme-jobfinding/services/payment/migrations"
)

// TC-PAY-522, TC-PAY-514, TC-PAY-517 over the real grpcx chain: only Job
// may call EntitlementService, and the use-case errors map to the documented
// statuses.
func TestTC_PAY_522_EntitlementRPCs(t *testing.T) {
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	ctx := context.Background()
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	orgs := billingtest.NewOrgs()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	svc := billing.New(billing.DefaultConfig(), billing.Deps{
		Store: postgres.NewStore(pool), Provider: &billingtest.Provider{}, Organizations: orgs, Clock: time.Now, Logger: logger,
	})
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"job-token": "job", "admin-token": "admin"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       logger,
	})
	paymentv1.RegisterEntitlementServiceServer(srv, grpctransport.NewEntitlementServer(svc))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	client := func(tok string) paymentv1.EntitlementServiceClient {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return paymentv1.NewEntitlementServiceClient(conn)
	}
	job, admin := client("job-token"), client("admin-token")

	campus := orgs.Org(domain.OrgCampus, uuid.Must(uuid.NewV7()))
	jobID := uuid.NewString()
	rreq := &paymentv1.ReserveJobPublishEntitlementRequest{}
	rreq.SetOrganizationId(campus.String())
	rreq.SetJobId(jobID)
	rreq.SetRequestKey("reserve-1")
	res, err := job.ReserveJobPublishEntitlement(ctx, rreq)
	if err != nil || res.GetReservation().GetGeneration() != 1 ||
		res.GetReservation().GetSource() != paymentv1.EntitlementSource_ENTITLEMENT_SOURCE_SUBSCRIPTION ||
		res.GetReservation().GetStatus() != paymentv1.ReservationStatus_RESERVATION_STATUS_RESERVED {
		t.Fatalf("reserve = %v %v", res, err)
	}
	creq := &paymentv1.CommitJobPublishEntitlementRequest{}
	creq.SetOrganizationId(campus.String())
	creq.SetJobId(jobID)
	creq.SetGeneration(2)
	creq.SetRequestKey("commit-stale")
	if _, err := job.CommitJobPublishEntitlement(ctx, creq); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("stale commit = %v", err)
	}
	creq.SetGeneration(1)
	creq.SetRequestKey("commit-1")
	if c, err := job.CommitJobPublishEntitlement(ctx, creq); err != nil || c.GetReservation().GetStatus() != paymentv1.ReservationStatus_RESERVATION_STATUS_COMMITTED {
		t.Fatalf("commit = %v %v", c, err)
	}
	lreq := &paymentv1.ReleaseJobPublishEntitlementRequest{}
	lreq.SetOrganizationId(campus.String())
	lreq.SetJobId(jobID)
	lreq.SetGeneration(1)
	lreq.SetRequestKey("release-1")
	if _, err := job.ReleaseJobPublishEntitlement(ctx, lreq); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("release after commit = %v", err)
	}

	ereq := &paymentv1.GetOrganizationEntitlementsRequest{}
	ereq.SetOrganizationId(campus.String())
	ent, err := job.GetOrganizationEntitlements(ctx, ereq)
	if err != nil || ent.GetPlanSlug() != domain.CampusPlanSlug || !ent.GetUnlimitedPosts() || ent.GetFeatured() || ent.HasValidUntil() {
		t.Fatalf("campus entitlements = %v %v", ent, err)
	}
	company := orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	ereq.SetOrganizationId(company.String())
	ent, err = job.GetOrganizationEntitlements(ctx, ereq)
	if err != nil || ent.GetPlanId() != "" || ent.GetFeatured() || ent.GetTalentPool() || ent.GetAnalytics() {
		t.Fatalf("company without plan = %v %v", ent, err)
	}
	rreq.SetOrganizationId(company.String())
	rreq.SetRequestKey("reserve-company")
	if _, err := job.ReserveJobPublishEntitlement(ctx, rreq); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("no entitlement = %v", err)
	}
	rreq.SetRequestKey("reserve-1")
	if _, err := job.ReserveJobPublishEntitlement(ctx, rreq); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("key reused = %v", err)
	}
	rreq.SetOrganizationId("nope")
	if _, err := job.ReserveJobPublishEntitlement(ctx, rreq); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id = %v", err)
	}
	// Allowlist (TDD §4.2): admin RPCs come in S18; Admin may not reserve.
	if _, err := admin.GetOrganizationEntitlements(ctx, ereq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("admin = %v", err)
	}
}
