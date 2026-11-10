package billing

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Config holds the business settings of the service.
type Config struct {
	// WebOrigin is the public origin; checkout returns to its payment
	// result page.
	WebOrigin string
	// PostCreditPriceIDR is the one-time price of one post credit (FR-519).
	PostCreditPriceIDR int64
	// ProviderTimeout bounds one Payment Request call; a timeout is an
	// ambiguous result (ADR-0015).
	ProviderTimeout time.Duration
	// InvoiceDueDays is how long a checkout stays payable, in days.
	InvoiceDueDays int
	// IdempotencyRetention keeps finished idempotency records for replay.
	IdempotencyRetention time.Duration
}

// DefaultConfig returns the production settings.
func DefaultConfig() Config {
	return Config{
		PostCreditPriceIDR:   99000,
		ProviderTimeout:      15 * time.Second,
		InvoiceDueDays:       1,
		IdempotencyRetention: 30 * 24 * time.Hour,
	}
}

// Deps are the adapters of the service.
type Deps struct {
	Store         Store
	Provider      Provider
	Organizations Organizations
	Clock         func() time.Time
	Logger        *slog.Logger
}

// Service implements the Payment use cases.
type Service struct {
	cfg Config
	d   Deps
}

// New builds a Service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	return &Service{cfg: cfg, d: d}
}

// Actor is the authenticated caller of an HTTP use case.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

func (s *Service) today() time.Time { return domain.Date(s.now()) }

// access is what an employer endpoint needs.
type access int

const (
	// anyMember: any member of a company organization (subscription read).
	anyMember access = iota
	// billing: owner or hr of a company organization.
	billing
)

// organization resolves the caller's company organization and checks the
// role and billing permission (API.md §2.3, §8). Only employers have
// billing; campus organizations hold the campus plan automatically.
func (s *Service) organization(ctx context.Context, a Actor, need access) (domain.Membership, error) {
	if a.Role != domain.RoleEmployer {
		return domain.Membership{}, domain.ErrRoleNotAllowed
	}
	m, err := s.d.Organizations.Member(ctx, a.UserID)
	if err != nil {
		return domain.Membership{}, err
	}
	if m.Type != domain.OrgCompany {
		return domain.Membership{}, domain.ErrForbidden
	}
	if need == billing && !m.CanManage {
		return domain.Membership{}, domain.ErrForbidden
	}
	return m, nil
}

// tx runs fn in a transaction.
func (s *Service) tx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error {
	return s.d.Store.InTx(ctx, fn)
}

// isNotFound reports a missing row.
func isNotFound(err error) bool { return errors.Is(err, domain.ErrNotFound) }

// Plans lists the public plans (FR-501).
func (s *Service) Plans(ctx context.Context) ([]domain.Plan, error) {
	var out []domain.Plan
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.ListPublicPlans(ctx)
		return err
	})
	return out, err
}

// PostCreditPrice is the one-time price of one credit (FR-519).
func (s *Service) PostCreditPrice() int64 { return s.cfg.PostCreditPriceIDR }

// pageArgs clamps page and perPage to the contract bounds.
func pageArgs(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	return page, min(perPage, 100)
}
