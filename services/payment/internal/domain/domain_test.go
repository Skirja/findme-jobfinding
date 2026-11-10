package domain_test

import (
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

func day(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

func ptr[T any](v T) *T { return &v }

// TC-PAY-504: a delivery must match the invoice before anything changes.
func TestTC_PAY_504_WebhookMatch(t *testing.T) {
	inv := domain.Invoice{AmountIDR: 999000, Currency: "IDR", ProviderPaymentRequestID: ptr("pr-1")}
	ok := domain.Webhook{Event: domain.EventCapture, Status: "SUCCEEDED", PaymentID: "py", PaymentRequestID: "pr-1", RequestAmount: 999000, Currency: "IDR"}
	if !ok.Match(inv) {
		t.Fatal("a matching capture must match")
	}
	for name, mutate := range map[string]func(*domain.Webhook){
		"amount":        func(w *domain.Webhook) { w.RequestAmount = 1 },
		"fraction":      func(w *domain.Webhook) { w.RequestAmount = 999000.5 },
		"currency":      func(w *domain.Webhook) { w.Currency = "USD" },
		"payment req":   func(w *domain.Webhook) { w.PaymentRequestID = "pr-2" },
		"status":        func(w *domain.Webhook) { w.Status = "FAILED" },
		"no payment id": func(w *domain.Webhook) { w.PaymentID = "" },
		"failure code":  func(w *domain.Webhook) { w.Event, w.Status = domain.EventFailure, "FAILED" },
	} {
		w := ok
		mutate(&w)
		if w.Match(inv) {
			t.Fatalf("%s mismatch must not match", name)
		}
	}
	// An ambiguous create left no provider ID: the delivery may set it.
	inv.ProviderPaymentRequestID = nil
	exp := domain.Webhook{Event: domain.EventExpiry, Status: "EXPIRED", PaymentRequestID: "pr-9", RequestAmount: 999000, Currency: "IDR"}
	if !exp.Match(inv) {
		t.Fatal("an expiry carries no payment id and must match")
	}
}

// TC-PAY-514, TC-PAY-512: the API status of a subscription.
func TestTC_PAY_514_APIStatus(t *testing.T) {
	// A 30-day plan started on 1 July ends on 31 July, exclusive (FR-512's
	// 14 days and a plan's duration_days are exact).
	end := day("2026-07-31")
	s := domain.Subscription{Status: domain.SubActive, EndDate: &end}
	if s.APIStatus(day("2026-07-30")) != domain.SubActive || !s.LiveOn(day("2026-07-30")) {
		t.Fatal("the day before the end date is the last valid day")
	}
	if s.APIStatus(day("2026-07-31")) != domain.SubExpired || s.LiveOn(day("2026-07-31")) {
		t.Fatal("on the end date the subscription is expired")
	}
	s.Trial = true
	if s.APIStatus(day("2026-07-01")) != domain.SubTrial {
		t.Fatal("an active trial is trial")
	}
	campus := domain.Subscription{Status: domain.SubActive, Plan: domain.Plan{Slug: domain.CampusPlanSlug}}
	if !campus.LiveOn(day("2099-01-01")) || !campus.HasQuota() {
		t.Fatal("the campus partnership has no end and no limit")
	}
}

// TC-PAY-507: the provider channel maps to the stored payment method.
func TestTC_PAY_507_PaymentMethod(t *testing.T) {
	for in, want := range map[string]string{
		"QRIS": "qris", "BCA_VIRTUAL_ACCOUNT": "va", "BRI_VA": "va", "CARDS": "card", "DANA": "ewallet", "": "ewallet",
	} {
		if got := domain.PaymentMethod(in); got != want {
			t.Fatalf("%q = %q, want %q", in, got, want)
		}
	}
	if domain.InvoiceNumber(2026, 7) != "INV-2026-000007" {
		t.Fatal(domain.InvoiceNumber(2026, 7))
	}
}
