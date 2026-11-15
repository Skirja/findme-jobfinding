package ratelimit

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
)

const specDoc = `
openapi: 3.1.0
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
paths:
  /login:
    post:
      operationId: login
      x-rate-limit: {per: ip, limit: 2, window: 60}
      responses: {'200': {description: ok}}
  /register:
    post:
      operationId: register
      x-rate-limit: {per: ip, limit: 2, window: 60}
      responses: {'200': {description: ok}}
  /free:
    post:
      operationId: free
      responses: {'200': {description: ok}}
`

type countLimiter struct {
	mu    sync.Mutex
	n     map[string]int
	rules map[string]Rule
}

func (c *countLimiter) Allow(_ context.Context, rule Rule, key string) (Decision, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rules[rule.Name] = rule
	c.n[rule.Name+"|"+key]++
	if c.n[rule.Name+"|"+key] > rule.Limit {
		return Decision{RetryAfter: 5 * time.Second}, nil
	}
	return Decision{Allowed: true}, nil
}

func load(t *testing.T, doc string) *openapi3.T {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

// Each operation has its own bucket: exhausting login leaves register open.
func TestSpecMiddlewarePerOperation(t *testing.T) {
	l := &countLimiter{n: map[string]int{}, rules: map[string]Rule{}}
	mw, err := SpecMiddleware(load(t, specDoc), l, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	post := func(path string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
		req.RemoteAddr = "203.0.113.9:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := range 2 {
		if c := post("/api/v1/login"); c != http.StatusOK {
			t.Fatalf("login %d = %d", i, c)
		}
	}
	if c := post("/api/v1/login"); c != http.StatusTooManyRequests {
		t.Fatalf("third login = %d", c)
	}
	if c := post("/api/v1/register"); c != http.StatusOK {
		t.Fatalf("register must have its own bucket, got %d", c)
	}
	for range 5 {
		if c := post("/api/v1/free"); c != http.StatusOK {
			t.Fatalf("unlimited operation = %d", c)
		}
	}
	if r := l.rules["login"]; r.Limit != 2 || r.Window != time.Minute {
		t.Fatalf("rule = %+v", r)
	}
}

func TestSpecMiddlewareRejectsBadExtension(t *testing.T) {
	for _, ext := range []string{"{per: everyone, limit: 1, window: 1}", "{per: ip, limit: 0, window: 1}", "{per: ip, limit: 1}"} {
		doc := `
openapi: 3.1.0
info: {title: t, version: "1"}
paths:
  /x:
    post:
      operationId: x
      x-rate-limit: ` + ext + `
      responses: {'200': {description: ok}}
`
		if _, err := SpecMiddleware(load(t, doc), &countLimiter{}, slog.New(slog.NewJSONHandler(io.Discard, nil))); err == nil {
			t.Errorf("%s accepted", ext)
		}
	}
}

const codeDoc = `
openapi: 3.1.0
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
paths:
  /apply:
    post:
      operationId: apply
      x-rate-limit: {per: ip, limit: 2, window: 60, code: APPLICATION_LIMIT_REACHED}
      responses: {'200': {description: ok}}
`

// A declared code replaces RATE_LIMITED in the 429.
func TestSpecMiddlewareCode(t *testing.T) {
	l := &countLimiter{n: map[string]int{}, rules: map[string]Rule{}}
	mw, err := SpecMiddleware(load(t, codeDoc), l, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	post := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
		req.RemoteAddr = "203.0.113.9:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if c := post("/api/v1/apply").Code; c != http.StatusOK {
		t.Fatalf("apply = %d", c)
	}
	if c := post("/api/v1/apply").Code; c != http.StatusOK {
		t.Fatalf("second apply = %d", c)
	}
	rec := post("/api/v1/apply")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third call = %d, want 429", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, `"APPLICATION_LIMIT_REACHED"`) {
		t.Fatalf("body = %s", body)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
}

// TC-SEC-210 (NFR-210): an authenticated request to an operation without
// its own x-rate-limit counts against the default 100 requests/minute of
// its user; the 101st is 429 RATE_LIMITED with Retry-After. Another user
// keeps a full bucket, an operation with its own limit is not counted
// twice, and anonymous callers are left to the gateway's per-IP limit.
func TestTC_SEC_210_DefaultUserLimit(t *testing.T) {
	l := &countLimiter{n: map[string]int{}, rules: map[string]Rule{}}
	mw, err := SpecMiddleware(load(t, specDoc), l, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	post := func(path, sub string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
		req.RemoteAddr = "203.0.113.9:1234"
		if sub != "" {
			c := &authjwt.Claims{Role: authjwt.RoleSeeker}
			c.Subject = sub
			req = req.WithContext(authjwt.WithClaims(req.Context(), c))
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for i := range Default.Limit {
		if c := post("/api/v1/free", "user-a").Code; c != http.StatusOK {
			t.Fatalf("request %d = %d", i+1, c)
		}
	}
	rec := post("/api/v1/free", "user-a")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request %d = %d, want 429", Default.Limit+1, rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" || !strings.Contains(rec.Body.String(), `"RATE_LIMITED"`) {
		t.Fatalf("429 without Retry-After or RATE_LIMITED: %v %s", rec.Header(), rec.Body.String())
	}
	if c := post("/api/v1/free", "user-b").Code; c != http.StatusOK {
		t.Fatalf("another user = %d, want its own bucket", c)
	}
	if c := post("/api/v1/login", "user-a").Code; c != http.StatusOK {
		t.Fatalf("operation with its own limit = %d, must not use the default bucket", c)
	}
	for i := range Default.Limit + 5 {
		if c := post("/api/v1/free", "").Code; c != http.StatusOK {
			t.Fatalf("anonymous request %d = %d, want the gateway to limit it", i+1, c)
		}
	}
	if r := l.rules[Default.Name]; r.Limit != 100 || r.Window != time.Minute {
		t.Fatalf("default rule = %+v", r)
	}
}
