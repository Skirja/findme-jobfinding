//go:build integration

package httptransport_test

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing/billingtest"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/config"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	httptransport "github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/payment/migrations"
)

const callbackToken = "test-callback-token"

// memLimiter counts requests per rule and key, ignoring time.
type memLimiter struct {
	mu sync.Mutex
	n  map[string]int
}

func (l *memLimiter) Allow(_ context.Context, rule ratelimit.Rule, key string) (ratelimit.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n[rule.Name+key]++
	if l.n[rule.Name+key] > rule.Limit {
		return ratelimit.Decision{Allowed: false, RetryAfter: 42 * time.Second}, nil
	}
	return ratelimit.Decision{Allowed: true}, nil
}

type keySource struct{ key *rsa.PrivateKey }

func (k keySource) Key(context.Context, string) (any, error) { return &k.key.PublicKey, nil }

type env struct {
	h        http.Handler
	key      *rsa.PrivateKey
	pool     *pgxpool.Pool
	orgs     *billingtest.Orgs
	provider *billingtest.Provider
	starter  uuid.UUID
	pro      uuid.UUID
	inactive uuid.UUID
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	ctx := context.Background()
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{pool: pool, orgs: billingtest.NewOrgs(), provider: &billingtest.Provider{}, key: testkit.RSAKey(t)}
	for _, p := range []struct {
		dst              *uuid.UUID
		name, slug       string
		price            int64
		posts            int
		featured, active bool
	}{
		{&e.starter, "Starter", "starter", 299000, 5, false, true},
		{&e.pro, "Pro", "pro", 999000, 20, true, true},
		{&e.inactive, "Legacy", "legacy", 199000, 3, false, false},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, is_featured_allowed, is_sponsored_allowed, has_analytics, has_talent_pool, features, is_active)
			VALUES ($1, $2, $3, 30, $4, $5, $5, true, $5, '["x"]'::jsonb, $6) RETURNING id`,
			p.name, p.slug, p.price, p.posts, p.featured, p.active).Scan(p.dst); err != nil {
			t.Fatal(err)
		}
	}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cfg := billing.DefaultConfig()
	cfg.WebOrigin = "https://findme.test"
	cfg.PostCreditPriceIDR = 99000
	svc := billing.New(cfg, billing.Deps{
		Store: postgres.NewStore(pool), Provider: e.provider, Organizations: e.orgs, Clock: time.Now, Logger: logger,
	})
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		if err := httptransport.Mount(api, httptransport.Options{
			Service: svc, Verifier: authjwt.NewVerifier(keySource{e.key}), Limiter: &memLimiter{n: map[string]int{}},
			Logger: logger, CallbackToken: callbackToken,
		}); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	h = testkit.ConformResponses(t, gen.GetSpec, h)
	e.h = h
	return e
}

func (e *env) token(t *testing.T, id uuid.UUID, role string) string {
	t.Helper()
	return testkit.MintJWT(t, e.key, testkit.TokenOptions{Subject: id.String(), Role: role})
}

// employer registers a company owned by a new employer and returns the
// owner's token and the organization.
func (e *env) employer(t *testing.T) (string, uuid.UUID, uuid.UUID) {
	t.Helper()
	owner := uuid.Must(uuid.NewV7())
	org := e.orgs.Org(domain.OrgCompany, owner)
	return e.token(t, owner, "employer"), org, owner
}

type response struct {
	Status int
	Body   map[string]any
	Header http.Header
}

func (r response) code() string {
	e, _ := r.Body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func (r response) data() map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func (r response) list() []map[string]any {
	raw, _ := r.Body["data"].([]any)
	out := make([]map[string]any, len(raw))
	for i, v := range raw {
		out[i], _ = v.(map[string]any)
	}
	return out
}

func want(t *testing.T, r response, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		t.Fatalf("status = %d code = %q, want %d %q (%v)", r.Status, r.code(), status, code, r.Body)
	}
}

func (e *env) do(t *testing.T, method, path, tok string, body any, headers ...string) response {
	t.Helper()
	var rd io.Reader
	if body != nil {
		if s, ok := body.(string); ok {
			rd = strings.NewReader(s)
		} else {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			rd = bytes.NewReader(b)
		}
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	out := response{Status: rec.Code, Header: rec.Header()}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out.Body); err != nil {
			t.Fatalf("%s %s: body is not JSON: %q", method, path, rec.Body.String())
		}
	}
	return out
}

func (e *env) subscribe(t *testing.T, tok string, plan uuid.UUID, key string) response {
	t.Helper()
	return e.do(t, http.MethodPost, "/api/v1/payment/subscribe", tok, map[string]any{"plan_id": plan}, "Idempotency-Key", key)
}

// webhook posts a provider delivery with the right token.
func (e *env) webhook(t *testing.T, id string, body map[string]any) response {
	t.Helper()
	return e.do(t, http.MethodPost, "/webhooks/xendit", "", body, "x-callback-token", callbackToken, "webhook-id", id)
}

// payload builds a provider-native delivery for an invoice.
func payload(event, status, reference, prID string, amount int64) map[string]any {
	data := map[string]any{
		"payment_request_id": prID, "reference_id": reference, "request_amount": amount,
		"currency": "IDR", "status": status, "channel_code": "QRIS",
	}
	if event != "payment_request.expiry" {
		data["payment_id"] = "py-" + uuid.NewString()
	}
	if event == "payment.failure" {
		data["failure_code"] = "INSUFFICIENT_BALANCE"
	}
	return map[string]any{"event": event, "business_id": "biz", "created": time.Now().UTC().Format(time.RFC3339), "data": data}
}

func capturePayload(reference string, amount int64) map[string]any {
	return payload("payment.capture", "SUCCEEDED", reference, "pr-"+reference, amount)
}

// events returns the outbox payloads of subject for aggregate id.
func (e *env) events(t *testing.T, subject string, aggregate uuid.UUID) [][]byte {
	t.Helper()
	rows, err := e.pool.Query(t.Context(), `SELECT payload FROM outbox_events WHERE subject = $1 AND aggregate_id = $2 ORDER BY id`, subject, aggregate)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out [][]byte
	for rows.Next() {
		var p []byte
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func str(m map[string]any, k string) string { s, _ := m[k].(string); return s }

func num(m map[string]any, k string) float64 { f, _ := m[k].(float64); return f }

func TestTC_PAY_HTTP(t *testing.T) {
	e := newEnv(t)

	// TC-PAY-501: the public plan list is sorted by price, hides inactive
	// plans and the campus partnership; the credit price is public too.
	t.Run("TC-PAY-501 plans", func(t *testing.T) {
		r := e.do(t, http.MethodGet, "/api/v1/payment/plans", "", nil)
		want(t, r, 200, "")
		list := r.list()
		if len(list) != 2 || str(list[0], "slug") != "starter" || str(list[1], "slug") != "pro" || num(list[1], "price_idr") != 999000 {
			t.Fatalf("plans = %v", list)
		}
		r = e.do(t, http.MethodGet, "/api/v1/payment/post-credits/pricing", "", nil)
		want(t, r, 200, "")
		if d := r.data(); num(d, "unit_price_idr") != 99000 || str(d, "currency") != "IDR" || num(d, "max_quantity") != 50 {
			t.Fatalf("pricing = %v", d)
		}
	})

	// TC-PAY-502: authorization of the employer endpoints.
	t.Run("TC-PAY-502 authorization", func(t *testing.T) {
		body := map[string]any{"plan_id": e.pro}
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/subscribe", "", body, "Idempotency-Key", "k"), 401, "UNAUTHORIZED")
		for _, role := range []string{"seeker", "campus", "admin"} {
			tok := e.token(t, uuid.Must(uuid.NewV7()), role)
			want(t, e.subscribe(t, tok, e.pro, "k-"+role), 403, "ROLE_NOT_ALLOWED")
			want(t, e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil), 403, "ROLE_NOT_ALLOWED")
		}
		lonely := e.token(t, uuid.Must(uuid.NewV7()), "employer")
		want(t, e.subscribe(t, lonely, e.pro, "k-lonely"), 404, "ORGANIZATION_NOT_FOUND")
		_, org, _ := e.employer(t)
		recruiter := uuid.Must(uuid.NewV7())
		e.orgs.Join(recruiter, org, false)
		rt := e.token(t, recruiter, "employer")
		want(t, e.subscribe(t, rt, e.pro, "k-rec"), 403, "FORBIDDEN")
		want(t, e.do(t, http.MethodGet, "/api/v1/payment/invoices", rt, nil), 403, "FORBIDDEN")
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/post-purchases", rt, map[string]any{"quantity": 1}, "Idempotency-Key", "k"), 403, "FORBIDDEN")
		// A recruiter still reads the plan usage (FR-508).
		want(t, e.do(t, http.MethodGet, "/api/v1/payment/subscription", rt, nil), 200, "")
	})

	// TC-PAY-502, TC-PAY-503: subscribe validation, checkout and
	// idempotent replay.
	t.Run("TC-PAY-502 subscribe idempotent", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/subscribe", tok, map[string]any{"plan_id": e.pro}), 422, "VALIDATION_FAILED")
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/subscribe", tok, `{"plan_id":`, "Idempotency-Key", "x"), 400, "INVALID_REQUEST")
		want(t, e.subscribe(t, tok, uuid.Must(uuid.NewV7()), "k0"), 422, "VALIDATION_FAILED")
		want(t, e.subscribe(t, tok, e.inactive, "k0b"), 422, "VALIDATION_FAILED")

		calls := e.provider.Calls()
		first := e.subscribe(t, tok, e.pro, "key-1")
		want(t, first, 201, "")
		d := first.data()
		if str(d, "status") != "pending" || num(d, "amount_idr") != 999000 || !strings.HasPrefix(str(d, "invoice_number"), "INV-") ||
			str(d, "checkout_url") != "https://checkout.test/"+str(d, "invoice_number") {
			t.Fatalf("checkout = %v", d)
		}
		last := e.provider.Requests[len(e.provider.Requests)-1]
		if last.ReferenceID != str(d, "invoice_number") || last.AmountIDR != 999000 ||
			last.ReturnURL != "https://findme.test/employer/billing/result?invoice_id="+str(d, "invoice_id") {
			t.Fatalf("provider request = %+v", last)
		}
		again := e.subscribe(t, tok, e.pro, "key-1")
		want(t, again, 201, "")
		if fmt.Sprint(again.data()) != fmt.Sprint(d) || e.provider.Calls() != calls+1 {
			t.Fatalf("replay = %v (calls %d → %d)", again.data(), calls, e.provider.Calls())
		}
		// A plan withdrawn after the first call still replays the first answer.
		if _, err := e.pool.Exec(t.Context(), `UPDATE plans SET is_active = false WHERE id = $1`, e.pro); err != nil {
			t.Fatal(err)
		}
		withdrawn := e.subscribe(t, tok, e.pro, "key-1")
		want(t, withdrawn, 201, "")
		want(t, e.subscribe(t, tok, e.pro, "key-new"), 422, "VALIDATION_FAILED")
		if _, err := e.pool.Exec(t.Context(), `UPDATE plans SET is_active = true WHERE id = $1`, e.pro); err != nil {
			t.Fatal(err)
		}
		if str(withdrawn.data(), "invoice_id") != str(d, "invoice_id") {
			t.Fatal("the replay must return the first checkout")
		}
		want(t, e.subscribe(t, tok, e.starter, "key-1"), 409, "IDEMPOTENCY_KEY_REUSED")
		if n := e.count(t, `SELECT count(*) FROM invoices WHERE invoice_number = $1`, str(d, "invoice_number")); n != 1 {
			t.Fatalf("invoices = %d", n)
		}
		// A pending subscription is not the current one.
		r := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil)
		want(t, r, 200, "")
		if r.Body["data"] != nil {
			t.Fatalf("pending must not be current: %v", r.Body["data"])
		}
	})

	// TC-PAY-503: an ambiguous provider timeout quarantines the attempt as
	// reconciling and is never retried; a definite rejection fails it.
	t.Run("TC-PAY-503 ambiguous and rejected", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		e.provider.SetErr(fmt.Errorf("%w: timeout", billing.ErrProviderAmbiguous))
		want(t, e.subscribe(t, tok, e.pro, "amb"), 502, "PAYMENT_GATEWAY_ERROR")
		calls := e.provider.Calls()
		e.provider.SetErr(nil)
		want(t, e.subscribe(t, tok, e.pro, "amb"), 502, "PAYMENT_GATEWAY_ERROR")
		if e.provider.Calls() != calls {
			t.Fatal("a reconciling attempt must never be retried")
		}
		var ref string
		if err := e.pool.QueryRow(t.Context(), `SELECT provider_reference_id FROM idempotency_records WHERE idempotency_key = 'amb' AND provider_attempt_status = 'reconciling'`).Scan(&ref); err != nil {
			t.Fatalf("reconciling record: %v", err)
		}
		// A provider callback resolves it and activates the subscription.
		want(t, e.webhook(t, "wh-amb", capturePayload(ref, 999000)), 200, "")
		r := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil)
		if str(r.data(), "status") != "active" {
			t.Fatalf("after capture = %v", r.Body)
		}
		if n := e.count(t, `SELECT count(*) FROM idempotency_records WHERE idempotency_key = 'amb' AND provider_attempt_status = 'resolved'`); n != 1 {
			t.Fatal("the callback must resolve the reconciling attempt")
		}

		// A first checkout that the provider rejects never becomes the
		// current subscription.
		fresh, _, _ := e.employer(t)
		e.provider.SetErr(fmt.Errorf("%w: status 400", billing.ErrProviderRejected))
		want(t, e.subscribe(t, fresh, e.pro, "rej-fresh"), 502, "PAYMENT_GATEWAY_ERROR")
		if cur := e.do(t, http.MethodGet, "/api/v1/payment/subscription", fresh, nil); cur.Body["data"] != nil {
			t.Fatalf("a rejected checkout must not be current: %v", cur.Body["data"])
		}
		r = e.subscribe(t, tok, e.starter, "rej")
		e.provider.SetErr(nil)
		want(t, r, 502, "PAYMENT_GATEWAY_ERROR")
		want(t, e.subscribe(t, tok, e.starter, "rej"), 502, "PAYMENT_GATEWAY_ERROR")
		if n := e.count(t, `SELECT count(*) FROM idempotency_records i JOIN invoices v ON v.invoice_number = i.provider_reference_id
			WHERE i.idempotency_key = 'rej' AND i.provider_attempt_status = 'failed' AND v.status = 'failed'`); n != 1 {
			t.Fatal("a rejected request fails its attempt and invoice")
		}
	})

	// TC-PAY-504..TC-PAY-507, TC-PAY-516: a validated capture marks the
	// invoice paid, records the transaction, activates the subscription and
	// emits payment.completed in one transaction.
	t.Run("TC-PAY-506 capture activates", func(t *testing.T) {
		tok, org, owner := e.employer(t)
		c := e.subscribe(t, tok, e.pro, "cap").data()
		ref := str(c, "invoice_number")
		want(t, e.webhook(t, "wh-cap-1", capturePayload(ref, 999000)), 200, "")

		sub := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil).data()
		plan, _ := sub["plan"].(map[string]any)
		if str(sub, "status") != "active" || num(sub, "posts_limit") != 20 || num(sub, "posts_used") != 0 ||
			num(sub, "posts_remaining") != 20 || str(plan, "slug") != "pro" || str(sub, "start_date") == "" || str(sub, "end_date") == "" {
			t.Fatalf("subscription = %v", sub)
		}
		start, _ := time.Parse(time.DateOnly, str(sub, "start_date"))
		end, _ := time.Parse(time.DateOnly, str(sub, "end_date"))
		if end.Sub(start) != 30*24*time.Hour {
			t.Fatalf("period = %s .. %s", start, end)
		}
		inv := e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+str(c, "invoice_id"), tok, nil)
		want(t, inv, 200, "")
		d := inv.data()
		txs, _ := d["transactions"].([]any)
		if str(d, "status") != "paid" || d["paid_at"] == nil || d["checkout_url"] != nil || len(txs) != 1 {
			t.Fatalf("invoice = %v", d)
		}
		tx0, _ := txs[0].(map[string]any)
		if str(tx0, "status") != "success" || str(tx0, "payment_method") != "qris" {
			t.Fatalf("transaction = %v", tx0)
		}
		evs := e.events(t, billing.SubjectPaymentCompleted, uuid.MustParse(str(c, "invoice_id")))
		if len(evs) != 1 {
			t.Fatalf("payment.completed events = %d", len(evs))
		}
		eventschema.RequireValidEvent(t, evs[0])
		var ce struct {
			Data map[string]any `json:"data"`
		}
		_ = json.Unmarshal(evs[0], &ce)
		if str(ce.Data, "organization_id") != org.String() || str(ce.Data, "billing_contact_user_id") != owner.String() ||
			str(ce.Data, "purpose") != "subscription" || str(ce.Data, "plan_name") != "Pro" {
			t.Fatalf("event data = %v", ce.Data)
		}
		// A replay of the same delivery is a no-op; another payload under the
		// same webhook-id is a conflict.
		before := e.count(t, `SELECT count(*) FROM transactions`)
		want(t, e.webhook(t, "wh-cap-1", capturePayload(ref, 999000)), 409, "WEBHOOK_REPLAY_CONFLICT")
		body := capturePayload(ref, 999000)
		raw, _ := json.Marshal(body)
		r1 := e.do(t, http.MethodPost, "/webhooks/xendit", "", string(raw), "x-callback-token", callbackToken, "webhook-id", "wh-cap-2")
		r2 := e.do(t, http.MethodPost, "/webhooks/xendit", "", string(raw), "x-callback-token", callbackToken, "webhook-id", "wh-cap-2")
		want(t, r1, 200, "")
		want(t, r2, 200, "")
		if len(e.events(t, billing.SubjectPaymentCompleted, uuid.MustParse(str(c, "invoice_id")))) != 1 {
			t.Fatal("a paid invoice must not emit payment.completed twice")
		}
		if e.count(t, `SELECT count(*) FROM transactions`) != before+1 {
			t.Fatal("the exact replay must not add a transaction")
		}
		// paid is terminal against a later failure or expiry.
		want(t, e.webhook(t, "wh-cap-fail", payload("payment.failure", "FAILED", ref, "pr-"+ref, 999000)), 200, "")
		want(t, e.webhook(t, "wh-cap-exp", payload("payment_request.expiry", "EXPIRED", ref, "pr-"+ref, 999000)), 200, "")
		if str(e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+str(c, "invoice_id"), tok, nil).data(), "status") != "paid" {
			t.Fatal("paid must be terminal")
		}
	})

	// TC-PAY-506, TC-PAY-514: a paid plan replaces the live one, which
	// emits subscription.expired; a capture for an organization deleted in
	// Job is still recorded, without a notification.
	t.Run("TC-PAY-506 replacement and vanished organization", func(t *testing.T) {
		tok, org, _ := e.employer(t)
		first := e.subscribe(t, tok, e.starter, "rp1").data()
		want(t, e.webhook(t, "wh-rp1", capturePayload(str(first, "invoice_number"), 299000)), 200, "")
		second := e.subscribe(t, tok, e.pro, "rp2").data()
		want(t, e.webhook(t, "wh-rp2", capturePayload(str(second, "invoice_number"), 999000)), 200, "")
		if evs := e.events(t, billing.SubjectSubscriptionExpired, uuid.MustParse(str(first, "subscription_id"))); len(evs) != 1 {
			t.Fatalf("replaced subscription expired events = %d", len(evs))
		}
		if plan, _ := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil).data()["plan"].(map[string]any); str(plan, "slug") != "pro" {
			t.Fatalf("current plan = %v", plan)
		}
		third := e.subscribe(t, tok, e.starter, "rp3").data()
		e.orgs.Remove(org)
		want(t, e.webhook(t, "wh-rp3", capturePayload(str(third, "invoice_number"), 299000)), 200, "")
		if n := e.count(t, `SELECT count(*) FROM invoices WHERE id = $1 AND status = 'paid'`, str(third, "invoice_id")); n != 1 {
			t.Fatal("a capture for a vanished organization must still mark the invoice paid")
		}
		if evs := e.events(t, billing.SubjectPaymentCompleted, uuid.MustParse(str(third, "invoice_id"))); len(evs) != 0 {
			t.Fatal("no notification without a billing contact")
		}
	})

	// TC-PAY-505: the callback token is checked before the body.
	t.Run("TC-PAY-505 webhook auth", func(t *testing.T) {
		body := capturePayload("INV-unknown", 1)
		receipts := e.count(t, `SELECT count(*) FROM webhook_receipts`)
		want(t, e.do(t, http.MethodPost, "/webhooks/xendit", "", body, "x-callback-token", "wrong", "webhook-id", "w1"), 401, "UNAUTHORIZED")
		want(t, e.do(t, http.MethodPost, "/webhooks/xendit", "", body, "webhook-id", "w1"), 401, "UNAUTHORIZED")
		want(t, e.do(t, http.MethodPost, "/webhooks/xendit", "", body, "x-callback-token", callbackToken), 401, "UNAUTHORIZED")
		want(t, e.do(t, http.MethodPost, "/webhooks/xendit", "", `{"event":`, "x-callback-token", "wrong", "webhook-id", "w1"), 401, "UNAUTHORIZED")
		if e.count(t, `SELECT count(*) FROM webhook_receipts`) != receipts {
			t.Fatal("an unauthenticated delivery must leave no trace")
		}
		want(t, e.do(t, http.MethodPost, "/webhooks/xendit", "", `{"event":`, "x-callback-token", callbackToken, "webhook-id", "w1"), 400, "INVALID_REQUEST")
		want(t, e.webhook(t, "w2", map[string]any{"event": "payment.capture"}), 422, "VALIDATION_FAILED")
		want(t, e.webhook(t, "w3", body), 404, "NOT_FOUND")
		// The generated /api/v1 twin of the path never processes deliveries.
		want(t, e.do(t, http.MethodPost, "/api/v1/webhooks/xendit", "", body, "x-callback-token", callbackToken, "webhook-id", "w4"), 404, "NOT_FOUND")
	})

	// TC-PAY-504: amount, currency or provider-ID mismatches are rejected
	// without changing state; a replay answers the same.
	t.Run("TC-PAY-504 mismatch rejected", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		c := e.subscribe(t, tok, e.starter, "mm").data()
		ref := str(c, "invoice_number")
		wrong := capturePayload(ref, 1000)
		want(t, e.webhook(t, "mm-amount", wrong), 422, "VALIDATION_FAILED")
		want(t, e.webhook(t, "mm-amount", wrong), 422, "VALIDATION_FAILED")
		cur := capturePayload(ref, 299000)
		cur["data"].(map[string]any)["currency"] = "USD"
		want(t, e.webhook(t, "mm-currency", cur), 422, "VALIDATION_FAILED")
		want(t, e.webhook(t, "mm-pr", payload("payment.capture", "SUCCEEDED", ref, "pr-other", 299000)), 422, "VALIDATION_FAILED")
		want(t, e.webhook(t, "mm-status", payload("payment.capture", "FAILED", ref, "pr-"+ref, 299000)), 422, "VALIDATION_FAILED")
		inv := e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+str(c, "invoice_id"), tok, nil).data()
		txs, _ := inv["transactions"].([]any)
		if str(inv, "status") != "pending" || len(txs) != 0 {
			t.Fatalf("a mismatch must change nothing: %v", inv)
		}
		if n := e.count(t, `SELECT count(*) FROM webhook_receipts WHERE webhook_id LIKE 'mm-%' AND status = 'rejected'`); n != 4 {
			t.Fatalf("rejected receipts = %d", n)
		}
	})

	// TC-PAY-504: a capture after an expiry (or failure) promotes the
	// invoice; failure and expiry of an unpaid invoice are recorded.
	t.Run("TC-PAY-504 capture after expiry", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		c := e.subscribe(t, tok, e.starter, "late").data()
		ref, id := str(c, "invoice_number"), str(c, "invoice_id")
		want(t, e.webhook(t, "late-fail", payload("payment.failure", "FAILED", ref, "pr-"+ref, 299000)), 200, "")
		if str(e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+id, tok, nil).data(), "status") != "failed" {
			t.Fatal("failure must fail an unpaid invoice")
		}
		want(t, e.webhook(t, "late-exp", payload("payment_request.expiry", "EXPIRED", ref, "pr-"+ref, 299000)), 200, "")
		if str(e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+id, tok, nil).data(), "status") != "void" {
			t.Fatal("expiry must void an unpaid invoice")
		}
		want(t, e.webhook(t, "late-cap", capturePayload(ref, 299000)), 200, "")
		inv := e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+id, tok, nil).data()
		txs, _ := inv["transactions"].([]any)
		if str(inv, "status") != "paid" || len(txs) != 2 {
			t.Fatalf("a late capture must promote the invoice: %v", inv)
		}
		if str(e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil).data(), "status") != "active" {
			t.Fatal("the promoted invoice activates its subscription")
		}
	})

	// TC-PAY-508, TC-PAY-509, TC-PAY-510: current subscription and invoices
	// are scoped to the caller's organization.
	t.Run("TC-PAY-509 invoices scoped", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		r := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil)
		want(t, r, 200, "")
		if meta, _ := r.Body["meta"].(map[string]any); r.Body["data"] != nil || meta["trial_available"] != true {
			t.Fatalf("no subscription yet = %v", r.Body)
		}
		a := e.subscribe(t, tok, e.starter, "i1").data()
		e.subscribe(t, tok, e.pro, "i2")
		list := e.do(t, http.MethodGet, "/api/v1/payment/invoices?per_page=1", tok, nil)
		want(t, list, 200, "")
		meta, _ := list.Body["meta"].(map[string]any)
		if len(list.list()) != 1 || num(meta, "total") != 2 || num(meta, "total_pages") != 2 ||
			str(list.list()[0], "plan_name") != "Pro" || str(list.list()[0], "purpose") != "subscription" {
			t.Fatalf("invoices = %v %v", list.list(), meta)
		}
		other, _, _ := e.employer(t)
		want(t, e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+str(a, "invoice_id"), other, nil), 404, "NOT_FOUND")
		want(t, e.do(t, http.MethodGet, "/api/v1/payment/invoices/not-a-uuid", tok, nil), 422, "VALIDATION_FAILED")
		if n := len(e.do(t, http.MethodGet, "/api/v1/payment/invoices", other, nil).list()); n != 0 {
			t.Fatalf("another organization sees %d invoices", n)
		}
	})

	// TC-PAY-511: cancel ends the live subscription at once and emits
	// subscription.expired.
	t.Run("TC-PAY-511 cancel", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/subscription/cancel", tok, nil), 409, "INVALID_STATE")
		c := e.subscribe(t, tok, e.pro, "cn").data()
		e.webhook(t, "wh-cn", capturePayload(str(c, "invoice_number"), 999000))
		r := e.do(t, http.MethodPost, "/api/v1/payment/subscription/cancel", tok, nil)
		want(t, r, 200, "")
		if str(r.data(), "status") != "cancelled" {
			t.Fatalf("cancel = %v", r.data())
		}
		if str(e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil).data(), "status") != "cancelled" {
			t.Fatal("the cancelled subscription stays visible as the latest one")
		}
		evs := e.events(t, billing.SubjectSubscriptionExpired, uuid.MustParse(str(c, "subscription_id")))
		if len(evs) != 1 {
			t.Fatalf("expired events = %d", len(evs))
		}
		eventschema.RequireValidEvent(t, evs[0])
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/subscription/cancel", tok, nil), 409, "INVALID_STATE")
	})

	// TC-PAY-512, TC-PAY-513: one 14-day, 3-post trial per organization.
	t.Run("TC-PAY-512 trial", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/trial", tok, map[string]any{"plan_id": uuid.New()}), 422, "VALIDATION_FAILED")
		r := e.do(t, http.MethodPost, "/api/v1/payment/trial", tok, map[string]any{"plan_id": e.pro})
		want(t, r, 201, "")
		d := r.data()
		start, _ := time.Parse(time.DateOnly, str(d, "start_date"))
		end, _ := time.Parse(time.DateOnly, str(d, "end_date"))
		if num(d, "posts_limit") != 3 || num(d, "posts_used") != 0 || end.Sub(start) != 14*24*time.Hour {
			t.Fatalf("trial = %v", d)
		}
		sub := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil).data()
		plan, _ := sub["plan"].(map[string]any)
		if str(sub, "status") != "trial" || plan["is_featured_allowed"] != true || num(sub, "posts_limit") != 3 {
			t.Fatalf("trial subscription = %v", sub)
		}
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/trial", tok, map[string]any{"plan_id": e.pro}), 409, "DUPLICATE_RESOURCE")
		if meta, _ := e.do(t, http.MethodGet, "/api/v1/payment/subscription", tok, nil).Body["meta"].(map[string]any); meta["trial_available"] != false {
			t.Fatalf("trial used, meta = %v", meta)
		}
		// Cancelling the trial does not give a second one.
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/subscription/cancel", tok, nil), 200, "")
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/trial", tok, map[string]any{"plan_id": e.starter}), 409, "DUPLICATE_RESOURCE")

		// A paid subscription blocks a trial.
		paid, _, _ := e.employer(t)
		c := e.subscribe(t, paid, e.starter, "tp").data()
		e.webhook(t, "wh-tp", capturePayload(str(c, "invoice_number"), 299000))
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/trial", paid, map[string]any{"plan_id": e.pro}), 409, "INVALID_STATE")
	})

	// TC-PAY-519..TC-PAY-521: credits are bought through a checkout and
	// usable only after a validated capture.
	t.Run("TC-PAY-520 credits", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/post-purchases", tok, map[string]any{"quantity": 0}, "Idempotency-Key", "c0"), 422, "VALIDATION_FAILED")
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/post-purchases", tok, map[string]any{"quantity": 51}, "Idempotency-Key", "c0"), 422, "VALIDATION_FAILED")
		r := e.do(t, http.MethodPost, "/api/v1/payment/post-purchases", tok, map[string]any{"quantity": 3}, "Idempotency-Key", "c1")
		want(t, r, 201, "")
		c := r.data()
		if num(c, "amount_idr") != 297000 || str(c, "status") != "pending" {
			t.Fatalf("checkout = %v", c)
		}
		again := e.do(t, http.MethodPost, "/api/v1/payment/post-purchases", tok, map[string]any{"quantity": 3}, "Idempotency-Key", "c1")
		want(t, again, 201, "")
		if str(again.data(), "invoice_id") != str(c, "invoice_id") {
			t.Fatal("replay must return the first checkout")
		}
		want(t, e.do(t, http.MethodPost, "/api/v1/payment/post-purchases", tok, map[string]any{"quantity": 2}, "Idempotency-Key", "c1"), 409, "IDEMPOTENCY_KEY_REUSED")
		list := e.do(t, http.MethodGet, "/api/v1/payment/post-purchases", tok, nil)
		meta, _ := list.Body["meta"].(map[string]any)
		if len(list.list()) != 1 || str(list.list()[0], "status") != "pending" || num(meta, "credits_remaining") != 0 {
			t.Fatalf("before payment = %v %v", list.list(), meta)
		}
		want(t, e.webhook(t, "wh-c1", capturePayload(str(c, "invoice_number"), 297000)), 200, "")
		list = e.do(t, http.MethodGet, "/api/v1/payment/post-purchases", tok, nil)
		meta, _ = list.Body["meta"].(map[string]any)
		if str(list.list()[0], "status") != "active" || num(list.list()[0], "remaining") != 3 || num(meta, "credits_remaining") != 3 {
			t.Fatalf("after payment = %v %v", list.list(), meta)
		}
		inv := e.do(t, http.MethodGet, "/api/v1/payment/invoices/"+str(c, "invoice_id"), tok, nil).data()
		pp, _ := inv["post_purchase"].(map[string]any)
		if str(inv, "purpose") != "post_purchase" || num(pp, "quantity") != 3 || inv["subscription"] != nil {
			t.Fatalf("invoice = %v", inv)
		}
		evs := e.events(t, billing.SubjectPaymentCompleted, uuid.MustParse(str(c, "invoice_id")))
		if len(evs) != 1 {
			t.Fatal("credit payment must emit payment.completed")
		}
		eventschema.RequireValidEvent(t, evs[0])
	})

	// Subscribe and purchases are rate limited per user.
	t.Run("rate limit", func(t *testing.T) {
		tok, _, _ := e.employer(t)
		var last response
		for i := range 11 {
			last = e.subscribe(t, tok, e.starter, fmt.Sprintf("rl-%d", i))
		}
		want(t, last, 429, "RATE_LIMITED")
		if last.Header.Get("Retry-After") == "" {
			t.Fatal("429 must carry Retry-After")
		}
	})
}
