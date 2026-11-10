package applications

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// analytics runs fn for an employer whose plan includes analytics (API.md
// §6.13, ADR-0020): a seeker, campus or admin gets ErrRoleNotAllowed, a plan
// without the feature ErrForbidden, a Payment outage ErrUnavailable.
func (s *Service) analytics(ctx context.Context, a Actor, fn func(ctx context.Context, tx Tx, org domain.Organization) error) error {
	if a.Role != domain.RoleEmployer {
		return domain.ErrRoleNotAllowed
	}
	return s.member(ctx, a, func(ctx context.Context, tx Tx, org domain.Organization) error {
		plan, err := s.d.Plans.Get(ctx, org.ID)
		if err != nil {
			return err
		}
		if !plan.Analytics {
			return domain.ErrForbidden
		}
		return fn(ctx, tx, org)
	})
}

// checkRange refuses an end before the start.
func checkRange(r Range) error {
	if r.From != nil && r.To != nil && r.To.Before(*r.From) {
		return domain.Invalid("end_date", domain.CodeOutOfRange)
	}
	return nil
}

// ListingAnalytics is the listing performance of the organization's jobs.
func (s *Service) ListingAnalytics(ctx context.Context, a Actor, jobID *uuid.UUID, r Range) ([]ListingStat, error) {
	if err := checkRange(r); err != nil {
		return nil, err
	}
	var out []ListingStat
	err := s.analytics(ctx, a, func(ctx context.Context, tx Tx, org domain.Organization) error {
		var err error
		out, err = tx.ListingStats(ctx, org.ID, jobID, r)
		return err
	})
	return out, err
}

// FunnelAnalytics is the hiring funnel of the organization.
func (s *Service) FunnelAnalytics(ctx context.Context, a Actor, r Range) (Funnel, error) {
	if err := checkRange(r); err != nil {
		return Funnel{}, err
	}
	var out Funnel
	err := s.analytics(ctx, a, func(ctx context.Context, tx Tx, org domain.Organization) error {
		var err error
		out, err = tx.Funnel(ctx, org.ID, r)
		return err
	})
	return out, err
}

// OrganizationAnalytics is the organization's job and application totals.
func (s *Service) OrganizationAnalytics(ctx context.Context, a Actor) (OrgTotals, error) {
	var out OrgTotals
	err := s.analytics(ctx, a, func(ctx context.Context, tx Tx, org domain.Organization) error {
		var err error
		out, err = tx.OrgTotals(ctx, org.ID)
		return err
	})
	return out, err
}

// ConversionRate is applications per view in percent, nil without views.
func (l ListingStat) ConversionRate() *float64 {
	if l.Views == 0 {
		return nil
	}
	v := float64(l.Applications) / float64(l.Views) * 100
	return &v
}
