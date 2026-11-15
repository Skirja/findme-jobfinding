package testkit

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// ConformResponses wraps the HTTP handler of a service under test so that
// every response to a request matching an operation of the bundled OpenAPI
// spec is validated against that spec (contract conformance, TODO Q1,
// ADR-0033):
//
//   - the status code must be declared by the operation (or `default`),
//     except an undeclared 5xx, which must still be the JSON ErrorEnvelope;
//   - declared response headers must match their schemas;
//   - a body with declared content must have a declared media type and
//     match its JSON schema (JSON Schema 2020-12 for OpenAPI 3.1).
//
// A violation fails t with the method, path, status and the first part of
// the body. Requests that match no operation (unknown paths, health checks)
// pass through unchecked. load is the service's generated gen.GetSpec; a
// fresh document is loaded so the handler under test keeps its own copy.
func ConformResponses(t testing.TB, load func() (*openapi3.T, error), h http.Handler) http.Handler {
	t.Helper()
	spec, err := load()
	if err != nil {
		t.Fatalf("testkit: load openapi spec: %v", err)
	}
	wrapped, err := conformHandler(spec, h, func(msg string) { t.Errorf("%s", msg) })
	if err != nil {
		t.Fatalf("testkit: %v", err)
	}
	return wrapped
}

// conformHandler is ConformResponses with the failure report injected.
func conformHandler(spec *openapi3.T, h http.Handler, report func(string)) (http.Handler, error) {
	registerXML.Do(func() { openapi3filter.RegisterBodyDecoder("application/xml", xmlBodyDecoder) })
	prefix := "/"
	if len(spec.Servers) > 0 && strings.HasPrefix(spec.Servers[0].URL, "/") {
		prefix = spec.Servers[0].URL
	}
	// Servers carry only the path prefix; the test requests have no host.
	spec.Servers = openapi3.Servers{{URL: prefix}}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		return nil, fmt.Errorf("openapi router: %w", err)
	}
	opts := &openapi3filter.Options{
		IncludeResponseStatus: true,
		MultiError:            true,
		AuthenticationFunc:    func(context.Context, *openapi3filter.AuthenticationInput) error { return nil },
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, params, err := router.FindRoute(r)
		if err != nil {
			h.ServeHTTP(w, r)
			return
		}
		tw := &teeWriter{ResponseWriter: w}
		h.ServeHTTP(tw, r)
		if tw.hijacked {
			return
		}
		status := tw.status
		if status == 0 {
			status = http.StatusOK
		}
		if status >= http.StatusInternalServerError && route.Operation.Responses.Status(status) == nil && route.Operation.Responses.Default() == nil {
			if err := validateServerError(spec, w.Header(), tw.body.Bytes()); err != nil {
				report(fmt.Sprintf("contract conformance: %s %s -> %d (operation %s): undeclared server error is not the error envelope: %v\nbody: %s",
					r.Method, r.URL.Path, status, route.Operation.OperationID, err, excerpt(tw.body.Bytes())))
			}
			return
		}
		in := &openapi3filter.ResponseValidationInput{
			RequestValidationInput: &openapi3filter.RequestValidationInput{
				Request: r, PathParams: params, Route: route, Options: opts,
			},
			Status:  status,
			Header:  w.Header(),
			Body:    io.NopCloser(bytes.NewReader(tw.body.Bytes())),
			Options: opts,
		}
		if err := openapi3filter.ValidateResponse(r.Context(), in); err != nil {
			report(fmt.Sprintf("contract conformance: %s %s -> %d (operation %s) does not match the OpenAPI spec: %v\nbody: %s",
				r.Method, r.URL.Path, status, route.Operation.OperationID, err, excerpt(tw.body.Bytes())))
		}
	}), nil
}

var registerXML sync.Once

// xmlBodyDecoder lets the sitemap operations (`application/xml`, schema
// `type: string`) be validated: the body must be well-formed XML and is
// checked against the schema as a string.
func xmlBodyDecoder(body io.Reader, _ http.Header, _ *openapi3.SchemaRef, _ openapi3filter.EncodingFn) (any, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		if _, err := dec.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return string(data), nil
			}
			return nil, fmt.Errorf("malformed xml: %w", err)
		}
	}
}

// validateServerError checks an undeclared 5xx response (ADR-0033: an
// unexpected 500 or an unavailable dependency can happen on any operation
// and is not declared on each one): it must still be the shared JSON error
// envelope of API.md §1.4.
func validateServerError(spec *openapi3.T, header http.Header, body []byte) error {
	if ct := header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		return fmt.Errorf("content type %q is not application/json", ct)
	}
	ref, ok := spec.Components.Schemas["ErrorEnvelope"]
	if !ok || ref.Value == nil {
		return errors.New("spec has no ErrorEnvelope schema")
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return fmt.Errorf("body is not JSON: %w", err)
	}
	return ref.Value.VisitJSON(v, openapi3.EnableJSONSchema2020(), openapi3.MultiErrors())
}

// teeWriter passes the response through and keeps a copy of the status and
// body for validation.
type teeWriter struct {
	http.ResponseWriter
	status   int
	body     bytes.Buffer
	hijacked bool
}

func (w *teeWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *teeWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *teeWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Hijack supports WebSocket upgrades; a hijacked connection is not
// validated (its frames are covered by the WebSocket contract tests).
func (w *teeWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("testkit: response writer does not support hijacking")
	}
	w.hijacked = true
	return hj.Hijack()
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *teeWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func excerpt(b []byte) string {
	const limit = 2000
	if len(b) > limit {
		return string(b[:limit]) + "..."
	}
	return string(b)
}
