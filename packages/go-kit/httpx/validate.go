package httpx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// OpenAPIValidator validates requests against spec before they reach the
// strict handler (ADR-0005). An unparseable body or parameter is 400
// INVALID_REQUEST; a schema violation is 422 VALIDATION_FAILED with
// field-level errors. Requests that match no operation pass through, so the
// router answers 404/405. Authentication is checked by authjwt, not here.
//
// An operation marked `x-defer-validation: true` passes through unvalidated:
// its service authenticates the request first (for example a webhook that
// must compare a token before its body is parsed) and then validates it with
// DeferredValidator.
func OpenAPIValidator(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
	return newValidator(spec, false)
}

// DeferredValidator validates only the operations marked
// `x-defer-validation: true`, with the same answers as OpenAPIValidator;
// every other request passes through.
func DeferredValidator(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
	return newValidator(spec, true)
}

// deferredExtension marks an operation validated after authentication.
const deferredExtension = "x-defer-validation"

func deferred(op *openapi3.Operation) bool {
	v, ok := op.Extensions[deferredExtension].(bool)
	return ok && v
}

func newValidator(spec *openapi3.T, onlyDeferred bool) (func(http.Handler) http.Handler, error) {
	defineFormats.Do(func() {
		// kin-openapi checks only date and date-time by default; a wrong
		// email or UUID must be a 422 field error too, not a 400 from the
		// generated decoder (API.md §1.5).
		openapi3.DefineStringFormatValidator("email", openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForEmail))
		openapi3.DefineStringFormatValidator("uuid", openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForUUIDOfRFC9562))
	})
	// Servers carry only the path prefix; host matching is not wanted.
	spec.Servers = openapi3.Servers{{URL: serverPrefix(spec)}}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		return nil, fmt.Errorf("openapi router: %w", err)
	}
	opts := &openapi3filter.Options{
		MultiError:         true,
		AuthenticationFunc: func(context.Context, *openapi3filter.AuthenticationInput) error { return nil },
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route, params, err := router.FindRoute(r)
			if err != nil {
				if errors.Is(err, routers.ErrPathNotFound) || errors.Is(err, routers.ErrMethodNotAllowed) {
					next.ServeHTTP(w, r)
					return
				}
				WriteError(w, http.StatusBadRequest, CodeInvalidRequest, "malformed request")
				return
			}
			if deferred(route.Operation) != onlyDeferred {
				next.ServeHTTP(w, r)
				return
			}
			in := &openapi3filter.RequestValidationInput{
				Request: r, PathParams: params, Route: route, Options: opts,
			}
			if err := openapi3filter.ValidateRequest(r.Context(), in); err != nil {
				status, code, msg, fields := classify(err)
				WriteError(w, status, code, msg, fields...)
				return
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

var defineFormats sync.Once

// missingProperty matches the kin-openapi reasons of a missing required
// property (both wordings it uses).
var missingProperty = regexp.MustCompile(`missing property '([^']+)'|property "([^"]+)" is missing`)

func serverPrefix(spec *openapi3.T) string {
	if len(spec.Servers) > 0 && strings.HasPrefix(spec.Servers[0].URL, "/") {
		return spec.Servers[0].URL
	}
	return "/"
}

func classify(err error) (int, string, string, []FieldError) {
	var errs []error
	var me openapi3.MultiError
	if errors.As(err, &me) {
		errs = me
	} else {
		errs = []error{err}
	}
	var fields []FieldError
	for _, e := range errs {
		// A body cut off by BodyLimit (unknown Content-Length) is 413.
		var mbe *http.MaxBytesError
		if errors.As(e, &mbe) {
			return http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "request body too large", nil
		}
		var re *openapi3filter.RequestError
		if errors.As(e, &re) && re.Parameter != nil {
			// A parameter that arrived but has the wrong type or format is a
			// schema violation (API §1.5: wrong type → 422), even though
			// kin-openapi reports it as a ParseError.
			fields = append(fields, fieldError(re, re.Err))
			continue
		}
		var pe *openapi3filter.ParseError
		if errors.As(e, &pe) {
			return http.StatusBadRequest, CodeInvalidRequest, "malformed request", nil
		}
		if re != nil {
			var inner openapi3.MultiError
			if errors.As(re.Err, &inner) && re.Parameter == nil {
				for _, ie := range inner {
					fields = append(fields, fieldError(re, ie))
				}
				continue
			}
			if re.RequestBody != nil && re.Err != nil && isDecodeError(re.Err) {
				return http.StatusBadRequest, CodeInvalidRequest, "malformed request", nil
			}
			fields = append(fields, fieldError(re, re.Err))
			continue
		}
		fields = append(fields, FieldError{Field: "", Code: "invalid", Message: "request is invalid"})
	}
	return http.StatusUnprocessableEntity, CodeValidationFailed, "validation failed", fields
}

func isDecodeError(err error) bool {
	var pe *openapi3filter.ParseError
	if errors.As(err, &pe) {
		return true
	}
	var se *openapi3.SchemaError
	return !errors.As(err, &se) && strings.Contains(err.Error(), "failed to decode")
}

func fieldError(re *openapi3filter.RequestError, err error) FieldError {
	field := ""
	if re.Parameter != nil {
		field = re.Parameter.Name
	}
	code := "invalid"
	msg := "value is invalid"
	var se *openapi3.SchemaError
	if errors.As(err, &se) {
		p := se.JSONPointer()
		// A missing required property may point at its parent object; name
		// the property itself so clients can attach the error to its input.
		if se.SchemaField == "required" {
			if m := missingProperty.FindStringSubmatch(se.Reason); m != nil {
				if name := m[1] + m[2]; len(p) == 0 || p[len(p)-1] != name {
					p = append(append([]string{}, p...), name)
				}
			}
		}
		if len(p) > 0 {
			field = strings.Join(p, ".")
		}
		code = se.SchemaField
		if code == "" {
			code = "invalid"
		}
		msg = se.Reason
	} else if re.Parameter != nil {
		var pe *openapi3filter.ParseError
		switch {
		case errors.Is(err, openapi3filter.ErrInvalidRequired) || (err != nil && strings.Contains(err.Error(), "required")):
			code, msg = "required", "value is required"
		case errors.As(err, &pe):
			code, msg = "type", "value has the wrong type"
		}
	}
	return FieldError{Field: field, Code: code, Message: msg}
}
