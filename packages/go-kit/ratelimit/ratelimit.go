// Package ratelimit is the service-level rate limiter (TDD §5.3): a Redis
// sliding window keyed per authenticated user, or per client IP when
// anonymous. A rejection answers 429 RATE_LIMITED with Retry-After.
package ratelimit

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
)

// Rule is a limit of Limit requests per Window.
type Rule struct {
	Name   string
	Limit  int
	Window time.Duration
	// Code is the error code of the 429; empty means RATE_LIMITED.
	Code string
}

// Presets from TDD §5.3.
var (
	// Default applies to every authenticated API request without its own
	// limit: 100 req/min per user (NFR-210).
	Default = Rule{Name: "default", Limit: 100, Window: time.Minute}
	// Sensitive applies to login, register, apply and quick apply: 10 req/min.
	Sensitive = Rule{Name: "sensitive", Limit: 10, Window: time.Minute}
)

// Decision is the result of one Allow call.
type Decision struct {
	Allowed bool
	// RetryAfter is how long until a slot frees up, when not allowed.
	RetryAfter time.Duration
}

// Limiter decides whether one more request under key is allowed.
type Limiter interface {
	Allow(ctx context.Context, rule Rule, key string) (Decision, error)
}

//go:embed sliding_window.lua
var slidingWindowLua string

var slidingWindow = redis.NewScript(slidingWindowLua)

// Redis is a sliding-window-log limiter over a sorted set per key. The
// keys are ephemeral and expire with the window (ADR-0011).
type Redis struct {
	client redis.Scripter
	prefix string
	now    func() time.Time
}

// NewRedis builds a Redis limiter. prefix namespaces the keys, for example
// "ratelimit:job".
func NewRedis(client redis.Scripter, prefix string) *Redis {
	return &Redis{client: client, prefix: prefix, now: time.Now}
}

// Allow implements Limiter.
func (l *Redis) Allow(ctx context.Context, rule Rule, key string) (Decision, error) {
	now := l.now().UnixMilli()
	k := fmt.Sprintf("%s:%s:%s", l.prefix, rule.Name, key)
	res, err := slidingWindow.Run(ctx, l.client, []string{k},
		now, rule.Window.Milliseconds(), rule.Limit, uuid.NewString()).Int64Slice()
	if err != nil {
		return Decision{}, fmt.Errorf("ratelimit: %w", err)
	}
	if res[0] == 1 {
		return Decision{Allowed: true}, nil
	}
	return Decision{RetryAfter: time.Duration(res[1]) * time.Millisecond}, nil
}

// KeyFunc derives the limiter key for a request.
type KeyFunc func(r *http.Request) string

// UserOrIP keys by the authenticated user ID ("u:<sub>") or, without
// claims, by the client IP ("ip:<addr>").
func UserOrIP(r *http.Request) string {
	if c, ok := authjwt.FromContext(r.Context()); ok {
		return "u:" + c.Subject
	}
	return "ip:" + ClientIP(r)
}

// ClientIP returns the client address for rate limiting. X-Forwarded-For
// is trusted only when the connection comes from a private or loopback
// address (Traefik on the internal network), and then only its last entry,
// the one the gateway appended: earlier entries are client-controlled. A
// direct connection is keyed by its own address, so a spoofed header cannot
// pick the limiter key.
func ClientIP(r *http.Request) string {
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	}
	addr, err := netip.ParseAddr(remote)
	if err != nil || (!addr.IsPrivate() && !addr.IsLoopback()) {
		return remote
	}
	xff := r.Header.Values("X-Forwarded-For")
	if len(xff) == 0 {
		return addr.String()
	}
	parts := strings.Split(xff[len(xff)-1], ",")
	if ip, err := netip.ParseAddr(strings.TrimSpace(parts[len(parts)-1])); err == nil {
		return ip.String()
	}
	return addr.String()
}

// Middleware enforces rule. If the limiter itself fails, the request is
// allowed and the failure logged: Redis holds only ephemeral data and must
// not take the API down.
func Middleware(l Limiter, rule Rule, key KeyFunc, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			d, err := l.Allow(r.Context(), rule, key(r))
			if err != nil {
				logger.WarnContext(r.Context(), "rate limiter unavailable", "rule", rule.Name, "error", err.Error())
				next.ServeHTTP(w, r)
				return
			}
			if !d.Allowed {
				secs := max(int(math.Ceil(d.RetryAfter.Seconds())), 1)
				w.Header().Set("Retry-After", strconv.Itoa(secs))
				code := rule.Code
				if code == "" {
					code = httpx.CodeRateLimited
				}
				httpx.WriteError(w, http.StatusTooManyRequests, code, "too many requests")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
