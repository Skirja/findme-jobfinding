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
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http/gen"
)

// Options wires the transport.
type Options struct {
	Service  *billing.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Logger   *slog.Logger
	// CallbackToken is the provider's x-callback-token (ADR-0015).
	CallbackToken string
}

// Server implements gen.StrictServerInterface.
type Server struct {
	svc           *billing.Service
	callbackToken string
	logger        *slog.Logger
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1 and the provider webhook at its
// absolute path /webhooks/xendit (API.md §8.8). Protected operations need a
// valid access token, as declared by the contract's security; operations
// with `x-rate-limit` get their own limit. The webhook compares its callback
// token before the request is validated or its body parsed.
func Mount(api chi.Router, o Options) error {
	if o.CallbackToken == "" {
		return errors.New("payment: webhook callback token is required")
	}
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
	validateLate, err := httpx.DeferredValidator(spec)
	if err != nil {
		return err
	}
	srv := &Server{svc: o.Service, callbackToken: o.CallbackToken, logger: o.Logger}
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
	// oapi-codegen also routes the webhook under /api/v1; only the absolute
	// path is the provider's endpoint (API.md §8.8), so the twin is a 404.
	r.Post("/api/v1/webhooks/xendit", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound, "not found")
	})
	wrapper := gen.ServerInterfaceWrapper{Handler: strict, ErrorHandlerFunc: httpx.RequestErrorHandler}
	api.With(srv.webhookAuth, validateLate).Post("/webhooks/xendit", wrapper.ReceiveXenditWebhook)
	return nil
}

var errUnauthenticated = httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")

// actor reads the caller from the verified claims.
func actor(ctx context.Context) (billing.Actor, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return billing.Actor{}, errUnauthenticated
	}
	id, err := uuid.Parse(c.Subject)
	if err != nil {
		return billing.Actor{}, errUnauthenticated
	}
	return billing.Actor{UserID: id, Role: domain.Role(c.Role)}, nil
}

// Error codes of the Payment API (API.md §15).
const (
	codeOrganizationNotFound = "ORGANIZATION_NOT_FOUND"
	codeInvalidState         = "INVALID_STATE"
	codeIdempotencyReused    = "IDEMPOTENCY_KEY_REUSED"
	codeWebhookConflict      = "WEBHOOK_REPLAY_CONFLICT"
	codeGateway              = "PAYMENT_GATEWAY_ERROR"
)

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	var fe *domain.FieldError
	switch {
	case errors.As(err, &fe):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, fe.Message,
			httpx.FieldError{Field: fe.Field, Code: fe.Code, Message: fe.Message})
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, "only employers manage billing")
	case errors.Is(err, domain.ErrForbidden):
		return httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, "billing permission required")
	case errors.Is(err, domain.ErrOrganizationNotFound):
		return httpx.NewError(http.StatusNotFound, codeOrganizationNotFound, "you do not belong to an organization yet")
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrUnknownReference):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "not found")
	case errors.Is(err, domain.ErrDuplicate):
		return httpx.NewError(http.StatusConflict, httpx.CodeDuplicateResource, "the free trial was already used")
	case errors.Is(err, domain.ErrInvalidState):
		return httpx.NewError(http.StatusConflict, codeInvalidState, "the subscription does not allow this action")
	case errors.Is(err, domain.ErrRequestInProgress):
		return httpx.NewError(http.StatusConflict, codeInvalidState, "a request with this Idempotency-Key is still in progress")
	case errors.Is(err, domain.ErrIdempotencyKeyReused):
		return httpx.NewError(http.StatusConflict, codeIdempotencyReused, "Idempotency-Key was used with another request")
	case errors.Is(err, domain.ErrWebhookConflict):
		return httpx.NewError(http.StatusConflict, codeWebhookConflict, "webhook-id replayed with another payload")
	case errors.Is(err, domain.ErrWebhookMismatch):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, "webhook does not match the invoice")
	case errors.Is(err, domain.ErrGateway):
		return httpx.NewError(http.StatusBadGateway, codeGateway, "the payment provider is unavailable; try again later")
	}
	return err
}
