package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// VerifyEmail consumes a verification token and marks the email verified
// (FR-103).
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	now := s.now()
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		userID, err := tx.ConsumeOneTimeToken(ctx, TokenVerification, HashToken(token), now)
		if err != nil {
			return err
		}
		return tx.MarkEmailVerified(ctx, userID, now)
	})
}

// ResendVerification sends a new verification link and invalidates the
// earlier ones; it does nothing for a verified account.
func (s *Service) ResendVerification(ctx context.Context, a Actor, locale string) error {
	now := s.now()
	var (
		u   domain.User
		tok string
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if u, err = tx.UserByID(ctx, a.UserID); err != nil {
			return err
		}
		if !u.Available() {
			return domain.ErrAccountUnavailable
		}
		if u.EmailVerified {
			return nil
		}
		tok, err = s.newOneTimeToken(ctx, tx, TokenVerification, u.ID, now)
		return err
	})
	if err != nil || tok == "" {
		return err
	}
	s.sendVerification(ctx, u, tok, locale)
	return nil
}

// ForgotPassword mails a reset link when an available account has the
// email (FR-111). It returns nil in every other case, so the answer never
// reveals whether the email exists.
func (s *Service) ForgotPassword(ctx context.Context, email, locale string) error {
	now := s.now()
	var (
		u   domain.User
		tok string
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		u, err = tx.UserByEmail(ctx, domain.NormalizeEmail(email))
		if errors.Is(err, domain.ErrNotFound) {
			return nil
		}
		if err != nil || !u.Available() {
			return err
		}
		tok, err = s.newOneTimeToken(ctx, tx, TokenReset, u.ID, now)
		return err
	})
	if err != nil || tok == "" {
		return err
	}
	mail := Email{
		Template: TemplateResetPassword, To: u.Email, UserID: u.ID, Locale: locale,
		Link: s.cfg.WebOrigin + "/reset-password?token=" + tok, IdempotencyKey: "reset:" + HashToken(tok),
	}
	// Sent after the response so its latency does not reveal the account.
	bg := context.WithoutCancel(ctx)
	s.d.Background(func() {
		sendCtx, cancel := context.WithTimeout(bg, 30*time.Second)
		defer cancel()
		s.send(sendCtx, mail)
	})
	return nil
}

// ResetPassword sets a new password with a reset token (FR-112): the token
// is consumed, the user's other reset tokens are invalidated and every
// session is revoked. A weak password leaves the token unused.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if err := domain.ValidatePassword(password); err != nil {
		return err
	}
	hash, err := s.d.Hasher.Hash(password)
	if err != nil {
		return err
	}
	now := s.now()
	var families []uuid.UUID
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		userID, err := tx.ConsumeOneTimeToken(ctx, TokenReset, HashToken(token), now)
		if err != nil {
			return err
		}
		if err := tx.InvalidateOneTimeTokens(ctx, TokenReset, userID, now); err != nil {
			return err
		}
		if err := tx.SetPassword(ctx, userID, hash, now); err != nil {
			return err
		}
		return s.revokeAllTx(ctx, tx, userID, uuid.Nil, reasonPasswordChanged, &families)
	})
	if err != nil {
		return err
	}
	s.markRevoked(ctx, families)
	return nil
}

// ChangePassword replaces the password after checking the current one
// (FR-113) and signs out every other session of the caller.
func (s *Service) ChangePassword(ctx context.Context, a Actor, current, next string) error {
	if err := domain.ValidatePassword(next); err != nil {
		return err
	}
	hash, err := s.d.Hasher.Hash(next)
	if err != nil {
		return err
	}
	now := s.now()
	var families []uuid.UUID
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		u, err := tx.UserByID(ctx, a.UserID)
		if err != nil {
			return err
		}
		if !u.Available() {
			return domain.ErrAccountUnavailable
		}
		if u.PasswordHash == nil || !s.d.Hasher.Verify(*u.PasswordHash, current) {
			return domain.ErrCurrentPasswordIncorrect
		}
		if err := tx.SetPassword(ctx, u.ID, hash, now); err != nil {
			return err
		}
		// A pending reset link must not undo the change.
		if err := tx.InvalidateOneTimeTokens(ctx, TokenReset, u.ID, now); err != nil {
			return err
		}
		return s.revokeAllTx(ctx, tx, u.ID, a.SessionID, reasonPasswordChanged, &families)
	})
	if err != nil {
		return err
	}
	s.markRevoked(ctx, families)
	return nil
}
