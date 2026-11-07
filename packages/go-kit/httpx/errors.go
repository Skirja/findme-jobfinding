// Package httpx holds the HTTP building blocks shared by every service: the
// chi base router, plain net/http middleware, the response envelopes and the
// health handlers (TDD §4.5, ADR-0005).
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Error codes from API.md §15.
const (
	CodeInvalidRequest    = "INVALID_REQUEST"
	CodeValidationFailed  = "VALIDATION_FAILED"
	CodeUnauthorized      = "UNAUTHORIZED"
	CodeTokenExpired      = "TOKEN_EXPIRED"
	CodeForbidden         = "FORBIDDEN"
	CodeRoleNotAllowed    = "ROLE_NOT_ALLOWED"
	CodeNotFound          = "NOT_FOUND"
	CodeMethodNotAllowed  = "METHOD_NOT_ALLOWED"
	CodeDuplicateResource = "DUPLICATE_RESOURCE"
	CodePayloadTooLarge   = "PAYLOAD_TOO_LARGE"
	CodeRateLimited       = "RATE_LIMITED"
	CodeInternal          = "INTERNAL_ERROR"
	CodeUnavailable       = "SERVICE_UNAVAILABLE"
)

// FieldError is one field-level validation failure (shared ValidationError).
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorEnvelope is the shared error response body.
type ErrorEnvelope struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Error   ErrorBody    `json:"error"`
	Errors  []FieldError `json:"errors,omitempty"`
}

// ErrorBody carries the machine-readable code.
type ErrorBody struct {
	Code string `json:"code"`
}

// Error is an error that knows its HTTP representation. App and transport
// code return it; the strict-server error handlers render it.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  []FieldError
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// NewError builds an *Error.
func NewError(status int, code, message string, fields ...FieldError) *Error {
	return &Error{Status: status, Code: code, Message: message, Fields: fields}
}

// WriteJSON writes v as JSON with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes the error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string, fields ...FieldError) {
	WriteJSON(w, status, ErrorEnvelope{
		Success: false,
		Message: message,
		Error:   ErrorBody{Code: code},
		Errors:  fields,
	})
}

// WriteErr renders err: an *Error keeps its status and code, anything else
// becomes 500 INTERNAL_ERROR and is logged without leaking details.
func WriteErr(w http.ResponseWriter, r *http.Request, err error) {
	var he *Error
	if errors.As(err, &he) {
		WriteError(w, he.Status, he.Code, he.Message, he.Fields...)
		return
	}
	slog.ErrorContext(r.Context(), "unhandled error", "error", err.Error(), "path", r.URL.Path)
	WriteError(w, http.StatusInternalServerError, CodeInternal, "internal server error")
}

// RequestErrorHandler is the strict-server RequestErrorHandlerFunc: a
// request the generated code could not decode is malformed (400).
func RequestErrorHandler(w http.ResponseWriter, _ *http.Request, _ error) {
	WriteError(w, http.StatusBadRequest, CodeInvalidRequest, "malformed request")
}

// ResponseErrorHandler is the strict-server ResponseErrorHandlerFunc.
func ResponseErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	WriteErr(w, r, err)
}
