package httptransport_test

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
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

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify/notifytest"
	httptransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http/gen"
)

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

// keySource serves the public half of key for every kid.
type keySource struct{ key *rsa.PrivateKey }

func (k keySource) Key(context.Context, string) (any, error) { return &k.key.PublicKey, nil }

type httpEnv struct {
	h   http.Handler
	key *rsa.PrivateKey
	svc *notify.Service
}

func newService(store notify.Store) *notify.Service {
	return notify.New(notify.Config{WebOrigin: "https://findme.test", From: "FINDME <no-reply@findme.test>"}, notify.Deps{
		Store: store, Mailer: &notifytest.Mailer{}, Clock: time.Now,
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
}

// newHTTPEnv mounts the transport over svc with a local verifier and an
// in-memory limiter.
func newHTTPEnv(t *testing.T, svc *notify.Service) *httpEnv {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	key := testkit.RSAKey(t)
	opts := httptransport.Options{
		Service:  svc,
		Verifier: authjwt.NewVerifier(keySource{key}),
		Limiter:  &memLimiter{n: map[string]int{}},
		Logger:   logger,
	}
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		if err := httptransport.Mount(api, opts); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	h = testkit.ConformResponses(t, gen.GetSpec, h)
	return &httpEnv{h: h, key: key, svc: svc}
}

func (e *httpEnv) user(t *testing.T, role string) (uuid.UUID, string) {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	return id, testkit.MintJWT(t, e.key, testkit.TokenOptions{Subject: id.String(), Role: role})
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

func (r response) meta() map[string]any {
	m, _ := r.Body["meta"].(map[string]any)
	return m
}

func want(t *testing.T, r response, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		t.Fatalf("status = %d code = %q, want %d %q (%v)", r.Status, r.code(), status, code, r.Body)
	}
}

func (e *httpEnv) do(t *testing.T, method, path, tok string, body any) response {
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

// seed registers id and gives it a verified-organization notification, the
// way the consumers do.
func seed(t *testing.T, store notify.Store, svc *notify.Service, id uuid.UUID, email string) {
	t.Helper()
	err := store.InTx(t.Context(), func(ctx context.Context, tx notify.Tx) error {
		if err := svc.OnUserRegistered(ctx, tx, uuid.Must(uuid.NewV7()), notify.Registration{UserID: id, Email: email, FullName: "Budi", Role: "employer"}); err != nil {
			return err
		}
		return svc.OnOrganizationVerificationUpdated(ctx, tx, notify.VerificationUpdate{
			OrganizationID: uuid.Must(uuid.NewV7()), OrganizationType: "company", OwnerUserID: id, Status: "verified",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

const someID = "0192a3b4-0000-7000-8000-000000000001"

// TC-NOTIF-902..TC-NOTIF-907: every endpoint needs a bearer token.
func TestTC_NOTIF_902_AnonymousIsUnauthorized(t *testing.T) {
	e := newHTTPEnv(t, newService(notifytest.NewStore()))
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/notifications"},
		{http.MethodPost, "/api/v1/notifications/" + someID + "/read"},
		{http.MethodPost, "/api/v1/notifications/read-all"},
		{http.MethodDelete, "/api/v1/notifications/" + someID},
		{http.MethodGet, "/api/v1/notifications/preferences"},
	} {
		want(t, e.do(t, c.method, c.path, "", nil), 401, "UNAUTHORIZED")
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", "", map[string]any{"system": false}), 401, "UNAUTHORIZED")
}

// TC-NOTIF-902..TC-NOTIF-905 and TC-NOTIF-907 over the in-memory store.
func TestTC_NOTIF_902_HTTP(t *testing.T) {
	store := notifytest.NewStore()
	RunInboxScenario(t, store, newService(store))
}

// RunInboxScenario drives the notification API end to end over store,
// including access to another user's notifications (IDOR) and every role.
func RunInboxScenario(t *testing.T, store notify.Store, svc *notify.Service) {
	e := newHTTPEnv(t, svc)
	meID, me := e.user(t, "employer")
	otherID, other := e.user(t, "seeker")
	seed(t, store, svc, meID, "me@example.com")
	seed(t, store, svc, otherID, "other@example.com")

	// FR-902: list, newest first, with the unread count.
	r := e.do(t, http.MethodGet, "/api/v1/notifications", me, nil)
	want(t, r, 200, "")
	items := r.list()
	if len(items) != 2 || items[0]["type"] != "organization_verified" || items[1]["type"] != "system" {
		t.Fatalf("list = %v", r.Body)
	}
	m := r.meta()
	if m["unread_count"] != 2.0 || m["total"] != 2.0 || m["page"] != 1.0 || m["per_page"] != 20.0 || m["total_pages"] != 1.0 {
		t.Fatalf("meta = %v", m)
	}
	first := items[0]
	if first["is_read"] != false || first["read_at"] != nil || first["title"] == "" || first["created_at"] == nil {
		t.Fatalf("item = %v", first)
	}
	if d, _ := first["data"].(map[string]any); d["kind"] != "organization_verified" {
		t.Fatalf("data = %v", first["data"])
	}
	r = e.do(t, http.MethodGet, "/api/v1/notifications?type=system", me, nil)
	if want(t, r, 200, ""); len(r.list()) != 1 || r.meta()["unread_count"] != 2.0 {
		t.Fatalf("type filter = %v", r.Body)
	}
	r = e.do(t, http.MethodGet, "/api/v1/notifications?per_page=1&page=2", me, nil)
	if want(t, r, 200, ""); len(r.list()) != 1 || r.meta()["total_pages"] != 2.0 {
		t.Fatalf("page 2 = %v", r.Body)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/notifications?type=welcome", me, nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodGet, "/api/v1/notifications?is_read=maybe", me, nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodGet, "/api/v1/notifications?per_page=101", me, nil), 422, "VALIDATION_FAILED")

	// FR-903: mark read; another user's notification is not found (IDOR).
	theirs := e.do(t, http.MethodGet, "/api/v1/notifications", other, nil).list()[0]["id"].(string)
	mine := first["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/notifications/"+theirs+"/read", me, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/notifications/not-a-uuid/read", me, nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPost, "/api/v1/notifications/"+someID+"/read", me, nil), 404, "NOT_FOUND")
	r = e.do(t, http.MethodPost, "/api/v1/notifications/"+mine+"/read", me, nil)
	if want(t, r, 200, ""); r.data()["is_read"] != true || r.data()["read_at"] == nil {
		t.Fatalf("read = %v", r.Body)
	}
	r = e.do(t, http.MethodGet, "/api/v1/notifications?is_read=false", me, nil)
	if want(t, r, 200, ""); len(r.list()) != 1 || r.meta()["unread_count"] != 1.0 {
		t.Fatalf("unread = %v", r.Body)
	}

	// FR-904: mark all read, only mine.
	r = e.do(t, http.MethodPost, "/api/v1/notifications/read-all", me, nil)
	if want(t, r, 200, ""); r.data()["updated"] != 1.0 {
		t.Fatalf("read-all = %v", r.Body)
	}
	if u := e.do(t, http.MethodGet, "/api/v1/notifications", other, nil).meta()["unread_count"]; u != 2.0 {
		t.Fatalf("other unread = %v", u)
	}

	// FR-905: delete, only mine.
	want(t, e.do(t, http.MethodDelete, "/api/v1/notifications/"+theirs, me, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodDelete, "/api/v1/notifications/"+mine, me, nil), 200, "")
	want(t, e.do(t, http.MethodDelete, "/api/v1/notifications/"+mine, me, nil), 404, "NOT_FOUND")
	if n := len(e.do(t, http.MethodGet, "/api/v1/notifications", other, nil).list()); n != 2 {
		t.Fatalf("other's notifications = %d", n)
	}

	// FR-907: preferences default to true and patch partially, per user.
	r = e.do(t, http.MethodGet, "/api/v1/notifications/preferences", me, nil)
	want(t, r, 200, "")
	for _, k := range []string{"email_notifications", "application_status", "job_alerts", "messages", "system"} {
		if r.data()[k] != true {
			t.Fatalf("default %s = %v", k, r.data()[k])
		}
	}
	r = e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", me, map[string]any{"system": false, "job_alerts": false})
	if want(t, r, 200, ""); r.data()["system"] != false || r.data()["job_alerts"] != false || r.data()["messages"] != true {
		t.Fatalf("patched = %v", r.Body)
	}
	if d := e.do(t, http.MethodGet, "/api/v1/notifications/preferences", me, nil).data(); d["system"] != false {
		t.Fatalf("persisted = %v", d)
	}
	if d := e.do(t, http.MethodGet, "/api/v1/notifications/preferences", other, nil).data(); d["system"] != true {
		t.Fatal("preferences are per user")
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", me, map[string]any{}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", me, map[string]any{"system": "no"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", me, map[string]any{"sms": true}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", me, "{"), 400, "INVALID_REQUEST")

	// Every role has an inbox.
	for _, role := range []string{"seeker", "employer", "campus", "admin"} {
		_, tok := e.user(t, role)
		r = e.do(t, http.MethodGet, "/api/v1/notifications", tok, nil)
		if want(t, r, 200, ""); len(r.list()) != 0 || r.meta()["unread_count"] != 0.0 {
			t.Fatalf("%s inbox = %v", role, r.Body)
		}
	}
}

// TC-NOTIF-907: the preferences update is rate limited per user.
func TestTC_NOTIF_907_RateLimit(t *testing.T) {
	e := newHTTPEnv(t, newService(notifytest.NewStore()))
	_, tok := e.user(t, "seeker")
	var r response
	for range 31 {
		r = e.do(t, http.MethodPatch, "/api/v1/notifications/preferences", tok, map[string]any{"system": true})
	}
	want(t, r, 429, "RATE_LIMITED")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
}
