package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
)

type memStore struct {
	rows      map[uuid.UUID]*memRow
	order     []uuid.UUID
	deletedTo time.Time
}

type memRow struct {
	Record
	published bool
	lastErr   string
	next      time.Time
}

func newMem() *memStore { return &memStore{rows: map[uuid.UUID]*memRow{}} }

func (m *memStore) Insert(_ context.Context, _ pgx.Tx, r Record) error {
	m.rows[r.ID] = &memRow{Record: r}
	m.order = append(m.order, r.ID)
	return nil
}

func (m *memStore) ClaimBatch(_ context.Context, _ pgx.Tx, limit int32) ([]Record, error) {
	var out []Record
	for _, id := range m.order {
		r := m.rows[id]
		if !r.published && !r.next.After(time.Now()) && len(out) < int(limit) {
			out = append(out, r.Record)
		}
	}
	return out, nil
}

func (m *memStore) MarkPublished(_ context.Context, _ pgx.Tx, id uuid.UUID) error {
	m.rows[id].published = true
	return nil
}

func (m *memStore) MarkFailed(_ context.Context, _ pgx.Tx, id uuid.UUID, e string, next time.Time) error {
	r := m.rows[id]
	r.AttemptCount++
	r.lastErr, r.next = e, next
	return nil
}

func (m *memStore) DeletePublishedBefore(_ context.Context, before time.Time) (int64, error) {
	m.deletedTo = before
	return 0, nil
}

type noTx struct{}

func (noTx) InTx(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
	return fn(ctx, nil)
}

type fakePub struct {
	fail  map[string]bool
	sent  []string
	msgID []string
}

func (p *fakePub) Publish(_ context.Context, subject string, _ []byte, msgID string) error {
	if p.fail[subject] {
		return errors.New("nats: no responders")
	}
	p.sent = append(p.sent, subject)
	p.msgID = append(p.msgID, msgID)
	return nil
}

func TestWriter_BuildsValidCloudEvent(t *testing.T) {
	store := newMem()
	w := NewWriter("job", store)
	agg := uuid.Must(uuid.NewV7())
	id, err := w.Add(t.Context(), nil, Event{
		Subject: "findme.job.posted.v1", AggregateType: "job", AggregateID: agg,
		Data: map[string]any{"job_id": agg.String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := store.rows[id]
	if r == nil || r.Subject != "findme.job.posted.v1" || r.AggregateID != agg {
		t.Fatalf("row = %+v", r)
	}
	if id.Version() != 7 {
		t.Fatalf("event id must be UUIDv7, got v%d", id.Version())
	}
	var ce CloudEvent
	if err := json.Unmarshal(r.Payload, &ce); err != nil {
		t.Fatal(err)
	}
	if ce.ID != id.String() || ce.Source != "findme/job" || ce.Type != "findme.job.posted.v1" || ce.SpecVersion != "1.0" {
		t.Fatalf("envelope = %+v", ce)
	}
	dir, err := eventschema.FindContractsDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := eventschema.New(dir).ValidateEnvelope(r.Payload); err != nil {
		t.Fatalf("envelope does not match the contract: %v", err)
	}
}

func TestWriter_RejectsBadInput(t *testing.T) {
	w := NewWriter("job", newMem())
	agg := uuid.Must(uuid.NewV7())
	for name, e := range map[string]Event{
		"bad subject":    {Subject: "job.posted", AggregateType: "job", AggregateID: agg, Data: map[string]any{}},
		"no aggregate":   {Subject: "findme.job.posted.v1", Data: map[string]any{}},
		"non-object":     {Subject: "findme.job.posted.v1", AggregateType: "job", AggregateID: agg, Data: []int{1}},
		"unmarshallable": {Subject: "findme.job.posted.v1", AggregateType: "job", AggregateID: agg, Data: map[string]any{"c": make(chan int)}},
	} {
		if _, err := w.Add(t.Context(), nil, e); err == nil {
			t.Fatalf("%s: expected error", name)
		}
	}
}

func TestDispatcher_PublishesAndBacksOff(t *testing.T) {
	store := newMem()
	w := NewWriter("job", store)
	agg := uuid.Must(uuid.NewV7())
	okID, _ := w.Add(t.Context(), nil, Event{Subject: "findme.job.posted.v1", AggregateType: "job", AggregateID: agg, Data: map[string]any{}})
	badID, _ := w.Add(t.Context(), nil, Event{Subject: "findme.application.submitted.v1", AggregateType: "application", AggregateID: agg, Data: map[string]any{}})

	pub := &fakePub{fail: map[string]bool{"findme.application.submitted.v1": true}}
	d := NewDispatcher(noTx{}, store, pub, slog.New(slog.NewJSONHandler(io.Discard, nil)), DispatcherConfig{})
	n, err := d.DispatchOnce(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if !store.rows[okID].published || len(pub.msgID) != 1 || pub.msgID[0] != okID.String() {
		t.Fatalf("published row must use event id as Nats-Msg-Id: %v", pub.msgID)
	}
	bad := store.rows[badID]
	if bad.published || bad.AttemptCount != 1 || bad.lastErr == "" || !bad.next.After(time.Now()) {
		t.Fatalf("failed row = %+v", bad)
	}
	// The failed row is not due yet, so the next pass claims nothing.
	if n, _ := d.DispatchOnce(t.Context()); n != 0 {
		t.Fatalf("backed-off row was re-claimed (n=%d)", n)
	}
}

func TestBackoff(t *testing.T) {
	maxDelay := 5 * time.Minute
	cases := map[int32]time.Duration{0: time.Second, 1: time.Second, 2: 2 * time.Second, 4: 8 * time.Second, 9: 256 * time.Second, 10: maxDelay, 64: maxDelay}
	for attempt, want := range cases {
		if got := Backoff(attempt, maxDelay); got != want {
			t.Fatalf("Backoff(%d) = %v, want %v", attempt, got, want)
		}
	}
}

func TestDispatcher_StopsBatchAtFirstFailure(t *testing.T) {
	store := newMem()
	w := NewWriter("job", store)
	agg := uuid.Must(uuid.NewV7())
	badID, _ := w.Add(t.Context(), nil, Event{Subject: "findme.application.submitted.v1", AggregateType: "application", AggregateID: agg, Data: map[string]any{}})
	laterID, _ := w.Add(t.Context(), nil, Event{Subject: "findme.job.posted.v1", AggregateType: "job", AggregateID: agg, Data: map[string]any{}})
	pub := &fakePub{fail: map[string]bool{"findme.application.submitted.v1": true}}
	d := NewDispatcher(noTx{}, store, pub, slog.New(slog.NewJSONHandler(io.Discard, nil)), DispatcherConfig{})
	if n, err := d.DispatchOnce(t.Context()); err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if len(pub.sent) != 0 {
		t.Fatalf("rows after a failed publish must not be attempted: %v", pub.sent)
	}
	if later := store.rows[laterID]; later.published || later.AttemptCount != 0 {
		t.Fatalf("untouched row must stay due without a recorded attempt: %+v", later)
	}
	if store.rows[badID].AttemptCount != 1 {
		t.Fatal("the failed row must record its attempt")
	}
	// Next poll: the failed row is backing off, the later row goes out.
	if n, _ := d.DispatchOnce(t.Context()); n != 1 || !store.rows[laterID].published {
		t.Fatalf("later row must be published on the next poll (n=%d)", n)
	}
}

func TestTruncateKeepsUTF8Valid(t *testing.T) {
	s := "ééé" // 2 bytes each
	if got := truncate(s, 3); got != "é" {
		t.Fatalf("truncate = %q", got)
	}
}
