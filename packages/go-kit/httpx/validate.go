package httpx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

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
func OpenAPIValidator(spec *openapi3.T) (func(http.Handler) http.Handler, error) {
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
		var pe *openapi3filter.ParseError
		if errors.As(e, &pe) {
			return http.StatusBadRequest, CodeInvalidRequest, "malformed request", nil
		}
		var re *openapi3filter.RequestError
		if errors.As(e, &re) {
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
		if p := se.JSONPointer(); len(p) > 0 {
			field = strings.Join(p, ".")
		}
		code = se.SchemaField
		if code == "" {
			code = "invalid"
		}
		msg = se.Reason
	} else if err != nil && re.Parameter != nil && strings.Contains(err.Error(), "required") {
		code, msg = "required", "value is required"
	}
	return FieldError{Field: field, Code: code, Message: msg}
}
