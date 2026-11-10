package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Idempotent operations (ERD §8.7).
const (
	OpSubscribe    = "subscribe"
	OpPostPurchase = "post_purchase"
)

// Checkout is the answer of subscribe and of a post-credit purchase; it is
// also the replay snapshot stored in idempotency_records.response_body.
type Checkout struct {
	SubscriptionID *uuid.UUID `json:"subscription_id,omitempty"`
	PostPurchaseID *uuid.UUID `json:"post_purchase_id,omitempty"`
	InvoiceID      uuid.UUID  `json:"invoice_id"`
	InvoiceNumber  string     `json:"invoice_number"`
	AmountIDR      int64      `json:"amount_idr"`
	CheckoutURL    string     `json:"checkout_url"`
	Status         string     `json:"status"`
}

// gatewayBody is the stored replay body of a failed attempt.
var gatewayBody = []byte(`{"error":"PAYMENT_GATEWAY_ERROR"}`)

// pendingCheckout is what a checkout creates before the provider call.
type pendingCheckout struct {
	subscriptionID *uuid.UUID
	postPurchaseID *uuid.UUID
	invoice        domain.Invoice
	description    string
}

// Subscribe creates a pending subscription, its invoice and a provider
// Payment Request (FR-502, FR-503). The subscription becomes active on a
// validated capture (FR-506).
func (s *Service) Subscribe(ctx context.Context, a Actor, planID uuid.UUID, key string) (Checkout, error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return Checkout{}, err
	}
	hash := domain.RequestHash(OpSubscribe, planID.String())
	// The plan is checked only for a new key, so a retry replays its first
	// answer even if the plan was withdrawn meanwhile (API.md §8.3).
	return s.checkout(ctx, m.OrganizationID, OpSubscribe, key, hash, func(ctx context.Context, tx Tx) (pendingCheckout, error) {
		plan, err := tx.Plan(ctx, planID)
		if isNotFound(err) || (err == nil && !plan.Purchasable()) {
			return pendingCheckout{}, &domain.FieldError{Field: "plan_id", Code: "invalid_value", Message: "plan is not available"}
		}
		if err != nil {
			return pendingCheckout{}, err
		}
		sub, err := tx.InsertSubscription(ctx, domain.Subscription{
			OrganizationID: m.OrganizationID, Plan: plan, Status: domain.SubPending, PostsLimit: plan.PostLimit,
		})
		if err != nil {
			return pendingCheckout{}, err
		}
		return pendingCheckout{
			subscriptionID: &sub.ID,
			invoice:        domain.Invoice{SubscriptionID: &sub.ID, AmountIDR: plan.PriceIDR},
			description:    fmt.Sprintf("FINDME %s (%d days)", plan.Name, plan.DurationDays),
		}, nil
	})
}

// PurchaseCredits creates a pending post purchase, its invoice and a
// provider Payment Request (FR-519, FR-520). The credits become usable on a
// validated capture (FR-521).
func (s *Service) PurchaseCredits(ctx context.Context, a Actor, quantity int32, key string) (Checkout, error) {
	m, err := s.organization(ctx, a, billing)
	if err != nil {
		return Checkout{}, err
	}
	if quantity < domain.MinCredits || quantity > domain.MaxCredits {
		return Checkout{}, &domain.FieldError{Field: "quantity", Code: "out_of_range", Message: "quantity must be between 1 and 50"}
	}
	price := s.cfg.PostCreditPriceIDR
	hash := domain.RequestHash(OpPostPurchase, strconv.Itoa(int(quantity)))
	return s.checkout(ctx, m.OrganizationID, OpPostPurchase, key, hash, func(ctx context.Context, tx Tx) (pendingCheckout, error) {
		p, err := tx.InsertPostPurchase(ctx, domain.PostPurchase{
			OrganizationID: m.OrganizationID, Quantity: quantity, UnitPriceIDR: price,
			TotalIDR: price * int64(quantity), Status: domain.PurchasePending,
		})
		if err != nil {
			return pendingCheckout{}, err
		}
		return pendingCheckout{
			postPurchaseID: &p.ID,
			invoice:        domain.Invoice{PostPurchaseID: &p.ID, AmountIDR: p.TotalIDR},
			description:    fmt.Sprintf("FINDME %d job post credit(s)", quantity),
		}, nil
	})
}

// checkout runs the idempotent provider flow of ADR-0015:
//  1. claim the idempotency record; a replay answers from it;
//  2. persist the resource, the invoice and the stable reference (the
//     invoice number) with the attempt in flight, and commit;
//  3. call the provider outside any transaction;
//  4. store the outcome: the checkout, a definite failure, or an ambiguous
//     result quarantined as reconciling and never retried.
func (s *Service) checkout(ctx context.Context, orgID uuid.UUID, op, key, hash string,
	create func(ctx context.Context, tx Tx) (pendingCheckout, error)) (Checkout, error) {
	var (
		pc     pendingCheckout
		rec    IdempotencyRecord
		replay *Checkout
	)
	now := s.now()
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		var (
			created bool
			err     error
		)
		rec, created, err = tx.ClaimIdempotency(ctx, IdempotencyRecord{
			OrganizationID: orgID, Operation: op, Key: key, RequestHash: hash,
		}, now.Add(s.cfg.IdempotencyRetention))
		if err != nil {
			return err
		}
		if !created {
			replay, err = replayOf(rec, hash)
			return err
		}
		pc, err = create(ctx, tx)
		if err != nil {
			return err
		}
		n, err := tx.NextInvoiceNumber(ctx)
		if err != nil {
			return err
		}
		due := domain.Date(now).AddDate(0, 0, s.cfg.InvoiceDueDays)
		pc.invoice.Number = domain.InvoiceNumber(now.Year(), n)
		pc.invoice.Currency = domain.Currency
		pc.invoice.Status = domain.InvoicePending
		pc.invoice.DueDate = &due
		pc.invoice, err = tx.InsertInvoice(ctx, pc.invoice)
		if err != nil {
			return err
		}
		resourceType, resourceID := "subscription", pc.subscriptionID
		if pc.postPurchaseID != nil {
			resourceType, resourceID = "post_purchase", pc.postPurchaseID
		}
		return tx.StartAttempt(ctx, rec.ID, pc.invoice.Number, resourceType, *resourceID)
	})
	if err != nil {
		return Checkout{}, err
	}
	if replay != nil {
		return *replay, nil
	}

	callCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.cfg.ProviderTimeout)
	res, callErr := s.d.Provider.CreatePaymentRequest(callCtx, PaymentRequest{
		ReferenceID: pc.invoice.Number, AmountIDR: pc.invoice.AmountIDR, Description: pc.description,
		ReturnURL: s.returnURL(pc.invoice.ID),
	})
	cancel()
	// The outcome is stored even when the client went away.
	store := context.WithoutCancel(ctx)
	switch {
	case callErr == nil:
		out := Checkout{
			SubscriptionID: pc.subscriptionID, PostPurchaseID: pc.postPurchaseID,
			InvoiceID: pc.invoice.ID, InvoiceNumber: pc.invoice.Number, AmountIDR: pc.invoice.AmountIDR,
			CheckoutURL: res.CheckoutURL, Status: string(domain.InvoicePending),
		}
		body, err := json.Marshal(out)
		if err != nil {
			return Checkout{}, err
		}
		err = s.tx(store, func(ctx context.Context, tx Tx) error {
			if err := tx.SetInvoiceCheckout(ctx, pc.invoice.ID, res.ProviderID, res.CheckoutURL, s.now()); err != nil {
				return err
			}
			return tx.FinishAttempt(ctx, rec.ID, AttemptResolved, http.StatusCreated, body)
		})
		if err != nil {
			return Checkout{}, err
		}
		return out, nil
	case errors.Is(callErr, ErrProviderRejected):
		s.d.Logger.WarnContext(ctx, "payment request rejected", "reference", pc.invoice.Number, "error", callErr.Error())
		err := s.tx(store, func(ctx context.Context, tx Tx) error {
			at := s.now()
			if err := tx.SetInvoiceStatus(ctx, pc.invoice.ID, domain.InvoiceFailed, nil, at); err != nil {
				return err
			}
			if pc.subscriptionID != nil {
				if err := tx.CancelSubscription(ctx, *pc.subscriptionID, at); err != nil {
					return err
				}
			} else if err := tx.CancelPostPurchase(ctx, *pc.postPurchaseID, at); err != nil {
				return err
			}
			return tx.FinishAttempt(ctx, rec.ID, AttemptFailed, http.StatusBadGateway, gatewayBody)
		})
		if err != nil {
			return Checkout{}, err
		}
		return Checkout{}, domain.ErrGateway
	default:
		// Ambiguous: the provider may hold a payable request. Quarantine it;
		// only a webhook resolves it (ADR-0015).
		s.d.Logger.WarnContext(ctx, "payment request result unknown; reconciling", "reference", pc.invoice.Number, "error", callErr.Error())
		err := s.tx(store, func(ctx context.Context, tx Tx) error {
			return tx.SetAttemptStatus(ctx, rec.ID, AttemptReconciling)
		})
		if err != nil {
			return Checkout{}, err
		}
		return Checkout{}, domain.ErrGateway
	}
}

// replayOf answers a request whose key is already recorded.
func replayOf(rec IdempotencyRecord, hash string) (*Checkout, error) {
	if rec.RequestHash != hash {
		return nil, domain.ErrIdempotencyKeyReused
	}
	switch rec.AttemptStatus {
	case AttemptResolved, AttemptFailed:
		if rec.ResponseStatus == nil || *rec.ResponseStatus != http.StatusCreated {
			return nil, domain.ErrGateway
		}
		var out Checkout
		if err := json.Unmarshal(rec.ResponseBody, &out); err != nil {
			return nil, err
		}
		return &out, nil
	case AttemptReconciling:
		return nil, domain.ErrGateway
	default:
		// not_started cannot be seen committed; in_flight is a concurrent
		// request with the same key.
		return nil, domain.ErrRequestInProgress
	}
}

// returnURL is the payment result page of an invoice.
func (s *Service) returnURL(invoiceID uuid.UUID) string {
	return s.cfg.WebOrigin + "/employer/billing/result?invoice_id=" + url.QueryEscape(invoiceID.String())
}
