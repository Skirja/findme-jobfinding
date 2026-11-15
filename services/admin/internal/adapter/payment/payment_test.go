package payment_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/payment"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

type fakePayment struct {
	paymentv1.PaymentAdminServiceClient
	subs   *paymentv1.GetAllSubscriptionsRequest
	txs    *paymentv1.GetAllTransactionsRequest
	update *paymentv1.UpdatePlanRequest
	create *paymentv1.CreatePlanRequest
	plan   *paymentv1.AdminPlan
	sub    *paymentv1.AdminSubscription
	tx     *paymentv1.AdminTransaction
	err    error
}

func (f *fakePayment) GetAllSubscriptions(_ context.Context, in *paymentv1.GetAllSubscriptionsRequest, _ ...grpc.CallOption) (*paymentv1.GetAllSubscriptionsResponse, error) {
	f.subs = in
	if f.err != nil {
		return nil, f.err
	}
	return paymentv1.GetAllSubscriptionsResponse_builder{Subscriptions: []*paymentv1.AdminSubscription{f.sub}, Total: proto.Int64(21)}.Build(), nil
}

func (f *fakePayment) GetAllTransactions(_ context.Context, in *paymentv1.GetAllTransactionsRequest, _ ...grpc.CallOption) (*paymentv1.GetAllTransactionsResponse, error) {
	f.txs = in
	if f.err != nil {
		return nil, f.err
	}
	return paymentv1.GetAllTransactionsResponse_builder{Transactions: []*paymentv1.AdminTransaction{f.tx}, Total: proto.Int64(1)}.Build(), nil
}

func (f *fakePayment) CreatePlan(_ context.Context, in *paymentv1.CreatePlanRequest, _ ...grpc.CallOption) (*paymentv1.CreatePlanResponse, error) {
	f.create = in
	if f.err != nil {
		return nil, f.err
	}
	return paymentv1.CreatePlanResponse_builder{Plan: f.plan}.Build(), nil
}

func (f *fakePayment) UpdatePlan(_ context.Context, in *paymentv1.UpdatePlanRequest, _ ...grpc.CallOption) (*paymentv1.UpdatePlanResponse, error) {
	f.update = in
	if f.err != nil {
		return nil, f.err
	}
	return paymentv1.UpdatePlanResponse_builder{Plan: f.plan}.Build(), nil
}

func (f *fakePayment) DeletePlan(_ context.Context, in *paymentv1.DeletePlanRequest, _ ...grpc.CallOption) (*paymentv1.DeletePlanResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return paymentv1.DeletePlanResponse_builder{PlanId: proto.String(in.GetPlanId()), Deleted: proto.Bool(true)}.Build(), nil
}

func (f *fakePayment) GetDailyStats(_ context.Context, _ *paymentv1.GetDailyStatsRequest, _ ...grpc.CallOption) (*paymentv1.GetDailyStatsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return paymentv1.GetDailyStatsResponse_builder{
		RevenueIdr: proto.Int64(499_000), CompletedPayments: proto.Int64(2), NewSubscriptions: proto.Int64(1),
		ActiveSubscriptions: proto.Int64(3), PostCreditsSold: proto.Int64(4),
		ActiveSubscriptionsByPlan: []*paymentv1.PlanCount{paymentv1.PlanCount_builder{PlanSlug: proto.String("basic"), Count: proto.Int64(3)}.Build()},
	}.Build(), nil
}

func ptr[T any](v T) *T { return &v }

// TestTC_ADMIN_717_PaymentListSubscriptions maps the request filters and
// the row (empty strings are null, dates are days).
func TestTC_ADMIN_717_PaymentListSubscriptions(t *testing.T) {
	admin, id, org, planID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	created := time.Date(2026, 11, 1, 2, 0, 0, 0, time.UTC)
	f := &fakePayment{sub: paymentv1.AdminSubscription_builder{
		SubscriptionId: proto.String(id.String()), OrganizationId: proto.String(org.String()), PlanId: proto.String(planID.String()),
		PlanName: proto.String("Basic"), PlanSlug: proto.String("basic"), Status: proto.String("active"),
		StartDate: proto.String("2026-11-01"), PostsUsed: proto.Int32(1), PostsLimit: proto.Int32(5), CreatedAt: timestamppb.New(created),
	}.Build()}
	c := payment.Client{Admin: f}
	rows, total, err := c.ListSubscriptions(context.Background(), admin, domain.SubscriptionFilter{Status: "active", PlanID: &planID}, 40, 20)
	if err != nil || total != 21 || len(rows) != 1 {
		t.Fatalf("rows %+v total %d err %v", rows, total, err)
	}
	if f.subs.GetAdminUserId() != admin.String() || f.subs.GetStatus() != "active" || f.subs.GetPlanId() != planID.String() ||
		f.subs.HasOrganizationId() || f.subs.GetPage().GetPageToken() != "40" || f.subs.GetPage().GetPageSize() != 20 {
		t.Fatalf("request = %v", f.subs)
	}
	r := rows[0]
	if r.ID != id || r.OrganizationName != nil || r.EndDate != nil || r.StartDate == nil || r.StartDate.Format(time.DateOnly) != "2026-11-01" ||
		!r.CreatedAt.Equal(created) || r.ActivatedAt != nil {
		t.Fatalf("row = %+v", r)
	}
}

// TestTC_ADMIN_718_PaymentListTransactions maps the date filters and row.
func TestTC_ADMIN_718_PaymentListTransactions(t *testing.T) {
	f := &fakePayment{tx: paymentv1.AdminTransaction_builder{
		TransactionId: proto.String(uuid.Must(uuid.NewV7()).String()), InvoiceId: proto.String(uuid.Must(uuid.NewV7()).String()),
		OrganizationId: proto.String(uuid.Must(uuid.NewV7()).String()), InvoiceNumber: proto.String("INV-1"),
		Purpose: proto.String("post_purchase"), AmountIdr: proto.Int64(50_000), PaymentMethod: proto.String("va"), Status: proto.String("pending"),
	}.Build()}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	rows, _, err := payment.Client{Admin: f}.ListTransactions(context.Background(), uuid.Must(uuid.NewV7()), domain.TransactionFilter{From: &from}, 0, 20)
	if err != nil || len(rows) != 1 || rows[0].PlanName != nil || rows[0].ProcessedAt != nil || rows[0].InvoiceNumber != "INV-1" {
		t.Fatalf("rows %+v err %v", rows, err)
	}
	if f.txs.GetFromDate() != "2026-11-01" || f.txs.HasToDate() {
		t.Fatalf("request = %v", f.txs)
	}
}

// TestTC_ADMIN_719_PaymentPlans: create sends every field, update only the
// set ones, features wrapped.
func TestTC_ADMIN_719_PaymentPlans(t *testing.T) {
	id := uuid.Must(uuid.NewV7())
	f := &fakePayment{plan: paymentv1.AdminPlan_builder{PlanId: proto.String(id.String()), Name: proto.String("Pro"), IsActive: proto.Bool(true)}.Build()}
	c := payment.Client{Admin: f}
	ctx := context.Background()
	p, err := c.CreatePlan(ctx, uuid.Must(uuid.NewV7()), domain.PlanInput{
		Name: ptr("Pro"), Slug: ptr("pro"), PriceIDR: ptr(int64(0)), DurationDays: ptr(int32(30)), PostLimit: ptr(int32(5)),
		IsFeaturedAllowed: ptr(false), IsSponsoredAllowed: ptr(false), HasAnalytics: ptr(true), HasTalentPool: ptr(false),
		IsActive: ptr(true), Features: ptr([]string{"a"}),
	})
	if err != nil || p.ID != id || p.Features == nil {
		t.Fatalf("plan %+v err %v", p, err)
	}
	if !f.create.HasPriceIdr() || f.create.GetPriceIdr() != 0 || !f.create.GetHasAnalytics() || len(f.create.GetFeatures()) != 1 {
		t.Fatalf("create = %v", f.create)
	}
	if _, err := c.UpdatePlan(ctx, uuid.Must(uuid.NewV7()), id, domain.PlanInput{IsActive: ptr(false), Features: ptr([]string{})}); err != nil {
		t.Fatal(err)
	}
	if f.update.HasName() || f.update.HasPriceIdr() || !f.update.HasIsActive() || f.update.GetIsActive() || !f.update.HasFeatures() ||
		len(f.update.GetFeatures().GetItems()) != 0 || f.update.GetPlanId() != id.String() {
		t.Fatalf("update = %v", f.update)
	}
	d, err := c.DeletePlan(ctx, uuid.Must(uuid.NewV7()), id)
	if err != nil || d.ID != id || !d.Deleted {
		t.Fatalf("delete %+v err %v", d, err)
	}
}

// TestTC_ADMIN_719_PaymentErrorMapping covers the admin.proto error rules.
func TestTC_ADMIN_719_PaymentErrorMapping(t *testing.T) {
	inUse, err := status.New(codes.FailedPrecondition, "in use").WithDetails(&errdetails.ErrorInfo{Reason: "PLAN_IN_USE", Domain: "payment"})
	if err != nil {
		t.Fatal(err)
	}
	protected, err := status.New(codes.FailedPrecondition, "protected").WithDetails(&errdetails.ErrorInfo{Reason: "PLAN_PROTECTED", Domain: "payment"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		err  error
		want error
	}{
		{inUse.Err(), domain.ErrPlanInUse},
		{protected.Err(), domain.ErrInvalidState},
		{status.Error(codes.FailedPrecondition, "bare"), domain.ErrInvalidState},
		{status.Error(codes.AlreadyExists, "slug"), domain.ErrSlugTaken},
		{status.Error(codes.NotFound, "plan"), domain.ErrNotFound},
		{status.Error(codes.InvalidArgument, "bad"), domain.ErrInvalidArgument},
		{status.Error(codes.Unavailable, "down"), domain.ErrUnavailable},
	}
	for _, c := range cases {
		f := &fakePayment{err: c.err}
		if _, err := (payment.Client{Admin: f}).DeletePlan(context.Background(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())); !errors.Is(err, c.want) {
			t.Errorf("%v: err = %v, want %v", c.err, err, c.want)
		}
	}
}

// TestTC_ADMIN_722_PaymentDailyStats maps the billing counters.
func TestTC_ADMIN_722_PaymentDailyStats(t *testing.T) {
	s, err := payment.Client{Admin: &fakePayment{}}.DailyStats(context.Background(), uuid.Nil, "2026-11-14")
	if err != nil || s.RevenueIDR != 499_000 || s.CompletedPayments != 2 || s.NewSubscriptions != 1 || s.ActiveSubscriptions != 3 ||
		s.ActiveSubscriptionsByPlan["basic"] != 3 || s.PostCreditsSold != 4 {
		t.Fatalf("stats %+v err %v", s, err)
	}
}
