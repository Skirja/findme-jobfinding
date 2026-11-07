package httpx

import (
	"context"
	"net/http"
	"time"
)

// Check is one readiness probe, for example a database ping.
type Check struct {
	Name  string
	Probe func(ctx context.Context) error
}

type healthBody struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

// Healthz is the liveness handler: the process is up.
func Healthz(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusOK, healthBody{Status: "ok"})
}

// Readyz returns the readiness handler. Every check runs with timeout; any
// failure answers 503 and names the failing dependency without its error.
func Readyz(timeout time.Duration, checks ...Check) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		body := healthBody{Status: "ok", Checks: make(map[string]string, len(checks))}
		status := http.StatusOK
		for _, c := range checks {
			if err := c.Probe(ctx); err != nil {
				body.Checks[c.Name] = "fail"
				body.Status = "unavailable"
				status = http.StatusServiceUnavailable
				continue
			}
			body.Checks[c.Name] = "ok"
		}
		WriteJSON(w, status, body)
	}
}

// MountHealth registers GET /healthz and GET /readyz.
func MountHealth(r interface {
	Get(pattern string, h http.HandlerFunc)
}, timeout time.Duration, checks ...Check) {
	r.Get("/healthz", Healthz)
	r.Get("/readyz", Readyz(timeout, checks...))
}
