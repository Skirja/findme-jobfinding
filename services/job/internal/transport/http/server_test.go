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

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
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
	h http.Handler
	// bare is h without the contract conformance check, for timing tests.
	bare http.Handler
	key  *rsa.PrivateKey
}

// newHTTPEnv mounts the transport over svc with a local verifier and an
// in-memory limiter.
func newHTTPEnv(t *testing.T, svc *organization.Service, opts ...func(*httptransport.Options)) *httpEnv {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	key := testkit.RSAKey(t)
	opts0 := httptransport.Options{
		Service:  svc,
		Verifier: authjwt.NewVerifier(keySource{key}),
		Limiter:  &memLimiter{n: map[string]int{}},
		Logger:   logger,
	}
	for _, f := range opts {
		f(&opts0)
	}
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		if err := httptransport.Mount(api, opts0); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	return &httpEnv{h: testkit.ConformResponses(t, gen.GetSpec, h), bare: h, key: key}
}

func (e *httpEnv) token(t *testing.T, sub, role string) string {
	t.Helper()
	return testkit.MintJWT(t, e.key, testkit.TokenOptions{Subject: sub, Role: role})
}

type response struct {
	Status int
	Body   map[string]any
	Header http.Header
}

func (r response) fieldCodes() map[string]string {
	out := map[string]string{}
	errs, _ := r.Body["errors"].([]any)
	for _, e := range errs {
		m, _ := e.(map[string]any)
		f, _ := m["field"].(string)
		c, _ := m["code"].(string)
		out[f] = c
	}
	return out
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

const someID = "0192a3b4-0000-7000-8000-000000000001"

// TC-ORG-221, TC-ORG-226, TC-ORG-227: every organization endpoint except
// the public profile needs a bearer token.
func TestTC_ORG_221_AnonymousIsUnauthorized(t *testing.T) {
	e := newHTTPEnv(t, organization.New(organization.DefaultConfig(), organization.Deps{}))
	// Bodies are valid, so the only failure left is the missing token. The
	// schema check runs before authentication (API.md §1.5 precedence),
	// which the last case pins.
	upload := map[string]any{"content_type": "image/png", "content_length": 10, "file_name": "a.png"}
	for _, p := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/organizations/me", nil},
		{http.MethodPost, "/api/v1/organizations/me", map[string]any{"type": "company", "name": "Tech"}},
		{http.MethodPatch, "/api/v1/organizations/me", map[string]any{"name": "Tech"}},
		{http.MethodPost, "/api/v1/organizations/me/logo/uploads", upload},
		{http.MethodPost, "/api/v1/organizations/me/photos", map[string]any{"object_key": "job/upload/photo/x"}},
		{http.MethodDelete, "/api/v1/organizations/me/photos/" + someID, nil},
		{http.MethodPatch, "/api/v1/organizations/me/culture", map[string]any{"benefits": []string{"BPJS"}}},
		{http.MethodPost, "/api/v1/organizations/me/verification-request", nil},
		{http.MethodGet, "/api/v1/organizations/me/members", nil},
		{http.MethodPost, "/api/v1/organizations/me/members", map[string]any{"email": "a@b.id", "role": "hr"}},
		{http.MethodDelete, "/api/v1/organizations/me/members/" + someID, nil},
		{http.MethodGet, "/api/v1/organizations/me/invitations", nil},
		{http.MethodPost, "/api/v1/organizations/invitations/accept", map[string]any{"token": "abc"}},
	} {
		r := e.do(t, p.method, p.path, "", p.body)
		if r.Status != http.StatusUnauthorized || r.Body["success"] != false {
			t.Fatalf("%s %s = %d %v", p.method, p.path, r.Status, r.Body)
		}
	}
	if r := e.do(t, http.MethodPost, "/api/v1/organizations/me", "", map[string]any{}); r.Status != http.StatusUnprocessableEntity {
		t.Fatalf("anonymous invalid body = %d %v, want 422 (schema before auth)", r.Status, r.Body)
	}
	// The public profile needs no token: a malformed slug reaches the
	// contract validation instead of the auth check.
	if r := e.do(t, http.MethodGet, "/api/v1/organizations/by-slug/Not_A_Slug", "", nil); r.Status != http.StatusUnprocessableEntity {
		t.Fatalf("public = %d %v", r.Status, r.Body)
	}
}

// TC-ORG-221, TC-ORG-224, TC-ORG-226: malformed and contract-invalid
// bodies are rejected before the use case runs.
func TestTC_ORG_221_ContractValidation(t *testing.T) {
	e := newHTTPEnv(t, organization.New(organization.DefaultConfig(), organization.Deps{}))
	tok := e.token(t, someID, "employer")
	cases := []struct {
		name, method, path string
		body               any
		status             int
		field              string
	}{
		{"no type", http.MethodPost, "/api/v1/organizations/me", map[string]any{"name": "Tech"}, 422, "type"},
		{"unknown type", http.MethodPost, "/api/v1/organizations/me", map[string]any{"type": "ngo", "name": "Tech"}, 422, "type"},
		{"name too short", http.MethodPost, "/api/v1/organizations/me", map[string]any{"type": "company", "name": "T"}, 422, "name"},
		{"slug in body", http.MethodPost, "/api/v1/organizations/me", map[string]any{"type": "company", "name": "Tech", "slug": "x"}, 422, ""},
		{"zero employees", http.MethodPost, "/api/v1/organizations/me", map[string]any{"type": "company", "name": "Tech", "employee_count": 0}, 422, "employee_count"},
		{"empty patch", http.MethodPatch, "/api/v1/organizations/me", map[string]any{}, 422, ""},
		{"type in patch", http.MethodPatch, "/api/v1/organizations/me", map[string]any{"type": "campus"}, 422, ""},
		{"malformed json", http.MethodPatch, "/api/v1/organizations/me", "{", 400, ""},
		{"too many benefits", http.MethodPatch, "/api/v1/organizations/me/culture", map[string]any{"benefits": make([]string, 31)}, 422, "benefits"},
		{"negative students", http.MethodPatch, "/api/v1/organizations/me/academic",
			map[string]any{"accreditation": nil, "faculties": []string{}, "study_programs": []string{}, "student_count": -1}, 422, "student_count"},
		{"invite bad email", http.MethodPost, "/api/v1/organizations/me/members", map[string]any{"email": "nope", "role": "hr"}, 422, "email"},
		{"invite owner", http.MethodPost, "/api/v1/organizations/me/members", map[string]any{"email": "a@b.id", "role": "owner"}, 422, "role"},
		{"accept empty token", http.MethodPost, "/api/v1/organizations/invitations/accept", map[string]any{"token": ""}, 422, "token"},
		{"bad member id", http.MethodDelete, "/api/v1/organizations/me/members/xyz", nil, 422, ""},
		{"upload without size", http.MethodPost, "/api/v1/organizations/me/logo/uploads", map[string]any{"content_type": "image/png", "file_name": "a.png"}, 422, "content_length"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := e.do(t, tc.method, tc.path, tok, tc.body)
			if r.Status != tc.status {
				t.Fatalf("status = %d, want %d (%v)", r.Status, tc.status, r.Body)
			}
			if tc.field != "" {
				if _, ok := r.fieldCodes()[tc.field]; !ok {
					t.Fatalf("errors = %v, want field %s", r.Body["errors"], tc.field)
				}
			}
		})
	}
}
