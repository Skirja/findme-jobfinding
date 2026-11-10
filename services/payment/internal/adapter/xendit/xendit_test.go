package xendit_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/xendit"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
)

func request() billing.PaymentRequest {
	return billing.PaymentRequest{ReferenceID: "INV-2026-000001", AmountIDR: 999000, Description: "FINDME Pro", ReturnURL: "https://findme.test/employer/billing/result?invoice_id=x"}
}

// TC-PAY-503: the adapter sends a Payments API v3 Payment Request and
// returns the redirect action as the checkout URL.
func TestTC_PAY_503_CreatePaymentRequest(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _, ok := r.BasicAuth()
		if r.URL.Path != "/v3/payment_requests" || r.Method != http.MethodPost || !ok || user != "xnd_secret" || r.Header.Get("api-version") != "2024-11-11" {
			t.Errorf("request = %s %s auth=%v %q version=%q", r.Method, r.URL.Path, ok, user, r.Header.Get("api-version"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"payment_request_id":"pr-1","status":"REQUIRES_ACTION","actions":[{"type":"PRESENT_TO_CUSTOMER","descriptor":"QR_STRING","value":"qr"},{"type":"REDIRECT_CUSTOMER","descriptor":"WEB_URL","value":"https://pay.test/1"}]}`))
	}))
	defer srv.Close()
	c := &xendit.Client{BaseURL: srv.URL, SecretKey: "xnd_secret", ChannelCode: "DANA"}
	res, err := c.CreatePaymentRequest(t.Context(), request())
	if err != nil || res.ProviderID != "pr-1" || res.CheckoutURL != "https://pay.test/1" {
		t.Fatalf("result = %+v %v", res, err)
	}
	props, _ := got["channel_properties"].(map[string]any)
	if got["reference_id"] != "INV-2026-000001" || got["request_amount"] != float64(999000) || got["currency"] != "IDR" ||
		got["type"] != "PAY" || got["channel_code"] != "DANA" || props["success_return_url"] != request().ReturnURL {
		t.Fatalf("body = %v", got)
	}
}

// TC-PAY-503: a 4xx created nothing; a 5xx, a 409 duplicate or a timeout is
// ambiguous and must be quarantined, never retried.
func TestTC_PAY_503_ProviderFailures(t *testing.T) {
	cases := []struct {
		name   string
		status int
		delay  time.Duration
		want   error
	}{
		{"bad request", http.StatusBadRequest, 0, billing.ErrProviderRejected},
		{"forbidden", http.StatusForbidden, 0, billing.ErrProviderRejected},
		{"duplicate", http.StatusConflict, 0, billing.ErrProviderAmbiguous},
		{"server error", http.StatusInternalServerError, 0, billing.ErrProviderAmbiguous},
		{"unavailable", http.StatusServiceUnavailable, 0, billing.ErrProviderAmbiguous},
		{"timeout", http.StatusCreated, 200 * time.Millisecond, billing.ErrProviderAmbiguous},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				time.Sleep(tc.delay)
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"error_code":"X","message":"secret detail"}`))
			}))
			defer srv.Close()
			c := &xendit.Client{BaseURL: srv.URL, SecretKey: "k", ChannelCode: "DANA", HTTP: &http.Client{Timeout: 50 * time.Millisecond}}
			_, err := c.CreatePaymentRequest(t.Context(), request())
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
	// Created, but without a web checkout action: the request exists.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"payment_request_id":"pr-2","actions":[]}`))
	}))
	defer srv.Close()
	c := &xendit.Client{BaseURL: srv.URL, SecretKey: "k", ChannelCode: "QRIS"}
	if _, err := c.CreatePaymentRequest(t.Context(), request()); !errors.Is(err, billing.ErrProviderAmbiguous) {
		t.Fatalf("no action = %v", err)
	}
}
