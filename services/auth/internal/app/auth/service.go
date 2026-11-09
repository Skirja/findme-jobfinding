package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// Config holds the token lifetimes and links of the use cases.
type Config struct {
	// AccessTTL is the access-token lifetime (FR-105: 15 minutes).
	AccessTTL time.Duration
	// RefreshTTL is the refresh-token lifetime (FR-105: 7 days).
	RefreshTTL time.Duration
	// VerifyTTL is the email verification token lifetime (24 hours).
	VerifyTTL time.Duration
	// ResetTTL is the password reset token lifetime (TDD §5.1: 30 minutes).
	ResetTTL time.Duration
	// OAuthStateTTL is the OAuth state lifetime (API.md §4.9: 300 s).
	OAuthStateTTL time.Duration
	// RefreshReuseGrace is how long after a rotation a replay of the old
	// token counts as a concurrent refresh of the same browser (another tab)
	// instead of reuse: it is refused without revoking the session.
	RefreshReuseGrace time.Duration
	// MailRetryDelay is the base delay between tries of a transactional
	// email (1x, then 2x).
	MailRetryDelay time.Duration
	// WebOrigin is the public origin of the web app, used in email links.
	WebOrigin string
	// TermsVersion is the version of the terms the user accepts.
	TermsVersion string
}

// DefaultConfig returns the lifetimes of the SRS and TDD.
func DefaultConfig(webOrigin, termsVersion string) Config {
	return Config{
		AccessTTL:         15 * time.Minute,
		RefreshTTL:        7 * 24 * time.Hour,
		VerifyTTL:         24 * time.Hour,
		ResetTTL:          30 * time.Minute,
		OAuthStateTTL:     300 * time.Second,
		RefreshReuseGrace: 10 * time.Second,
		MailRetryDelay:    2 * time.Second,
		WebOrigin:         strings.TrimRight(webOrigin, "/"),
		TermsVersion:      termsVersion,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store     Store
	Hasher    Hasher
	Signer    Signer
	Mailer    Mailer
	Revoker   Revoker
	States    StateStore
	Providers map[string]OAuthProvider
	Clock     func() time.Time
	Logger    *slog.Logger
	// Background runs work that must not delay the response, such as the
	// forgot-password email (its latency would reveal that the account
	// exists). Default: a goroutine.
	Background func(func())
}

// Service implements the Auth use cases.
type Service struct {
	cfg Config
	d   Deps
	// dummyHash is compared on a login with an unknown email so the
	// response time does not reveal whether the account exists.
	dummyHash string
}

// New creates the service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Background == nil {
		d.Background = func(f func()) { go f() }
	}
	s := &Service{cfg: cfg, d: d}
	s.dummyHash, _ = d.Hasher.Hash("Dummy-password-1!")
	return s
}

// Actor is the caller of a protected use case, from the verified JWT.
type Actor struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
}

// Session is the result of a sign-in or a refresh.
type Session struct {
	User             domain.User
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

// randomToken returns 256 random bits, base64url without padding.
func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read never fails (Go 1.24+)
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken is the stored form of a refresh or one-time token: hex SHA-256.
// The tokens carry 256 random bits, so a fast hash is enough.
func HashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// openSession inserts the first token of a new session family and signs the
// access token.
func (s *Service) openSession(ctx context.Context, tx Tx, u domain.User, ip, ua string, now time.Time) (Session, error) {
	return s.issue(ctx, tx, u, newID(), ip, ua, now)
}

// issue inserts a refresh token in family and signs an access token for it.
func (s *Service) issue(ctx context.Context, tx Tx, u domain.User, family uuid.UUID, ip, ua string, now time.Time) (Session, error) {
	rt := randomToken()
	st := domain.SessionToken{
		ID: newID(), UserID: u.ID, TokenHash: HashToken(rt), FamilyID: family,
		IPAddress: strPtr(ip), UserAgent: strPtr(ua), ExpiresAt: now.Add(s.cfg.RefreshTTL), CreatedAt: now,
	}
	if err := tx.InsertSessionToken(ctx, st); err != nil {
		return Session{}, err
	}
	access, err := s.d.Signer.Sign(AccessClaims{
		UserID: u.ID, SessionID: family, Role: u.Role, ID: newID().String(),
		IssuedAt: now, ExpiresAt: now.Add(s.cfg.AccessTTL),
	})
	if err != nil {
		return Session{}, err
	}
	return Session{User: u, AccessToken: access, RefreshToken: rt, RefreshExpiresAt: st.ExpiresAt}, nil
}

// Reasons of findme.auth.session_revoked.v1.
const (
	reasonLogout          = "logout"
	reasonRevokeAll       = "revoke_all"
	reasonRefreshReuse    = "refresh_reuse"
	reasonPasswordChanged = "password_changed"
)

// sessionRevoked queues one findme.auth.session_revoked.v1 per family.
func sessionRevoked(ctx context.Context, tx Tx, userID uuid.UUID, families []uuid.UUID, reason string, at time.Time) error {
	for _, f := range families {
		if err := tx.AddEvent(ctx, outbox.Event{
			Subject: "findme.auth.session_revoked.v1", AggregateType: "session", AggregateID: f,
			Data: map[string]string{
				"user_id": userID.String(), "sid": f.String(), "reason": reason, "revoked_at": at.Format(time.RFC3339Nano),
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

// markRevoked sets the revoked-sid markers after the revocation committed.
// A failure only delays the effect until the access tokens expire, so it is
// logged instead of failing the request.
func (s *Service) markRevoked(ctx context.Context, families []uuid.UUID) {
	if len(families) == 0 {
		return
	}
	sids := make([]string, len(families))
	for i, f := range families {
		sids[i] = f.String()
	}
	if err := s.d.Revoker.Revoke(ctx, sids...); err != nil {
		s.d.Logger.ErrorContext(ctx, "set revoked-sid markers", "error", err.Error(), "count", len(sids))
	}
}

// dedupe returns ids without repeats, keeping the first order.
func dedupe(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	out := ids[:0:0]
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
