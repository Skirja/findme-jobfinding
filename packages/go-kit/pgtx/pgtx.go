// Package pgtx runs a function inside one Postgres transaction. The outbox
// writer, the outbox dispatcher and the idempotent event consumer share it,
// so a domain change, its outbox row and its processed_events marker commit
// together (TDD §4.3).
package pgtx

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Runner runs fn in a transaction: commit when fn returns nil, roll back
// otherwise.
type Runner interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error
}

// Beginner is satisfied by *pgxpool.Pool and *pgx.Conn.
type Beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Pool adapts a Beginner to Runner.
type Pool struct{ DB Beginner }

// InTx implements Runner.
func (p Pool) InTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) (err error) {
	tx, err := p.DB.Begin(ctx)
	if err != nil {
		return fmt.Errorf("pgtx: begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
				err = errors.Join(err, fmt.Errorf("pgtx: rollback: %w", rbErr))
			}
		}
	}()
	if err = fn(ctx, tx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("pgtx: commit: %w", err)
	}
	return nil
}
