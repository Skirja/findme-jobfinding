// Package payment is the client of Payment PaymentAdminService (API.md
// §13.2, FR-701, FR-717–FR-719, FR-722; ADR-0030 §7). Admin passes the
// acting admin as admin_user_id.
package payment

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/rpcerr"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// deadline is the gRPC deadline of one call (TDD §4.2).
const deadline = 2 * time.Second

// reasonPlanInUse is the ErrorInfo reason of a DeletePlan refused while a
// subscription of the plan is open (admin.proto).
const reasonPlanInUse = "PLAN_IN_USE"

// Client implements billing.Payment, moderation.Billing and stats.Billing.
type Client struct {
	Admin paymentv1.PaymentAdminServiceClient
}

var (
	_ billing.Payment    = Client{}
	_ moderation.Billing = Client{}
	_ stats.Billing      = Client{}
)

// mapErr maps the Payment status: AlreadyExists is a slug in use,
// FailedPrecondition with reason PLAN_IN_USE a plan in use and any other
// FailedPrecondition a refused state (admin.proto); the rest maps like the
// other providers (rpcerr).
func mapErr(err error) error {
	st, ok := status.FromError(err)
	if ok {
		switch st.Code() {
		case codes.AlreadyExists:
			return domain.ErrSlugTaken
		case codes.FailedPrecondition:
			for _, d := range st.Details() {
				if info, ok := d.(*errdetails.ErrorInfo); ok && info.GetReason() == reasonPlanInUse {
					return domain.ErrPlanInUse
				}
			}
			return domain.ErrInvalidState
		}
	}
	return rpcerr.Map(err)
}

func page(offset int64, limit int32) *commonv1.PageRequest {
	return commonv1.PageRequest_builder{PageSize: proto.Int32(limit), PageToken: proto.String(strconv.FormatInt(offset, 10))}.Build()
}

// ListSubscriptions implements billing.Payment.
func (c Client) ListSubscriptions(ctx context.Context, adminID uuid.UUID, f domain.SubscriptionFilter, offset int64, limit int32) ([]domain.Subscription, int64, error) {
	req := paymentv1.GetAllSubscriptionsRequest_builder{
		AdminUserId: proto.String(adminID.String()), Status: opt(f.Status), PlanId: optID(f.PlanID),
		OrganizationId: optID(f.OrganizationID), Page: page(offset, limit),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.GetAllSubscriptions(cctx, req)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Subscription, 0, len(res.GetSubscriptions()))
	for _, s := range res.GetSubscriptions() {
		d, err := subscription(s)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, res.GetTotal(), nil
}

// ListTransactions implements billing.Payment.
func (c Client) ListTransactions(ctx context.Context, adminID uuid.UUID, f domain.TransactionFilter, offset int64, limit int32) ([]domain.Transaction, int64, error) {
	req := paymentv1.GetAllTransactionsRequest_builder{
		AdminUserId: proto.String(adminID.String()), Status: opt(f.Status), PaymentMethod: opt(f.PaymentMethod),
		OrganizationId: optID(f.OrganizationID), FromDate: optDate(f.From), ToDate: optDate(f.To), Page: page(offset, limit),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.GetAllTransactions(cctx, req)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Transaction, 0, len(res.GetTransactions()))
	for _, t := range res.GetTransactions() {
		d, err := transaction(t)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, res.GetTotal(), nil
}

// ListPlans implements billing.Payment.
func (c Client) ListPlans(ctx context.Context, adminID uuid.UUID) ([]domain.Plan, error) {
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.GetAllPlans(cctx, paymentv1.GetAllPlansRequest_builder{AdminUserId: proto.String(adminID.String())}.Build())
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Plan, 0, len(res.GetPlans()))
	for _, p := range res.GetPlans() {
		d, err := plan(p)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// CreatePlan implements billing.Payment; every field of in is set.
func (c Client) CreatePlan(ctx context.Context, adminID uuid.UUID, in domain.PlanInput) (domain.Plan, error) {
	b := paymentv1.CreatePlanRequest_builder{
		AdminUserId: proto.String(adminID.String()), Name: in.Name, Slug: in.Slug, PriceIdr: in.PriceIDR,
		DurationDays: in.DurationDays, PostLimit: in.PostLimit, IsFeaturedAllowed: in.IsFeaturedAllowed,
		IsSponsoredAllowed: in.IsSponsoredAllowed, HasAnalytics: in.HasAnalytics, HasTalentPool: in.HasTalentPool,
		IsActive: in.IsActive,
	}
	if in.Features != nil {
		b.Features = *in.Features
	}
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.CreatePlan(cctx, b.Build())
	if err != nil {
		return domain.Plan{}, mapErr(err)
	}
	return plan(res.GetPlan())
}

// UpdatePlan implements billing.Payment: unset fields stay unset in the
// request (explicit presence).
func (c Client) UpdatePlan(ctx context.Context, adminID, planID uuid.UUID, in domain.PlanInput) (domain.Plan, error) {
	b := paymentv1.UpdatePlanRequest_builder{
		AdminUserId: proto.String(adminID.String()), PlanId: proto.String(planID.String()), Name: in.Name, Slug: in.Slug,
		PriceIdr: in.PriceIDR, DurationDays: in.DurationDays, PostLimit: in.PostLimit, IsFeaturedAllowed: in.IsFeaturedAllowed,
		IsSponsoredAllowed: in.IsSponsoredAllowed, HasAnalytics: in.HasAnalytics, HasTalentPool: in.HasTalentPool,
		IsActive: in.IsActive,
	}
	if in.Features != nil {
		b.Features = paymentv1.PlanFeatures_builder{Items: *in.Features}.Build()
	}
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.UpdatePlan(cctx, b.Build())
	if err != nil {
		return domain.Plan{}, mapErr(err)
	}
	return plan(res.GetPlan())
}

// DeletePlan implements billing.Payment.
func (c Client) DeletePlan(ctx context.Context, adminID, planID uuid.UUID) (domain.PlanDeletion, error) {
	req := paymentv1.DeletePlanRequest_builder{AdminUserId: proto.String(adminID.String()), PlanId: proto.String(planID.String())}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.DeletePlan(cctx, req)
	if err != nil {
		return domain.PlanDeletion{}, mapErr(err)
	}
	id, err := uuid.Parse(res.GetPlanId())
	if err != nil {
		return domain.PlanDeletion{}, rpcerr.BadResponse("plan id")
	}
	return domain.PlanDeletion{ID: id, Deleted: res.GetDeleted(), IsActive: res.GetIsActive()}, nil
}

// DailyStats implements moderation.Billing and stats.Billing.
func (c Client) DailyStats(ctx context.Context, adminID uuid.UUID, date string) (domain.BillingStats, error) {
	req := paymentv1.GetDailyStatsRequest_builder{AdminUserId: proto.String(adminID.String()), Date: proto.String(date)}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Admin.GetDailyStats(cctx, req)
	if err != nil {
		return domain.BillingStats{}, mapErr(err)
	}
	s := domain.BillingStats{
		RevenueIDR: res.GetRevenueIdr(), CompletedPayments: res.GetCompletedPayments(), NewSubscriptions: res.GetNewSubscriptions(),
		ActiveSubscriptions: res.GetActiveSubscriptions(), PostCreditsSold: res.GetPostCreditsSold(),
		ActiveSubscriptionsByPlan: map[string]int64{},
	}
	for _, p := range res.GetActiveSubscriptionsByPlan() {
		s.ActiveSubscriptionsByPlan[p.GetPlanSlug()] += p.GetCount()
	}
	return s, nil
}

func subscription(s *paymentv1.AdminSubscription) (domain.Subscription, error) {
	id, err := uuid.Parse(s.GetSubscriptionId())
	if err != nil {
		return domain.Subscription{}, rpcerr.BadResponse("subscription id")
	}
	org, err := uuid.Parse(s.GetOrganizationId())
	if err != nil {
		return domain.Subscription{}, rpcerr.BadResponse("organization id")
	}
	planID, err := uuid.Parse(s.GetPlanId())
	if err != nil {
		return domain.Subscription{}, rpcerr.BadResponse("plan id")
	}
	start, err := date(s.GetStartDate())
	if err != nil {
		return domain.Subscription{}, err
	}
	end, err := date(s.GetEndDate())
	if err != nil {
		return domain.Subscription{}, err
	}
	out := domain.Subscription{
		ID: id, OrganizationID: org, OrganizationName: opt(s.GetOrganizationName()), PlanID: planID,
		PlanName: s.GetPlanName(), PlanSlug: s.GetPlanSlug(), Status: s.GetStatus(), StartDate: start, EndDate: end,
		PostsUsed: s.GetPostsUsed(), PostsLimit: s.GetPostsLimit(),
		ActivatedAt: ts(s.GetActivatedAt()), CancelledAt: ts(s.GetCancelledAt()),
	}
	if t := ts(s.GetCreatedAt()); t != nil {
		out.CreatedAt = *t
	}
	return out, nil
}

func transaction(t *paymentv1.AdminTransaction) (domain.Transaction, error) {
	id, err := uuid.Parse(t.GetTransactionId())
	if err != nil {
		return domain.Transaction{}, rpcerr.BadResponse("transaction id")
	}
	inv, err := uuid.Parse(t.GetInvoiceId())
	if err != nil {
		return domain.Transaction{}, rpcerr.BadResponse("invoice id")
	}
	org, err := uuid.Parse(t.GetOrganizationId())
	if err != nil {
		return domain.Transaction{}, rpcerr.BadResponse("organization id")
	}
	out := domain.Transaction{
		ID: id, InvoiceID: inv, InvoiceNumber: t.GetInvoiceNumber(), OrganizationID: org,
		OrganizationName: opt(t.GetOrganizationName()), Purpose: t.GetPurpose(), PlanName: opt(t.GetPlanName()),
		AmountIDR: t.GetAmountIdr(), PaymentMethod: t.GetPaymentMethod(), Status: t.GetStatus(), ProcessedAt: ts(t.GetProcessedAt()),
	}
	if c := ts(t.GetCreatedAt()); c != nil {
		out.CreatedAt = *c
	}
	return out, nil
}

func plan(p *paymentv1.AdminPlan) (domain.Plan, error) {
	id, err := uuid.Parse(p.GetPlanId())
	if err != nil {
		return domain.Plan{}, rpcerr.BadResponse("plan id")
	}
	features := p.GetFeatures()
	if features == nil {
		features = []string{}
	}
	return domain.Plan{
		ID: id, Name: p.GetName(), Slug: p.GetSlug(), PriceIDR: p.GetPriceIdr(), DurationDays: p.GetDurationDays(),
		PostLimit: p.GetPostLimit(), IsFeaturedAllowed: p.GetIsFeaturedAllowed(), IsSponsoredAllowed: p.GetIsSponsoredAllowed(),
		HasAnalytics: p.GetHasAnalytics(), HasTalentPool: p.GetHasTalentPool(), Features: features,
		IsActive: p.GetIsActive(), ActiveSubscriptions: p.GetActiveSubscriptions(),
	}, nil
}

// date parses a YYYY-MM-DD day; empty is nil.
func date(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil, rpcerr.BadResponse("date")
	}
	return &d, nil
}

func optDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := domain.UTCDay(*t).Format(time.DateOnly)
	return &s
}

func optID(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

// opt maps the proto "empty means unset" convention to a nil pointer, in
// both directions.
func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ts(t *timestamppb.Timestamp) *time.Time {
	if t == nil {
		return nil
	}
	v := t.AsTime().UTC()
	return &v
}
