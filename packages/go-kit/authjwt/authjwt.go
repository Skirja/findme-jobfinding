// Package authjwt verifies FINDME access tokens locally (ADR-0009, TDD §5.1):
// RS256 only, the key chosen by kid from a cached JWKS, and the claims iss,
// aud, sub, sid, role, nbf and exp checked. Services never call Auth to
// verify a token.
package authjwt

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
)

// Expected token constants (ADR-0009).
const (
	Issuer   = "findme-auth"
	Audience = "findme-api"
	// Leeway tolerates small clock skew on exp and nbf.
	Leeway = 30 * time.Second
)

// Roles carried in the role claim.
const (
	RoleSeeker   = "seeker"
	RoleEmployer = "employer"
	RoleCampus   = "campus"
	RoleAdmin    = "admin"
)

// Errors returned by Verify.
var (
	ErrMissingToken = errors.New("authjwt: missing bearer token")
	ErrInvalidToken = errors.New("authjwt: invalid token")
	ErrExpiredToken = errors.New("authjwt: token expired")
	ErrRevoked      = errors.New("authjwt: session revoked")
)

// Claims are the verified access-token claims.
type Claims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
	Role      string `json:"role"`
}

// UserID returns the sub claim.
func (c *Claims) UserID() string { return c.Subject }

// KeySource resolves an RSA public key by kid. *JWKS implements it.
type KeySource interface {
	Key(ctx context.Context, kid string) (any, error)
}

// RevocationChecker reports whether a session ID was revoked, backed by the
// Redis marker auth:revoked_sid:<sid> (ADR-0011). It is optional: Chat and
// sensitive endpoints use it.
type RevocationChecker interface {
	IsRevoked(ctx context.Context, sid string) (bool, error)
}

// Verifier checks access tokens.
type Verifier struct {
	keys    KeySource
	revoked RevocationChecker
	now     func() time.Time
}

// Option configures a Verifier.
type Option func(*Verifier)

// WithRevocation enables the revoked-sid check.
func WithRevocation(rc RevocationChecker) Option { return func(v *Verifier) { v.revoked = rc } }

// WithClock overrides the time source (tests).
func WithClock(now func() time.Time) Option { return func(v *Verifier) { v.now = now } }

// NewVerifier builds a Verifier over keys.
func NewVerifier(keys KeySource, opts ...Option) *Verifier {
	v := &Verifier{keys: keys, now: time.Now}
	for _, o := range opts {
		o(v)
	}
	return v
}

// Verify parses and validates a compact JWT.
func (v *Verifier) Verify(ctx context.Context, token string) (*Claims, error) {
	if token == "" {
		return nil, ErrMissingToken
	}
	claims := &Claims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(Leeway),
		jwt.WithTimeFunc(v.now),
	)
	_, err := parser.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, errors.New("missing kid")
		}
		return v.keys.Key(ctx, kid)
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	if claims.Subject == "" || claims.SessionID == "" || !validRole(claims.Role) {
		return nil, fmt.Errorf("%w: missing sub, sid or role", ErrInvalidToken)
	}
	if v.revoked != nil {
		revoked, err := v.revoked.IsRevoked(ctx, claims.SessionID)
		if err != nil {
			return nil, fmt.Errorf("authjwt: revocation check: %w", err)
		}
		if revoked {
			return nil, ErrRevoked
		}
	}
	return claims, nil
}

func validRole(r string) bool {
	return slices.Contains([]string{RoleSeeker, RoleEmployer, RoleCampus, RoleAdmin}, r)
}

type ctxKey struct{}

// WithClaims stores claims in ctx.
func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}

// FromContext returns the verified claims, if any.
func FromContext(ctx context.Context) (*Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(*Claims)
	return c, ok
}

// BearerToken extracts the token from an Authorization header.
func BearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	scheme, tok, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(tok)
}

// Middleware requires a valid access token: 401 UNAUTHORIZED for a
// missing, invalid or revoked token, 401 TOKEN_EXPIRED for an expired one.
func (v *Verifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := v.Verify(r.Context(), BearerToken(r))
		switch {
		case err == nil:
		case errors.Is(err, ErrExpiredToken):
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeTokenExpired, "access token expired")
			return
		case errors.Is(err, ErrMissingToken), errors.Is(err, ErrInvalidToken), errors.Is(err, ErrRevoked):
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")
			return
		default:
			httpx.WriteErr(w, r, err)
			return
		}
		ctx := kitlog.WithUserID(WithClaims(r.Context(), claims), claims.Subject)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Optional serves anonymous callers too: a valid token adds its claims, an
// expired one is 401 TOKEN_EXPIRED (the client refreshes and retries), and a
// missing, invalid or revoked token is served without claims, so a stale
// session never breaks a public page.
func (v *Verifier) Optional(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := BearerToken(r)
		if tok == "" {
			next.ServeHTTP(w, r)
			return
		}
		claims, err := v.Verify(r.Context(), tok)
		switch {
		case err == nil:
			ctx := kitlog.WithUserID(WithClaims(r.Context(), claims), claims.Subject)
			next.ServeHTTP(w, r.WithContext(ctx))
		case errors.Is(err, ErrExpiredToken):
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeTokenExpired, "access token expired")
		case errors.Is(err, ErrMissingToken), errors.Is(err, ErrInvalidToken), errors.Is(err, ErrRevoked):
			next.ServeHTTP(w, r)
		default:
			httpx.WriteErr(w, r, err)
		}
	})
}

// HasRole reports whether ctx holds claims with one of roles.
func HasRole(ctx context.Context, roles ...string) bool {
	c, ok := FromContext(ctx)
	return ok && slices.Contains(roles, c.Role)
}

// RequireRole is an app-layer guard: it returns an *httpx.Error (401 when
// unauthenticated, 403 ROLE_NOT_ALLOWED for another role) or nil.
func RequireRole(ctx context.Context, roles ...string) error {
	c, ok := FromContext(ctx)
	if !ok {
		return httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "authentication required")
	}
	if !slices.Contains(roles, c.Role) {
		return httpx.NewError(http.StatusForbidden, httpx.CodeRoleNotAllowed, "role not allowed")
	}
	return nil
}
