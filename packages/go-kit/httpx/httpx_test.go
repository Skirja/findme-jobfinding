package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
)

const testSpec = `
openapi: 3.1.0
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
paths:
  /things:
    post:
      operationId: createThing
      security: [{bearerAuth: []}]
      parameters:
        - {name: limit, in: query, schema: {type: integer, maximum: 100}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [name]
              properties:
                name: {type: string, minLength: 2}
                count: {type: integer}
      responses: {"201": {description: ok}}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
`

func discard() *slog.Logger { return slog.New(slog.NewJSONHandler(io.Discard, nil)) }

func decodeEnv(t *testing.T, rec *httptest.ResponseRecorder) ErrorEnvelope {
	t.Helper()
	var e ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("body is not an envelope: %v: %s", err, rec.Body.String())
	}
	if e.Success {
		t.Fatal("error envelope must have success=false")
	}
	return e
}

func validatorHandler(t *testing.T) http.Handler {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData([]byte(testSpec))
	if err != nil {
		t.Fatal(err)
	}
	mw, err := OpenAPIValidator(spec)
	if err != nil {
		t.Fatal(err)
	}
	r := NewRouter(discard())
	r.Use(mw)
	r.Post("/api/v1/things", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) })
	return r
}

func TestOpenAPIValidator(t *testing.T) {
	h := validatorHandler(t)
	tests := []struct {
		name, method, path, body string
		wantStatus               int
		wantCode                 string
		wantField                string
	}{
		{"valid", http.MethodPost, "/api/v1/things?limit=5", `{"name":"ok"}`, 201, "", ""},
		{"malformed json", http.MethodPost, "/api/v1/things", `{"name":`, 400, CodeInvalidRequest, ""},
		{"missing required field", http.MethodPost, "/api/v1/things", `{}`, 422, CodeValidationFailed, ""},
		{"too short", http.MethodPost, "/api/v1/things", `{"name":"x"}`, 422, CodeValidationFailed, "name"},
		{"wrong type", http.MethodPost, "/api/v1/things", `{"name":"ok","count":"many"}`, 422, CodeValidationFailed, "count"},
		{"query above maximum", http.MethodPost, "/api/v1/things?limit=500", `{"name":"ok"}`, 422, CodeValidationFailed, "limit"},
		{"unknown path passes through", http.MethodGet, "/api/v1/nothing", ``, 404, CodeNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCode == "" {
				return
			}
			e := decodeEnv(t, rec)
			if e.Error.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", e.Error.Code, tt.wantCode)
			}
			if tt.wantCode == CodeValidationFailed && len(e.Errors) == 0 {
				t.Fatal("422 must carry field errors")
			}
			if tt.wantField != "" {
				found := false
				for _, f := range e.Errors {
					found = found || f.Field == tt.wantField
				}
				if !found {
					t.Fatalf("no error for field %q in %+v", tt.wantField, e.Errors)
				}
			}
		})
	}
}

func TestRouter_NotFoundAndMethodNotAllowed(t *testing.T) {
	r := NewRouter(discard())
	r.Get("/x", func(http.ResponseWriter, *http.Request) {})
	for _, tc := range []struct {
		method, path string
		status       int
		code         string
	}{{http.MethodGet, "/missing", 404, CodeNotFound}, {http.MethodPost, "/x", 405, CodeMethodNotAllowed}} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, nil))
		if rec.Code != tc.status || decodeEnv(t, rec).Error.Code != tc.code {
			t.Fatalf("%s %s: got %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestRequestID(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = kitlog.RequestID(r.Context())
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header.Set(HeaderRequestID, "abc-123")
	h.ServeHTTP(rec, req)
	if seen != "abc-123" || rec.Header().Get(HeaderRequestID) != "abc-123" {
		t.Fatalf("valid incoming id must be kept, got %q", seen)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	req.Header.Set(HeaderRequestID, "bad id with spaces\n")
	h.ServeHTTP(rec, req)
	if seen == "" || strings.Contains(seen, " ") || rec.Header().Get(HeaderRequestID) != seen {
		t.Fatalf("invalid id must be replaced, got %q", seen)
	}
}

func TestTraceIDFromTraceparent(t *testing.T) {
	valid := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	if got := TraceIDFromTraceparent(valid); got != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("got %q", got)
	}
	for _, bad := range []string{"", "garbage", "00-zz-00f067aa0ba902b7-01", "00-" + strings.Repeat("0", 32) + "-00f067aa0ba902b7-01"} {
		if got := TraceIDFromTraceparent(bad); got != "" {
			t.Fatalf("TraceIDFromTraceparent(%q) = %q, want empty", bad, got)
		}
	}
}

func TestRecover(t *testing.T) {
	h := Recover(discard())(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	if rec.Code != 500 || decodeEnv(t, rec).Error.Code != CodeInternal || strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestBodyLimit(t *testing.T) {
	h := BodyLimit(8)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			WriteError(w, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "too large")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		body   string
		chunk  bool
		status int
	}{{"small", false, 204}, {"this is too long", false, 413}, {"this is too long", true, 413}} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(tc.body))
		if tc.chunk {
			req.ContentLength = -1
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("body %q chunked=%v: status %d, want %d", tc.body, tc.chunk, rec.Code, tc.status)
		}
	}
}

func TestReadyz(t *testing.T) {
	ok := Check{Name: "db", Probe: func(context.Context) error { return nil }}
	bad := Check{Name: "nats", Probe: func(context.Context) error { return errors.New("secret dsn detail") }}
	slow := Check{Name: "redis", Probe: func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }}

	rec := httptest.NewRecorder()
	Readyz(time.Second, ok)(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil))
	if rec.Code != 200 {
		t.Fatalf("all ok must be 200, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	Readyz(50*time.Millisecond, ok, bad, slow)(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil))
	if rec.Code != 503 {
		t.Fatalf("failing check must be 503, got %d", rec.Code)
	}
	var body healthBody
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body.Checks["db"] != "ok" || body.Checks["nats"] != "fail" || body.Checks["redis"] != "fail" {
		t.Fatalf("checks = %v", body.Checks)
	}
	if strings.Contains(rec.Body.String(), "secret dsn detail") {
		t.Fatal("probe error must not leak")
	}

	rec = httptest.NewRecorder()
	Healthz(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))
	if rec.Code != 200 || !bytes.Contains(rec.Body.Bytes(), []byte(`"ok"`)) {
		t.Fatalf("healthz: %d %s", rec.Code, rec.Body.String())
	}
}

func TestWriteErr(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	WriteErr(rec, req, NewError(409, CodeDuplicateResource, "exists"))
	if rec.Code != 409 || decodeEnv(t, rec).Error.Code != CodeDuplicateResource {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	slog.SetDefault(discard())
	WriteErr(rec, req, errors.New("db password=hunter2"))
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "hunter2") {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	RequestErrorHandler(rec, req, errors.New("x"))
	if rec.Code != 400 || decodeEnv(t, rec).Error.Code != CodeInvalidRequest {
		t.Fatalf("got %d", rec.Code)
	}
}
