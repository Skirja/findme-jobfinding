package natsx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
)

// Consumer defaults decided by the owner on 2026-11-07 (TDD §4.3).
//
// MaxDeliver is enforced by Process, not by the server: the server-side
// consumer has no delivery limit, so a message whose dead-lettering fails
// is retried instead of being dropped when the server's limit runs out.
const (
	MaxDeliver = 5
	AckWait    = 30 * time.Second
)

// RedeliveryBackoff is the delay before delivery n+1 after a failed
// delivery n (1-based).
var RedeliveryBackoff = []time.Duration{time.Second, 5 * time.Second, 30 * time.Second, 2 * time.Minute}

// Event is a decoded CloudEvent handed to a handler.
type Event struct {
	ID          uuid.UUID
	Type        string
	Source      string
	Time        time.Time
	Traceparent string
	Data        json.RawMessage
}

// ProcessedStore is the idempotency port over <schema>.processed_events,
// implemented by each service with sqlc. TryMark inserts
// (consumer, event_id, subject) ON CONFLICT DO NOTHING and reports whether
// the row was new.
type ProcessedStore interface {
	TryMark(ctx context.Context, tx pgx.Tx, consumer string, eventID uuid.UUID, subject string) (bool, error)
}

// Handler applies an event's side effects inside tx. Returning an error
// rolls back and schedules a redelivery.
type Handler func(ctx context.Context, tx pgx.Tx, ev Event) error

// ErrPermanent marks a failure that will never succeed (for example data
// that violates its schema); the message goes to the DLQ at once.
var ErrPermanent = errors.New("natsx: permanent failure")

var durableRe = regexp.MustCompile(`^[a-z]+-[a-z0-9-]+$`)

// ConsumerConfig describes one durable consumer.
type ConsumerConfig struct {
	Stream string
	// Durable is "<svc>-<purpose>", e.g. "job-applicant-projection".
	Durable string
	// Subjects filter the stream, e.g. "findme.user.skill_profile_updated.v1".
	Subjects []string
}

// Consumer is a running idempotent consumer.
type Consumer struct {
	cfg       ConsumerConfig
	tx        pgtx.Runner
	processed ProcessedStore
	handler   Handler
	js        jetstream.JetStream
	logger    *slog.Logger
}

// NewConsumer validates cfg and builds a Consumer.
func NewConsumer(js jetstream.JetStream, cfg ConsumerConfig, tx pgtx.Runner, processed ProcessedStore, h Handler, logger *slog.Logger) (*Consumer, error) {
	if !durableRe.MatchString(cfg.Durable) {
		return nil, fmt.Errorf("natsx: durable %q must look like <svc>-<purpose>", cfg.Durable)
	}
	if cfg.Stream == "" || len(cfg.Subjects) == 0 {
		return nil, errors.New("natsx: stream and subjects are required")
	}
	return &Consumer{cfg: cfg, tx: tx, processed: processed, handler: h, js: js, logger: logger}, nil
}

// Start provisions the durable pull consumer and consumes until ctx ends.
func (c *Consumer) Start(ctx context.Context) error {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, c.cfg.Stream, jetstream.ConsumerConfig{
		Durable:        c.cfg.Durable,
		FilterSubjects: c.cfg.Subjects,
		AckPolicy:      jetstream.AckExplicitPolicy,
		AckWait:        AckWait,
		MaxDeliver:     -1,
		DeliverPolicy:  jetstream.DeliverAllPolicy,
	})
	if err != nil {
		return fmt.Errorf("natsx: ensure consumer %s: %w", c.cfg.Durable, err)
	}
	cc, err := cons.Consume(func(m jetstream.Msg) { c.Process(ctx, m) })
	if err != nil {
		return fmt.Errorf("natsx: consume %s: %w", c.cfg.Durable, err)
	}
	go func() {
		<-ctx.Done()
		cc.Drain()
	}()
	return nil
}

// DLQSubject is where a consumer's dead letters go.
func (c *Consumer) DLQSubject() string { return DLQSubjectPrefix + c.cfg.Durable }

// Process handles one message: decode, dedupe and handle in one
// transaction, then ack. Exported for tests.
func (c *Consumer) Process(ctx context.Context, m jetstream.Msg) {
	delivered := uint64(1)
	if md, err := m.Metadata(); err == nil {
		delivered = md.NumDelivered
	}
	ev, err := decode(m.Data())
	if err != nil {
		c.deadLetter(ctx, m, fmt.Errorf("%w: %w", ErrPermanent, err))
		return
	}
	ctx = kitlog.WithEventID(ctx, ev.ID.String())
	err = c.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) (err error) {
		// A panicking handler must not kill the service: it becomes a
		// retryable failure and the transaction rolls back.
		defer func() {
			if p := recover(); p != nil {
				c.logger.ErrorContext(ctx, "event handler panic", "consumer", c.cfg.Durable, "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
				err = fmt.Errorf("natsx: handler panic: %v", p)
			}
		}()
		fresh, err := c.processed.TryMark(ctx, tx, c.cfg.Durable, ev.ID, m.Subject())
		if err != nil || !fresh {
			return err
		}
		return c.handler(ctx, tx, ev)
	})
	switch {
	case err == nil:
		if aerr := m.Ack(); aerr != nil {
			c.logger.WarnContext(ctx, "event ack failed", "consumer", c.cfg.Durable, "error", aerr.Error())
		}
	case errors.Is(err, ErrPermanent) || delivered >= MaxDeliver:
		c.deadLetter(ctx, m, err)
	default:
		delay := RedeliveryBackoff[min(int(delivered), len(RedeliveryBackoff))-1]
		c.logger.WarnContext(ctx, "event handling failed, will retry", "consumer", c.cfg.Durable,
			"subject", m.Subject(), "delivery", delivered, "retry_in", delay.String(), "error", err.Error())
		_ = m.NakWithDelay(delay)
	}
}

func (c *Consumer) deadLetter(ctx context.Context, m jetstream.Msg, cause error) {
	c.logger.ErrorContext(ctx, "event dead-lettered", "consumer", c.cfg.Durable,
		"subject", m.Subject(), "error", cause.Error())
	msg := &nats.Msg{Subject: c.DLQSubject(), Data: m.Data(), Header: nats.Header{}}
	msg.Header.Set("Findme-Original-Subject", m.Subject())
	msg.Header.Set("Findme-Error", truncate(cause.Error(), 300))
	if _, err := c.js.PublishMsg(ctx, msg); err != nil {
		// Never drop the message: ask for a redelivery and try the DLQ again.
		c.logger.ErrorContext(ctx, "dlq publish failed, will retry", "consumer", c.cfg.Durable, "error", err.Error())
		_ = m.NakWithDelay(RedeliveryBackoff[len(RedeliveryBackoff)-1])
		return
	}
	_ = m.Term()
}

func decode(raw []byte) (Event, error) {
	var ce struct {
		ID          string          `json:"id"`
		Type        string          `json:"type"`
		Source      string          `json:"source"`
		Time        time.Time       `json:"time"`
		Traceparent string          `json:"traceparent"`
		Data        json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &ce); err != nil {
		return Event{}, fmt.Errorf("decode cloudevent: %w", err)
	}
	id, err := uuid.Parse(ce.ID)
	if err != nil || ce.Type == "" || len(ce.Data) == 0 {
		return Event{}, errors.New("cloudevent lacks id, type or data")
	}
	return Event{ID: id, Type: ce.Type, Source: ce.Source, Time: ce.Time, Traceparent: ce.Traceparent, Data: ce.Data}, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
