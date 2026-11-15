package grpctransport

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// ErrorInfo reasons of a FailedPrecondition from PaymentAdminService
// (admin.proto, API.md §13.2).
const (
	ReasonPlanInUse     = "PLAN_IN_USE"
	ReasonPlanProtected = "PLAN_PROTECTED"
	errorDomain         = "payment.findme"
)

// AdminServer implements paymentv1.PaymentAdminServiceServer (ADR-0030 §7).
// The allowlist admits Admin only, which is trusted for the role check.
type AdminServer struct {
	paymentv1.UnimplementedPaymentAdminServiceServer
	svc *admin.Service
}

// NewAdminServer builds the PaymentAdminService server.
func NewAdminServer(svc *admin.Service) *AdminServer {
	return &AdminServer{svc: svc}
}

// withReason builds a status carrying a google.rpc.ErrorInfo detail.
func withReason(c codes.Code, msg, reason string) error {
	st := status.New(c, msg)
	info := &errdetails.ErrorInfo{Reason: reason, Domain: errorDomain}
	if d, err := st.WithDetails(info); err == nil {
		return d.Err()
	}
	return st.Err()
}

// adminStatus maps the admin use-case errors: a malformed request is
// InvalidArgument (with a BadRequest detail naming the fields), an unknown
// plan NotFound, a slug of another plan AlreadyExists, and a plan in use or
// protected FailedPrecondition with its ErrorInfo reason.
func adminStatus(err error) error {
	var v *domain.ValidationError
	switch {
	case errors.As(err, &v):
		st := status.New(codes.InvalidArgument, v.Error())
		br := &errdetails.BadRequest{}
		for _, f := range v.Fields {
			br.FieldViolations = append(br.FieldViolations, &errdetails.BadRequest_FieldViolation{Field: f.Field, Description: f.Code})
		}
		if d, derr := st.WithDetails(br); derr == nil {
			return d.Err()
		}
		return st.Err()
	case errors.Is(err, domain.ErrNotFound):
		return grpcx.ToStatus(grpcx.ErrNotFound)
	case errors.Is(err, domain.ErrSlugTaken):
		return status.Error(codes.AlreadyExists, "plan slug already taken")
	case errors.Is(err, domain.ErrPlanInUse):
		return withReason(codes.FailedPrecondition, "plan in use by a subscription", ReasonPlanInUse)
	case errors.Is(err, domain.ErrPlanProtected):
		return withReason(codes.FailedPrecondition, "the campus partnership plan cannot be changed", ReasonPlanProtected)
	}
	return grpcx.ToStatus(err)
}

// checkAdmin requires the acting admin's ID; Payment records it nowhere.
func checkAdmin(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return adminStatus(domain.Invalid("admin_user_id", domain.CodeInvalidValue))
	}
	return nil
}

func pageResponse(next string) *commonv1.PageResponse {
	r := &commonv1.PageResponse{}
	r.SetNextPageToken(next)
	return r
}

func setTime(set func(*timestamppb.Timestamp), t *time.Time) {
	if t != nil {
		set(timestamppb.New(*t))
	}
}

// setNonEmpty leaves a field unset for an empty value (admin.proto: empty
// means not set).
func setNonEmpty(set func(string), v string) {
	if v != "" {
		set(v)
	}
}

func setDay(set func(string), t *time.Time) {
	if t != nil {
		set(t.UTC().Format(time.DateOnly))
	}
}

func toAdminSubscription(r admin.SubscriptionRow) *paymentv1.AdminSubscription {
	s := r.Subscription
	m := &paymentv1.AdminSubscription{}
	m.SetSubscriptionId(s.ID.String())
	m.SetOrganizationId(s.OrganizationID.String())
	setNonEmpty(m.SetOrganizationName, r.OrganizationName)
	m.SetPlanId(s.Plan.ID.String())
	m.SetPlanName(s.Plan.Name)
	m.SetPlanSlug(s.Plan.Slug)
	m.SetStatus(string(s.Status))
	setDay(m.SetStartDate, s.StartDate)
	setDay(m.SetEndDate, s.EndDate)
	m.SetPostsUsed(s.PostsUsed)
	m.SetPostsLimit(s.PostsLimit)
	setTime(m.SetActivatedAt, s.ActivatedAt)
	setTime(m.SetCancelledAt, s.CancelledAt)
	m.SetCreatedAt(timestamppb.New(s.CreatedAt))
	return m
}

func toAdminTransaction(r admin.TransactionRow) *paymentv1.AdminTransaction {
	m := &paymentv1.AdminTransaction{}
	m.SetTransactionId(r.ID.String())
	m.SetInvoiceId(r.InvoiceID.String())
	m.SetInvoiceNumber(r.InvoiceNumber)
	m.SetOrganizationId(r.OrganizationID.String())
	setNonEmpty(m.SetOrganizationName, r.OrganizationName)
	m.SetPurpose(string(r.Purpose))
	if r.PlanName != nil {
		m.SetPlanName(*r.PlanName)
	}
	m.SetAmountIdr(r.AmountIDR)
	m.SetPaymentMethod(r.PaymentMethod)
	m.SetStatus(r.Status)
	setTime(m.SetProcessedAt, r.ProcessedAt)
	m.SetCreatedAt(timestamppb.New(r.CreatedAt))
	return m
}

func toAdminPlan(r admin.PlanRow) *paymentv1.AdminPlan {
	p := r.Plan
	m := &paymentv1.AdminPlan{}
	m.SetPlanId(p.ID.String())
	m.SetName(p.Name)
	m.SetSlug(p.Slug)
	m.SetPriceIdr(p.PriceIDR)
	m.SetDurationDays(p.DurationDays)
	m.SetPostLimit(p.PostLimit)
	m.SetIsFeaturedAllowed(p.FeaturedAllowed)
	m.SetIsSponsoredAllowed(p.SponsoredAllowed)
	m.SetHasAnalytics(p.HasAnalytics)
	m.SetHasTalentPool(p.HasTalentPool)
	m.SetFeatures(p.Features)
	m.SetIsActive(p.Active)
	m.SetActiveSubscriptions(r.ActiveSubscriptions)
	return m
}

// GetAllSubscriptions implements FR-717.
func (s *AdminServer) GetAllSubscriptions(ctx context.Context, req *paymentv1.GetAllSubscriptionsRequest) (*paymentv1.GetAllSubscriptionsResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	page, err := s.svc.ListSubscriptions(ctx, admin.SubscriptionQuery{
		Status: req.GetStatus(), PlanID: req.GetPlanId(), OrganizationID: req.GetOrganizationId(),
		PageToken: req.GetPage().GetPageToken(), PageSize: req.GetPage().GetPageSize(),
	})
	if err != nil {
		return nil, adminStatus(err)
	}
	out := make([]*paymentv1.AdminSubscription, len(page.Items))
	for i, r := range page.Items {
		out[i] = toAdminSubscription(r)
	}
	res := &paymentv1.GetAllSubscriptionsResponse{}
	res.SetSubscriptions(out)
	res.SetPage(pageResponse(page.Next))
	res.SetTotal(page.Total)
	return res, nil
}

// GetAllTransactions implements FR-718.
func (s *AdminServer) GetAllTransactions(ctx context.Context, req *paymentv1.GetAllTransactionsRequest) (*paymentv1.GetAllTransactionsResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	page, err := s.svc.ListTransactions(ctx, admin.TransactionQuery{
		Status: req.GetStatus(), PaymentMethod: req.GetPaymentMethod(), OrganizationID: req.GetOrganizationId(),
		From: req.GetFromDate(), To: req.GetToDate(),
		PageToken: req.GetPage().GetPageToken(), PageSize: req.GetPage().GetPageSize(),
	})
	if err != nil {
		return nil, adminStatus(err)
	}
	out := make([]*paymentv1.AdminTransaction, len(page.Items))
	for i, r := range page.Items {
		out[i] = toAdminTransaction(r)
	}
	res := &paymentv1.GetAllTransactionsResponse{}
	res.SetTransactions(out)
	res.SetPage(pageResponse(page.Next))
	res.SetTotal(page.Total)
	return res, nil
}

// GetAllPlans implements FR-719.
func (s *AdminServer) GetAllPlans(ctx context.Context, req *paymentv1.GetAllPlansRequest) (*paymentv1.GetAllPlansResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	plans, err := s.svc.Plans(ctx)
	if err != nil {
		return nil, adminStatus(err)
	}
	out := make([]*paymentv1.AdminPlan, len(plans))
	for i, p := range plans {
		out[i] = toAdminPlan(p)
	}
	res := &paymentv1.GetAllPlansResponse{}
	res.SetPlans(out)
	return res, nil
}

// CreatePlan implements FR-719.
func (s *AdminServer) CreatePlan(ctx context.Context, req *paymentv1.CreatePlanRequest) (*paymentv1.CreatePlanResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	p, err := s.svc.CreatePlan(ctx, admin.PlanInput{
		Name: req.GetName(), Slug: req.GetSlug(), PriceIDR: req.GetPriceIdr(), DurationDays: req.GetDurationDays(),
		PostLimit: req.GetPostLimit(), FeaturedAllowed: req.GetIsFeaturedAllowed(), SponsoredAllowed: req.GetIsSponsoredAllowed(),
		HasAnalytics: req.GetHasAnalytics(), HasTalentPool: req.GetHasTalentPool(), Features: req.GetFeatures(),
		Active: req.GetIsActive(),
	})
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &paymentv1.CreatePlanResponse{}
	res.SetPlan(toAdminPlan(p))
	return res, nil
}

// present returns a pointer to v when has is true.
func present[T any](has bool, v T) *T {
	if !has {
		return nil
	}
	return &v
}

// UpdatePlan implements FR-719: only the fields that are set change.
func (s *AdminServer) UpdatePlan(ctx context.Context, req *paymentv1.UpdatePlanRequest) (*paymentv1.UpdatePlanResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	pt := admin.PlanPatch{
		Name:             present(req.HasName(), req.GetName()),
		Slug:             present(req.HasSlug(), req.GetSlug()),
		PriceIDR:         present(req.HasPriceIdr(), req.GetPriceIdr()),
		DurationDays:     present(req.HasDurationDays(), req.GetDurationDays()),
		PostLimit:        present(req.HasPostLimit(), req.GetPostLimit()),
		FeaturedAllowed:  present(req.HasIsFeaturedAllowed(), req.GetIsFeaturedAllowed()),
		SponsoredAllowed: present(req.HasIsSponsoredAllowed(), req.GetIsSponsoredAllowed()),
		HasAnalytics:     present(req.HasHasAnalytics(), req.GetHasAnalytics()),
		HasTalentPool:    present(req.HasHasTalentPool(), req.GetHasTalentPool()),
		Active:           present(req.HasIsActive(), req.GetIsActive()),
	}
	if req.HasFeatures() {
		items := req.GetFeatures().GetItems()
		if items == nil {
			items = []string{}
		}
		pt.Features = &items
	}
	p, err := s.svc.UpdatePlan(ctx, req.GetPlanId(), pt)
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &paymentv1.UpdatePlanResponse{}
	res.SetPlan(toAdminPlan(p))
	return res, nil
}

// DeletePlan implements FR-719.
func (s *AdminServer) DeletePlan(ctx context.Context, req *paymentv1.DeletePlanRequest) (*paymentv1.DeletePlanResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	r, err := s.svc.DeletePlan(ctx, req.GetPlanId())
	if err != nil {
		return nil, adminStatus(err)
	}
	res := &paymentv1.DeletePlanResponse{}
	res.SetPlanId(r.ID.String())
	res.SetDeleted(r.Deleted)
	res.SetIsActive(r.Active)
	return res, nil
}

// GetDailyStats implements FR-722 (ADR-0030 §7).
func (s *AdminServer) GetDailyStats(ctx context.Context, req *paymentv1.GetDailyStatsRequest) (*paymentv1.GetDailyStatsResponse, error) {
	if err := checkAdmin(req.GetAdminUserId()); err != nil {
		return nil, err
	}
	st, err := s.svc.DailyStats(ctx, req.GetDate())
	if err != nil {
		return nil, adminStatus(err)
	}
	byPlan := make([]*paymentv1.PlanCount, len(st.ActiveByPlan))
	for i, c := range st.ActiveByPlan {
		m := &paymentv1.PlanCount{}
		m.SetPlanSlug(c.Slug)
		m.SetCount(c.Count)
		byPlan[i] = m
	}
	res := &paymentv1.GetDailyStatsResponse{}
	res.SetRevenueIdr(st.RevenueIDR)
	res.SetCompletedPayments(st.CompletedPayments)
	res.SetNewSubscriptions(st.NewSubscriptions)
	res.SetActiveSubscriptions(st.ActiveSubscriptions)
	res.SetActiveSubscriptionsByPlan(byPlan)
	res.SetPostCreditsSold(st.PostCreditsSold)
	return res, nil
}
