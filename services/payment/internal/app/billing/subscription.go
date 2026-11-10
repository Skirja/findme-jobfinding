package billing

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Event subjects produced by Payment (API.md §14).
const (
	SubjectPaymentCompleted     = "findme.payment.completed.v1"
	SubjectSubscriptionExpiring = "findme.subscription.expiring.v1"
	SubjectSubscriptionExpired  = "findme.subscription.expired.v1"
)

// SubscriptionView is a subscription as the employer sees it.
type SubscriptionView struct {
	domain.Subscription
	// Status is the API status (trial, expired before the scheduler ran).
	APIStatus domain.SubscriptionStatus
}

func (s *Service) view(sub domain.Subscription) SubscriptionView {
	return SubscriptionView{Subscription: sub, APIStatus: sub.APIStatus(s.today())}
}

// Current is the organization's current subscription and whether its
// free trial is still available.
type Current struct {
	// Subscription is nil when the organization never had one.
	Subscription   *SubscriptionView
	TrialAvailable bool
}

// CurrentSubscription returns the organization's live subscription or
// trial, else its most recently ended one (FR-508, FR-518), and whether the
// one free trial is still unused (FR-513).
func (s *Service) CurrentSubscription(ctx context.Context, a Actor) (Current, error) {
	m, err := s.organization(ctx, a, anyMember)
	if err != nil {
		return Current{}, err
	}
	var out Current
	err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
		used, err := tx.TrialExists(ctx, m.OrganizationID)
		if err != nil {
			return err
		}
		out.TrialAvailable = !used
		sub, err := tx.CurrentSubscription(ctx, m.OrganizationID, s.today())
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		v := s.view(sub)
		out.Subscription = &v
		return nil
	})
	return out, err
}

// TrialResult is a started free trial.
type TrialResult struct {
	TrialID      uuid.UUID
	Subscription domain.Subscription
}

// StartTrial starts the organization's one free trial: 14 days and 3 posts
// with the features of the chosen plan (FR-512, FR-513). It is refused
// while a paid subscription is active.
func (s *Service) StartTrial(ctx context.Context, a Actor, planID uuid.UUID) (TrialResult, error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return TrialResult{}, err
	}
	var out TrialResult
	err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.LockOrganization(ctx, m.OrganizationID); err != nil {
			return err
		}
		plan, err := tx.Plan(ctx, planID)
		if isNotFound(err) || (err == nil && !plan.Purchasable()) {
			return &domain.FieldError{Field: "plan_id", Code: "invalid_value", Message: "plan is not available"}
		}
		if err != nil {
			return err
		}
		used, err := tx.TrialExists(ctx, m.OrganizationID)
		if err != nil {
			return err
		}
		if used {
			return domain.ErrDuplicate
		}
		today := s.today()
		if _, err := tx.LockLiveSubscription(ctx, m.OrganizationID, today); err == nil {
			return domain.ErrInvalidState
		} else if !isNotFound(err) {
			return err
		}
		end := today.AddDate(0, 0, domain.TrialDays)
		sub, err := tx.InsertSubscription(ctx, domain.Subscription{
			OrganizationID: m.OrganizationID, Plan: plan, Status: domain.SubPending, PostsLimit: domain.TrialPostLimit,
		})
		if err != nil {
			return err
		}
		now := s.now()
		if err := tx.ActivateSubscription(ctx, sub.ID, today, &end, now); err != nil {
			return err
		}
		trialID, err := tx.InsertTrial(ctx, m.OrganizationID, sub.ID, today, end, domain.TrialPostLimit)
		if err != nil {
			return err
		}
		sub.Status, sub.StartDate, sub.EndDate, sub.ActivatedAt, sub.Trial = domain.SubActive, &today, &end, &now, true
		out = TrialResult{TrialID: trialID, Subscription: sub}
		return nil
	})
	return out, err
}

// CancelSubscription ends the live subscription or trial at once (FR-511):
// premium features stop and nothing is refunded. It emits
// subscription.expired so Job unfeatures the listings.
func (s *Service) CancelSubscription(ctx context.Context, a Actor) (SubscriptionView, error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return SubscriptionView{}, err
	}
	info, err := s.d.Organizations.BillingInfo(ctx, m.OrganizationID)
	if err != nil {
		return SubscriptionView{}, err
	}
	var out SubscriptionView
	err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.LockOrganization(ctx, m.OrganizationID); err != nil {
			return err
		}
		sub, err := tx.LockLiveSubscription(ctx, m.OrganizationID, s.today())
		if isNotFound(err) {
			return domain.ErrInvalidState
		}
		if err != nil {
			return err
		}
		now := s.now()
		if err := tx.CancelSubscription(ctx, sub.ID, now); err != nil {
			return err
		}
		if sub.Trial {
			if err := tx.EndTrial(ctx, sub.ID, now); err != nil {
				return err
			}
		}
		if err := s.emitExpired(ctx, tx, sub, info, EndCancelled, now); err != nil {
			return err
		}
		sub.Status, sub.CancelledAt = domain.SubCancelled, &now
		out = s.view(sub)
		return nil
	})
	return out, err
}

// expiredData is the findme.subscription.expired.v1 payload.
type expiredData struct {
	SubscriptionID       uuid.UUID `json:"subscription_id"`
	OrganizationID       uuid.UUID `json:"organization_id"`
	BillingContactUserID uuid.UUID `json:"billing_contact_user_id"`
	PlanName             string    `json:"plan_name"`
	Trial                bool      `json:"trial"`
	Reason               string    `json:"reason"`
	ExpiredAt            time.Time `json:"expired_at"`
}

// Why a subscription ended (findme.subscription.expired.v1 reason).
const (
	EndExpired   = "expired"
	EndCancelled = "cancelled"
	EndReplaced  = "replaced"
)

func (s *Service) emitExpired(ctx context.Context, tx Tx, sub domain.Subscription, info domain.BillingInfo, reason string, at time.Time) error {
	return tx.AddEvent(ctx, outbox.Event{
		Subject: SubjectSubscriptionExpired, AggregateType: "subscription", AggregateID: sub.ID,
		Data: expiredData{
			SubscriptionID: sub.ID, OrganizationID: sub.OrganizationID, BillingContactUserID: info.BillingContactUserID,
			PlanName: sub.Plan.Name, Trial: sub.Trial, Reason: reason, ExpiredAt: at,
		},
	})
}

// Invoices lists the organization's invoices, newest first (FR-509).
func (s *Service) Invoices(ctx context.Context, a Actor, page, perPage int) (Page[domain.Invoice], error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return Page[domain.Invoice]{}, err
	}
	page, perPage = pageArgs(page, perPage)
	out := Page[domain.Invoice]{Page: page, PerPage: perPage}
	err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out.Items, out.Total, err = tx.ListInvoices(ctx, m.OrganizationID, perPage, (page-1)*perPage)
		return err
	})
	return out, err
}

// InvoiceDetail is an invoice with its transactions (FR-510).
type InvoiceDetail struct {
	Invoice      domain.Invoice
	Transactions []domain.Transaction
}

// Invoice returns one invoice of the organization; another organization's
// is domain.ErrNotFound.
func (s *Service) Invoice(ctx context.Context, a Actor, id uuid.UUID) (InvoiceDetail, error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return InvoiceDetail{}, err
	}
	var out InvoiceDetail
	err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
		inv, err := tx.Invoice(ctx, m.OrganizationID, id)
		if err != nil {
			return err
		}
		txs, err := tx.Transactions(ctx, inv.ID)
		if err != nil {
			return err
		}
		out = InvoiceDetail{Invoice: inv, Transactions: txs}
		return nil
	})
	return out, err
}

// PurchasePage is a page of purchases with the usable credits left.
type PurchasePage struct {
	Page[domain.PostPurchase]
	CreditsRemaining int64
}

// PostPurchases lists the organization's credit purchases, newest first.
func (s *Service) PostPurchases(ctx context.Context, a Actor, page, perPage int) (PurchasePage, error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return PurchasePage{}, err
	}
	page, perPage = pageArgs(page, perPage)
	out := PurchasePage{Page: Page[domain.PostPurchase]{Page: page, PerPage: perPage}}
	err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out.Items, out.Total, err = tx.ListPostPurchases(ctx, m.OrganizationID, perPage, (page-1)*perPage)
		if err != nil {
			return err
		}
		out.CreditsRemaining, err = tx.CreditsRemaining(ctx, m.OrganizationID)
		return err
	})
	return out, err
}
