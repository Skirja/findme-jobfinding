//go:build integration

package natsx

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

func TestJetStream_PublishDedupAndIdempotentConsume(t *testing.T) {
	nc, js, err := Connect(Options{URL: testkit.StartNATS(t), Name: "findme-test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	// Provisioning is idempotent.
	for range 2 {
		if err := EnsureStream(ctx, js, StreamConfig("FINDME_AUTH", "findme.user.>", "findme.auth.>")); err != nil {
			t.Fatal(err)
		}
	}
	if err := EnsureStream(ctx, js, DLQStreamConfig()); err != nil {
		t.Fatal(err)
	}

	w := outbox.NewWriter("auth", nil)
	ce, err := w.Build(outbox.Event{Subject: "findme.user.registered.v1", AggregateType: "user",
		AggregateID: uuid.Must(uuid.NewV7()), Data: map[string]any{"user_id": "x"}})
	if err != nil {
		t.Fatal(err)
	}
	payload := mustJSON(t, ce)
	pub := Publisher{JS: js}
	// The same Nats-Msg-Id twice: the server stores it once.
	for range 2 {
		if err := pub.Publish(ctx, ce.Type, payload, ce.ID); err != nil {
			t.Fatal(err)
		}
	}
	info, err := js.Stream(ctx, "FINDME_AUTH")
	if err != nil {
		t.Fatal(err)
	}
	if si, _ := info.Info(ctx); si.State.Msgs != 1 {
		t.Fatalf("stream holds %d messages, want 1 (Nats-Msg-Id dedup)", si.State.Msgs)
	}

	var handled atomic.Int32
	p := &memProcessed{seen: map[string]bool{}}
	c, err := NewConsumer(js, ConsumerConfig{Stream: "FINDME_AUTH", Durable: "notification-contacts", Subjects: []string{"findme.user.registered.v1"}},
		rollbackTx{p: p}, p, func(_ context.Context, _ pgx.Tx, ev Event) error {
			if ev.ID.String() != ce.ID {
				t.Errorf("event id %s, want %s", ev.ID, ce.ID)
			}
			handled.Add(1)
			return nil
		}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for handled.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if handled.Load() != 1 {
		t.Fatalf("handled %d times, want 1", handled.Load())
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
