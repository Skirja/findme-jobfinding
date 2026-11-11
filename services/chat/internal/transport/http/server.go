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
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http/gen"
)

// Options wires the transport.
type Options struct {
	Service  *chat.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Logger   *slog.Logger
	// WebSocket serves the absolute /ws path (the gateway).
	WebSocket http.Handler
}

// Server implements gen.StrictServerInterface.
type Server struct {
	svc *chat.Service
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1 and the WebSocket at its absolute
// path /ws (API.md §12). REST operations need a seeker or employer access
// token; the use cases check participation. /ws authenticates with the
// one-time ticket instead (security: [] in the contract).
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
	r := api.With(requestOrigin, authenticate, limit)
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       r,
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	r.Get("/ws", o.WebSocket.ServeHTTP)
	return nil
}

type originKey struct{}

// requestOrigin puts the Origin header in the context for the ticket
// endpoint (FR-415).
func requestOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), originKey{}, r.Header.Get("Origin"))))
	})
}

func originOf(ctx context.Context) string {
	o, _ := ctx.Value(originKey{}).(string)
	return o
}

var errUnauthenticated = httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")

// actor reads the caller from the verified claims.
func actor(ctx context.Context) (chat.Actor, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return chat.Actor{}, errUnauthenticated
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return chat.Actor{}, errUnauthenticated
	}
	return chat.Actor{UserID: id, Role: c.Role, SessionID: c.SessionID}, nil
}

// Error codes of API.md §15 not in go-kit.
const (
	codeInvalidState  = "INVALID_STATE"
	codeOrgNotFound   = "ORGANIZATION_NOT_FOUND"
	codeUploadMissing = "UPLOAD_NOT_FOUND"
	codeInvalidFile   = "INVALID_FILE"
)

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	var fe *domain.FieldError
	switch {
	case errors.As(err, &fe):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, "validation failed",
			httpx.FieldError{Field: fe.Field, Code: fe.Code, Message: fieldMessage(fe)})
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "resource not found")
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, "only seekers and employers can chat")
	case errors.Is(err, domain.ErrForbiddenOrigin):
		return httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, "origin not allowed")
	case errors.Is(err, domain.ErrOrganizationNotFound):
		return httpx.NewError(http.StatusNotFound, codeOrgNotFound, "you do not belong to a company yet")
	case errors.Is(err, domain.ErrBlocked):
		return httpx.NewError(http.StatusConflict, codeInvalidState, "the conversation is blocked")
	case errors.Is(err, domain.ErrUploadNotFound):
		return httpx.NewError(http.StatusUnprocessableEntity, codeUploadMissing, "upload not found or expired")
	case errors.Is(err, domain.ErrInvalidFile):
		return httpx.NewError(http.StatusUnprocessableEntity, codeInvalidFile, "invalid file type, content or size")
	case errors.Is(err, domain.ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, "service temporarily unavailable")
	}
	return err
}

func fieldMessage(fe *domain.FieldError) string {
	switch fe.Code {
	case "invalid_recipient":
		return "The recipient cannot receive messages from you"
	case "not_found":
		return "Not found"
	case "required":
		return "Required"
	case "too_long":
		return "Too long"
	}
	return "Invalid value"
}
