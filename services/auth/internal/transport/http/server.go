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

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
)

// KeySet publishes the public signing keys.
type KeySet interface {
	JWKS() []map[string]string
}

// Options wires the transport.
type Options struct {
	Service  *auth.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Keys     KeySet
	Logger   *slog.Logger
}

// Server implements gen.StrictServerInterface.
type Server struct {
	svc    *auth.Service
	keys   KeySet
	logger *slog.Logger
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1 and the JWKS at its absolute path
// /.well-known/jwks.json (API.md §4.13). Protected operations need a valid
// access token, as declared by the contract's security; login, register and
// forgot-password are limited per source IP (FR-117).
func Mount(api chi.Router, o Options) error {
	spec, err := gen.GetSpec()
	if err != nil {
		return err
	}
	authenticate, err := authjwt.SpecMiddleware(spec, o.Verifier)
	if err != nil {
		return err
	}
	srv := &Server{svc: o.Service, keys: o.Keys, logger: o.Logger}
	strict := gen.NewStrictHandlerWithOptions(srv, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
	})
	r := api.With(requestMeta, authenticate, limits(o.Limiter, o.Logger))
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       r,
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	wrapper := gen.ServerInterfaceWrapper{Handler: strict, ErrorHandlerFunc: httpx.RequestErrorHandler}
	r.Get("/.well-known/jwks.json", wrapper.GetJwks)
	return nil
}

// limits applies the per-IP sensitive limit (10/min) to the unauthenticated
// credential endpoints and the per-user one to the authenticated mail and
// password endpoints.
func limits(l ratelimit.Limiter, logger *slog.Logger) func(http.Handler) http.Handler {
	perIP := ratelimit.Middleware(l, ratelimit.Sensitive, ratelimit.ClientIP, logger)
	perUser := ratelimit.Middleware(l, ratelimit.Sensitive, ratelimit.UserOrIP, logger)
	return func(next http.Handler) http.Handler {
		ip, user := perIP(next), perUser(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}
			switch r.URL.Path {
			case "/api/v1/auth/login", "/api/v1/auth/register", "/api/v1/auth/forgot-password":
				ip.ServeHTTP(w, r)
			case "/api/v1/auth/resend-verification", "/api/v1/auth/change-password":
				user.ServeHTTP(w, r)
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}

type metaKey struct{}

type meta struct {
	ip, userAgent, locale string
}

// requestMeta puts the client IP, user agent and preferred email locale in
// the context for the strict handlers.
func requestMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := meta{ip: ratelimit.ClientIP(r), userAgent: truncate(r.UserAgent(), 512), locale: "id"}
		if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "en") {
			m.locale = "en"
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), metaKey{}, m)))
	})
}

func metaFrom(ctx context.Context) meta {
	m, _ := ctx.Value(metaKey{}).(meta)
	return m
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// actor reads the caller from the verified claims.
func actor(ctx context.Context) (auth.Actor, error) {
	c, ok := authjwt.FromContext(ctx)
	if !ok {
		return auth.Actor{}, httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")
	}
	var a auth.Actor
	if a.UserID.UnmarshalText([]byte(c.Subject)) != nil || a.SessionID.UnmarshalText([]byte(c.SessionID)) != nil {
		return auth.Actor{}, httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")
	}
	return a, nil
}

// Auth-specific error codes (API.md §15).
const (
	codeEmailExists        = "EMAIL_ALREADY_EXISTS"
	codePasswordTooWeak    = "PASSWORD_TOO_WEAK"
	codeBadLogin           = "INVALID_CREDENTIALS"
	codeAccountUnavailable = "ACCOUNT_UNAVAILABLE"
	codeTokenInvalid       = "TOKEN_INVALID"
)

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrEmailTaken):
		return httpx.NewError(http.StatusConflict, codeEmailExists, "email already registered")
	case errors.Is(err, domain.ErrPasswordTooWeak):
		return httpx.NewError(http.StatusUnprocessableEntity, codePasswordTooWeak,
			"password needs at least 8 characters with an uppercase letter, a number and a symbol",
			httpx.FieldError{Field: "password", Code: "too_weak", Message: "password does not meet the policy"})
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return validation("role", "not_allowed", "role not allowed")
	case errors.Is(err, domain.ErrAgeNotConfirmed):
		return validation("age_confirmed", "required", "age confirmation is required")
	case errors.Is(err, domain.ErrTermsNotAccepted):
		return validation("terms_accepted", "required", "the terms must be accepted")
	case errors.Is(err, domain.ErrInvalidCredentials):
		return httpx.NewError(http.StatusUnauthorized, codeBadLogin, "invalid email or password")
	case errors.Is(err, domain.ErrAccountUnavailable):
		return httpx.NewError(http.StatusForbidden, codeAccountUnavailable, "account unavailable")
	case errors.Is(err, domain.ErrSessionInvalid):
		return httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "session invalid")
	case errors.Is(err, domain.ErrTokenInvalid):
		return httpx.NewError(http.StatusUnprocessableEntity, codeTokenInvalid, "the link is invalid, expired or already used")
	case errors.Is(err, domain.ErrCurrentPasswordIncorrect):
		return validation("current_password", "incorrect", "current password is incorrect")
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "not found")
	}
	return err
}

func validation(field, code, msg string) error {
	return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, msg,
		httpx.FieldError{Field: field, Code: code, Message: msg})
}

func errorEnvelope(code, msg string) gen.ErrorEnvelope {
	return gen.ErrorEnvelope{Success: false, Message: msg, Error: gen.ErrorDetail{Code: code}}
}

func ok(msg string) gen.MessageEnvelope { return gen.MessageEnvelope{Success: true, Message: msg} }
