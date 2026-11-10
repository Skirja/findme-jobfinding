package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Store implements organization.Store over the job schema.
type Store struct {
	tx     pgtx.Runner
	outbox *outbox.Writer
}

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{tx: pgtx.Pool{DB: pool}, outbox: outbox.NewWriter("job", NewEventStore(pool))}
}

// InTx implements organization.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx organization.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, s.repo(tx))
	})
}

func (s *Store) repo(tx pgx.Tx) *txRepo {
	return &txRepo{q: sqlc.New(tx), tx: tx, outbox: s.outbox}
}

// txRepo implements the Tx ports of the organization and job use cases
// over one transaction.
type txRepo struct {
	q      *sqlc.Queries
	tx     pgx.Tx
	outbox *outbox.Writer
}

var _ organization.Tx = (*txRepo)(nil)

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// uniqueViolation is the Postgres SQLSTATE of a unique-index conflict.
const uniqueViolation = "23505"

// uniqueIndex is the index of a unique-violation error, or "".
func uniqueIndex(err error) string {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == uniqueViolation {
		return pe.ConstraintName
	}
	return ""
}

func toJSON(v any) ([]byte, error) { return json.Marshal(v) }

func fromJSON[T any](b []byte) (T, error) {
	var v T
	if len(b) == 0 {
		return v, nil
	}
	err := json.Unmarshal(b, &v)
	return v, err
}
