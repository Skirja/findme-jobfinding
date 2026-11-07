package pgtx

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeTx struct {
	pgx.Tx
	committed, rolledBack bool
}

func (f *fakeTx) Commit(context.Context) error   { f.committed = true; return nil }
func (f *fakeTx) Rollback(context.Context) error { f.rolledBack = true; return nil }

type fakeDB struct{ tx *fakeTx }

func (d *fakeDB) Begin(context.Context) (pgx.Tx, error) { d.tx = &fakeTx{}; return d.tx, nil }

func TestInTx(t *testing.T) {
	db := &fakeDB{}
	if err := (Pool{DB: db}).InTx(t.Context(), func(context.Context, pgx.Tx) error { return nil }); err != nil || !db.tx.committed {
		t.Fatalf("success must commit: %v", err)
	}
	boom := errors.New("boom")
	if err := (Pool{DB: db}).InTx(t.Context(), func(context.Context, pgx.Tx) error { return boom }); !errors.Is(err, boom) || !db.tx.rolledBack || db.tx.committed {
		t.Fatalf("error must roll back: %v", err)
	}
}

func TestInTx_PanicRollsBackAndRepanics(t *testing.T) {
	db := &fakeDB{}
	defer func() {
		if recover() == nil {
			t.Fatal("panic must propagate")
		}
		if !db.tx.rolledBack || db.tx.committed {
			t.Fatal("a panicking fn must roll the transaction back")
		}
	}()
	_ = (Pool{DB: db}).InTx(t.Context(), func(context.Context, pgx.Tx) error { panic("x") })
}
