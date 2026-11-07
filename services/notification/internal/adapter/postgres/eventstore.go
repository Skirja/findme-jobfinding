// Package postgres holds the Postgres adapters of the service.
package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres/sqlc"
)

// EventStore implements outbox.Store and natsx.ProcessedStore over the
// service's outbox_events and processed_events tables.
type EventStore struct{ db sqlc.DBTX }

// NewEventStore builds an EventStore; db runs the non-transactional
// retention deletes.
func NewEventStore(db sqlc.DBTX) *EventStore { return &EventStore{db: db} }

// Insert adds an outbox row inside the caller's transaction.
func (s *EventStore) Insert(ctx context.Context, tx pgx.Tx, r outbox.Record) error {
	return sqlc.New(tx).InsertOutboxEvent(ctx, sqlc.InsertOutboxEventParams{
		ID: r.ID, AggregateType: r.AggregateType, AggregateID: r.AggregateID, Subject: r.Subject, Payload: r.Payload,
	})
}

// ClaimBatch locks due rows for the dispatcher.
func (s *EventStore) ClaimBatch(ctx context.Context, tx pgx.Tx, limit int32) ([]outbox.Record, error) {
	rows, err := sqlc.New(tx).ClaimOutboxBatch(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]outbox.Record, len(rows))
	for i, r := range rows {
		out[i] = outbox.Record{
			ID: r.ID, AggregateType: r.AggregateType, AggregateID: r.AggregateID,
			Subject: r.Subject, Payload: r.Payload, AttemptCount: r.AttemptCount,
		}
	}
	return out, nil
}

// MarkPublished records a successful publish.
func (s *EventStore) MarkPublished(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	return sqlc.New(tx).MarkOutboxPublished(ctx, id)
}

// MarkFailed records a failed publish and schedules the next attempt.
func (s *EventStore) MarkFailed(ctx context.Context, tx pgx.Tx, id uuid.UUID, lastError string, next time.Time) error {
	return sqlc.New(tx).MarkOutboxFailed(ctx, sqlc.MarkOutboxFailedParams{ID: id, LastError: &lastError, NextAttemptAt: next})
}

// DeletePublishedBefore removes published rows older than before.
func (s *EventStore) DeletePublishedBefore(ctx context.Context, before time.Time) (int64, error) {
	return sqlc.New(s.db).DeletePublishedOutboxBefore(ctx, &before)
}

// TryMark records that consumer processed eventID, inside the handler's
// transaction. It reports false when the event was already processed.
func (s *EventStore) TryMark(ctx context.Context, tx pgx.Tx, consumer string, eventID uuid.UUID, subject string) (bool, error) {
	n, err := sqlc.New(tx).MarkEventProcessed(ctx, sqlc.MarkEventProcessedParams{Consumer: consumer, EventID: eventID, Subject: subject})
	return n == 1, err
}

// DeleteProcessedBefore removes processed_events rows older than before.
func (s *EventStore) DeleteProcessedBefore(ctx context.Context, before time.Time) (int64, error) {
	return sqlc.New(s.db).DeleteProcessedBefore(ctx, before)
}
