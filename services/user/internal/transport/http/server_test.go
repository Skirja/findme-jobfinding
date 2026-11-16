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
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	httptransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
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
}

// newHTTPEnv mounts the transport over svc with a local verifier and an
// in-memory limiter.
func newHTTPEnv(t *testing.T, svc *profile.Service) *httpEnv {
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
	return &httpEnv{h: h, key: key}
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

// TC-USER-201, TC-USER-212: every User endpoint needs a bearer token;
// anonymous reads of a seeker profile are refused before any lookup.
func TestTC_USER_212_AnonymousIsUnauthorized(t *testing.T) {
	e := newHTTPEnv(t, profile.New(profile.DefaultConfig(), profile.Deps{}))
	for _, p := range [][2]string{
		{http.MethodGet, "/api/v1/users/profile"},
		{http.MethodGet, "/api/v1/users/0192a3b4-0000-7000-8000-000000000001"},
		{http.MethodGet, "/api/v1/users/skills?q=go"},
		{http.MethodGet, "/api/v1/users/profile/resumes"},
		{http.MethodDelete, "/api/v1/users/profile/educations/0192a3b4-0000-7000-8000-000000000001"},
	} {
		r := e.do(t, p[0], p[1], "", nil)
		if r.Status != http.StatusUnauthorized || r.Body["success"] != false {
			t.Fatalf("%s %s = %d %v", p[0], p[1], r.Status, r.Body)
		}
	}
}

// TC-USER-213, TC-USER-204, TC-USER-211: malformed and contract-invalid
// bodies are rejected by the contract before the use case runs.
func TestTC_USER_213_ContractValidation(t *testing.T) {
	e := newHTTPEnv(t, profile.New(profile.DefaultConfig(), profile.Deps{}))
	tok := e.token(t, "0192a3b4-0000-7000-8000-000000000001", "seeker")
	cases := []struct {
		name, method, path string
		body               any
		status             int
		field              string
	}{
		{"empty patch", http.MethodPatch, "/api/v1/users/profile", map[string]any{}, 422, ""},
		{"phone not +62", http.MethodPatch, "/api/v1/users/profile", map[string]any{"phone": "08123"}, 422, "phone"},
		{"unknown language", http.MethodPatch, "/api/v1/users/profile", map[string]any{"language": "fr"}, 422, "language"},
		{"unknown field", http.MethodPatch, "/api/v1/users/profile", map[string]any{"avatar_url": "x"}, 422, ""},
		{"malformed json", http.MethodPatch, "/api/v1/users/profile", "{", 400, ""},
		{"education without institution", http.MethodPost, "/api/v1/users/profile/educations",
			map[string]any{"degree": "S1", "start_date": "2023-08-01", "is_current": true}, 422, "institution"},
		{"bad gpa", http.MethodPost, "/api/v1/users/profile/educations",
			map[string]any{"institution": "UI", "degree": "S1", "start_date": "2023-08-01", "is_current": true, "gpa": "9.9.9"}, 422, "gpa"},
		{"video too long", http.MethodPost, "/api/v1/users/profile/video-cvs",
			map[string]any{"object_key": "user/video/x", "duration_seconds": 61}, 422, "duration_seconds"},
		{"unknown level", http.MethodPost, "/api/v1/users/profile/skills",
			map[string]any{"skill_id": "0192a3b4-0000-7000-8000-000000000001", "level": "guru"}, 422, "level"},
		{"bad uuid", http.MethodGet, "/api/v1/users/not-a-uuid", nil, 422, ""},
		{"per_page over 100", http.MethodGet, "/api/v1/users/skills?per_page=101", nil, 422, ""},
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
