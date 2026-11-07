package ratelimit

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
)

type fakeLimiter struct {
	d    Decision
	err  error
	keys []string
}

func (f *fakeLimiter) Allow(_ context.Context, _ Rule, key string) (Decision, error) {
	f.keys = append(f.keys, key)
	return f.d, f.err
}

func run(t *testing.T, l Limiter, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	h := Middleware(l, Sensitive, UserOrIP, logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestMiddleware_Rejects429WithRetryAfter(t *testing.T) {
	rec := run(t, &fakeLimiter{d: Decision{RetryAfter: 1500 * time.Millisecond}}, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status %d", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "2" {
		t.Fatalf("Retry-After = %q, want 2 (rounded up)", got)
	}
	var e httpx.ErrorEnvelope
	_ = json.Unmarshal(rec.Body.Bytes(), &e)
	if e.Error.Code != httpx.CodeRateLimited {
		t.Fatalf("code %q", e.Error.Code)
	}
}

func TestMiddleware_RetryAfterAtLeastOneSecond(t *testing.T) {
	rec := run(t, &fakeLimiter{d: Decision{RetryAfter: time.Millisecond}}, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))
	if rec.Header().Get("Retry-After") != "1" {
		t.Fatalf("Retry-After = %q", rec.Header().Get("Retry-After"))
	}
}

func TestMiddleware_AllowsAndFailsOpen(t *testing.T) {
	if rec := run(t, &fakeLimiter{d: Decision{Allowed: true}}, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)); rec.Code != 204 {
		t.Fatalf("allowed: %d", rec.Code)
	}
	if rec := run(t, &fakeLimiter{err: errors.New("redis down")}, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)); rec.Code != 204 {
		t.Fatalf("limiter error must fail open: %d", rec.Code)
	}
}

func TestUserOrIP(t *testing.T) {
	tests := []struct {
		name, remote, xff, want string
	}{
		{"direct, no header", "203.0.113.9:5555", "", "ip:203.0.113.9"},
		{"direct client cannot spoof XFF", "203.0.113.9:5555", "1.2.3.4", "ip:203.0.113.9"},
		{"via gateway: last hop wins", "172.18.0.5:4000", "6.6.6.6, 198.51.100.7", "ip:198.51.100.7"},
		{"via gateway, no header", "10.0.0.9:5555", "", "ip:10.0.0.9"},
		{"via gateway, garbage header", "10.0.0.9:5555", "not-an-ip", "ip:10.0.0.9"},
		{"loopback proxy", "127.0.0.1:1", "198.51.100.8", "ip:198.51.100.8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remote
			if tt.xff != "" {
				req.Header.Set("X-Forwarded-For", tt.xff)
			}
			if got := UserOrIP(req); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	c := &authjwt.Claims{Role: authjwt.RoleSeeker}
	c.Subject = "user-1"
	req = req.WithContext(authjwt.WithClaims(req.Context(), c))
	if got := UserOrIP(req); got != "u:user-1" {
		t.Fatalf("got %q", got)
	}
}

func TestPresets(t *testing.T) {
	if Default.Limit != 100 || Default.Window != time.Minute || Sensitive.Limit != 10 || Sensitive.Window != time.Minute {
		t.Fatalf("presets drifted from TDD §5.3: %+v %+v", Default, Sensitive)
	}
}
