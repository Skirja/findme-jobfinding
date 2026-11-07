package natsx

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type fakeMsg struct {
	jetstream.Msg
	data      []byte
	subject   string
	delivered uint64
	acked     bool
	termed    bool
	nakDelay  time.Duration
}

func (m *fakeMsg) Metadata() (*jetstream.MsgMetadata, error) {
	return &jetstream.MsgMetadata{NumDelivered: m.delivered}, nil
}
func (m *fakeMsg) Data() []byte                       { return m.data }
func (m *fakeMsg) Subject() string                    { return m.subject }
func (m *fakeMsg) Ack() error                         { m.acked = true; return nil }
func (m *fakeMsg) Term() error                        { m.termed = true; return nil }
func (m *fakeMsg) NakWithDelay(d time.Duration) error { m.nakDelay = d; return nil }

type fakeJS struct {
	jetstream.JetStream
	published []*nats.Msg
	fail      bool
}

func (j *fakeJS) PublishMsg(_ context.Context, m *nats.Msg, _ ...jetstream.PublishOpt) (*jetstream.PubAck, error) {
	if j.fail {
		return nil, errors.New("nats: timeout")
	}
	j.published = append(j.published, m)
	return &jetstream.PubAck{}, nil
}

type memProcessed struct{ seen map[string]bool }

func (p *memProcessed) TryMark(_ context.Context, _ pgx.Tx, consumer string, id uuid.UUID, _ string) (bool, error) {
	k := consumer + "/" + id.String()
	if p.seen[k] {
		return false, nil
	}
	p.seen[k] = true
	return true, nil
}

// rollbackTx mimics a transaction: the processed marker survives only if
// the handler succeeds.
type rollbackTx struct{ p *memProcessed }

func (r rollbackTx) InTx(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
	snapshot := map[string]bool{}
	for k, v := range r.p.seen {
		snapshot[k] = v
	}
	if err := fn(ctx, nil); err != nil {
		r.p.seen = snapshot
		return err
	}
	return nil
}

const subject = "findme.user.registered.v1"

func event(id uuid.UUID) []byte {
	return []byte(`{"specversion":"1.0","id":"` + id.String() + `","source":"findme/auth","type":"` + subject +
		`","time":"2026-11-07T00:00:00Z","datacontenttype":"application/json","data":{"user_id":"x"}}`)
}

func newConsumer(t *testing.T, h Handler) (*Consumer, *fakeJS) {
	t.Helper()
	js := &fakeJS{}
	p := &memProcessed{seen: map[string]bool{}}
	c, err := NewConsumer(js, ConsumerConfig{Stream: "FINDME_AUTH", Durable: "notification-contacts", Subjects: []string{subject}},
		rollbackTx{p: p}, p, h, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return c, js
}

func TestProcess_DuplicateHandledOnce(t *testing.T) {
	calls := 0
	c, _ := newConsumer(t, func(context.Context, pgx.Tx, Event) error { calls++; return nil })
	id := uuid.Must(uuid.NewV7())
	for range 3 {
		m := &fakeMsg{data: event(id), subject: subject, delivered: 1}
		c.Process(t.Context(), m)
		if !m.acked {
			t.Fatal("every delivery, including duplicates, must be acked")
		}
	}
	if calls != 1 {
		t.Fatalf("handler ran %d times, want 1", calls)
	}
}

func TestProcess_FailureRetriesWithBackoffThenDLQ(t *testing.T) {
	calls := 0
	c, js := newConsumer(t, func(context.Context, pgx.Tx, Event) error { calls++; return errors.New("db busy") })
	id := uuid.Must(uuid.NewV7())
	for n := uint64(1); n < MaxDeliver; n++ {
		m := &fakeMsg{data: event(id), subject: subject, delivered: n}
		c.Process(t.Context(), m)
		if m.acked || m.termed || m.nakDelay != RedeliveryBackoff[n-1] {
			t.Fatalf("delivery %d: acked=%v termed=%v delay=%v", n, m.acked, m.termed, m.nakDelay)
		}
	}
	if len(js.published) != 0 {
		t.Fatal("no DLQ before the last delivery")
	}
	last := &fakeMsg{data: event(id), subject: subject, delivered: MaxDeliver}
	c.Process(t.Context(), last)
	if !last.termed || len(js.published) != 1 || js.published[0].Subject != "findme.dlq.notification-contacts" {
		t.Fatalf("last delivery must go to DLQ: termed=%v published=%v", last.termed, js.published)
	}
	if js.published[0].Header.Get("Findme-Original-Subject") != subject {
		t.Fatal("DLQ message must keep the original subject")
	}
	if calls != MaxDeliver {
		t.Fatalf("a failed attempt must not mark the event processed: handler ran %d times", calls)
	}
}

func TestProcess_PermanentAndUndecodableGoStraightToDLQ(t *testing.T) {
	c, js := newConsumer(t, func(context.Context, pgx.Tx, Event) error { return ErrPermanent })
	m := &fakeMsg{data: event(uuid.Must(uuid.NewV7())), subject: subject, delivered: 1}
	c.Process(t.Context(), m)
	bad := &fakeMsg{data: []byte(`not json`), subject: subject, delivered: 1}
	c.Process(t.Context(), bad)
	if !m.termed || !bad.termed || len(js.published) != 2 {
		t.Fatalf("termed=%v/%v dlq=%d", m.termed, bad.termed, len(js.published))
	}
}

func TestNewConsumer_ValidatesConfig(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	p := &memProcessed{}
	for _, cfg := range []ConsumerConfig{
		{Stream: "S", Durable: "Bad Name", Subjects: []string{subject}},
		{Stream: "S", Durable: "nohyphen", Subjects: []string{subject}},
		{Stream: "", Durable: "job-x", Subjects: []string{subject}},
		{Stream: "S", Durable: "job-x"},
	} {
		if _, err := NewConsumer(nil, cfg, rollbackTx{p}, p, nil, logger); err == nil {
			t.Fatalf("expected error for %+v", cfg)
		}
	}
}

func TestStreamConfigs(t *testing.T) {
	s := StreamConfig("FINDME_JOB", "findme.job.>")
	if s.MaxAge != 7*24*time.Hour || s.Duplicates != 2*time.Minute || s.Storage != jetstream.FileStorage || s.Replicas != 1 {
		t.Fatalf("stream defaults drifted: %+v", s)
	}
	d := DLQStreamConfig()
	if d.Name != "FINDME_DLQ" || d.MaxAge != 14*24*time.Hour || d.Subjects[0] != "findme.dlq.>" {
		t.Fatalf("dlq defaults drifted: %+v", d)
	}
}

func TestProcess_DLQPublishFailureIsRetriedNotDropped(t *testing.T) {
	c, js := newConsumer(t, func(context.Context, pgx.Tx, Event) error { return errors.New("still failing") })
	js.fail = true
	m := &fakeMsg{data: event(uuid.Must(uuid.NewV7())), subject: subject, delivered: MaxDeliver}
	c.Process(t.Context(), m)
	if m.termed || m.acked || m.nakDelay == 0 {
		t.Fatalf("a failed DLQ publish must Nak for another attempt: termed=%v acked=%v delay=%v", m.termed, m.acked, m.nakDelay)
	}
	// Later delivery beyond MaxDeliver: DLQ is reachable again.
	js.fail = false
	m = &fakeMsg{data: m.data, subject: subject, delivered: MaxDeliver + 3}
	c.Process(t.Context(), m)
	if !m.termed || len(js.published) != 1 {
		t.Fatalf("message must reach the DLQ once it is reachable: termed=%v dlq=%d", m.termed, len(js.published))
	}
}

func TestProcess_HandlerPanicIsRetryable(t *testing.T) {
	c, _ := newConsumer(t, func(context.Context, pgx.Tx, Event) error { panic("nil map") })
	id := uuid.Must(uuid.NewV7())
	m := &fakeMsg{data: event(id), subject: subject, delivered: 1}
	c.Process(t.Context(), m)
	if m.acked || m.termed || m.nakDelay != RedeliveryBackoff[0] {
		t.Fatalf("panic must become a retry: acked=%v termed=%v delay=%v", m.acked, m.termed, m.nakDelay)
	}
	// The processed marker was rolled back, so a fixed handler still runs.
	ran := false
	c.handler = func(context.Context, pgx.Tx, Event) error { ran = true; return nil }
	c.Process(t.Context(), &fakeMsg{data: event(id), subject: subject, delivered: 2})
	if !ran {
		t.Fatal("event must not be marked processed by a panicking attempt")
	}
}
