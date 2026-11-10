package billing

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// completedData is the findme.payment.completed.v1 payload.
type completedData struct {
	InvoiceID            uuid.UUID `json:"invoice_id"`
	InvoiceNumber        string    `json:"invoice_number"`
	OrganizationID       uuid.UUID `json:"organization_id"`
	BillingContactUserID uuid.UUID `json:"billing_contact_user_id"`
	AmountIDR            int64     `json:"amount_idr"`
	Purpose              string    `json:"purpose"`
	PlanName             *string   `json:"plan_name"`
	Quantity             *int32    `json:"quantity"`
	PaidAt               time.Time `json:"paid_at"`
}

// HandleWebhook applies one authenticated provider delivery (FR-504–FR-507,
// API.md §8.8, ADR-0015). The token was already compared by the transport.
//   - The same webhook-id with the same payload hash answers what the first
//     delivery answered; with another hash it is domain.ErrWebhookConflict.
//   - An unknown reference is domain.ErrUnknownReference and a mismatching
//     amount, currency, status or provider ID domain.ErrWebhookMismatch;
//     both are recorded as rejected receipts and change nothing else.
//   - Otherwise the receipt, the invoice and subscription or purchase
//     change, the transaction and the outbox event commit together.
func (s *Service) HandleWebhook(ctx context.Context, w domain.Webhook) error {
	// The billing contact of a capture is read before the transaction, so
	// no lock is held across the gRPC call. A Job outage fails the delivery
	// and the provider retries it.
	var info *domain.BillingInfo
	if w.Event == domain.EventCapture {
		var inv domain.Invoice
		err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
			var err error
			inv, err = tx.InvoiceByNumber(ctx, w.ReferenceID)
			return err
		})
		if err != nil && !isNotFound(err) {
			return err
		}
		if err == nil {
			bi, err := s.d.Organizations.BillingInfo(ctx, inv.OrganizationID)
			switch {
			case err == nil:
				info = &bi
			case isNotFound(err):
				// The organization is gone: the payment is still recorded,
				// without a notification.
				s.d.Logger.WarnContext(ctx, "capture for an unknown organization", "reference", w.ReferenceID)
			default:
				return err
			}
		}
	}

	var outcome error
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		now := s.now()
		receiptID, fresh, err := tx.InsertReceipt(ctx, w, now)
		if err != nil {
			return err
		}
		if !fresh {
			r, err := tx.Receipt(ctx, w.ID)
			if err != nil {
				return err
			}
			if r.PayloadHash != w.Hash {
				outcome = domain.ErrWebhookConflict
				return nil
			}
			outcome = r.Outcome()
			return nil
		}
		reject := func(reason string, cause error) error {
			outcome = cause
			return tx.FinishReceipt(ctx, receiptID, domain.ReceiptRejected, &reason, now)
		}
		inv, err := tx.LockInvoiceByNumber(ctx, w.ReferenceID)
		if isNotFound(err) {
			return reject(domain.ReasonUnknownReference, domain.ErrUnknownReference)
		}
		if err != nil {
			return err
		}
		if !w.Match(inv) {
			return reject(domain.ReasonMismatch, domain.ErrWebhookMismatch)
		}
		if inv.ProviderPaymentRequestID == nil {
			// The create call was ambiguous: adopt the provider's ID.
			if err := tx.SetInvoiceProviderID(ctx, inv.ID, w.PaymentRequestID, now); err != nil {
				if errors.Is(err, domain.ErrDuplicate) {
					return reject(domain.ReasonMismatch, domain.ErrWebhookMismatch)
				}
				return err
			}
		}
		if err := s.resolveAttempt(ctx, tx, w); err != nil {
			return err
		}
		switch w.Event {
		case domain.EventCapture:
			err = s.capture(ctx, tx, inv, w, info, now)
		case domain.EventFailure:
			err = s.fail(ctx, tx, inv, w, now)
		case domain.EventExpiry:
			if inv.Status != domain.InvoicePaid {
				err = tx.SetInvoiceStatus(ctx, inv.ID, domain.InvoiceVoid, nil, now)
			}
		}
		if err != nil {
			return err
		}
		return tx.FinishReceipt(ctx, receiptID, domain.ReceiptProcessed, nil, now)
	})
	if err != nil {
		return err
	}
	return outcome
}

// resolveAttempt ends a reconciling attempt of the reference: a provider
// callback proves the request's fate (ERD §8.7). The client never received
// a checkout for it, so its replay stays a gateway error and a new key
// starts a new checkout.
func (s *Service) resolveAttempt(ctx context.Context, tx Tx, w domain.Webhook) error {
	rec, err := tx.LockAttemptByReference(ctx, w.ReferenceID)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if rec.AttemptStatus != AttemptReconciling {
		return nil
	}
	status := AttemptFailed
	if w.Event == domain.EventCapture {
		status = AttemptResolved
	}
	return tx.FinishAttempt(ctx, rec.ID, status, http.StatusBadGateway, gatewayBody)
}

// providerResponse keeps the non-sensitive provider fields of a delivery.
func providerResponse(w domain.Webhook) []byte {
	b, _ := json.Marshal(map[string]any{
		"event": w.Event, "status": w.Status, "payment_id": w.PaymentID,
		"payment_request_id": w.PaymentRequestID, "channel_code": w.ChannelCode,
		"failure_code": w.FailureCode, "created": w.Created,
	})
	return b
}

// capture records the payment and, unless the invoice is already paid,
// marks it paid, activates what it paid for and emits payment.completed.
// A capture promotes a failed or void invoice (delivery reordering).
func (s *Service) capture(ctx context.Context, tx Tx, inv domain.Invoice, w domain.Webhook, info *domain.BillingInfo, now time.Time) error {
	pid := w.PaymentID
	added, err := tx.InsertTransaction(ctx, domain.Transaction{
		InvoiceID: inv.ID, ProviderPaymentID: &pid, AmountIDR: inv.AmountIDR,
		Method: domain.PaymentMethod(w.ChannelCode), Status: domain.TxSuccess, ProcessedAt: &now,
	}, providerResponse(w))
	if err != nil {
		return err
	}
	if inv.Status == domain.InvoicePaid {
		if added {
			// Another payment of a paid invoice: money to refund.
			s.d.Logger.WarnContext(ctx, "second payment captured for a paid invoice", "reference", inv.Number)
		}
		return nil
	}
	if err := tx.SetInvoiceStatus(ctx, inv.ID, domain.InvoicePaid, &now, now); err != nil {
		return err
	}
	if inv.SubscriptionID != nil {
		if err := s.activate(ctx, tx, *inv.SubscriptionID, info, now); err != nil {
			return err
		}
	} else if err := tx.ActivatePostPurchase(ctx, *inv.PostPurchaseID, now); err != nil {
		return err
	}
	if info == nil {
		// No billing contact (the organization is gone): nobody to notify.
		return nil
	}
	return tx.AddEvent(ctx, outbox.Event{
		Subject: SubjectPaymentCompleted, AggregateType: "invoice", AggregateID: inv.ID,
		Data: completedData{
			InvoiceID: inv.ID, InvoiceNumber: inv.Number, OrganizationID: inv.OrganizationID,
			BillingContactUserID: info.BillingContactUserID, AmountIDR: inv.AmountIDR,
			Purpose: string(inv.Purpose()), PlanName: inv.PlanName, Quantity: inv.Quantity, PaidAt: now,
		},
	})
}

// activate starts a paid subscription today (FR-506). It replaces the
// organization's live subscription or trial, which ends now and emits
// subscription.expired, so premium effects of the old plan stop (FR-514).
func (s *Service) activate(ctx context.Context, tx Tx, subID uuid.UUID, info *domain.BillingInfo, now time.Time) error {
	sub, err := tx.LockSubscription(ctx, subID)
	if err != nil {
		return err
	}
	if sub.Status == domain.SubActive {
		return nil
	}
	// Captures of the same organization run one after the other.
	if err := tx.LockOrganization(ctx, sub.OrganizationID); err != nil {
		return err
	}
	today := domain.Date(now)
	old, err := tx.LockLiveSubscription(ctx, sub.OrganizationID, today)
	switch {
	case err == nil:
		if err := tx.CancelSubscription(ctx, old.ID, now); err != nil {
			return err
		}
		if old.Trial {
			if err := tx.EndTrial(ctx, old.ID, now); err != nil {
				return err
			}
		}
		if info != nil {
			if err := s.emitExpired(ctx, tx, old, *info, EndReplaced, now); err != nil {
				return err
			}
		}
	case !isNotFound(err):
		return err
	}
	end := today.AddDate(0, 0, int(sub.Plan.DurationDays))
	return tx.ActivateSubscription(ctx, sub.ID, today, &end, now)
}

// fail records a failed payment attempt. `paid` is terminal: a failure
// after a capture is an out-of-order no-op (only its receipt is kept).
func (s *Service) fail(ctx context.Context, tx Tx, inv domain.Invoice, w domain.Webhook, now time.Time) error {
	if inv.Status == domain.InvoicePaid {
		return nil
	}
	pid := w.PaymentID
	if _, err := tx.InsertTransaction(ctx, domain.Transaction{
		InvoiceID: inv.ID, ProviderPaymentID: &pid, AmountIDR: inv.AmountIDR,
		Method: domain.PaymentMethod(w.ChannelCode), Status: domain.TxFailed, ProcessedAt: &now,
	}, providerResponse(w)); err != nil {
		return err
	}
	return tx.SetInvoiceStatus(ctx, inv.ID, domain.InvoiceFailed, nil, now)
}
