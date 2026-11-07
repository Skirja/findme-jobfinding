-- Consumer idempotency queries (ERD §13.2), adapted to go-kit/natsx.ProcessedStore.

-- name: MarkEventProcessed :execrows
INSERT INTO processed_events (consumer, event_id, subject)
VALUES ($1, $2, $3)
ON CONFLICT (consumer, event_id) DO NOTHING;

-- name: DeleteProcessedBefore :execrows
DELETE FROM processed_events WHERE processed_at < $1;
