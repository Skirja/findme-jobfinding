// Package httptransport is the REST transport of the service. Handlers implement the
// strict server interface that oapi-codegen generates from the OpenAPI
// contract (ADR-0005), so a new operation in the contract fails to compile
// until it is implemented here.
package httptransport

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
)

// Options wires the transport.
type Options struct {
	Service  *profile.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Logger   *slog.Logger
}

// Server implements gen.StrictServerInterface.
type Server struct {
	svc *profile.Service
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1. Every operation needs a valid
// access token (the contract's global bearerAuth); operations with
// `x-rate-limit` get their own limit. Authorization (role, ownership) is
// done by the use cases.
func Mount(api chi.Router, o Options) error {
	spec, err := gen.GetSpec()
	if err != nil {
		return err
	}
	authenticate, err := authjwt.SpecMiddleware(spec, o.Verifier)
	if err != nil {
		return err
	}
	limit, err := ratelimit.SpecMiddleware(spec, o.Limiter, o.Logger)
	if err != nil {
		return err
	}
	strict := gen.NewStrictHandlerWithOptions(&Server{svc: o.Service}, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
	})
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       api.With(authenticate, limit),
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	return nil
}

var errUnauthenticated = httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")

// actor reads the caller from the verified claims.
func actor(ctx context.Context) (profile.Actor, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return profile.Actor{}, errUnauthenticated
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return profile.Actor{}, errUnauthenticated
	}
	return profile.Actor{UserID: id, Role: domain.Role(c.Role)}, nil
}

// User-specific error codes (API.md §15).
const (
	codeProfileNotFound    = "PROFILE_NOT_FOUND"
	codeInvalidFile        = "INVALID_FILE"
	codeUploadNotFound     = "UPLOAD_NOT_FOUND"
	codeLimitReached       = "LIMIT_REACHED"
	codeParseNotRetryable  = "PARSE_NOT_RETRYABLE"
	msgValidationFailed    = "validation failed"
	msgRoleNotAllowed      = "your role cannot use this endpoint"
	msgNotFound            = "not found"
	msgProfileNotFound     = "profile not found; it is created shortly after registration"
	msgInvalidFile         = "the file type, size or content is not allowed"
	msgUploadNotFound      = "upload not found or expired"
	msgLimitReached        = "the list is full"
	msgParseNotRetryable   = "only a failed parse can be retried"
	msgDuplicateResource   = "already on your profile"
	fieldMessageValidation = "invalid value"
)

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		fields := make([]httpx.FieldError, len(ve.Fields))
		for i, f := range ve.Fields {
			fields[i] = httpx.FieldError{Field: f.Field, Code: f.Code, Message: fieldMessageValidation}
		}
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, msgValidationFailed, fields...)
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, msgRoleNotAllowed)
	case errors.Is(err, domain.ErrProfileNotFound):
		return httpx.NewError(http.StatusNotFound, codeProfileNotFound, msgProfileNotFound)
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, msgNotFound)
	case errors.Is(err, domain.ErrDuplicate):
		return httpx.NewError(http.StatusConflict, httpx.CodeDuplicateResource, msgDuplicateResource)
	case errors.Is(err, domain.ErrInvalidFile):
		return httpx.NewError(http.StatusUnprocessableEntity, codeInvalidFile, msgInvalidFile)
	case errors.Is(err, domain.ErrUploadNotFound):
		return httpx.NewError(http.StatusUnprocessableEntity, codeUploadNotFound, msgUploadNotFound,
			httpx.FieldError{Field: "object_key", Code: "not_found", Message: msgUploadNotFound})
	case errors.Is(err, domain.ErrLimitReached):
		return httpx.NewError(http.StatusUnprocessableEntity, codeLimitReached, msgLimitReached)
	case errors.Is(err, domain.ErrParseNotRetryable):
		return httpx.NewError(http.StatusConflict, codeParseNotRetryable, msgParseNotRetryable)
	}
	return err
}

// Conversions between the generated models and the domain.

func nstr(p *string) nullable.Nullable[string] {
	if p == nil {
		return nullable.NewNullNullable[string]()
	}
	return nullable.NewNullableWithValue(*p)
}

func ntime(p *time.Time) nullable.Nullable[time.Time] {
	if p == nil {
		return nullable.NewNullNullable[time.Time]()
	}
	return nullable.NewNullableWithValue(*p)
}

func ndate(p *time.Time) nullable.Nullable[openapi_types.Date] {
	if p == nil {
		return nullable.NewNullNullable[openapi_types.Date]()
	}
	return nullable.NewNullableWithValue(openapi_types.Date{Time: *p})
}

// patchStr applies a nullable PATCH field: absent keeps dst, null clears it.
func patchStr(dst **string, v nullable.Nullable[string]) {
	if !v.IsSpecified() {
		return
	}
	if v.IsNull() {
		*dst = nil
		return
	}
	s := v.MustGet()
	*dst = &s
}

func patchDate(dst **time.Time, v nullable.Nullable[openapi_types.Date]) {
	if !v.IsSpecified() {
		return
	}
	if v.IsNull() {
		*dst = nil
		return
	}
	d := v.MustGet().Time
	*dst = &d
}

func optStr(v nullable.Nullable[string]) *string {
	var p *string
	patchStr(&p, v)
	return p
}

func optDate(v nullable.Nullable[openapi_types.Date]) *time.Time {
	var p *time.Time
	patchDate(&p, v)
	return p
}

func deletedOK() gen.DeletedJSONResponse {
	return gen.DeletedJSONResponse{Success: true, Message: "deleted"}
}
