package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// RegisterInput is a self-service registration (FR-101).
type RegisterInput struct {
	Email         string
	Password      string
	Role          domain.Role
	FullName      string
	AgeConfirmed  bool
	TermsAccepted bool
	IP            string
	UserAgent     string
	Locale        string
}

// Register creates an account, opens its first session, publishes
// findme.user.registered.v1 and sends the verification email (FR-101–FR-103).
func (s *Service) Register(ctx context.Context, in RegisterInput) (Session, error) {
	switch {
	case !in.Role.SelfService():
		return Session{}, domain.ErrRoleNotAllowed
	case !in.AgeConfirmed:
		return Session{}, domain.ErrAgeNotConfirmed
	case !in.TermsAccepted:
		return Session{}, domain.ErrTermsNotAccepted
	}
	if err := domain.ValidatePassword(in.Password); err != nil {
		return Session{}, err
	}
	hash, err := s.d.Hasher.Hash(in.Password)
	if err != nil {
		return Session{}, err
	}
	now := s.now()
	u := s.newUser(domain.NormalizeEmail(in.Email), in.Role, &hash, false, in.IP, now)
	var sess Session
	var verifyToken string
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.CreateUser(ctx, u); err != nil {
			return err
		}
		if err := userRegistered(ctx, tx, u, in.FullName); err != nil {
			return err
		}
		if verifyToken, err = s.newOneTimeToken(ctx, tx, TokenVerification, u.ID, now); err != nil {
			return err
		}
		sess, err = s.openSession(ctx, tx, u, in.IP, in.UserAgent, now)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	s.sendVerification(ctx, u, verifyToken, in.Locale)
	return sess, nil
}

func (s *Service) newUser(email string, role domain.Role, hash *string, verified bool, ip string, now time.Time) domain.User {
	u := domain.User{
		ID: newID(), Email: email, PasswordHash: hash, Role: role, Status: domain.StatusActive,
		EmailVerified: verified, AgeConfirmedAt: now, TermsVersion: s.cfg.TermsVersion, TermsAcceptedAt: now,
		ConsentIP: strPtr(ip), CreatedAt: now, UpdatedAt: now,
	}
	if verified {
		u.EmailVerifiedAt = &now
	}
	return u
}

func userRegistered(ctx context.Context, tx Tx, u domain.User, fullName string) error {
	return tx.AddEvent(ctx, outbox.Event{
		Subject: "findme.user.registered.v1", AggregateType: "user", AggregateID: u.ID,
		Data: map[string]string{"user_id": u.ID.String(), "email": u.Email, "full_name": fullName, "role": string(u.Role)},
	})
}

// LoginInput is an email and password sign-in (FR-104).
type LoginInput struct {
	Email     string
	Password  string
	IP        string
	UserAgent string
}

// Login checks the credentials and opens a new session. Users with an
// unverified email may log in (owner decision 2026-11-09).
func (s *Service) Login(ctx context.Context, in LoginInput) (Session, error) {
	now := s.now()
	var sess Session
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		u, err := tx.UserByEmail(ctx, domain.NormalizeEmail(in.Email))
		if errors.Is(err, domain.ErrNotFound) {
			s.d.Hasher.Verify(s.dummyHash, in.Password)
			return domain.ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		if u.PasswordHash == nil || !s.d.Hasher.Verify(*u.PasswordHash, in.Password) {
			return domain.ErrInvalidCredentials
		}
		if u, err = endLapsedSuspension(ctx, tx, u, now); err != nil {
			return err
		}
		if !u.Available() {
			return domain.ErrAccountUnavailable
		}
		if err := tx.SetLastLogin(ctx, u.ID, now); err != nil {
			return err
		}
		u.LastLoginAt = &now
		sess, err = s.openSession(ctx, tx, u, in.IP, in.UserAgent, now)
		return err
	})
	return sess, err
}

// endLapsedSuspension sets a suspended account whose suspension has ended
// back to active wherever the account itself signs in or asks for access:
// password and OAuth sign-in, refresh and forgot-password (lazy expiry,
// ADR-0029 §3).
func endLapsedSuspension(ctx context.Context, tx Tx, u domain.User, now time.Time) (domain.User, error) {
	if !u.SuspensionLapsed(now) {
		return u, nil
	}
	if err := tx.ReactivateUser(ctx, u.ID, now); err != nil {
		return u, err
	}
	return u.Reactivated(), nil
}

// Me returns the account of the caller (FR-116).
func (s *Service) Me(ctx context.Context, a Actor) (domain.User, error) {
	var u domain.User
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		u, err = tx.UserByID(ctx, a.UserID)
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.ErrAccountUnavailable
	}
	if err != nil {
		return domain.User{}, err
	}
	if !u.Available() {
		return domain.User{}, domain.ErrAccountUnavailable
	}
	return u, nil
}

// CreateAdmin provisions an admin account; it backs the protected
// `auth admin create` command, the only way to get an admin (FR-101).
func (s *Service) CreateAdmin(ctx context.Context, email, password string) (domain.User, error) {
	if err := domain.ValidatePassword(password); err != nil {
		return domain.User{}, err
	}
	hash, err := s.d.Hasher.Hash(password)
	if err != nil {
		return domain.User{}, err
	}
	u := s.newUser(domain.NormalizeEmail(email), domain.RoleAdmin, &hash, true, "", s.now())
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.CreateUser(ctx, u); err != nil {
			return err
		}
		return userRegistered(ctx, tx, u, "")
	})
	return u, err
}

// sendVerification mails the verification link. The account is already
// committed, so a failure is logged and the user can resend.
func (s *Service) sendVerification(ctx context.Context, u domain.User, token, locale string) {
	s.send(ctx, Email{
		Template: TemplateVerifyEmail, To: u.Email, UserID: u.ID, Locale: locale,
		Link: s.webLink(locale, "/verify-email?token="+token), IdempotencyKey: "verify:" + HashToken(token),
	})
}

// webLink is an absolute link to a web page in the email's locale (`/en`
// prefix for English, none for Indonesian).
func (s *Service) webLink(locale, path string) string {
	if locale == "en" {
		path = "/en" + path
	}
	return s.cfg.WebOrigin + path
}

// mailAttempts is how many times a transactional email is tried; the
// idempotency key makes a retry safe if an earlier try was delivered.
const mailAttempts = 3

// send delivers e in the background, after the response: the request does
// not wait for Notification (whose SMTP latency would also reveal whether
// an account exists) and a slow or failed try is retried instead of being
// lost.
func (s *Service) send(ctx context.Context, e Email) {
	bg := context.WithoutCancel(ctx)
	s.d.Background(func() {
		var err error
		for attempt := range mailAttempts {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt) * s.cfg.MailRetryDelay)
			}
			sendCtx, cancel := context.WithTimeout(bg, 15*time.Second)
			err = s.d.Mailer.Send(sendCtx, e)
			cancel()
			if err == nil {
				return
			}
		}
		s.d.Logger.ErrorContext(bg, "send transactional email", "template", e.Template, "user_id", e.UserID.String(), "attempts", mailAttempts, "error", err.Error())
	})
}

// newOneTimeToken invalidates the user's earlier tokens of kind and stores a
// new one; it returns the plaintext for the email link.
func (s *Service) newOneTimeToken(ctx context.Context, tx Tx, kind TokenKind, userID uuid.UUID, now time.Time) (string, error) {
	if err := tx.InvalidateOneTimeTokens(ctx, kind, userID, now); err != nil {
		return "", err
	}
	ttl := s.cfg.VerifyTTL
	if kind == TokenReset {
		ttl = s.cfg.ResetTTL
	}
	tok := randomToken()
	err := tx.InsertOneTimeToken(ctx, kind, domain.OneTimeToken{
		ID: newID(), UserID: userID, TokenHash: HashToken(tok), ExpiresAt: now.Add(ttl), CreatedAt: now,
	})
	return tok, err
}
