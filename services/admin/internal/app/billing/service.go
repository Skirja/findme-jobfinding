package billing

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Plan limits (ADR-0030 §7, API.md §10.7).
const (
	maxPlanNameLen    = 50
	maxPlanSlugLen    = 50
	maxPlanPrice      = 1_000_000_000
	maxPlanDuration   = 3650
	maxPlanPostLimit  = 100_000
	maxPlanFeatures   = 20
	maxPlanFeatureLen = 100
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Service runs the billing administration use cases.
type Service struct{ pay Payment }

// New builds a Service.
func New(p Payment) *Service { return &Service{pay: p} }

func authorize(a domain.Actor) error {
	if a.Role != domain.RoleAdmin {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// ListSubscriptions implements FR-717.
func (s *Service) ListSubscriptions(ctx context.Context, a domain.Actor, f domain.SubscriptionFilter, p domain.PageRequest) (domain.Page[domain.Subscription], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.Subscription]{}, err
	}
	p = p.Normalize()
	items, total, err := s.pay.ListSubscriptions(ctx, a.UserID, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.Subscription]{}, err
	}
	return domain.Page[domain.Subscription]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// ListTransactions implements FR-718; from after to is 422.
func (s *Service) ListTransactions(ctx context.Context, a domain.Actor, f domain.TransactionFilter, p domain.PageRequest) (domain.Page[domain.Transaction], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.Transaction]{}, err
	}
	if f.From != nil && f.To != nil && domain.UTCDay(*f.From).After(domain.UTCDay(*f.To)) {
		return domain.Page[domain.Transaction]{}, &domain.FieldError{Field: "from", Code: domain.CodeInvalid}
	}
	p = p.Normalize()
	items, total, err := s.pay.ListTransactions(ctx, a.UserID, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.Transaction]{}, err
	}
	return domain.Page[domain.Transaction]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// ListPlans implements FR-719: every plan, active or not.
func (s *Service) ListPlans(ctx context.Context, a domain.Actor) ([]domain.Plan, error) {
	if err := authorize(a); err != nil {
		return nil, err
	}
	return s.pay.ListPlans(ctx, a.UserID)
}

// CreatePlan implements FR-719: name, slug, price, duration and post limit
// are required; the feature flags default to false, features to none and
// is_active to true.
func (s *Service) CreatePlan(ctx context.Context, a domain.Actor, in domain.PlanInput) (domain.Plan, error) {
	if err := authorize(a); err != nil {
		return domain.Plan{}, err
	}
	required := map[string]bool{
		"name": in.Name == nil, "slug": in.Slug == nil, "price_idr": in.PriceIDR == nil,
		"duration_days": in.DurationDays == nil, "post_limit": in.PostLimit == nil,
	}
	for _, f := range []string{"name", "slug", "price_idr", "duration_days", "post_limit"} {
		if required[f] {
			return domain.Plan{}, &domain.FieldError{Field: f, Code: domain.CodeRequired}
		}
	}
	in, err := checkPlan(in)
	if err != nil {
		return domain.Plan{}, err
	}
	no, yes := false, true
	for _, f := range []**bool{&in.IsFeaturedAllowed, &in.IsSponsoredAllowed, &in.HasAnalytics, &in.HasTalentPool} {
		if *f == nil {
			*f = &no
		}
	}
	if in.IsActive == nil {
		in.IsActive = &yes
	}
	if in.Features == nil {
		in.Features = &[]string{}
	}
	return s.pay.CreatePlan(ctx, a.UserID, in)
}

// UpdatePlan implements FR-719: only the fields set change, with the
// create rules. Payment refuses the campus partnership plan.
func (s *Service) UpdatePlan(ctx context.Context, a domain.Actor, id uuid.UUID, in domain.PlanInput) (domain.Plan, error) {
	if err := authorize(a); err != nil {
		return domain.Plan{}, err
	}
	in, err := checkPlan(in)
	if err != nil {
		return domain.Plan{}, err
	}
	return s.pay.UpdatePlan(ctx, a.UserID, id, in)
}

// DeletePlan implements FR-719: Payment deletes or deactivates the plan.
func (s *Service) DeletePlan(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.PlanDeletion, error) {
	if err := authorize(a); err != nil {
		return domain.PlanDeletion{}, err
	}
	return s.pay.DeletePlan(ctx, a.UserID, id)
}

// checkPlan applies the field rules to the fields that are set and trims
// the name and the feature lines.
func checkPlan(in domain.PlanInput) (domain.PlanInput, error) {
	if in.Name != nil {
		n, err := text("name", *in.Name, maxPlanNameLen)
		if err != nil {
			return in, err
		}
		in.Name = &n
	}
	if in.Slug != nil {
		if utf8.RuneCountInString(*in.Slug) > maxPlanSlugLen {
			return in, &domain.FieldError{Field: "slug", Code: domain.CodeTooLong}
		}
		if !slugPattern.MatchString(*in.Slug) {
			return in, &domain.FieldError{Field: "slug", Code: domain.CodeInvalid}
		}
	}
	if in.PriceIDR != nil && (*in.PriceIDR < 0 || *in.PriceIDR > maxPlanPrice) {
		return in, &domain.FieldError{Field: "price_idr", Code: domain.CodeInvalid}
	}
	if in.DurationDays != nil && (*in.DurationDays < 1 || *in.DurationDays > maxPlanDuration) {
		return in, &domain.FieldError{Field: "duration_days", Code: domain.CodeInvalid}
	}
	if in.PostLimit != nil && (*in.PostLimit < 1 || *in.PostLimit > maxPlanPostLimit) {
		return in, &domain.FieldError{Field: "post_limit", Code: domain.CodeInvalid}
	}
	if in.Features != nil {
		if len(*in.Features) > maxPlanFeatures {
			return in, &domain.FieldError{Field: "features", Code: domain.CodeTooLong}
		}
		out := make([]string, len(*in.Features))
		for i, f := range *in.Features {
			v, err := text("features", f, maxPlanFeatureLen)
			if err != nil {
				return in, err
			}
			out[i] = v
		}
		in.Features = &out
	}
	return in, nil
}

// text checks a length as sent, then trims; blank is required.
func text(field, s string, limit int) (string, error) {
	if utf8.RuneCountInString(s) > limit {
		return "", &domain.FieldError{Field: field, Code: domain.CodeTooLong}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", &domain.FieldError{Field: field, Code: domain.CodeRequired}
	}
	return s, nil
}
