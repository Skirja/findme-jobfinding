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

const sharedDoc = `
openapi: 3.1.0
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
paths:
  /apply:
    post:
      operationId: apply
      x-rate-limit: {per: ip, limit: 2, window: 60, bucket: apply, code: APPLICATION_LIMIT_REACHED}
      responses: {'200': {description: ok}}
  /quick:
    post:
      operationId: quick
      x-rate-limit: {per: ip, limit: 2, window: 60, bucket: apply, code: APPLICATION_LIMIT_REACHED}
      responses: {'200': {description: ok}}
`

// Operations naming the same bucket share a counter, and the 429 carries
// the declared code.
func TestSpecMiddlewareSharedBucketAndCode(t *testing.T) {
	l := &countLimiter{n: map[string]int{}, rules: map[string]Rule{}}
	mw, err := SpecMiddleware(load(t, sharedDoc), l, slog.New(slog.NewJSONHandler(io.Discard, nil)))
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
	if c := post("/api/v1/quick").Code; c != http.StatusOK {
		t.Fatalf("quick = %d", c)
	}
	rec := post("/api/v1/apply")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third call in the shared bucket = %d, want 429", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, `"APPLICATION_LIMIT_REACHED"`) {
		t.Fatalf("body = %s", body)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
}
