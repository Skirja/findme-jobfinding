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
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/campus"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Options wires the transport.
type Options struct {
	Service *organization.Service
	Jobs    *jobs.Service
	// Applications serves apply, tracking and analytics (S8).
	Applications *applications.Service
	// Saved serves saved jobs and saved searches (S9).
	Saved *saved.Service
	// Campus serves the campus directory and statistics (S10).
	Campus *campus.Service
	// Talent serves the talent pool and candidate invitations (S16).
	Talent *talent.Service
	// Reviews serves company reviews (S20).
	Reviews  *reviews.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Logger   *slog.Logger
	// WebOrigin is the public web origin of the sitemap and robots URLs
	// (S7).
	WebOrigin string
}

// Server implements gen.StrictServerInterface.
type Server struct {
	org     *organization.Service
	jobs    *jobs.Service
	apps    *applications.Service
	saved   *saved.Service
	campus  *campus.Service
	talent  *talent.Service
	reviews *reviews.Service
	log     *slog.Logger
	origin  string
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1. Operations need a valid access
// token unless the contract marks them public (`security: []`); operations
// with `x-rate-limit` get their own limit. Authorization (role, membership)
// is done by the use cases.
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
	logger := o.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	srv := &Server{org: o.Service, jobs: o.Jobs, apps: o.Applications, saved: o.Saved, campus: o.Campus, talent: o.Talent, reviews: o.Reviews, log: logger, origin: strings.TrimRight(o.WebOrigin, "/")}
	strict := gen.NewStrictHandlerWithOptions(srv, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
	})
	r := api.With(requestLocale, requestClientIP, authenticate, limit)
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       r,
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	// The SEO files live at the origin root (API.md §6.14).
	wrapper := gen.ServerInterfaceWrapper{Handler: strict, ErrorHandlerFunc: httpx.RequestErrorHandler}
	r.Get("/sitemap.xml", wrapper.GetSitemapIndex)
	r.Get("/sitemaps/jobs.xml", wrapper.GetJobsSitemap)
	r.Get("/sitemaps/organizations.xml", wrapper.GetOrganizationsSitemap)
	r.Get("/robots.txt", wrapper.GetRobots)
	return nil
}

type localeKey struct{}

// requestLocale puts the preferred email locale (Accept-Language: en, or
// id by default) in the context for the strict handlers.
func requestLocale(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l := "id"
		if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "en") {
			l = "en"
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), localeKey{}, l)))
	})
}

func localeFrom(ctx context.Context) string {
	l, _ := ctx.Value(localeKey{}).(string)
	return l
}

var errUnauthenticated = httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")

// actor reads the caller from the verified claims.
func actor(ctx context.Context) (organization.Actor, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return organization.Actor{}, errUnauthenticated
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return organization.Actor{}, errUnauthenticated
	}
	return organization.Actor{UserID: id, Role: domain.Role(c.Role)}, nil
}

// Job-specific error codes (API.md §15).
const (
	codeOrganizationNotFound = "ORGANIZATION_NOT_FOUND"
	codeInvalidState         = "INVALID_STATE"
	codeInviteInvalid        = "INVITE_INVALID"
	codeInvalidFile          = "INVALID_FILE"
	codeUploadNotFound       = "UPLOAD_NOT_FOUND"
	codeLimitReached         = "LIMIT_REACHED"
	codeEntitlementRequired  = "ENTITLEMENT_REQUIRED"

	msgValidationFailed      = "validation failed"
	msgRoleNotAllowed        = "your role cannot use this endpoint"
	msgForbidden             = "your organization role cannot do this"
	msgNotFound              = "not found"
	msgOrganizationNotFound  = "you do not belong to an organization yet"
	msgDuplicateResource     = "you already belong to an organization"
	msgInvalidState          = "the resource is not in a state that allows this action"
	msgInviteInvalid         = "the invitation is unknown, used, revoked or expired"
	msgInvalidFile           = "the file type, size or content is not allowed"
	msgUploadNotFound        = "upload not found or expired"
	msgLimitReached          = "the gallery is full"
	msgEntitlementRequired   = "no job post left: subscribe to a plan or buy post credits"
	msgUnavailable           = "a dependent service is unavailable, try again later"
	fieldMessageInvalidValue = "invalid value"
)

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		fields := make([]httpx.FieldError, len(ve.Fields))
		for i, f := range ve.Fields {
			fields[i] = httpx.FieldError{Field: f.Field, Code: f.Code, Message: fieldMessageInvalidValue}
		}
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, msgValidationFailed, fields...)
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, msgRoleNotAllowed)
	case errors.Is(err, domain.ErrForbidden):
		return httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, msgForbidden)
	case errors.Is(err, domain.ErrOrganizationNotFound):
		return httpx.NewError(http.StatusNotFound, codeOrganizationNotFound, msgOrganizationNotFound)
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, msgNotFound)
	case errors.Is(err, domain.ErrDuplicate):
		return httpx.NewError(http.StatusConflict, httpx.CodeDuplicateResource, msgDuplicateResource)
	case errors.Is(err, domain.ErrConflict):
		return httpx.NewError(http.StatusConflict, codeInvalidState, msgInvalidState)
	case errors.Is(err, domain.ErrInviteInvalid):
		return httpx.NewError(http.StatusUnprocessableEntity, codeInviteInvalid, msgInviteInvalid,
			httpx.FieldError{Field: "token", Code: "invalid", Message: msgInviteInvalid})
	case errors.Is(err, domain.ErrInvalidFile):
		return httpx.NewError(http.StatusUnprocessableEntity, codeInvalidFile, msgInvalidFile)
	case errors.Is(err, domain.ErrUploadNotFound):
		return httpx.NewError(http.StatusUnprocessableEntity, codeUploadNotFound, msgUploadNotFound,
			httpx.FieldError{Field: "object_key", Code: "not_found", Message: msgUploadNotFound})
	case errors.Is(err, domain.ErrEntitlementRequired):
		return httpx.NewError(http.StatusForbidden, codeEntitlementRequired, msgEntitlementRequired)
	case errors.Is(err, domain.ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, msgUnavailable)
	case errors.Is(err, domain.ErrLimitReached):
		return httpx.NewError(http.StatusUnprocessableEntity, codeLimitReached, msgLimitReached)
	}
	return err
}

func nval[T any](p *T) nullable.Nullable[T] {
	if p == nil {
		return nullable.NewNullNullable[T]()
	}
	return nullable.NewNullableWithValue(*p)
}

// opt converts a nullable PATCH field to the use case form.
func opt[T any](v nullable.Nullable[T]) organization.Opt[T] {
	if !v.IsSpecified() {
		return organization.Opt[T]{}
	}
	if v.IsNull() {
		return organization.Set[T](nil)
	}
	x := v.MustGet()
	return organization.Set(&x)
}

// optional reads a nullable create field: absent or null is nil.
func optional[T any](v nullable.Nullable[T]) *T {
	if !v.IsSpecified() || v.IsNull() {
		return nil
	}
	x := v.MustGet()
	return &x
}

func deletedOK() gen.DeletedJSONResponse {
	return gen.DeletedJSONResponse{Success: true, Message: "deleted"}
}
