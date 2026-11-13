// Package auth holds the Auth use cases (SRS FR-101–FR-121): registration,
// login, refresh rotation with reuse detection, logout and multi-device
// sessions, email verification, password recovery and change, and the OAuth
// redirect flow. Adapters implement the ports in this file.
package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// TokenKind selects the one-time token table.
type TokenKind int

// One-time token kinds.
const (
	TokenVerification TokenKind = iota + 1
	TokenReset
)

// Tx is the unit of work over the auth schema. Reads of a session token lock
// the row until the transaction ends.
type Tx interface {
	CreateUser(ctx context.Context, u domain.User) error // domain.ErrEmailTaken
	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	SetPassword(ctx context.Context, id uuid.UUID, hash string, at time.Time) error
	MarkEmailVerified(ctx context.Context, id uuid.UUID, at time.Time) error
	SetLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error
	// ReactivateUser sets a suspended account whose suspension ended by now
	// back to active (lazy expiry, ADR-0029 §3); a no-op otherwise.
	ReactivateUser(ctx context.Context, id uuid.UUID, now time.Time) error

	InsertSessionToken(ctx context.Context, st domain.SessionToken) error
	// SessionTokenByHash returns the token row and locks it (FOR UPDATE).
	SessionTokenByHash(ctx context.Context, hash string) (domain.SessionToken, error)
	MarkTokenRotated(ctx context.Context, id uuid.UUID, at time.Time) error
	RevokeFamily(ctx context.Context, family uuid.UUID, at time.Time) error
	ListSessions(ctx context.Context, userID uuid.UUID, now time.Time) ([]domain.SessionView, error)
	// RevokeUserSessions revokes every active session of userID except the
	// family except (uuid.Nil keeps none) and returns the revoked families.
	RevokeUserSessions(ctx context.Context, userID, except uuid.UUID, now time.Time) ([]uuid.UUID, error)
	// RevokeSession revokes one active session of userID; false when it is
	// not the user's or no longer active.
	RevokeSession(ctx context.Context, userID, family uuid.UUID, now time.Time) (bool, error)

	InsertOneTimeToken(ctx context.Context, kind TokenKind, t domain.OneTimeToken) error
	// ConsumeOneTimeToken marks an unexpired, unused token used and returns
	// its user; domain.ErrTokenInvalid otherwise.
	ConsumeOneTimeToken(ctx context.Context, kind TokenKind, hash string, now time.Time) (uuid.UUID, error)
	InvalidateOneTimeTokens(ctx context.Context, kind TokenKind, userID uuid.UUID, at time.Time) error

	OAuthUser(ctx context.Context, provider, subject string) (uuid.UUID, error)
	LinkOAuth(ctx context.Context, a domain.OAuthAccount) error

	// AddEvent writes an event to the transactional outbox.
	AddEvent(ctx context.Context, e outbox.Event) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Hasher hashes passwords (bcrypt cost 12, FR-118).
type Hasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

// AccessClaims are the claims of an access token (ADR-0009).
type AccessClaims struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      domain.Role
	// ID is the jti claim.
	ID        string
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// Signer signs access tokens with the current RS256 key.
type Signer interface {
	Sign(c AccessClaims) (string, error)
}

// Email templates sent through Notification SendTransactionalEmail.
const (
	TemplateVerifyEmail   = "verify_email"
	TemplateResetPassword = "reset_password"
)

// Email is one transactional email carrying a one-time link. It goes
// through gRPC only, never NATS.
type Email struct {
	Template       string
	To             string
	UserID         uuid.UUID
	Link           string
	Locale         string
	IdempotencyKey string
}

// Mailer sends transactional emails.
type Mailer interface {
	Send(ctx context.Context, e Email) error
}

// Revoker sets the revoked-sid markers that make the access tokens of the
// sessions stop working before they expire (ADR-0011).
type Revoker interface {
	Revoke(ctx context.Context, sids ...string) error
}

// OAuthState is the server side of an OAuth sign-in in flight (ERD §4).
type OAuthState struct {
	Provider     string `json:"provider"`
	Role         string `json:"role"`
	Next         string `json:"next"`
	AgeConfirmed bool   `json:"age_confirmed"`
	BindingHash  string `json:"binding_hash"`
	Verifier     string `json:"verifier"`
}

// StateStore keeps OAuth states for a TTL; Take removes and returns one
// atomically (domain.ErrNotFound when missing or expired).
type StateStore interface {
	Put(ctx context.Context, state string, s OAuthState, ttl time.Duration) error
	Take(ctx context.Context, state string) (OAuthState, error)
}

// Identity is the account reported by an OAuth provider.
type Identity struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
}

// OAuthProvider is one OAuth 2.0 / OpenID Connect provider (PKCE S256).
type OAuthProvider interface {
	AuthCodeURL(state, verifier string) string
	Exchange(ctx context.Context, code, verifier string) (Identity, error)
}
