package httptransport

import (
	"context"
	"math"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http/gen"
)

func date(t *time.Time) *openapi_types.Date {
	if t == nil {
		return nil
	}
	return &openapi_types.Date{Time: *t}
}

// int32Of clamps n to the int32 range of the contract.
func int32Of(n int64) int32 {
	switch {
	case n > math.MaxInt32:
		return math.MaxInt32
	case n < math.MinInt32:
		return math.MinInt32
	}
	return int32(n)
}

func pageMeta(page, perPage int, total int64) gen.PageMeta {
	pages := (total + int64(perPage) - 1) / int64(perPage)
	return gen.PageMeta{Page: int32Of(int64(page)), PerPage: int32Of(int64(perPage)), Total: total, TotalPages: int32Of(pages)}
}

func pageArg(p *int32) int {
	if p == nil {
		return 0
	}
	return int(*p)
}

func toPlan(p domain.Plan) gen.Plan {
	return gen.Plan{
		Id: p.ID, Name: p.Name, Slug: p.Slug, PriceIdr: p.PriceIDR, DurationDays: p.DurationDays, PostLimit: p.PostLimit,
		IsFeaturedAllowed: p.FeaturedAllowed, IsSponsoredAllowed: p.SponsoredAllowed, HasAnalytics: p.HasAnalytics,
		HasTalentPool: p.HasTalentPool, Features: p.Features,
	}
}

func toPlanRef(p domain.Plan) gen.PlanRef {
	return gen.PlanRef{
		Id: p.ID, Name: p.Name, Slug: p.Slug, IsFeaturedAllowed: p.FeaturedAllowed,
		IsSponsoredAllowed: p.SponsoredAllowed, HasAnalytics: p.HasAnalytics, HasTalentPool: p.HasTalentPool,
	}
}

func toSubscription(v billing.SubscriptionView) gen.Subscription {
	return gen.Subscription{
		Id: v.ID, Plan: toPlanRef(v.Plan), Status: gen.SubscriptionStatus(v.APIStatus),
		StartDate: date(v.StartDate), EndDate: date(v.EndDate), PostsUsed: v.PostsUsed,
		PostsLimit: v.PostsLimit, PostsRemaining: v.PostsRemaining(),
	}
}

// ListPlans implements FR-501.
func (s *Server) ListPlans(ctx context.Context, _ gen.ListPlansRequestObject) (gen.ListPlansResponseObject, error) {
	plans, err := s.svc.Plans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]gen.Plan, len(plans))
	for i, p := range plans {
		out[i] = toPlan(p)
	}
	return gen.ListPlans200JSONResponse{Success: true, Data: out}, nil
}

// GetSubscription implements FR-508 and FR-518.
func (s *Server) GetSubscription(ctx context.Context, _ gen.GetSubscriptionRequestObject) (gen.GetSubscriptionResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	cur, err := s.svc.CurrentSubscription(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := gen.GetSubscription200JSONResponse{Success: true, Meta: gen.SubscriptionMeta{TrialAvailable: cur.TrialAvailable}}
	if v := cur.Subscription; v != nil {
		sub := gen.NullableSubscription(toSubscription(*v))
		resp.Data = &sub
	}
	return resp, nil
}

// Subscribe implements FR-502 and FR-503.
func (s *Server) Subscribe(ctx context.Context, req gen.SubscribeRequestObject) (gen.SubscribeResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.svc.Subscribe(ctx, a, req.Body.PlanId, req.Params.IdempotencyKey)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.Subscribe201JSONResponse{Success: true, Data: gen.SubscribeResult{
		SubscriptionId: *c.SubscriptionID, InvoiceId: c.InvoiceID, InvoiceNumber: c.InvoiceNumber,
		AmountIdr: c.AmountIDR, CheckoutUrl: c.CheckoutURL, Status: gen.CheckoutStatus(c.Status),
	}}, nil
}

// StartTrial implements FR-512 and FR-513.
func (s *Server) StartTrial(ctx context.Context, req gen.StartTrialRequestObject) (gen.StartTrialResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	t, err := s.svc.StartTrial(ctx, a, req.Body.PlanId)
	if err != nil {
		return nil, mapErr(err)
	}
	sub := t.Subscription
	return gen.StartTrial201JSONResponse{Success: true, Message: ptr("Free trial started"), Data: gen.TrialResult{
		TrialId: t.TrialID, SubscriptionId: sub.ID, StartDate: *date(sub.StartDate), EndDate: *date(sub.EndDate),
		PostsLimit: sub.PostsLimit, PostsUsed: sub.PostsUsed,
	}}, nil
}

// CancelSubscription implements FR-511.
func (s *Server) CancelSubscription(ctx context.Context, _ gen.CancelSubscriptionRequestObject) (gen.CancelSubscriptionResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.CancelSubscription(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CancelSubscription200JSONResponse{Success: true, Data: toSubscription(v)}, nil
}

func toInvoiceSummary(i domain.Invoice) gen.InvoiceSummary {
	return gen.InvoiceSummary{
		Id: i.ID, InvoiceNumber: i.Number, Purpose: gen.InvoicePurpose(i.Purpose()), PlanName: i.PlanName,
		Quantity: i.Quantity, AmountIdr: i.AmountIDR, Currency: gen.InvoiceSummaryCurrency(i.Currency),
		Status: gen.InvoiceStatus(i.Status), CheckoutUrl: i.PublicCheckoutURL(), DueDate: date(i.DueDate),
		PaidAt: i.PaidAt, CreatedAt: i.CreatedAt,
	}
}

// ListInvoices implements FR-509.
func (s *Server) ListInvoices(ctx context.Context, req gen.ListInvoicesRequestObject) (gen.ListInvoicesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	page, err := s.svc.Invoices(ctx, a, pageArg(req.Params.Page), pageArg(req.Params.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.InvoiceSummary, len(page.Items))
	for i, inv := range page.Items {
		items[i] = toInvoiceSummary(inv)
	}
	return gen.ListInvoices200JSONResponse{Success: true, Data: items, Meta: pageMeta(page.Page, page.PerPage, page.Total)}, nil
}

// GetInvoice implements FR-510.
func (s *Server) GetInvoice(ctx context.Context, req gen.GetInvoiceRequestObject) (gen.GetInvoiceResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	d, err := s.svc.Invoice(ctx, a, req.InvoiceId)
	if err != nil {
		return nil, mapErr(err)
	}
	i := d.Invoice
	out := gen.InvoiceDetail{
		Id: i.ID, InvoiceNumber: i.Number, Purpose: gen.InvoicePurpose(i.Purpose()), AmountIdr: i.AmountIDR,
		Currency: gen.InvoiceDetailCurrency(i.Currency), Status: gen.InvoiceStatus(i.Status),
		CheckoutUrl: i.PublicCheckoutURL(), DueDate: date(i.DueDate), PaidAt: i.PaidAt, CreatedAt: i.CreatedAt,
		Transactions: make([]gen.Transaction, len(d.Transactions)),
	}
	if i.SubscriptionID != nil {
		name := ""
		if i.PlanName != nil {
			name = *i.PlanName
		}
		out.Subscription = &gen.InvoiceSubscriptionRef{Id: *i.SubscriptionID, PlanName: name}
	}
	if i.PostPurchaseID != nil {
		var q int32
		if i.Quantity != nil {
			q = *i.Quantity
		}
		out.PostPurchase = &gen.InvoicePostPurchaseRef{Id: *i.PostPurchaseID, Quantity: q}
	}
	for k, t := range d.Transactions {
		out.Transactions[k] = gen.Transaction{
			Id: t.ID, PaymentMethod: gen.TransactionPaymentMethod(t.Method), Status: gen.TransactionStatus(t.Status),
			AmountIdr: t.AmountIDR, ProcessedAt: t.ProcessedAt,
		}
	}
	return gen.GetInvoice200JSONResponse{Success: true, Data: out}, nil
}

// GetPostCreditPricing implements FR-519.
func (s *Server) GetPostCreditPricing(_ context.Context, _ gen.GetPostCreditPricingRequestObject) (gen.GetPostCreditPricingResponseObject, error) {
	return gen.GetPostCreditPricing200JSONResponse{Success: true, Data: gen.PostCreditPricing{
		UnitPriceIdr: s.svc.PostCreditPrice(), Currency: gen.PostCreditPricingCurrency(domain.Currency),
		MinQuantity: domain.MinCredits, MaxQuantity: domain.MaxCredits,
	}}, nil
}

// PurchasePostCredits implements FR-520.
func (s *Server) PurchasePostCredits(ctx context.Context, req gen.PurchasePostCreditsRequestObject) (gen.PurchasePostCreditsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.svc.PurchaseCredits(ctx, a, req.Body.Quantity, req.Params.IdempotencyKey)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.PurchasePostCredits201JSONResponse{Success: true, Data: gen.PostPurchaseCheckout{
		PostPurchaseId: *c.PostPurchaseID, InvoiceId: c.InvoiceID, InvoiceNumber: c.InvoiceNumber,
		AmountIdr: c.AmountIDR, CheckoutUrl: c.CheckoutURL, Status: gen.CheckoutStatus(c.Status),
	}}, nil
}

// ListPostPurchases implements FR-519 and FR-521.
func (s *Server) ListPostPurchases(ctx context.Context, req gen.ListPostPurchasesRequestObject) (gen.ListPostPurchasesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	page, err := s.svc.PostPurchases(ctx, a, pageArg(req.Params.Page), pageArg(req.Params.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.PostPurchase, len(page.Items))
	for i, p := range page.Items {
		items[i] = gen.PostPurchase{
			Id: p.ID, Quantity: p.Quantity, PostsUsed: p.PostsUsed, Remaining: p.Remaining(),
			UnitPriceIdr: p.UnitPriceIDR, TotalAmountIdr: p.TotalIDR, Status: gen.PostPurchaseStatus(p.Status),
			ActivatedAt: p.ActivatedAt, CreatedAt: p.CreatedAt,
		}
	}
	m := pageMeta(page.Page.Page, page.PerPage, page.Total)
	return gen.ListPostPurchases200JSONResponse{Success: true, Data: items, Meta: gen.PostPurchaseListMeta{
		Page: m.Page, PerPage: m.PerPage, Total: m.Total, TotalPages: m.TotalPages, CreditsRemaining: page.CreditsRemaining,
	}}, nil
}

func ptr[T any](v T) *T { return &v }
