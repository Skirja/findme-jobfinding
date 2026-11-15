package billing_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

func ptr[T any](v T) *T { return &v }

type fixture struct {
	svc   *billing.Service
	pay   *moderationtest.Payment
	admin domain.Actor
	plan  uuid.UUID
}

func newFixture() *fixture {
	f := &fixture{admin: domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin}, plan: uuid.Must(uuid.NewV7())}
	f.pay = &moderationtest.Payment{Err: map[string]error{}, Plans: map[uuid.UUID]domain.Plan{
		f.plan: {ID: f.plan, Name: "Basic", Slug: "basic", PriceIDR: 199_000, DurationDays: 30, PostLimit: 5, IsActive: true},
	}}
	f.svc = billing.New(f.pay)
	return f
}

func wantField(t *testing.T, err error, field, code string) {
	t.Helper()
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != field || fe.Code != code {
		t.Fatalf("err = %v, want field error %s/%s", err, field, code)
	}
}

func validPlan() domain.PlanInput {
	return domain.PlanInput{
		Name: ptr("Enterprise"), Slug: ptr("enterprise"), PriceIDR: ptr(int64(2_999_000)),
		DurationDays: ptr(int32(365)), PostLimit: ptr(int32(100)), Features: ptr([]string{"100 job posts"}),
	}
}

// TestTC_ADMIN_717_ListSubscriptions passes the filters and paging to
// Payment and pages the total.
func TestTC_ADMIN_717_ListSubscriptions(t *testing.T) {
	f := newFixture()
	org := uuid.Must(uuid.NewV7())
	f.pay.Total = 41
	f.pay.Subscriptions = []domain.Subscription{{ID: uuid.Must(uuid.NewV7()), Status: "active"}}
	res, err := f.svc.ListSubscriptions(context.Background(), f.admin,
		domain.SubscriptionFilter{Status: "active", PlanID: &f.plan, OrganizationID: &org}, domain.PageRequest{Page: 2, PerPage: 20})
	if err != nil {
		t.Fatal(err)
	}
	c := f.pay.Calls()[0]
	if c.AdminID != f.admin.UserID || c.Offset != 20 || c.Limit != 20 || f.pay.SubFilter.Status != "active" ||
		*f.pay.SubFilter.PlanID != f.plan || *f.pay.SubFilter.OrganizationID != org {
		t.Fatalf("call = %+v filter = %+v", c, f.pay.SubFilter)
	}
	if res.Meta.Total != 41 || res.Meta.TotalPages != 3 || len(res.Items) != 1 {
		t.Fatalf("page = %+v", res)
	}
}

// TestTC_ADMIN_718_ListTransactions: from after to is 422; the inclusive
// dates go to Payment.
func TestTC_ADMIN_718_ListTransactions(t *testing.T) {
	f := newFixture()
	from, to := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	_, err := f.svc.ListTransactions(context.Background(), f.admin, domain.TransactionFilter{From: &to, To: &from}, domain.PageRequest{})
	wantField(t, err, "from", domain.CodeInvalid)
	if len(f.pay.Calls()) != 0 {
		t.Fatal("an invalid range must not reach Payment")
	}
	if _, err := f.svc.ListTransactions(context.Background(), f.admin,
		domain.TransactionFilter{Status: "success", PaymentMethod: "qris", From: &from, To: &from}, domain.PageRequest{}); err != nil {
		t.Fatal(err)
	}
	if f.pay.TxFilter.Status != "success" || f.pay.TxFilter.PaymentMethod != "qris" || !f.pay.TxFilter.From.Equal(from) {
		t.Fatalf("filter = %+v", f.pay.TxFilter)
	}
}

// TestTC_ADMIN_719_CreatePlanDefaults: feature flags default to false,
// is_active to true and features to an empty list; names are trimmed.
func TestTC_ADMIN_719_CreatePlanDefaults(t *testing.T) {
	f := newFixture()
	in := validPlan()
	in.Name = ptr("  Enterprise  ")
	in.Features = nil
	p, err := f.svc.CreatePlan(context.Background(), f.admin, in)
	if err != nil {
		t.Fatal(err)
	}
	got := f.pay.Input
	if *got.Name != "Enterprise" || got.IsActive == nil || !*got.IsActive || got.IsFeaturedAllowed == nil || *got.IsFeaturedAllowed ||
		got.IsSponsoredAllowed == nil || got.HasAnalytics == nil || got.HasTalentPool == nil || got.Features == nil || len(*got.Features) != 0 {
		t.Fatalf("payment input = %+v", got)
	}
	if !p.IsActive || p.Name != "Enterprise" {
		t.Fatalf("plan = %+v", p)
	}
}

// TestTC_ADMIN_719_PlanValidation covers the ADR-0030 §7 limits on create
// and update.
func TestTC_ADMIN_719_PlanValidation(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	cases := []struct {
		edit        func(*domain.PlanInput)
		field, code string
	}{
		{func(p *domain.PlanInput) { p.Name = ptr("   ") }, "name", domain.CodeRequired},
		{func(p *domain.PlanInput) { p.Name = ptr(strings.Repeat("n", 51)) }, "name", domain.CodeTooLong},
		{func(p *domain.PlanInput) { p.Slug = ptr("Pro Plan") }, "slug", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.Slug = ptr("pro-") }, "slug", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.Slug = ptr(strings.Repeat("a", 51)) }, "slug", domain.CodeTooLong},
		{func(p *domain.PlanInput) { p.PriceIDR = ptr(int64(-1)) }, "price_idr", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.PriceIDR = ptr(int64(1_000_000_001)) }, "price_idr", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.DurationDays = ptr(int32(0)) }, "duration_days", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.DurationDays = ptr(int32(3651)) }, "duration_days", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.PostLimit = ptr(int32(0)) }, "post_limit", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.PostLimit = ptr(int32(100_001)) }, "post_limit", domain.CodeInvalid},
		{func(p *domain.PlanInput) { p.Features = ptr(make([]string, 21)) }, "features", domain.CodeTooLong},
		{func(p *domain.PlanInput) { p.Features = ptr([]string{"ok", "  "}) }, "features", domain.CodeRequired},
		{func(p *domain.PlanInput) { p.Features = ptr([]string{strings.Repeat("f", 101)}) }, "features", domain.CodeTooLong},
	}
	for _, c := range cases {
		in := validPlan()
		c.edit(&in)
		_, err := f.svc.CreatePlan(ctx, f.admin, in)
		wantField(t, err, c.field, c.code)
		up := domain.PlanInput{}
		c.edit(&up)
		_, err = f.svc.UpdatePlan(ctx, f.admin, f.plan, up)
		wantField(t, err, c.field, c.code)
	}
	if len(f.pay.Calls()) != 0 {
		t.Fatalf("invalid input reached Payment: %+v", f.pay.Calls())
	}
	// Create needs every required field.
	_, err := f.svc.CreatePlan(ctx, f.admin, domain.PlanInput{Slug: ptr("x"), PriceIDR: ptr(int64(0)), DurationDays: ptr(int32(1)), PostLimit: ptr(int32(1))})
	wantField(t, err, "name", domain.CodeRequired)
	// Boundaries are accepted.
	in := validPlan()
	in.PriceIDR, in.DurationDays, in.PostLimit = ptr(int64(0)), ptr(int32(3650)), ptr(int32(100_000))
	feats := make([]string, 20)
	for i := range feats {
		feats[i] = strings.Repeat("f", 100)
	}
	in.Features = &feats
	if _, err := f.svc.CreatePlan(ctx, f.admin, in); err != nil {
		t.Fatalf("boundaries: %v", err)
	}
}

// TestTC_ADMIN_719_UpdateAndDelete: only the sent fields go to Payment;
// Payment's errors pass through (404, 409 SLUG_TAKEN, PLAN_IN_USE,
// INVALID_STATE, 503).
func TestTC_ADMIN_719_UpdateAndDelete(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	p, err := f.svc.UpdatePlan(ctx, f.admin, f.plan, domain.PlanInput{IsActive: ptr(false)})
	if err != nil || p.IsActive || f.pay.Input.Name != nil {
		t.Fatalf("update = %+v %v, input %+v", p, err, f.pay.Input)
	}
	f.pay.Deletion = domain.PlanDeletion{Deleted: false, IsActive: false}
	d, err := f.svc.DeletePlan(ctx, f.admin, f.plan)
	if err != nil || d.ID != f.plan || d.Deleted || d.IsActive {
		t.Fatalf("delete = %+v %v", d, err)
	}
	if _, err := f.svc.DeletePlan(ctx, f.admin, uuid.Must(uuid.NewV7())); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown plan: %v", err)
	}
	for _, want := range []error{domain.ErrSlugTaken, domain.ErrInvalidState, domain.ErrUnavailable} {
		f.pay.Err["UpdatePlan"] = want
		if _, err := f.svc.UpdatePlan(ctx, f.admin, f.plan, domain.PlanInput{Slug: ptr("pro")}); !errors.Is(err, want) {
			t.Fatalf("update err = %v, want %v", err, want)
		}
	}
	f.pay.Err["DeletePlan"] = domain.ErrPlanInUse
	if _, err := f.svc.DeletePlan(ctx, f.admin, f.plan); !errors.Is(err, domain.ErrPlanInUse) {
		t.Fatalf("delete err = %v, want ErrPlanInUse", err)
	}
}

// TestTC_ADMIN_719_RoleNotAllowed: every billing use case is admin only and
// makes no RPC for other roles.
func TestTC_ADMIN_719_RoleNotAllowed(t *testing.T) {
	ctx := context.Background()
	for _, role := range []string{"seeker", "employer", "campus", ""} {
		f := newFixture()
		a := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}
		calls := map[string]func() error{
			"subscriptions": func() error {
				_, err := f.svc.ListSubscriptions(ctx, a, domain.SubscriptionFilter{}, domain.PageRequest{})
				return err
			},
			"transactions": func() error {
				_, err := f.svc.ListTransactions(ctx, a, domain.TransactionFilter{}, domain.PageRequest{})
				return err
			},
			"plans":  func() error { _, err := f.svc.ListPlans(ctx, a); return err },
			"create": func() error { _, err := f.svc.CreatePlan(ctx, a, validPlan()); return err },
			"update": func() error { _, err := f.svc.UpdatePlan(ctx, a, f.plan, domain.PlanInput{}); return err },
			"delete": func() error { _, err := f.svc.DeletePlan(ctx, a, f.plan); return err },
		}
		for name, call := range calls {
			if err := call(); !errors.Is(err, domain.ErrRoleNotAllowed) {
				t.Errorf("%q %s: err = %v", role, name, err)
			}
		}
		if len(f.pay.Calls()) != 0 {
			t.Fatalf("%q: RPCs made", role)
		}
	}
}
