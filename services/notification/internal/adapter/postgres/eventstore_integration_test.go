//go:build integration

package postgres_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/config"
	"github.com/Skirja/findme-jobfinding/services/notification/migrations"
)

type capture struct{ ids []string }

func (c *capture) Publish(_ context.Context, _ string, _ []byte, msgID string) error {
	c.ids = append(c.ids, msgID)
	return nil
}

// TestMigrationsAndEventStore runs the service migrations up, down and up
// again as role findme_notification, then drives the outbox and processed_events
// adapters against the real tables.
func TestMigrationsAndEventStore(t *testing.T) {
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL(config.Name)
	for _, step := range []string{"up", "down", "up"} {
		if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, step, io.Discard); err != nil {
			t.Fatalf("migrate %s: %v", step, err)
		}
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	store := postgres.NewEventStore(pool)
	tx := pgtx.Pool{DB: pool}

	w := outbox.NewWriter(config.Name, store)
	var id uuid.UUID
	if err := tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		id, err = w.Add(ctx, tx, outbox.Event{Subject: "findme.test.created.v1", AggregateType: "test", AggregateID: uuid.Must(uuid.NewV7()), Data: map[string]any{"ok": true}})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	pub := &capture{}
	d := outbox.NewDispatcher(tx, store, pub, slog.New(slog.NewJSONHandler(io.Discard, nil)), outbox.DispatcherConfig{})
	if n, err := d.DispatchOnce(ctx); err != nil || n != 1 {
		t.Fatalf("dispatch: n=%d err=%v", n, err)
	}
	if len(pub.ids) != 1 || pub.ids[0] != id.String() {
		t.Fatalf("published %v, want [%s]", pub.ids, id)
	}
	if n, _ := d.DispatchOnce(ctx); n != 0 {
		t.Fatal("a published row must not be claimed again")
	}
	if n, err := store.DeletePublishedBefore(ctx, time.Now().Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("retention delete: n=%d err=%v", n, err)
	}

	eventID := uuid.Must(uuid.NewV7())
	for i, want := range []bool{true, false} {
		var fresh bool
		if err := tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
			fresh, err = store.TryMark(ctx, tx, "notification-test", eventID, "findme.test.created.v1")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if fresh != want {
			t.Fatalf("TryMark #%d = %v, want %v", i+1, fresh, want)
		}
	}
	if n, err := store.DeleteProcessedBefore(ctx, time.Now().Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("processed retention: n=%d err=%v", n, err)
	}
}
