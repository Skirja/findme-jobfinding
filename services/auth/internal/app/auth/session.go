package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// RefreshInput is a refresh-cookie presentation (FR-107).
type RefreshInput struct {
	Token     string
	IP        string
	UserAgent string
}

// Refresh consumes a refresh token and issues its successor in the same
// session, in one transaction with the token row locked (TDD §5.1). A
// token that was already rotated is a replay: the whole session is revoked
// and domain.ErrSessionInvalid returned.
func (s *Service) Refresh(ctx context.Context, in RefreshInput) (Session, error) {
	if in.Token == "" {
		return Session{}, domain.ErrSessionInvalid
	}
	now := s.now()
	var (
		sess   Session
		reused *domain.SessionToken
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		st, err := tx.SessionTokenByHash(ctx, HashToken(in.Token))
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrSessionInvalid
		}
		if err != nil {
			return err
		}
		if st.RevokedAt != nil || !st.ExpiresAt.After(now) {
			return domain.ErrSessionInvalid
		}
		if st.RotatedAt != nil && now.Sub(*st.RotatedAt) < s.cfg.RefreshReuseGrace {
			// Another tab of the same browser refreshed a moment ago; its
			// response carries the successor cookie, so this request only
			// has to retry (API.md §4.3).
			return domain.ErrRefreshInProgress
		}
		if st.RotatedAt != nil {
			// Commit the family revocation, then report the failure.
			reused = &st
			if err := tx.RevokeFamily(ctx, st.FamilyID, now); err != nil {
				return err
			}
			return sessionRevoked(ctx, tx, st.UserID, []uuid.UUID{st.FamilyID}, reasonRefreshReuse, now)
		}
		u, err := tx.UserByID(ctx, st.UserID)
		if err != nil {
			return err
		}
		if u, err = endLapsedSuspension(ctx, tx, u, now); err != nil {
			return err
		}
		if !u.Available() {
			return domain.ErrAccountUnavailable
		}
		if err := tx.MarkTokenRotated(ctx, st.ID, now); err != nil {
			return err
		}
		sess, err = s.issue(ctx, tx, u, st.FamilyID, in.IP, in.UserAgent, now)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	if reused != nil {
		s.d.Logger.WarnContext(ctx, "refresh token reuse; session revoked", "user_id", reused.UserID.String(), "sid", reused.FamilyID.String())
		s.markRevoked(ctx, []uuid.UUID{reused.FamilyID})
		return Session{}, domain.ErrSessionInvalid
	}
	return sess, nil
}

// Logout revokes the caller's session (FR-108). Logging out of a session
// that is already gone is a no-op.
func (s *Service) Logout(ctx context.Context, a Actor) error {
	return s.revokeOne(ctx, a, a.SessionID, false)
}

// RevokeSession revokes one session of the caller, for example a lost
// device (FR-119). domain.ErrNotFound when it is not the caller's or no
// longer active.
func (s *Service) RevokeSession(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.revokeOne(ctx, a, id, true)
}

func (s *Service) revokeOne(ctx context.Context, a Actor, family uuid.UUID, mustExist bool) error {
	now := s.now()
	var revoked bool
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		revoked, err = tx.RevokeSession(ctx, a.UserID, family, now)
		if err != nil || !revoked {
			return err
		}
		return sessionRevoked(ctx, tx, a.UserID, []uuid.UUID{family}, reasonLogout, now)
	})
	if err != nil {
		return err
	}
	if !revoked && mustExist {
		return domain.ErrNotFound
	}
	// A logout of a session that is already gone (for example its refresh
	// token expired) still blocks the access token that made the call.
	s.markRevoked(ctx, []uuid.UUID{family})
	return nil
}

// ListSessions lists the caller's active sessions, newest sign-in first,
// with the current one flagged (FR-119).
func (s *Service) ListSessions(ctx context.Context, a Actor) ([]domain.SessionView, error) {
	var list []domain.SessionView
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		list, err = tx.ListSessions(ctx, a.UserID, s.now())
		return err
	})
	for i := range list {
		list[i].Current = list[i].ID == a.SessionID
	}
	return list, err
}

// RevokeOtherSessions signs out every session of the caller except the
// current one (FR-120) and returns how many were revoked.
func (s *Service) RevokeOtherSessions(ctx context.Context, a Actor) (int, error) {
	families, err := s.revokeAll(ctx, a.UserID, a.SessionID, reasonRevokeAll)
	return len(families), err
}

// revokeAll revokes every active session of userID except keep, queues the
// events in the same transaction and sets the markers after the commit.
func (s *Service) revokeAll(ctx context.Context, userID, keep uuid.UUID, reason string) ([]uuid.UUID, error) {
	var families []uuid.UUID
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		return s.revokeAllTx(ctx, tx, userID, keep, reason, &families)
	})
	if err != nil {
		return nil, err
	}
	s.markRevoked(ctx, families)
	return families, nil
}

// RevokeAllInTx revokes every active session of userID inside tx and
// queues one findme.auth.session_revoked.v1 per session with reason, for a
// use case that changes the account in the same transaction (admin
// suspend, ban and delete, ADR-0029 §2). The caller sets the markers with
// MarkRevoked after the commit.
func (s *Service) RevokeAllInTx(ctx context.Context, tx Tx, userID uuid.UUID, reason string) ([]uuid.UUID, error) {
	var families []uuid.UUID
	err := s.revokeAllTx(ctx, tx, userID, uuid.Nil, reason, &families)
	return families, err
}

// MarkRevoked sets the revoked-sid markers of families after the
// revocation committed.
func (s *Service) MarkRevoked(ctx context.Context, families []uuid.UUID) {
	s.markRevoked(ctx, families)
}

func (s *Service) revokeAllTx(ctx context.Context, tx Tx, userID, keep uuid.UUID, reason string, out *[]uuid.UUID) error {
	now := s.now()
	families, err := tx.RevokeUserSessions(ctx, userID, keep, now)
	if err != nil {
		return err
	}
	*out = dedupe(families)
	return sessionRevoked(ctx, tx, userID, *out, reason, now)
}
