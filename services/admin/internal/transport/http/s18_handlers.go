package httptransport

import (
	"context"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// CreateReport implements POST /reports for any authenticated role
// (ADR-0030 §1).
func (s *Server) CreateReport(ctx context.Context, req gen.CreateReportRequestObject) (gen.CreateReportResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	r, err := s.svc.CreateReport(ctx, a, moderation.ReportInput{
		TargetType: string(b.TargetType), TargetID: b.TargetId, Reason: string(b.Reason), Description: b.Description,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateReport201JSONResponse{Success: true, Data: gen.Report{
		Id: r.ID, TargetType: gen.ReportTargetType(r.TargetType), TargetId: r.TargetID, Reason: gen.ReportReason(r.Reason),
		Description: r.Description, Status: gen.ReportStatus(r.Status), CreatedAt: r.CreatedAt,
	}}, nil
}

// AdminListReports implements FR-714.
func (s *Server) AdminListReports(ctx context.Context, req gen.AdminListReportsRequestObject) (gen.AdminListReportsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	res, err := s.svc.ListReports(ctx, a, domain.ReportFilter{Status: str(p.Status), TargetType: str(p.TargetType)}, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminReport, len(res.Items))
	for i, r := range res.Items {
		data[i] = adminReport(r)
	}
	return gen.AdminListReports200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminResolveReport implements FR-715.
func (s *Server) AdminResolveReport(ctx context.Context, req gen.AdminResolveReportRequestObject) (gen.AdminResolveReportResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	r, err := s.svc.ResolveReport(ctx, a, req.ReportId, moderation.ResolveInput{
		Action: domain.ReportAction(b.Action), Note: b.Note, DurationDays: b.DurationDays,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminResolveReport200JSONResponse{Success: true, Data: adminReport(r)}, nil
}

// AdminGetAnalytics implements FR-716.
func (s *Server) AdminGetAnalytics(ctx context.Context, req gen.AdminGetAnalyticsRequestObject) (gen.AdminGetAnalyticsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	res, err := s.stats.Analytics(ctx, a, domain.Metric(str(p.Metric)), day(p.StartDate), day(p.EndDate))
	if err != nil {
		return nil, mapErr(err)
	}
	series := make([]gen.AnalyticsPoint, len(res.Series))
	for i, pt := range res.Series {
		series[i] = gen.AnalyticsPoint{Date: openapi_types.Date{Time: pt.Date}, Value: pt.Value}
	}
	return gen.AdminGetAnalytics200JSONResponse{Success: true, Data: gen.PlatformAnalytics{
		Metric: gen.AnalyticsMetric(res.Metric), StartDate: openapi_types.Date{Time: res.StartDate},
		EndDate: openapi_types.Date{Time: res.EndDate}, Total: res.Total, Series: series,
	}}, nil
}

// AdminListSubscriptions implements FR-717.
func (s *Server) AdminListSubscriptions(ctx context.Context, req gen.AdminListSubscriptionsRequestObject) (gen.AdminListSubscriptionsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	f := domain.SubscriptionFilter{Status: str(p.Status), PlanID: id(p.PlanId), OrganizationID: id(p.OrganizationId)}
	res, err := s.billing.ListSubscriptions(ctx, a, f, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminSubscription, len(res.Items))
	for i, x := range res.Items {
		data[i] = gen.AdminSubscription{
			Id: x.ID, OrganizationId: x.OrganizationID, OrganizationName: x.OrganizationName, PlanId: x.PlanID,
			PlanName: x.PlanName, PlanSlug: x.PlanSlug, Status: gen.AdminSubscriptionStatus(x.Status),
			StartDate: date(x.StartDate), EndDate: date(x.EndDate), PostsUsed: x.PostsUsed, PostsLimit: x.PostsLimit,
			ActivatedAt: x.ActivatedAt, CancelledAt: x.CancelledAt, CreatedAt: x.CreatedAt,
		}
	}
	return gen.AdminListSubscriptions200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminListTransactions implements FR-718.
func (s *Server) AdminListTransactions(ctx context.Context, req gen.AdminListTransactionsRequestObject) (gen.AdminListTransactionsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	f := domain.TransactionFilter{
		Status: str(p.Status), PaymentMethod: str(p.PaymentMethod), OrganizationID: id(p.OrganizationId),
		From: day(p.From), To: day(p.To),
	}
	res, err := s.billing.ListTransactions(ctx, a, f, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminTransaction, len(res.Items))
	for i, x := range res.Items {
		data[i] = gen.AdminTransaction{
			Id: x.ID, InvoiceId: x.InvoiceID, InvoiceNumber: x.InvoiceNumber, OrganizationId: x.OrganizationID,
			OrganizationName: x.OrganizationName, Purpose: gen.AdminTransactionPurpose(x.Purpose), PlanName: x.PlanName,
			AmountIdr: x.AmountIDR, PaymentMethod: gen.AdminPaymentMethod(x.PaymentMethod), Status: gen.AdminTransactionStatus(x.Status),
			ProcessedAt: x.ProcessedAt, CreatedAt: x.CreatedAt,
		}
	}
	return gen.AdminListTransactions200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminListPlans implements FR-719.
func (s *Server) AdminListPlans(ctx context.Context, _ gen.AdminListPlansRequestObject) (gen.AdminListPlansResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	plans, err := s.billing.ListPlans(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminPlan, len(plans))
	for i, p := range plans {
		data[i] = plan(p)
	}
	return gen.AdminListPlans200JSONResponse{Success: true, Data: data}, nil
}

// AdminCreatePlan implements FR-719.
func (s *Server) AdminCreatePlan(ctx context.Context, req gen.AdminCreatePlanRequestObject) (gen.AdminCreatePlanResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	p, err := s.billing.CreatePlan(ctx, a, domain.PlanInput{
		Name: &b.Name, Slug: &b.Slug, PriceIDR: &b.PriceIdr, DurationDays: &b.DurationDays, PostLimit: &b.PostLimit,
		IsFeaturedAllowed: b.IsFeaturedAllowed, IsSponsoredAllowed: b.IsSponsoredAllowed, HasAnalytics: b.HasAnalytics,
		HasTalentPool: b.HasTalentPool, Features: b.Features, IsActive: b.IsActive,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminCreatePlan201JSONResponse{Success: true, Data: plan(p)}, nil
}

// AdminUpdatePlan implements FR-719.
func (s *Server) AdminUpdatePlan(ctx context.Context, req gen.AdminUpdatePlanRequestObject) (gen.AdminUpdatePlanResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	p, err := s.billing.UpdatePlan(ctx, a, req.PlanId, domain.PlanInput{
		Name: b.Name, Slug: b.Slug, PriceIDR: b.PriceIdr, DurationDays: b.DurationDays, PostLimit: b.PostLimit,
		IsFeaturedAllowed: b.IsFeaturedAllowed, IsSponsoredAllowed: b.IsSponsoredAllowed, HasAnalytics: b.HasAnalytics,
		HasTalentPool: b.HasTalentPool, Features: b.Features, IsActive: b.IsActive,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminUpdatePlan200JSONResponse{Success: true, Data: plan(p)}, nil
}

// AdminDeletePlan implements FR-719.
func (s *Server) AdminDeletePlan(ctx context.Context, req gen.AdminDeletePlanRequestObject) (gen.AdminDeletePlanResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	d, err := s.billing.DeletePlan(ctx, a, req.PlanId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminDeletePlan200JSONResponse{Success: true, Data: gen.DeletePlanResult{Id: d.ID, Deleted: d.Deleted, IsActive: d.IsActive}}, nil
}

// AdminListContent implements FR-720.
func (s *Server) AdminListContent(ctx context.Context, req gen.AdminListContentRequestObject) (gen.AdminListContentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	res, err := s.cms.List(ctx, a, domain.ContentFilter{Type: str(p.Type), Status: str(p.Status), Query: str(p.Q)}, page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.AdminContentSummary, len(res.Items))
	for i, c := range res.Items {
		data[i] = gen.AdminContentSummary{
			Id: c.ID, Slug: c.Slug, Title: c.Title, Type: gen.ContentType(c.Type), Status: gen.ContentStatus(c.Status),
			ParentId: c.ParentID, Metadata: contentMetadata(c.Metadata), AuthorId: c.AuthorID, PublishedAt: c.PublishedAt,
			CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		}
	}
	return gen.AdminListContent200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// AdminCreateContent implements FR-720.
func (s *Server) AdminCreateContent(ctx context.Context, req gen.AdminCreateContentRequestObject) (gen.AdminCreateContentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	typ := string(b.Type)
	in := domain.ContentInput{
		Slug: &b.Slug, Title: &b.Title, Body: &b.Body, Type: &typ, Metadata: metadataIn(b.Metadata), ParentID: id(b.ParentId),
	}
	if b.Status != nil {
		st := string(*b.Status)
		in.Status = &st
	}
	c, err := s.cms.Create(ctx, a, in)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminCreateContent201JSONResponse{Success: true, Data: content(c)}, nil
}

// AdminGetContent implements FR-720.
func (s *Server) AdminGetContent(ctx context.Context, req gen.AdminGetContentRequestObject) (gen.AdminGetContentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.cms.Get(ctx, a, req.ContentId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminGetContent200JSONResponse{Success: true, Data: content(c)}, nil
}

// AdminUpdateContent implements FR-720: parent_id null removes the parent,
// an absent parent_id keeps it.
func (s *Server) AdminUpdateContent(ctx context.Context, req gen.AdminUpdateContentRequestObject) (gen.AdminUpdateContentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	in := domain.ContentInput{Slug: b.Slug, Title: b.Title, Body: b.Body, Metadata: metadataIn(b.Metadata)}
	if b.Type != nil {
		t := string(*b.Type)
		in.Type = &t
	}
	if b.Status != nil {
		st := string(*b.Status)
		in.Status = &st
	}
	if b.ParentId.IsSpecified() {
		in.ParentSet = true
		if !b.ParentId.IsNull() {
			p := b.ParentId.MustGet()
			in.ParentID = &p
		}
	}
	c, err := s.cms.Update(ctx, a, req.ContentId, in)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminUpdateContent200JSONResponse{Success: true, Data: content(c)}, nil
}

// AdminDeleteContent implements FR-720 (soft delete).
func (s *Server) AdminDeleteContent(ctx context.Context, req gen.AdminDeleteContentRequestObject) (gen.AdminDeleteContentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.cms.Delete(ctx, a, req.ContentId); err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminDeleteContent204Response{}, nil
}

// AdminPublishContent implements FR-720.
func (s *Server) AdminPublishContent(ctx context.Context, req gen.AdminPublishContentRequestObject) (gen.AdminPublishContentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	c, err := s.cms.Publish(ctx, a, req.ContentId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AdminPublishContent200JSONResponse{Success: true, Data: content(c)}, nil
}

func adminReport(r domain.ReportView) gen.AdminReport {
	return gen.AdminReport{
		Id: r.ID, ReporterId: r.ReporterID, TargetType: gen.ReportTargetType(r.TargetType), TargetId: r.TargetID,
		Reason: gen.ReportReason(r.Reason), Description: r.Description, Status: gen.ReportStatus(r.Status),
		ResolvedBy: r.ResolvedBy, ResolutionNote: r.ResolutionNote, ResolvedAt: r.ResolvedAt,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		TargetLabel: r.Target.Label, TargetRef: r.Target.Ref, TargetResolution: gen.ReportTargetResolution(r.Target.Resolution),
	}
}

func plan(p domain.Plan) gen.AdminPlan {
	return gen.AdminPlan{
		Id: p.ID, Name: p.Name, Slug: p.Slug, PriceIdr: p.PriceIDR, DurationDays: p.DurationDays, PostLimit: p.PostLimit,
		IsFeaturedAllowed: p.IsFeaturedAllowed, IsSponsoredAllowed: p.IsSponsoredAllowed, HasAnalytics: p.HasAnalytics,
		HasTalentPool: p.HasTalentPool, Features: nonNil(p.Features), IsActive: p.IsActive, ActiveSubscriptions: p.ActiveSubscriptions,
	}
}

func content(c domain.Content) gen.AdminContent {
	return gen.AdminContent{
		Id: c.ID, Slug: c.Slug, Title: c.Title, Body: c.Body, Type: gen.ContentType(c.Type), Status: gen.ContentStatus(c.Status),
		ParentId: c.ParentID, Metadata: contentMetadata(c.Metadata), AuthorId: c.AuthorID, PublishedAt: c.PublishedAt,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func contentMetadata(m domain.ContentMetadata) gen.ContentMetadata {
	return gen.ContentMetadata{SeoTitle: m.SEOTitle, SeoDescription: m.SEODescription, OgImage: m.OGImage, Category: category(m.Category)}
}

func metadataIn(m *gen.ContentMetadata) *domain.ContentMetadata {
	if m == nil {
		return nil
	}
	var cat *string
	if m.Category != nil {
		c := string(*m.Category)
		cat = &c
	}
	return &domain.ContentMetadata{SEOTitle: m.SeoTitle, SEODescription: m.SeoDescription, OGImage: m.OgImage, Category: cat}
}

func id(p *openapi_types.UUID) *uuid.UUID {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// day turns a query date into a UTC day; unset is nil.
func day(d *openapi_types.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := domain.UTCDay(d.Time)
	return &t
}

func date(t *time.Time) *openapi_types.Date {
	if t == nil {
		return nil
	}
	return &openapi_types.Date{Time: *t}
}
