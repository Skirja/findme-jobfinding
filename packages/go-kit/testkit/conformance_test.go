package testkit

import (
	"context"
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
