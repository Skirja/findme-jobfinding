// Package stub is the local payment provider (ADR-0015,
// PAYMENT_PROVIDER=stub). It creates no payment: the checkout URL is the
// FINDME payment result page itself, and a test or a developer simulates
// the provider by posting a webhook to /webhooks/xendit.
package stub

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
)

// Provider implements billing.Provider without a network call.
type Provider struct{}

var _ billing.Provider = Provider{}

// CreatePaymentRequest returns a deterministic provider ID derived from the
// reference and sends the browser straight to the return page.
func (Provider) CreatePaymentRequest(_ context.Context, r billing.PaymentRequest) (billing.PaymentRequestResult, error) {
	return billing.PaymentRequestResult{ProviderID: "pr-stub-" + r.ReferenceID, CheckoutURL: r.ReturnURL}, nil
}
