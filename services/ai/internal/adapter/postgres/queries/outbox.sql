-- Outbox queries (ERD §13.1), adapted to go-kit/outbox.Store.

-- name: InsertOutboxEvent :exec
INSERT INTO outbox_events (id, aggregate_type, aggregate_id, subject, payload)
VALUES ($1, $2, $3, $4, $5);

-- name: ClaimOutboxBatch :many
SELECT id, aggregate_type, aggregate_id, subject, payload, attempt_count
FROM outbox_events
WHERE published_at IS NULL AND next_attempt_at <= now()
ORDER BY id
LIMIT $1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE outbox_events SET published_at = now() WHERE id = $1;

-- name: MarkOutboxFailed :exec
UPDATE outbox_events
SET attempt_count = attempt_count + 1, last_error = $2, next_attempt_at = $3
WHERE id = $1;

-- name: DeletePublishedOutboxBefore :execrows
DELETE FROM outbox_events WHERE published_at IS NOT NULL AND published_at < $1;
