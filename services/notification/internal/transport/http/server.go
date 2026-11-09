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

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http/gen"
)

// Options wires the transport.
type Options struct {
	Service  *notify.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Logger   *slog.Logger
}

// Server implements gen.StrictServerInterface.
type Server struct {
	svc *notify.Service
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1. Every operation needs a valid
// access token; the use cases scope every query to the caller, which is
// the authorization of this API (any role has an inbox).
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

// caller reads the user ID from the verified claims.
func caller(ctx context.Context) (uuid.UUID, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return uuid.Nil, errUnauthenticated
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return uuid.Nil, errUnauthenticated
	}
	return id, nil
}

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "notification not found")
	}
	return err
}
