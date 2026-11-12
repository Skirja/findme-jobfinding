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
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/jobdesc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

// retryAfterSeconds is the retry hint of every 503 (ADR-0024 §3).
const retryAfterSeconds = 30

// codeAIServiceError is the 502 code of API.md §15.
const codeAIServiceError = "AI_SERVICE_ERROR"

// Assessment conflict codes (API.md §9.5, ADR-0026 §3).
const (
	codeAssessmentPassed = "ASSESSMENT_ALREADY_PASSED"
	codeMaxAttempts      = "MAX_ATTEMPTS_REACHED"
	codeSessionInactive  = "SESSION_NOT_ACTIVE"
	codeTimeExpired      = "ASSESSMENT_TIME_EXPIRED"
)

// Options wires the transport.
type Options struct {
	Resume    *resume.Service
	Career    *career.Service
	Recommend *recommend.Service
	// Assessment serves the skill assessments and badges (ADR-0026).
	Assessment *assessment.Service
	// JobDesc serves the job description generator (ADR-0027).
	JobDesc  *jobdesc.Service
	Verifier *authjwt.Verifier
	Limiter  ratelimit.Limiter
	Logger   *slog.Logger
}

// Server implements gen.StrictServerInterface.
type Server struct {
	resume     *resume.Service
	career     *career.Service
	recommend  *recommend.Service
	assessment *assessment.Service
	jobdesc    *jobdesc.Service
}

var _ gen.StrictServerInterface = (*Server)(nil)

// Mount registers the API under /api/v1. Every operation needs an access
// token; the use cases allow only seekers (ADR-0024 §4), except the job
// description generator, which allows only employers (ADR-0027 §1).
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
	strict := gen.NewStrictHandlerWithOptions(&Server{resume: o.Resume, career: o.Career, recommend: o.Recommend, assessment: o.Assessment, jobdesc: o.JobDesc}, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: responseError,
	})
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       api.With(authenticate, limit),
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	return nil
}

// responseError renders use-case errors; every 503 carries Retry-After.
func responseError(w http.ResponseWriter, r *http.Request, err error) {
	var he *httpx.Error
	if errors.As(err, &he) && he.Status == http.StatusServiceUnavailable {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
	}
	httpx.WriteErr(w, r, err)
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

func language(h *gen.AcceptLanguage) domain.Language {
	if h == nil {
		return domain.LangID
	}
	return domain.ParseLanguage(*h)
}

// mapErr turns a domain error into its HTTP form; anything else stays an
// internal error.
func mapErr(err error) error {
	var fe *domain.FieldError
	switch {
	case errors.As(err, &fe):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, "validation failed",
			httpx.FieldError{Field: fe.Field, Code: fe.Code, Message: fieldMessage(fe.Code)})
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, "your role cannot use this AI tool")
	case errors.Is(err, domain.ErrNotFound):
		return httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "resource not found")
	case errors.Is(err, domain.ErrAssessmentPassed):
		return httpx.NewError(http.StatusConflict, codeAssessmentPassed, "the assessment is already passed")
	case errors.Is(err, domain.ErrMaxAttempts):
		return httpx.NewError(http.StatusConflict, codeMaxAttempts, "no assessment attempt left")
	case errors.Is(err, domain.ErrSessionNotActive):
		return httpx.NewError(http.StatusConflict, codeSessionInactive, "the session is not the open session")
	case errors.Is(err, domain.ErrTimeExpired):
		return httpx.NewError(http.StatusConflict, codeTimeExpired, "the assessment time limit has passed")
	case errors.Is(err, domain.ErrLLMUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, "the AI provider is busy, try again shortly")
	case errors.Is(err, domain.ErrLLMFailed):
		return httpx.NewError(http.StatusBadGateway, codeAIServiceError, "the AI provider could not answer")
	case errors.Is(err, domain.ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, "service temporarily unavailable")
	}
	return err
}

func fieldMessage(code string) string {
	switch code {
	case domain.CodeRequired:
		return "Required"
	case domain.CodeTooShort:
		return "Too short"
	case domain.CodeTooLong:
		return "Too long"
	case domain.CodeUnreadable:
		return "The resume text cannot be read"
	}
	return "Invalid value"
}
