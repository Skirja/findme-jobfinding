package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/config"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
)

func handler(t *testing.T, checks ...httpx.Check) http.Handler {
	t.Helper()
	h, err := service.NewHTTPHandler(slog.New(slog.NewJSONHandler(io.Discard, nil)), gen.GetSpec, checks, func(chi.Router) {})
	if err != nil {
		t.Fatal(err)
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
	rec := get(t, handler(t), http.MethodGet, "/api/v1/auth/does-not-exist")
	var e httpx.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || rec.Code != http.StatusNotFound || e.Success || e.Error.Code != httpx.CodeNotFound {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestAdminCommandUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"delete"}, {"create"}, {"create", "--email"}} {
		if err := runAdmin(t.Context(), args, strings.NewReader("pw"), io.Discard); !errors.Is(err, errAdminUsage) {
			t.Fatalf("%v: err = %v", args, err)
		}
	}
}

func TestProvidersNeedAClientID(t *testing.T) {
	if p := providers(config.Config{WebOrigin: "https://findme.test"}); len(p) != 0 {
		t.Fatalf("providers without client IDs must be disabled: %v", p)
	}
	p := providers(config.Config{WebOrigin: "https://findme.test/", GoogleClientID: "g", LinkedInClientID: "l"})
	if len(p) != 2 {
		t.Fatalf("providers = %v", p)
	}
}

func TestUnknownSubcommand(t *testing.T) {
	if code := app().Main([]string{"bogus"}); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}
