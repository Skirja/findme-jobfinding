package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// Store implements auth.Store over the auth schema; events go to the
// transactional outbox in the same transaction.
type Store struct {
	tx     pgtx.Runner
	outbox *outbox.Writer
}

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{tx: pgtx.Pool{DB: pool}, outbox: outbox.NewWriter("auth", NewEventStore(pool))}
}

// InTx implements auth.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx auth.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, &txRepo{tx: tx, q: sqlc.New(tx), outbox: s.outbox})
	})
}

type txRepo struct {
	tx     pgx.Tx
	q      *sqlc.Queries
	outbox *outbox.Writer
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func toUser(r sqlc.User) domain.User {
	return domain.User{
		ID: r.ID, Email: r.Email, PasswordHash: r.PasswordHash, Role: domain.Role(r.Role), Status: domain.Status(r.Status),
		EmailVerified: r.EmailVerified, EmailVerifiedAt: r.EmailVerifiedAt, AgeConfirmedAt: r.AgeConfirmedAt,
		TermsVersion: r.TermsVersion, TermsAcceptedAt: r.TermsAcceptedAt, ConsentIP: r.ConsentIp,
		LastLoginAt: r.LastLoginAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, DeletedAt: r.DeletedAt,
		SuspendedUntil: r.SuspendedUntil, StatusReason: r.StatusReason,
	}
}

// uniqueViolation is the Postgres SQLSTATE of a unique-index conflict.
const uniqueViolation = "23505"

func (r *txRepo) CreateUser(ctx context.Context, u domain.User) error {
	err := r.q.CreateUser(ctx, sqlc.CreateUserParams{
		ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash, Role: string(u.Role), Status: string(u.Status),
		EmailVerified: u.EmailVerified, EmailVerifiedAt: u.EmailVerifiedAt, AgeConfirmedAt: u.AgeConfirmedAt,
		TermsVersion: u.TermsVersion, TermsAcceptedAt: u.TermsAcceptedAt, ConsentIp: u.ConsentIP, CreatedAt: u.CreatedAt,
	})
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == uniqueViolation {
		return domain.ErrEmailTaken
	}
	return err
}

func (r *txRepo) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	u, err := r.q.UserByEmail(ctx, email)
	return toUser(u), notFound(err)
}

func (r *txRepo) UserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, err := r.q.UserByID(ctx, id)
	return toUser(u), notFound(err)
}

func one(n int64, err error) error {
	if err == nil && n == 0 {
		return domain.ErrNotFound
	}
	return err
}

func (r *txRepo) SetPassword(ctx context.Context, id uuid.UUID, hash string, at time.Time) error {
	return one(r.q.SetPassword(ctx, sqlc.SetPasswordParams{ID: id, PasswordHash: &hash, UpdatedAt: at}))
}

func (r *txRepo) MarkEmailVerified(ctx context.Context, id uuid.UUID, at time.Time) error {
	// 0 rows means already verified, which is fine.
	_, err := r.q.MarkEmailVerified(ctx, sqlc.MarkEmailVerifiedParams{ID: id, EmailVerifiedAt: &at})
	return err
}

func (r *txRepo) SetLastLogin(ctx context.Context, id uuid.UUID, at time.Time) error {
	return one(r.q.SetLastLogin(ctx, sqlc.SetLastLoginParams{ID: id, LastLoginAt: &at}))
}

func (r *txRepo) ReactivateUser(ctx context.Context, id uuid.UUID, now time.Time) error {
	// 0 rows means the suspension had not ended or was lifted already.
	_, err := r.q.ReactivateUser(ctx, sqlc.ReactivateUserParams{ID: id, Now: now})
	return err
}

func (r *txRepo) InsertSessionToken(ctx context.Context, st domain.SessionToken) error {
	return r.q.InsertSessionToken(ctx, sqlc.InsertSessionTokenParams{
		ID: st.ID, UserID: st.UserID, RefreshTokenHash: st.TokenHash, TokenFamilyID: st.FamilyID,
		IpAddress: st.IPAddress, UserAgent: st.UserAgent, ExpiresAt: st.ExpiresAt, CreatedAt: st.CreatedAt,
	})
}

func (r *txRepo) SessionTokenByHash(ctx context.Context, hash string) (domain.SessionToken, error) {
	s, err := r.q.SessionTokenByHashForUpdate(ctx, hash)
	if err != nil {
		return domain.SessionToken{}, notFound(err)
	}
	return domain.SessionToken{
		ID: s.ID, UserID: s.UserID, TokenHash: s.RefreshTokenHash, FamilyID: s.TokenFamilyID, RotatedAt: s.RotatedAt,
		IPAddress: s.IpAddress, UserAgent: s.UserAgent, ExpiresAt: s.ExpiresAt, CreatedAt: s.CreatedAt, RevokedAt: s.RevokedAt,
	}, nil
}

func (r *txRepo) MarkTokenRotated(ctx context.Context, id uuid.UUID, at time.Time) error {
	return one(r.q.MarkTokenRotated(ctx, sqlc.MarkTokenRotatedParams{ID: id, RotatedAt: &at}))
}

func (r *txRepo) RevokeFamily(ctx context.Context, family uuid.UUID, at time.Time) error {
	return r.q.RevokeFamily(ctx, sqlc.RevokeFamilyParams{TokenFamilyID: family, RevokedAt: &at})
}

func (r *txRepo) ListSessions(ctx context.Context, userID uuid.UUID, now time.Time) ([]domain.SessionView, error) {
	rows, err := r.q.ListActiveSessions(ctx, sqlc.ListActiveSessionsParams{UserID: userID, ExpiresAt: now})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SessionView, len(rows))
	for i, s := range rows {
		out[i] = domain.SessionView{
			ID: s.ID, IPAddress: s.IpAddress, UserAgent: s.UserAgent,
			CreatedAt: s.SignedInAt, LastUsedAt: s.LastUsedAt, ExpiresAt: s.ExpiresAt,
		}
	}
	return out, nil
}

func (r *txRepo) RevokeUserSessions(ctx context.Context, userID, except uuid.UUID, now time.Time) ([]uuid.UUID, error) {
	return r.q.RevokeUserFamilies(ctx, sqlc.RevokeUserFamiliesParams{RevokedAt: &now, UserID: userID, ExceptFamily: except})
}

func (r *txRepo) RevokeSession(ctx context.Context, userID, family uuid.UUID, now time.Time) (bool, error) {
	n, err := r.q.RevokeUserFamily(ctx, sqlc.RevokeUserFamilyParams{RevokedAt: &now, UserID: userID, Family: family})
	return n > 0, err
}

func (r *txRepo) InsertOneTimeToken(ctx context.Context, kind auth.TokenKind, t domain.OneTimeToken) error {
	if kind == auth.TokenReset {
		return r.q.InsertResetToken(ctx, sqlc.InsertResetTokenParams{ID: t.ID, UserID: t.UserID, TokenHash: t.TokenHash, ExpiresAt: t.ExpiresAt, CreatedAt: t.CreatedAt})
	}
	return r.q.InsertVerificationToken(ctx, sqlc.InsertVerificationTokenParams{ID: t.ID, UserID: t.UserID, TokenHash: t.TokenHash, ExpiresAt: t.ExpiresAt, CreatedAt: t.CreatedAt})
}

func (r *txRepo) ConsumeOneTimeToken(ctx context.Context, kind auth.TokenKind, hash string, now time.Time) (uuid.UUID, error) {
	var (
		id  uuid.UUID
		err error
	)
	if kind == auth.TokenReset {
		id, err = r.q.ConsumeResetToken(ctx, sqlc.ConsumeResetTokenParams{Now: &now, TokenHash: hash})
	} else {
		id, err = r.q.ConsumeVerificationToken(ctx, sqlc.ConsumeVerificationTokenParams{Now: &now, TokenHash: hash})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, domain.ErrTokenInvalid
	}
	return id, err
}

func (r *txRepo) InvalidateOneTimeTokens(ctx context.Context, kind auth.TokenKind, userID uuid.UUID, at time.Time) error {
	if kind == auth.TokenReset {
		return r.q.InvalidateResetTokens(ctx, sqlc.InvalidateResetTokensParams{UserID: userID, ConsumedAt: &at})
	}
	return r.q.InvalidateVerificationTokens(ctx, sqlc.InvalidateVerificationTokensParams{UserID: userID, ConsumedAt: &at})
}

func (r *txRepo) OAuthUser(ctx context.Context, provider, subject string) (uuid.UUID, error) {
	id, err := r.q.OAuthUser(ctx, sqlc.OAuthUserParams{Provider: provider, ProviderUserID: subject})
	return id, notFound(err)
}

func (r *txRepo) LinkOAuth(ctx context.Context, a domain.OAuthAccount) error {
	return r.q.LinkOAuth(ctx, sqlc.LinkOAuthParams{
		ID: a.ID, UserID: a.UserID, Provider: a.Provider, ProviderUserID: a.ProviderUserID, ProviderEmail: a.ProviderEmail, CreatedAt: a.CreatedAt,
	})
}

func (r *txRepo) AddEvent(ctx context.Context, e outbox.Event) error {
	_, err := r.outbox.Add(ctx, r.tx, e)
	return err
}
