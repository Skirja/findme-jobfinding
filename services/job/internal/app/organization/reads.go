package organization

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// JobSummary is an active public job shown on the public profile.
type JobSummary struct {
	ID    uuid.UUID
	Slug  string
	Title string
}

// MaxPublicJobs caps the active jobs listed on a public profile.
const MaxPublicJobs = 20

// PublicView is the public organization profile (FR-225, FR-228).
type PublicView struct {
	Org        domain.Organization
	LogoURL    *string
	Photos     []PhotoView
	Verified   bool
	ActiveJobs []JobSummary
}

// Public returns the public profile by slug; anyone may read it.
func (s *Service) Public(ctx context.Context, slug string) (PublicView, error) {
	var (
		o    domain.Organization
		jobs []JobSummary
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if o, err = tx.OrganizationBySlug(ctx, slug); err != nil {
			return err
		}
		jobs, err = tx.PublicActiveJobs(ctx, o.ID, MaxPublicJobs)
		return err
	})
	if err != nil {
		return PublicView{}, err
	}
	logo, photos, err := s.urls(ctx, o)
	if err != nil {
		return PublicView{}, err
	}
	return PublicView{Org: o, LogoURL: logo, Photos: photos, Verified: o.Verified(), ActiveJobs: jobs}, nil
}

// MaxSummaries caps one GetOrganizationSummaries batch.
const MaxSummaries = 100

// ErrTooMany is returned when a batch read asks for more than MaxSummaries
// organizations.
var ErrTooMany = errors.New("too many ids")

// Summary is the display data of an organization for Chat (FR-402).
type Summary struct {
	ID       uuid.UUID
	Name     string
	Type     domain.OrgType
	LogoKey  *string
	Verified bool
	// Slug names the public page; Admin links report targets to it (U6).
	Slug string
}

// Summaries returns the live organizations among ids; unknown ids are
// skipped.
func (s *Service) Summaries(ctx context.Context, ids []uuid.UUID) ([]Summary, error) {
	if len(ids) > MaxSummaries {
		return nil, ErrTooMany
	}
	var list []domain.Organization
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		list, err = tx.Organizations(ctx, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]Summary, len(list))
	for i, o := range list {
		out[i] = Summary{ID: o.ID, Name: o.Name, Type: o.Type, LogoKey: o.LogoKey, Verified: o.Verified(), Slug: o.Slug}
	}
	return out, nil
}

// BillingInfo returns an organization for Payment (FR-503, FR-517); the
// billing contact is the owner.
func (s *Service) BillingInfo(ctx context.Context, id uuid.UUID) (domain.Organization, error) {
	var o domain.Organization
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		o, err = tx.Organization(ctx, id)
		return err
	})
	return o, err
}

// Membership is a user's organization and role in it.
type Membership struct {
	Organization domain.Organization
	Role         domain.MemberRole
}

// MemberOrganization returns the live organization the user belongs to, for
// Payment to scope billing (FR-502, FR-508); domain.ErrNotFound when the
// user has none.
func (s *Service) MemberOrganization(ctx context.Context, userID uuid.UUID) (Membership, error) {
	var out Membership
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		m, err := tx.MemberByUser(ctx, userID)
		if err != nil {
			return err
		}
		o, err := tx.Organization(ctx, m.OrganizationID)
		if err != nil {
			return err
		}
		out = Membership{Organization: o, Role: m.Role}
		return nil
	})
	return out, err
}
