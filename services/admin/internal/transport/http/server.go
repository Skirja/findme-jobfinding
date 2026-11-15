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

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/cms"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// 409 codes of API.md §15.
const (
	codeInvalidState    = "INVALID_STATE"
	codeAlreadyReported = "ALREADY_REPORTED"
	codeSlugTaken       = "SLUG_TAKEN"
	codePlanInUse       = "PLAN_IN_USE"
)

// Options wires the transport.
type Options struct {
	Moderation *moderation.Service
	// Stats, Billing and CMS serve the S18 analytics, billing and content
	// endpoints (ADR-0030).
	Stats   *stats.Service
	Billing *billing.Service
	CMS     *cms.Service
	// Blog serves the public blog of S19 (ADR-0031); WebOrigin is the
	// public web origin of the blog sitemap URLs.
	Blog      *blog.Service
	WebOrigin string
	Verifier  *authjwt.Verifier
	Limiter   ratelimit.Limiter
	Logger    *slog.Logger
}

// Server implements gen.StrictServerInterface.
type Server struct {
	svc     *moderation.Service
	stats   *stats.Service
	billing *billing.Service
	cms     *cms.Service
	blog    *blog.Service
	origin  string
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1 and the blog sitemap at the origin
// root. Operations need an access token unless the contract marks them
// public (`security: []`: the S19 blog, ADR-0031); the admin use cases
// allow only admins (ADR-0029 §1), POST /reports any role (ADR-0030 §1).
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
	srv := &Server{
		svc: o.Moderation, stats: o.Stats, billing: o.Billing, cms: o.CMS, blog: o.Blog,
		origin: strings.TrimRight(o.WebOrigin, "/"),
	}
	strict := gen.NewStrictHandlerWithOptions(srv, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
	})
	r := api.With(authenticate, limit)
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       r,
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	// The blog sitemap lives at the origin root (ADR-0031 §5).
	wrapper := gen.ServerInterfaceWrapper{Handler: strict, ErrorHandlerFunc: httpx.RequestErrorHandler}
	r.Get("/sitemaps/blog.xml", wrapper.GetBlogSitemap)
	return nil
}

var errUnauthenticated = httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")

// actor reads the caller from the verified claims.
func actor(ctx context.Context) (domain.Actor, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return domain.Actor{}, errUnauthenticated
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return domain.Actor{}, errUnauthenticated
	}
	return domain.Actor{UserID: id, Role: c.Role}, nil
}

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error (500, logged without details by httpx).
func mapErr(err error) error {
	var fe *domain.FieldError
	switch {
	case errors.As(err, &fe):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, "validation failed",
			httpx.FieldError{Field: fe.Field, Code: fe.Code, Message: fieldMessage(fe.Code)})
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, "only admins can use the admin API")
	case errors.Is(err, domain.ErrForbidden):
		return httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, "the action is not allowed")
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "resource not found")
	case errors.Is(err, domain.ErrInvalidState):
		return httpx.NewError(http.StatusConflict, codeInvalidState, "the action is not allowed in the current state")
	case errors.Is(err, domain.ErrAlreadyReported):
		return httpx.NewError(http.StatusConflict, codeAlreadyReported, "you already reported this")
	case errors.Is(err, domain.ErrSlugTaken):
		return httpx.NewError(http.StatusConflict, codeSlugTaken, "the slug is already in use")
	case errors.Is(err, domain.ErrPlanInUse):
		return httpx.NewError(http.StatusConflict, codePlanInUse, "the plan has open subscriptions")
	case errors.Is(err, domain.ErrInvalidArgument):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, "validation failed")
	case errors.Is(err, domain.ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, "service temporarily unavailable")
	}
	return err
}

func fieldMessage(code string) string {
	switch code {
	case domain.CodeRequired:
		return "Required"
	case domain.CodeTooLong:
		return "Too long"
	}
	return "Invalid value"
}

func page(p, pp *int32) domain.PageRequest {
	var r domain.PageRequest
	if p != nil {
		r.Page = *p
	}
	if pp != nil {
		r.PerPage = *pp
	}
	return r.Normalize()
}

func meta(m domain.PageMeta) gen.PageMeta {
	return gen.PageMeta{Page: m.Page, PerPage: m.PerPage, Total: m.Total, TotalPages: m.TotalPages}
}

func str[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}
