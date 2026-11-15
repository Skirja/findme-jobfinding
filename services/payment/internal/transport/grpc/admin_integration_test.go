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
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing/billingtest"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/config"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/payment/internal/transport/grpc"
	"github.com/Skirja/findme-jobfinding/services/payment/migrations"
)

// adminEnv is a migrated payment schema behind the real grpcx chain with
// both Payment gRPC services registered.
type adminEnv struct {
	pool    *pgxpool.Pool
	orgs    *billingtest.Orgs
	billing *billing.Service
	admin   paymentv1.PaymentAdminServiceClient
	job     paymentv1.PaymentAdminServiceClient
	adminID string
}

func startAdmin(t *testing.T) *adminEnv {
	t.Helper()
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
	bsvc := billing.New(billing.DefaultConfig(), billing.Deps{
		Store: postgres.NewStore(pool), Provider: &billingtest.Provider{}, Organizations: orgs, Clock: time.Now, Logger: logger,
	})
	asvc := admin.New(admin.Deps{Store: postgres.NewAdminStore(pool), Organizations: orgs, Clock: time.Now, Logger: logger})
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"job-token": "job", "admin-token": "admin"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       logger,
	})
	paymentv1.RegisterEntitlementServiceServer(srv, grpctransport.NewEntitlementServer(bsvc))
	paymentv1.RegisterPaymentAdminServiceServer(srv, grpctransport.NewAdminServer(asvc))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	client := func(tok string) *grpc.ClientConn {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	return &adminEnv{
		pool: pool, orgs: orgs, billing: bsvc,
		admin:   paymentv1.NewPaymentAdminServiceClient(client("admin-token")),
		job:     paymentv1.NewPaymentAdminServiceClient(client("job-token")),
		adminID: uuid.NewString(),
	}
}

func (e *adminEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (e *adminEnv) id(t *testing.T, sql string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := e.pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func (e *adminEnv) plan(t *testing.T, name, slug string, price int64) uuid.UUID {
	t.Helper()
	return e.id(t, `INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, features)
		VALUES ($1, $2, $3, 30, 5, '["one"]'::jsonb) RETURNING id`, name, slug, price)
}

// sub inserts a subscription of org created at created.
func (e *adminEnv) sub(t *testing.T, org, plan uuid.UUID, st string, created time.Time) uuid.UUID {
	t.Helper()
	return e.id(t, `INSERT INTO subscriptions (organization_id, plan_id, status, start_date, end_date, posts_used, posts_limit, activated_at, created_at)
		VALUES ($1, $2, $3, $4::timestamptz::date, $4::timestamptz::date + 30, 1, 5, $4, $4) RETURNING id`, org, plan, st, created)
}

func page(token string, size int32) *commonv1.PageRequest {
	p := &commonv1.PageRequest{}
	p.SetPageToken(token)
	p.SetPageSize(size)
	return p
}

// reason returns the ErrorInfo reason of a gRPC error, or "".
func reason(err error) string {
	st, _ := status.FromError(err)
	for _, d := range st.Details() {
		if info, ok := d.(*errdetails.ErrorInfo); ok {
			return info.GetReason()
		}
	}
	return ""
}

// TDD §4.2: PaymentAdminService answers Admin only, and Admin still may
// not call EntitlementService.
func TestTC_ADMIN_717_AdminRPCAllowlist(t *testing.T) {
	e := startAdmin(t)
	ctx := t.Context()
	calls := []func(c paymentv1.PaymentAdminServiceClient) error{
		func(c paymentv1.PaymentAdminServiceClient) error {
			r := &paymentv1.GetAllSubscriptionsRequest{}
			r.SetAdminUserId(e.adminID)
			_, err := c.GetAllSubscriptions(ctx, r)
			return err
		},
		func(c paymentv1.PaymentAdminServiceClient) error {
			r := &paymentv1.GetAllTransactionsRequest{}
			r.SetAdminUserId(e.adminID)
			_, err := c.GetAllTransactions(ctx, r)
			return err
		},
		func(c paymentv1.PaymentAdminServiceClient) error {
			r := &paymentv1.GetAllPlansRequest{}
			r.SetAdminUserId(e.adminID)
			_, err := c.GetAllPlans(ctx, r)
			return err
		},
		func(c paymentv1.PaymentAdminServiceClient) error {
			r := &paymentv1.GetDailyStatsRequest{}
			r.SetAdminUserId(e.adminID)
			r.SetDate("2026-11-10")
			_, err := c.GetDailyStats(ctx, r)
			return err
		},
	}
	for i, call := range calls {
		if err := call(e.admin); err != nil {
			t.Errorf("admin call %d = %v", i, err)
		}
		if err := call(e.job); status.Code(err) != codes.PermissionDenied {
			t.Errorf("job call %d = %v, want PermissionDenied", i, err)
		}
	}
	for _, m := range []string{
		paymentv1.PaymentAdminService_GetAllSubscriptions_FullMethodName,
		paymentv1.PaymentAdminService_GetAllTransactions_FullMethodName,
		paymentv1.PaymentAdminService_GetAllPlans_FullMethodName,
		paymentv1.PaymentAdminService_CreatePlan_FullMethodName,
		paymentv1.PaymentAdminService_UpdatePlan_FullMethodName,
		paymentv1.PaymentAdminService_DeletePlan_FullMethodName,
		paymentv1.PaymentAdminService_GetDailyStats_FullMethodName,
	} {
		if got := grpctransport.Allowlist[m]; !slices.Equal(got, []string{"admin"}) {
			t.Errorf("allowlist %s = %v", m, got)
		}
	}
	jr := &paymentv1.CreatePlanRequest{}
	jr.SetAdminUserId(e.adminID)
	jr.SetName("X")
	jr.SetSlug("x")
	jr.SetDurationDays(1)
	jr.SetPostLimit(1)
	if _, err := e.job.CreatePlan(ctx, jr); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("job create = %v", err)
	}
	r := &paymentv1.GetAllPlansRequest{}
	r.SetAdminUserId("not-a-uuid")
	if _, err := e.admin.GetAllPlans(ctx, r); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad admin id = %v", err)
	}
}

// FR-717: every organization's subscriptions, newest first, filtered and
// paged, with the organization name from Job.
func TestTC_ADMIN_717_GetAllSubscriptions(t *testing.T) {
	e := startAdmin(t)
	ctx := t.Context()
	pro := e.plan(t, "Pro", "pro", 999000)
	basic := e.plan(t, "Basic", "basic", 99000)
	a := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	b := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	unknown := uuid.Must(uuid.NewV7())
	t0 := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	s1 := e.sub(t, a, pro, "expired", t0)
	s2 := e.sub(t, a, basic, "active", t0.Add(24*time.Hour))
	s3 := e.sub(t, b, pro, "active", t0.Add(48*time.Hour))
	s4 := e.sub(t, unknown, pro, "cancelled", t0.Add(72*time.Hour))
	e.exec(t, `UPDATE subscriptions SET cancelled_at = $2 WHERE id = $1`, s4, t0.Add(73*time.Hour))

	req := &paymentv1.GetAllSubscriptionsRequest{}
	req.SetAdminUserId(e.adminID)
	req.SetPage(page("", 3))
	res, err := e.admin.GetAllSubscriptions(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(r *paymentv1.GetAllSubscriptionsResponse) []string {
		var out []string
		for _, s := range r.GetSubscriptions() {
			out = append(out, s.GetSubscriptionId())
		}
		return out
	}
	if res.GetTotal() != 4 || !slices.Equal(ids(res), []string{s4.String(), s3.String(), s2.String()}) || res.GetPage().GetNextPageToken() != "3" {
		t.Fatalf("first page = %v total %d next %q", ids(res), res.GetTotal(), res.GetPage().GetNextPageToken())
	}
	first := res.GetSubscriptions()[0]
	if first.GetOrganizationId() != unknown.String() || first.GetOrganizationName() != "" || first.GetPlanSlug() != "pro" ||
		first.GetPlanName() != "Pro" || first.GetStatus() != "cancelled" || !first.HasCancelledAt() || first.GetPostsUsed() != 1 ||
		first.GetPostsLimit() != 5 || first.GetStartDate() != "2026-10-04" || first.GetEndDate() != "2026-11-03" ||
		!first.GetCreatedAt().AsTime().Equal(t0.Add(72*time.Hour)) || !first.HasActivatedAt() {
		t.Fatalf("row = %v", first)
	}
	if n := res.GetSubscriptions()[1].GetOrganizationName(); n == "" {
		t.Fatal("organization name missing")
	}
	req.SetPage(page("3", 3))
	res, err = e.admin.GetAllSubscriptions(ctx, req)
	if err != nil || !slices.Equal(ids(res), []string{s1.String()}) || res.GetPage().GetNextPageToken() != "" {
		t.Fatalf("last page = %v %v", ids(res), err)
	}

	req.SetPage(nil)
	req.SetStatus("active")
	res, err = e.admin.GetAllSubscriptions(ctx, req)
	if err != nil || res.GetTotal() != 2 || !slices.Equal(ids(res), []string{s3.String(), s2.String()}) {
		t.Fatalf("status filter = %v %v", ids(res), err)
	}
	req.SetPlanId(pro.String())
	res, err = e.admin.GetAllSubscriptions(ctx, req)
	if err != nil || !slices.Equal(ids(res), []string{s3.String()}) {
		t.Fatalf("plan filter = %v %v", ids(res), err)
	}
	req.SetStatus("")
	req.SetPlanId("")
	req.SetOrganizationId(a.String())
	res, err = e.admin.GetAllSubscriptions(ctx, req)
	if err != nil || res.GetTotal() != 2 || !slices.Equal(ids(res), []string{s2.String(), s1.String()}) {
		t.Fatalf("organization filter = %v %v", ids(res), err)
	}
	if e.orgs.Calls == 0 {
		t.Fatal("Job was never asked for a name")
	}

	for _, bad := range []func(r *paymentv1.GetAllSubscriptionsRequest){
		func(r *paymentv1.GetAllSubscriptionsRequest) { r.SetStatus("trial") },
		func(r *paymentv1.GetAllSubscriptionsRequest) { r.SetPlanId("nope") },
		func(r *paymentv1.GetAllSubscriptionsRequest) { r.SetPage(page("x", 10)) },
		func(r *paymentv1.GetAllSubscriptionsRequest) { r.SetPage(page("", -1)) },
	} {
		r := &paymentv1.GetAllSubscriptionsRequest{}
		r.SetAdminUserId(e.adminID)
		bad(r)
		if _, err := e.admin.GetAllSubscriptions(ctx, r); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%v = %v, want InvalidArgument", r, err)
		}
	}
}

// FR-718: every transaction with its invoice, purpose and plan, filtered by
// status, method, organization and inclusive UTC days.
func TestTC_ADMIN_718_GetAllTransactions(t *testing.T) {
	e := startAdmin(t)
	ctx := t.Context()
	pro := e.plan(t, "Pro", "pro", 999000)
	a := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	b := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	t0 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	sub := e.sub(t, a, pro, "active", t0)
	pp := e.id(t, `INSERT INTO post_purchases (organization_id, quantity, unit_price_idr, total_amount_idr, status)
		VALUES ($1, 2, 99000, 198000, 'active') RETURNING id`, b)
	invA := e.id(t, `INSERT INTO invoices (subscription_id, invoice_number, amount_idr, status) VALUES ($1, 'INV-2026-000001', 999000, 'paid') RETURNING id`, sub)
	invB := e.id(t, `INSERT INTO invoices (post_purchase_id, invoice_number, amount_idr, status) VALUES ($1, 'INV-2026-000002', 198000, 'pending') RETURNING id`, pp)
	tx := func(inv uuid.UUID, amount int64, method, st string, created time.Time) uuid.UUID {
		return e.id(t, `INSERT INTO transactions (invoice_id, provider_payment_id, amount_idr, payment_method, status, provider_response, processed_at, created_at)
			VALUES ($1, $2, $3, $4, $5, '{"secret":"x"}'::jsonb, $6, $6) RETURNING id`, inv, uuid.NewString(), amount, method, st, created)
	}
	t1 := tx(invA, 999000, "qris", "failed", t0.Add(9*time.Hour))
	t2 := tx(invA, 999000, "qris", "success", t0.Add(23*time.Hour+59*time.Minute))
	t3 := tx(invB, 198000, "ewallet", "pending", t0.Add(24*time.Hour))

	req := &paymentv1.GetAllTransactionsRequest{}
	req.SetAdminUserId(e.adminID)
	res, err := e.admin.GetAllTransactions(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(r *paymentv1.GetAllTransactionsResponse) []string {
		var out []string
		for _, x := range r.GetTransactions() {
			out = append(out, x.GetTransactionId())
		}
		return out
	}
	if res.GetTotal() != 3 || !slices.Equal(ids(res), []string{t3.String(), t2.String(), t1.String()}) {
		t.Fatalf("all = %v %d", ids(res), res.GetTotal())
	}
	credit, paid := res.GetTransactions()[0], res.GetTransactions()[1]
	if credit.GetPurpose() != "post_purchase" || credit.GetPlanName() != "" || credit.GetInvoiceId() != invB.String() ||
		credit.GetInvoiceNumber() != "INV-2026-000002" || credit.GetOrganizationId() != b.String() || credit.GetOrganizationName() == "" ||
		credit.GetAmountIdr() != 198000 || credit.GetPaymentMethod() != "ewallet" || credit.GetStatus() != "pending" {
		t.Fatalf("credit row = %v", credit)
	}
	if paid.GetPurpose() != "subscription" || paid.GetPlanName() != "Pro" || paid.GetOrganizationId() != a.String() ||
		!paid.HasProcessedAt() || !paid.GetCreatedAt().AsTime().Equal(t0.Add(23*time.Hour+59*time.Minute)) {
		t.Fatalf("subscription row = %v", paid)
	}

	req.SetFromDate("2026-11-01")
	req.SetToDate("2026-11-01")
	res, err = e.admin.GetAllTransactions(ctx, req)
	if err != nil || !slices.Equal(ids(res), []string{t2.String(), t1.String()}) {
		t.Fatalf("one day = %v %v", ids(res), err)
	}
	req.SetFromDate("2026-11-02")
	req.SetToDate("")
	res, err = e.admin.GetAllTransactions(ctx, req)
	if err != nil || !slices.Equal(ids(res), []string{t3.String()}) {
		t.Fatalf("from only = %v %v", ids(res), err)
	}
	req.SetFromDate("")
	req.SetStatus("success")
	req.SetPaymentMethod("qris")
	req.SetOrganizationId(a.String())
	res, err = e.admin.GetAllTransactions(ctx, req)
	if err != nil || res.GetTotal() != 1 || !slices.Equal(ids(res), []string{t2.String()}) {
		t.Fatalf("filters = %v %v", ids(res), err)
	}
	req.SetOrganizationId(b.String())
	res, err = e.admin.GetAllTransactions(ctx, req)
	if err != nil || res.GetTotal() != 0 || len(res.GetTransactions()) != 0 {
		t.Fatalf("no match = %v %v", ids(res), err)
	}

	for _, bad := range []func(r *paymentv1.GetAllTransactionsRequest){
		func(r *paymentv1.GetAllTransactionsRequest) { r.SetStatus("paid") },
		func(r *paymentv1.GetAllTransactionsRequest) { r.SetPaymentMethod("cash") },
		func(r *paymentv1.GetAllTransactionsRequest) { r.SetFromDate("2026-11-05"); r.SetToDate("2026-11-04") },
		func(r *paymentv1.GetAllTransactionsRequest) { r.SetToDate("11/04/2026") },
	} {
		r := &paymentv1.GetAllTransactionsRequest{}
		r.SetAdminUserId(e.adminID)
		bad(r)
		if _, err := e.admin.GetAllTransactions(ctx, r); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%v = %v, want InvalidArgument", r, err)
		}
	}
}

func createReq(adminID, name, slug string, price int64) *paymentv1.CreatePlanRequest {
	r := &paymentv1.CreatePlanRequest{}
	r.SetAdminUserId(adminID)
	r.SetName(name)
	r.SetSlug(slug)
	r.SetPriceIdr(price)
	r.SetDurationDays(30)
	r.SetPostLimit(5)
	r.SetHasTalentPool(true)
	r.SetFeatures([]string{"5 posts", "Talent pool"})
	r.SetIsActive(true)
	return r
}

// FR-719: list, create and update plans with the ADR-0030 §7 rules.
func TestTC_ADMIN_719_PlanEditor(t *testing.T) {
	e := startAdmin(t)
	ctx := t.Context()
	created, err := e.admin.CreatePlan(ctx, createReq(e.adminID, "Growth", "growth", 499000))
	if err != nil {
		t.Fatal(err)
	}
	p := created.GetPlan()
	if p.GetSlug() != "growth" || p.GetName() != "Growth" || p.GetPriceIdr() != 499000 || p.GetDurationDays() != 30 ||
		p.GetPostLimit() != 5 || !p.GetHasTalentPool() || p.GetHasAnalytics() || !p.GetIsActive() || p.GetActiveSubscriptions() != 0 ||
		!slices.Equal(p.GetFeatures(), []string{"5 posts", "Talent pool"}) {
		t.Fatalf("created = %v", p)
	}
	if _, err := e.admin.CreatePlan(ctx, createReq(e.adminID, "Again", "growth", 1)); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("slug taken = %v", err)
	}
	bad := createReq(e.adminID, "", "Bad Slug", -1)
	bad.SetPostLimit(0)
	_, err = e.admin.CreatePlan(ctx, bad)
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid = %v", err)
	}
	for _, f := range []string{"name", "slug", "price_idr", "post_limit"} {
		if !strings.Contains(status.Convert(err).Message(), f) {
			t.Errorf("message %q lacks %s", status.Convert(err).Message(), f)
		}
	}
	free, err := e.admin.CreatePlan(ctx, createReq(e.adminID, "Free", "free", 0))
	if err != nil {
		t.Fatal(err)
	}
	hidden := createReq(e.adminID, "Hidden", "hidden", 199000)
	hidden.SetIsActive(false)
	if _, err := e.admin.CreatePlan(ctx, hidden); err != nil {
		t.Fatal(err)
	}

	// A running subscription keeps its posts_limit when the plan changes.
	org := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	planID := uuid.MustParse(p.GetPlanId())
	sid := e.sub(t, org, planID, "active", time.Now().UTC())

	up := &paymentv1.UpdatePlanRequest{}
	up.SetAdminUserId(e.adminID)
	up.SetPlanId(p.GetPlanId())
	up.SetPriceIdr(599000)
	up.SetPostLimit(9)
	up.SetHasTalentPool(false)
	f := &paymentv1.PlanFeatures{}
	f.SetItems([]string{"9 posts"})
	up.SetFeatures(f)
	updated, err := e.admin.UpdatePlan(ctx, up)
	if err != nil {
		t.Fatal(err)
	}
	u := updated.GetPlan()
	if u.GetPriceIdr() != 599000 || u.GetPostLimit() != 9 || u.GetHasTalentPool() || u.GetName() != "Growth" ||
		u.GetSlug() != "growth" || u.GetDurationDays() != 30 || !u.GetIsActive() || u.GetActiveSubscriptions() != 1 ||
		!slices.Equal(u.GetFeatures(), []string{"9 posts"}) {
		t.Fatalf("updated = %v", u)
	}
	var limit int32
	if err := e.pool.QueryRow(ctx, `SELECT posts_limit FROM subscriptions WHERE id = $1`, sid).Scan(&limit); err != nil || limit != 5 {
		t.Fatalf("running posts_limit = %d %v", limit, err)
	}
	// Set-but-empty features clears the list; unset fields stay.
	noFeatures := &paymentv1.UpdatePlanRequest{}
	noFeatures.SetAdminUserId(e.adminID)
	noFeatures.SetPlanId(p.GetPlanId())
	noFeatures.SetFeatures(&paymentv1.PlanFeatures{})
	if r, err := e.admin.UpdatePlan(ctx, noFeatures); err != nil || len(r.GetPlan().GetFeatures()) != 0 || r.GetPlan().GetPriceIdr() != 599000 {
		t.Fatalf("clear features = %v %v", r, err)
	}
	slug := &paymentv1.UpdatePlanRequest{}
	slug.SetAdminUserId(e.adminID)
	slug.SetPlanId(free.GetPlan().GetPlanId())
	slug.SetSlug("growth")
	if _, err := e.admin.UpdatePlan(ctx, slug); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("update slug taken = %v", err)
	}
	slug.SetSlug("UPPER")
	if _, err := e.admin.UpdatePlan(ctx, slug); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("update invalid slug = %v", err)
	}
	slug.SetPlanId(uuid.NewString())
	slug.SetSlug("fresh")
	if _, err := e.admin.UpdatePlan(ctx, slug); status.Code(err) != codes.NotFound {
		t.Fatalf("update unknown = %v", err)
	}

	// Deactivating hides the plan from pricing.
	off := &paymentv1.UpdatePlanRequest{}
	off.SetAdminUserId(e.adminID)
	off.SetPlanId(p.GetPlanId())
	off.SetIsActive(false)
	if r, err := e.admin.UpdatePlan(ctx, off); err != nil || r.GetPlan().GetIsActive() {
		t.Fatalf("deactivate = %v %v", r, err)
	}
	public, err := e.billing.Plans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range public {
		if pl.Slug == "growth" || pl.Slug == "hidden" || pl.Slug == domain.CampusPlanSlug {
			t.Fatalf("public plans show %s", pl.Slug)
		}
	}

	// The campus partnership plan cannot change.
	var campus uuid.UUID
	if err := e.pool.QueryRow(ctx, `SELECT id FROM plans WHERE slug = 'campus-partnership'`).Scan(&campus); err != nil {
		t.Fatal(err)
	}
	cup := &paymentv1.UpdatePlanRequest{}
	cup.SetAdminUserId(e.adminID)
	cup.SetPlanId(campus.String())
	cup.SetName("Campus Plus")
	if _, err := e.admin.UpdatePlan(ctx, cup); status.Code(err) != codes.FailedPrecondition || reason(err) != "PLAN_PROTECTED" {
		t.Fatalf("update campus = %v reason %q", err, reason(err))
	}

	list := &paymentv1.GetAllPlansRequest{}
	list.SetAdminUserId(e.adminID)
	all, err := e.admin.GetAllPlans(ctx, list)
	if err != nil {
		t.Fatal(err)
	}
	var slugs []string
	for _, pl := range all.GetPlans() {
		slugs = append(slugs, pl.GetSlug())
		if pl.GetSlug() == "growth" && (pl.GetActiveSubscriptions() != 1 || pl.GetIsActive()) {
			t.Fatalf("growth row = %v", pl)
		}
		if pl.GetSlug() == domain.CampusPlanSlug && (pl.GetName() != "Campus Partnership" || !pl.GetIsActive()) {
			t.Fatalf("campus row = %v", pl)
		}
	}
	// price_idr then name: Campus Partnership (0) before Free (0).
	if !slices.Equal(slugs, []string{domain.CampusPlanSlug, "free", "hidden", "growth"}) {
		t.Fatalf("order = %v", slugs)
	}
}

// FR-719: plan deletion is blocked while active subscriptions use the plan;
// otherwise the plan is deleted when nothing references it, else
// deactivated.
func TestTC_ADMIN_719_DeletePlan(t *testing.T) {
	e := startAdmin(t)
	ctx := t.Context()
	del := func(id uuid.UUID) (*paymentv1.DeletePlanResponse, error) {
		r := &paymentv1.DeletePlanRequest{}
		r.SetAdminUserId(e.adminID)
		r.SetPlanId(id.String())
		return e.admin.DeletePlan(ctx, r)
	}
	org := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
	for _, st := range []string{"pending", "active", "suspended"} {
		pl := e.plan(t, "Busy "+st, "busy-"+st, 1000)
		e.sub(t, uuid.Must(uuid.NewV7()), pl, st, time.Now().UTC())
		if _, err := del(pl); status.Code(err) != codes.FailedPrecondition || reason(err) != "PLAN_IN_USE" {
			t.Fatalf("%s: delete = %v reason %q", st, err, reason(err))
		}
		var active bool
		if err := e.pool.QueryRow(ctx, `SELECT is_active FROM plans WHERE id = $1`, pl).Scan(&active); err != nil || !active {
			t.Fatalf("%s: plan changed (%v %v)", st, active, err)
		}
	}

	ended := e.plan(t, "Ended", "ended", 1000)
	sid := e.sub(t, org, ended, "expired", time.Now().UTC())
	e.exec(t, `INSERT INTO invoices (subscription_id, invoice_number, amount_idr, status) VALUES ($1, 'INV-2026-000009', 1000, 'paid')`, sid)
	res, err := del(ended)
	if err != nil || res.GetDeleted() || res.GetIsActive() || res.GetPlanId() != ended.String() {
		t.Fatalf("deactivate = %v %v", res, err)
	}
	var active bool
	if err := e.pool.QueryRow(ctx, `SELECT is_active FROM plans WHERE id = $1`, ended).Scan(&active); err != nil || active {
		t.Fatalf("ended plan active = %v %v", active, err)
	}
	// Deleting it again only deactivates again.
	if res, err := del(ended); err != nil || res.GetDeleted() {
		t.Fatalf("again = %v %v", res, err)
	}

	unused := e.plan(t, "Unused", "unused", 1000)
	res, err = del(unused)
	if err != nil || !res.GetDeleted() || res.GetIsActive() || res.GetPlanId() != unused.String() {
		t.Fatalf("delete = %v %v", res, err)
	}
	var n int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM plans WHERE id = $1`, unused).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unused plan rows = %d %v", n, err)
	}
	if _, err := del(unused); status.Code(err) != codes.NotFound {
		t.Fatalf("deleted again = %v", err)
	}

	var campus uuid.UUID
	if err := e.pool.QueryRow(ctx, `SELECT id FROM plans WHERE slug = 'campus-partnership'`).Scan(&campus); err != nil {
		t.Fatal(err)
	}
	if _, err := del(campus); status.Code(err) != codes.FailedPrecondition || reason(err) != "PLAN_PROTECTED" {
		t.Fatalf("delete campus = %v reason %q", err, reason(err))
	}
	r := &paymentv1.DeletePlanRequest{}
	r.SetAdminUserId(e.adminID)
	r.SetPlanId("nope")
	if _, err := e.admin.DeletePlan(ctx, r); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id = %v", err)
	}
}

// FR-722 (ADR-0030 §7): the billing counters of one UTC day and the live
// active subscriptions.
func TestTC_ADMIN_722_GetDailyStats(t *testing.T) {
	e := startAdmin(t)
	ctx := t.Context()
	pro := e.plan(t, "Pro", "pro", 999000)
	basic := e.plan(t, "Basic", "basic", 99000)
	day := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	last := day.Add(24*time.Hour - time.Microsecond)
	next := day.Add(24 * time.Hour)
	org := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()

	// Subscriptions: one activated on the day and live; one live from the
	// day before; one active past its end (not live); one expired.
	s1 := e.sub(t, org, pro, "active", day.Add(3*time.Hour))
	e.exec(t, `UPDATE subscriptions SET end_date = $2::timestamptz::date + 30 WHERE id = $1`, s1, now)
	s2 := e.sub(t, uuid.Must(uuid.NewV7()), basic, "active", day.Add(-time.Hour))
	e.exec(t, `UPDATE subscriptions SET end_date = $2::timestamptz::date + 30 WHERE id = $1`, s2, now)
	s3 := e.sub(t, uuid.Must(uuid.NewV7()), pro, "active", day.AddDate(0, 0, -40))
	e.exec(t, `UPDATE subscriptions SET end_date = $2::timestamptz::date WHERE id = $1`, s3, now)
	e.sub(t, uuid.Must(uuid.NewV7()), pro, "expired", last)

	// Invoices: paid on the day (two), paid the next day, pending.
	inv := func(n string, amount int64, st string, paid *time.Time) uuid.UUID {
		return e.id(t, `INSERT INTO invoices (subscription_id, invoice_number, amount_idr, status, paid_at) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			s1, n, amount, st, paid)
	}
	at := func(t time.Time) *time.Time { return &t }
	i1 := inv("INV-1", 999000, "paid", at(day.Add(time.Hour)))
	inv("INV-2", 99000, "paid", at(last))
	inv("INV-3", 5, "paid", at(next))
	inv("INV-4", 7, "pending", nil)

	// Transactions: two successes on the day, a failure on the day, a
	// success the day before.
	tx := func(st string, processed time.Time) {
		e.exec(t, `INSERT INTO transactions (invoice_id, provider_payment_id, amount_idr, payment_method, status, processed_at)
			VALUES ($1, $2, 1, 'qris', $3, $4)`, i1, uuid.NewString(), st, processed)
	}
	tx("success", day)
	tx("success", last)
	tx("failed", day.Add(time.Hour))
	tx("success", day.Add(-time.Microsecond))

	// Post purchases activated on the day (3 + 2), the next day (7), never.
	pp := func(q int, activated *time.Time) {
		e.exec(t, `INSERT INTO post_purchases (organization_id, quantity, unit_price_idr, total_amount_idr, status, activated_at)
			VALUES ($1, $2, 99000, $2 * 99000, 'active', $3)`, org, q, activated)
	}
	pp(3, at(day.Add(2*time.Hour)))
	pp(2, at(last))
	pp(7, at(next))
	pp(11, nil)

	req := &paymentv1.GetDailyStatsRequest{}
	req.SetAdminUserId(e.adminID)
	req.SetDate("2026-11-10")
	res, err := e.admin.GetDailyStats(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	// new_subscriptions: s1 and the expired one, activated at the last
	// instant of the day.
	if res.GetRevenueIdr() != 1_098_000 || res.GetCompletedPayments() != 2 || res.GetNewSubscriptions() != 2 ||
		res.GetActiveSubscriptions() != 2 || res.GetPostCreditsSold() != 5 {
		t.Fatalf("stats = %v", res)
	}
	byPlan := map[string]int64{}
	for _, c := range res.GetActiveSubscriptionsByPlan() {
		byPlan[c.GetPlanSlug()] = c.GetCount()
	}
	if len(byPlan) != 2 || byPlan["pro"] != 1 || byPlan["basic"] != 1 {
		t.Fatalf("by plan = %v", byPlan)
	}

	req.SetDate("2026-11-09")
	res, err = e.admin.GetDailyStats(ctx, req)
	if err != nil || res.GetRevenueIdr() != 0 || res.GetCompletedPayments() != 1 || res.GetNewSubscriptions() != 1 ||
		res.GetPostCreditsSold() != 0 || res.GetActiveSubscriptions() != 2 {
		t.Fatalf("day before = %v %v", res, err)
	}
	// The Admin aggregator's scheduled run sends the nil UUID (ADR-0030 §4).
	sched := &paymentv1.GetDailyStatsRequest{}
	sched.SetAdminUserId(uuid.Nil.String())
	sched.SetDate("2026-11-10")
	if res, err := e.admin.GetDailyStats(ctx, sched); err != nil || res.GetRevenueIdr() != 1_098_000 {
		t.Fatalf("scheduled run = %v %v", res, err)
	}
	req.SetDate("10-11-2026")
	if _, err := e.admin.GetDailyStats(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad date = %v", err)
	}
}
