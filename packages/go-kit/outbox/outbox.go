// Package outbox implements the transactional outbox (TDD §4.3, ERD §13.1,
// ADR-0007). A use case calls Writer.Add inside the transaction that changes
// the domain; the Dispatcher later publishes the stored CloudEvent to NATS
// with Nats-Msg-Id = event id and marks the row published.
//
// The SQL lives in each service's sqlc queries (AGENTS: no SQL outside
// sqlc); the service adapts its generated queries to Store.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Record is one outbox_events row.
type Record struct {
	ID            uuid.UUID
	AggregateType string
	AggregateID   uuid.UUID
	Subject       string
	Payload       []byte
	AttemptCount  int32
}

// Store is the persistence port, implemented by each service over its own
// <schema>.outbox_events table.
type Store interface {
	Insert(ctx context.Context, tx pgx.Tx, r Record) error
	// ClaimBatch locks up to limit due rows: published_at IS NULL AND
	// next_attempt_at <= now() ORDER BY id FOR UPDATE SKIP LOCKED.
	ClaimBatch(ctx context.Context, tx pgx.Tx, limit int32) ([]Record, error)
	MarkPublished(ctx context.Context, tx pgx.Tx, id uuid.UUID) error
	MarkFailed(ctx context.Context, tx pgx.Tx, id uuid.UUID, lastError string, nextAttemptAt time.Time) error
	// DeletePublishedBefore removes published rows older than before.
	DeletePublishedBefore(ctx context.Context, before time.Time) (int64, error)
}

// Event is what a use case emits.
type Event struct {
	Subject       string
	AggregateType string
	AggregateID   uuid.UUID
	// Data is marshalled to JSON and must match the event's data schema.
	Data any
	// Traceparent is the optional W3C trace context extension.
	Traceparent string
}

// CloudEvent is the structured CloudEvents 1.0 envelope
// (contracts/events/_envelope/cloudevent.v1.schema.json).
type CloudEvent struct {
	SpecVersion     string          `json:"specversion"`
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	Type            string          `json:"type"`
	Time            time.Time       `json:"time"`
	DataContentType string          `json:"datacontenttype"`
	Traceparent     string          `json:"traceparent,omitempty"`
	Data            json.RawMessage `json:"data"`
}

var subjectRe = regexp.MustCompile(`^findme\.[a-z][a-z_]*\.[a-z][a-z_]*\.v[1-9][0-9]*$`)

// Writer adds events to the outbox.
type Writer struct {
	service string
	store   Store
	now     func() time.Time
}

// NewWriter creates a Writer for service ("auth", "job", ...).
func NewWriter(service string, store Store) *Writer {
	return &Writer{service: service, store: store, now: time.Now}
}

// Add builds the CloudEvent and inserts it in tx. It returns the event ID.
func (w *Writer) Add(ctx context.Context, tx pgx.Tx, e Event) (uuid.UUID, error) {
	ce, err := w.Build(e)
	if err != nil {
		return uuid.Nil, err
	}
	payload, err := json.Marshal(ce)
	if err != nil {
		return uuid.Nil, fmt.Errorf("outbox: marshal envelope: %w", err)
	}
	id := uuid.MustParse(ce.ID)
	if err := w.store.Insert(ctx, tx, Record{
		ID: id, AggregateType: e.AggregateType, AggregateID: e.AggregateID,
		Subject: e.Subject, Payload: payload,
	}); err != nil {
		return uuid.Nil, fmt.Errorf("outbox: insert: %w", err)
	}
	return id, nil
}

// Build creates the envelope for e with a fresh UUIDv7.
func (w *Writer) Build(e Event) (CloudEvent, error) {
	if !subjectRe.MatchString(e.Subject) {
		return CloudEvent{}, fmt.Errorf("outbox: invalid subject %q", e.Subject)
	}
	if e.AggregateType == "" || e.AggregateID == uuid.Nil {
		return CloudEvent{}, errors.New("outbox: aggregate type and id are required")
	}
	data, err := json.Marshal(e.Data)
	if err != nil {
		return CloudEvent{}, fmt.Errorf("outbox: marshal data: %w", err)
	}
	if len(data) == 0 || data[0] != '{' {
		return CloudEvent{}, errors.New("outbox: data must be a JSON object")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return CloudEvent{}, fmt.Errorf("outbox: event id: %w", err)
	}
	return CloudEvent{
		SpecVersion:     "1.0",
		ID:              id.String(),
		Source:          "findme/" + w.service,
		Type:            e.Subject,
		Time:            w.now().UTC(),
		DataContentType: "application/json",
		Traceparent:     e.Traceparent,
		Data:            data,
	}, nil
}
