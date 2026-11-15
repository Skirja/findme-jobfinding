package testkit

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

const conformanceSpec = `
openapi: 3.1.2
info: {title: t, version: "1"}
servers: [{url: /api/v1}]
paths:
  /things/{id}:
    get:
      operationId: getThing
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
      responses:
        '200':
          description: ok
          content:
            application/json:
              schema:
                type: object
                required: [success, data]
                properties:
                  success: {type: boolean}
                  data:
                    type: object
                    required: [name, note]
                    properties:
                      name: {type: string}
                      note: {type: [string, 'null']}
        '404':
          description: missing
          content:
            application/json:
              schema: {type: object, required: [success], properties: {success: {type: boolean}}}
  /sitemap.xml:
    get:
      operationId: getSitemap
      responses:
        '200':
          description: xml
          content:
            application/xml:
              schema: {type: string}
components:
  schemas:
    ErrorEnvelope:
      type: object
      required: [success, message, error]
      properties:
        success: {const: false}
        message: {type: string}
        error: {type: object, required: [code], properties: {code: {type: string}}}
`

func loadConformanceSpec(t *testing.T) *openapi3.T {
	t.Helper()
	spec, err := openapi3.NewLoader().LoadFromData([]byte(conformanceSpec))
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return spec
}

func serveConformance(t *testing.T, path string, status int, body string) []string {
	return serveConformanceAs(t, "application/json", path, status, body)
}

func serveConformanceAs(t *testing.T, contentType, path string, status int, body string) []string {
	t.Helper()
	var reports []string
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
	wrapped, err := conformHandler(loadConformanceSpec(t), h, func(m string) { reports = append(reports, m) })
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	if rec.Code != status || rec.Body.String() != body {
		t.Fatalf("response not passed through: %d %q", rec.Code, rec.Body.String())
	}
	return reports
}

func TestConformResponses(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		status int
		body   string
		fail   string
	}{
		{name: "conforming body", path: "/api/v1/things/1", status: 200, body: `{"success":true,"data":{"name":"a","note":null}}`},
		{name: "declared error status", path: "/api/v1/things/1", status: 404, body: `{"success":false}`},
		{name: "unknown path is not checked", path: "/healthz", status: 200, body: `{}`},
		{name: "missing required field", path: "/api/v1/things/1", status: 200, body: `{"success":true,"data":{"name":"a"}}`, fail: "note"},
		{name: "wrong type", path: "/api/v1/things/1", status: 200, body: `{"success":true,"data":{"name":1,"note":null}}`, fail: "name"},
		{name: "undeclared status", path: "/api/v1/things/1", status: 409, body: `{"success":false}`, fail: "status is not supported"},
		{name: "undeclared 500 with the envelope", path: "/api/v1/things/1", status: 500, body: `{"success":false,"message":"x","error":{"code":"INTERNAL_ERROR"}}`},
		{name: "undeclared 503 without the envelope", path: "/api/v1/things/1", status: 503, body: `{"oops":true}`, fail: "error envelope"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reports := serveConformance(t, c.path, c.status, c.body)
			if c.fail == "" {
				if len(reports) != 0 {
					t.Fatalf("unexpected reports: %v", reports)
				}
				return
			}
			if len(reports) != 1 || !strings.Contains(reports[0], c.fail) || !strings.Contains(reports[0], "getThing") {
				t.Fatalf("reports = %v, want one mentioning %q", reports, c.fail)
			}
		})
	}
}

func TestConformResponsesXML(t *testing.T) {
	if r := serveConformanceAs(t, "application/xml", "/api/v1/sitemap.xml", 200, `<?xml version="1.0"?><urlset></urlset>`); len(r) != 0 {
		t.Fatalf("unexpected reports: %v", r)
	}
	if r := serveConformanceAs(t, "application/xml", "/api/v1/sitemap.xml", 200, `<urlset>`); len(r) != 1 || !strings.Contains(r[0], "malformed xml") {
		t.Fatalf("reports = %v, want a malformed xml report", r)
	}
	if r := serveConformanceAs(t, "text/html", "/api/v1/sitemap.xml", 200, `<p>`); len(r) != 1 {
		t.Fatalf("reports = %v, want an undeclared content type report", r)
	}
}

// An absolute server URL (a deployed spec) still prefixes every operation
// with its path, so the test requests keep being validated.
func TestConformResponsesAbsoluteServerURL(t *testing.T) {
	spec := loadConformanceSpec(t)
	spec.Servers = openapi3.Servers{{URL: "https://api.example.test/api/v1"}}
	var reports []string
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"name":"a"}}`))
	})
	c, err := conformHandler(spec, h, func(m string) { reports = append(reports, m) })
	if err != nil {
		t.Fatal(err)
	}
	c.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/things/1", nil))
	if c.prefix != "/api/v1" || c.matched.Load() != 1 || len(reports) != 1 || !strings.Contains(reports[0], "note") {
		t.Fatalf("prefix %q, matched %d, reports %v: want /api/v1, 1 and one report on note", c.prefix, c.matched.Load(), reports)
	}
}

// recordingTB keeps the errors and cleanups of ConformResponses.
type recordingTB struct {
	testing.TB
	errors   []string
	cleanups []func()
}

func (r *recordingTB) Helper()          {}
func (r *recordingTB) Cleanup(f func()) { r.cleanups = append(r.cleanups, f) }
func (r *recordingTB) Errorf(format string, a ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, a...))
}
func (r *recordingTB) Fatalf(format string, a ...any) { r.TB.Fatalf(format, a...) }

// A test whose requests under the base path all miss the spec fails at
// cleanup; one that validated a response, or only called paths outside the
// base path, does not.
func TestConformResponsesFailsWhenNothingMatched(t *testing.T) {
	load := func() (*openapi3.T, error) { return loadConformanceSpec(t), nil }
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"success":false}`))
	})
	cases := []struct {
		name  string
		paths []string
		fail  bool
	}{
		{name: "only unmatched paths under the base", paths: []string{"/api/v1/missing", "/api/v1/things"}, fail: true},
		{name: "one matched path", paths: []string{"/api/v1/missing", "/api/v1/things/1"}},
		{name: "only paths outside the base", paths: []string{"/healthz"}},
		{name: "no request", paths: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := &recordingTB{TB: t}
			wrapped := ConformResponses(rec, load, h)
			for _, p := range c.paths {
				wrapped.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, p, nil))
			}
			for _, f := range rec.cleanups {
				f()
			}
			failed := len(rec.errors) == 1 && strings.Contains(rec.errors[0], "no response was validated")
			if failed != c.fail || (!c.fail && len(rec.errors) != 0) {
				t.Fatalf("errors = %v, want failure %v", rec.errors, c.fail)
			}
		})
	}
}
