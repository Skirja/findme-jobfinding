// Package xendit is the Xendit Payments API v3 adapter (ADR-0015): it
// creates Payment Requests with POST /v3/payment_requests, header
// api-version 2024-11-11 and HTTP Basic auth with the secret key.
package xendit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
)

// APIVersion is the Payments API version FINDME is built against.
const APIVersion = "2024-11-11"

// Client implements billing.Provider.
type Client struct {
	BaseURL   string
	SecretKey string
	// ChannelCode is the payment channel of every request, for example
	// DANA or OVO: a channel whose action redirects the customer to a web
	// checkout.
	ChannelCode string
	HTTP        *http.Client
}

var _ billing.Provider = (*Client)(nil)

type channelProperties struct {
	SuccessReturnURL string `json:"success_return_url"`
	FailureReturnURL string `json:"failure_return_url"`
}

type createRequest struct {
	ReferenceID       string            `json:"reference_id"`
	Type              string            `json:"type"`
	Country           string            `json:"country"`
	Currency          string            `json:"currency"`
	RequestAmount     int64             `json:"request_amount"`
	CaptureMethod     string            `json:"capture_method"`
	ChannelCode       string            `json:"channel_code"`
	ChannelProperties channelProperties `json:"channel_properties"`
	Description       string            `json:"description,omitempty"`
}

type action struct {
	Type       string `json:"type"`
	Descriptor string `json:"descriptor"`
	Value      string `json:"value"`
}

type createResponse struct {
	PaymentRequestID string   `json:"payment_request_id"`
	Actions          []action `json:"actions"`
}

// CreatePaymentRequest implements billing.Provider. A 4xx answer created
// nothing (rejected), except 409 DUPLICATE_ERROR, which means a request
// with this reference may exist; a 5xx, a timeout or a broken connection is
// ambiguous and never retried here.
func (c *Client) CreatePaymentRequest(ctx context.Context, r billing.PaymentRequest) (billing.PaymentRequestResult, error) {
	body, err := json.Marshal(createRequest{
		ReferenceID: r.ReferenceID, Type: "PAY", Country: "ID", Currency: "IDR",
		RequestAmount: r.AmountIDR, CaptureMethod: "AUTOMATIC", ChannelCode: c.ChannelCode,
		ChannelProperties: channelProperties{SuccessReturnURL: r.ReturnURL, FailureReturnURL: r.ReturnURL},
		Description:       r.Description,
	})
	if err != nil {
		return billing.PaymentRequestResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/v3/payment_requests", bytes.NewReader(body))
	if err != nil {
		return billing.PaymentRequestResult{}, err
	}
	req.SetBasicAuth(c.SecretKey, "")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-version", APIVersion)
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return billing.PaymentRequestResult{}, fmt.Errorf("%w: %w", billing.ErrProviderAmbiguous, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return billing.PaymentRequestResult{}, fmt.Errorf("%w: read body", billing.ErrProviderAmbiguous)
	}
	switch {
	case res.StatusCode == http.StatusOK || res.StatusCode == http.StatusCreated:
	case res.StatusCode == http.StatusConflict || res.StatusCode >= 500:
		return billing.PaymentRequestResult{}, fmt.Errorf("%w: status %d %s", billing.ErrProviderAmbiguous, res.StatusCode, errorCode(raw))
	default:
		return billing.PaymentRequestResult{}, fmt.Errorf("%w: status %d %s", billing.ErrProviderRejected, res.StatusCode, errorCode(raw))
	}
	var out createResponse
	if err := json.Unmarshal(raw, &out); err != nil || out.PaymentRequestID == "" {
		// Created, but unreadable: the request exists at the provider.
		return billing.PaymentRequestResult{}, fmt.Errorf("%w: unreadable response", billing.ErrProviderAmbiguous)
	}
	for _, a := range out.Actions {
		if a.Type == "REDIRECT_CUSTOMER" && a.Descriptor == "WEB_URL" && a.Value != "" {
			return billing.PaymentRequestResult{ProviderID: out.PaymentRequestID, CheckoutURL: a.Value}, nil
		}
	}
	return billing.PaymentRequestResult{}, fmt.Errorf("%w: no web checkout action for channel %s", billing.ErrProviderAmbiguous, c.ChannelCode)
}

// errorCode extracts the provider error code, never the message (which may
// echo request data).
func errorCode(raw []byte) string {
	var e struct {
		ErrorCode string `json:"error_code"`
	}
	_ = json.Unmarshal(raw, &e)
	return e.ErrorCode
}
