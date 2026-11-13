package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// InAdminTx implements admin.Store over the same transaction runner as
// InTx.
func (s *Store) InAdminTx(ctx context.Context, fn func(ctx context.Context, tx admin.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, &txRepo{tx: tx, q: sqlc.New(tx), outbox: s.outbox})
	})
}

func (r *txRepo) LockUser(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, err := r.q.UserByIDForUpdate(ctx, id)
	return toUser(u), notFound(err)
}

func (r *txRepo) SetUserStatus(ctx context.Context, c admin.StatusChange) error {
	return one(r.q.SetUserStatus(ctx, sqlc.SetUserStatusParams{
		ID: c.UserID, Status: string(c.Status), SuspendedUntil: c.SuspendedUntil, StatusReason: c.Reason, UpdatedAt: c.At,
	}))
}

func (r *txRepo) SoftDeleteUser(ctx context.Context, id uuid.UUID, at time.Time) error {
	return one(r.q.SoftDeleteUser(ctx, sqlc.SoftDeleteUserParams{ID: id, At: &at}))
}

func (r *txRepo) ListUsers(ctx context.Context, q admin.ListQuery) ([]domain.User, int64, error) {
	var role, status *string
	if q.Role != nil {
		v := string(*q.Role)
		role = &v
	}
	if q.Status != nil {
		v := string(*q.Status)
		status = &v
	}
	total, err := r.q.CountUsers(ctx, sqlc.CountUsersParams{
		Role: role, Deleted: q.Deleted, Status: status, Now: q.Now, EmailPattern: q.EmailPattern,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.q.ListUsers(ctx, sqlc.ListUsersParams{
		Role: role, Deleted: q.Deleted, Status: status, Now: q.Now, EmailPattern: q.EmailPattern,
		Sort: string(q.Sort), PageOffset: q.Offset, PageLimit: q.Limit,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.User, len(rows))
	for i, u := range rows {
		out[i] = toUser(u)
	}
	return out, total, nil
}

func (r *txRepo) UserCounts(ctx context.Context, dayStart, dayEnd, now time.Time) (admin.UserCounts, error) {
	c := admin.UserCounts{Live: map[domain.Role]int64{}, New: map[domain.Role]int64{}}
	live, err := r.q.LiveUsersByRole(ctx)
	if err != nil {
		return c, err
	}
	for _, row := range live {
		c.Live[domain.Role(row.Role)] = row.Total
	}
	created, err := r.q.NewUsersByRole(ctx, sqlc.NewUsersByRoleParams{DayStart: dayStart, DayEnd: dayEnd})
	if err != nil {
		return c, err
	}
	for _, row := range created {
		c.New[domain.Role(row.Role)] = row.Total
	}
	m, err := r.q.ModeratedUserCounts(ctx, now)
	if err != nil {
		return c, err
	}
	c.Suspended, c.Banned = m.Suspended, m.Banned
	return c, nil
}
