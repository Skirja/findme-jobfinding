package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	httptransport "github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

func handler(t *testing.T, checks ...httpx.Check) http.Handler {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	var mountErr error
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, checks, func(api chi.Router) {
		mountErr = httptransport.Mount(api, httptransport.Options{
			Moderation: moderation.New(moderation.Deps{}),
			Verifier:   authjwt.NewVerifier(authjwt.NewJWKS(testkit.JWKSServer(t, testkit.RSAKey(t)))),
			Limiter:    ratelimit.NewRedis(nil, "admin"),
			Logger:     logger,
		})
	})
	if err != nil || mountErr != nil {
		t.Fatal(err, mountErr)
	}
	return h
}

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, path, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	rec := get(t, handler(t), http.MethodGet, "/healthz")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("GET /healthz = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get(httpx.HeaderRequestID) == "" {
		t.Fatal("every response must carry X-Request-Id")
	}
	if rec := get(t, handler(t), http.MethodPost, "/healthz"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /healthz = %d, want 405", rec.Code)
	}
}

func TestReadyz(t *testing.T) {
	up := httpx.Check{Name: "postgres", Probe: func(context.Context) error { return nil }}
	down := httpx.Check{Name: "redis", Probe: func(context.Context) error { return errors.New("connection refused") }}
	if rec := get(t, handler(t, up), http.MethodGet, "/readyz"); rec.Code != http.StatusOK {
		t.Fatalf("ready = %d", rec.Code)
	}
	rec := get(t, handler(t, up, down), http.MethodGet, "/readyz")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("a failing dependency must give 503, got %d", rec.Code)
	}
}

func TestUnknownAPIPathUsesEnvelope(t *testing.T) {
	rec := get(t, handler(t), http.MethodGet, "/api/v1/admin/does-not-exist")
	var e httpx.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || rec.Code != http.StatusNotFound || e.Success || e.Error.Code != httpx.CodeNotFound {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestUnknownSubcommand(t *testing.T) {
	if code := app().Main([]string{"bogus"}); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
