-- Request idempotency, webhook receipts and job-publish entitlements
-- (ERD §8.7–§8.10).

-- name: InsertIdempotency :one
INSERT INTO idempotency_records (organization_id, operation, idempotency_key, request_hash, expires_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (organization_id, operation, idempotency_key) DO NOTHING
RETURNING *;

-- name: LockIdempotency :one
SELECT * FROM idempotency_records
WHERE organization_id = $1 AND operation = $2 AND idempotency_key = $3
FOR UPDATE;

-- name: StartAttempt :exec
UPDATE idempotency_records
SET provider_reference_id = sqlc.arg(reference), provider_attempt_status = 'in_flight',
    resource_type = sqlc.arg(resource_type), resource_id = sqlc.arg(resource_id)
WHERE id = sqlc.arg(id);

-- name: FinishAttempt :exec
UPDATE idempotency_records
SET provider_attempt_status = sqlc.arg(status), response_status = sqlc.arg(response_status),
    response_body = sqlc.arg(response_body)
WHERE id = sqlc.arg(id);

-- name: SetAttemptStatus :exec
UPDATE idempotency_records SET provider_attempt_status = sqlc.arg(status) WHERE id = sqlc.arg(id);

-- name: LockAttemptByReference :one
SELECT * FROM idempotency_records WHERE provider_reference_id = $1 FOR UPDATE;

-- name: MarkStaleAttempts :execrows
UPDATE idempotency_records SET provider_attempt_status = 'reconciling'
WHERE provider_attempt_status = 'in_flight' AND created_at < sqlc.arg(cutoff);

-- name: PurgeIdempotency :execrows
DELETE FROM idempotency_records
WHERE expires_at < sqlc.arg(now) AND provider_attempt_status IN ('resolved', 'failed');

-- name: InsertReceipt :one
INSERT INTO webhook_receipts (provider, webhook_id, event_type, payload_hash, status, received_at)
VALUES ($1, $2, $3, $4, 'received', $5)
ON CONFLICT (provider, webhook_id) DO NOTHING
RETURNING id;

-- name: GetReceipt :one
SELECT * FROM webhook_receipts WHERE provider = $1 AND webhook_id = $2;

-- name: FinishReceipt :exec
UPDATE webhook_receipts
SET status = sqlc.arg(status), failure_reason = sqlc.narg(failure_reason), processed_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: LockOrganization :exec
-- Serializes the entitlement and subscription changes of one organization
-- for the rest of the transaction.
SELECT pg_advisory_xact_lock(hashtextextended('payment-org/' || sqlc.arg(organization_id)::uuid::text, 0));

-- name: LockReservation :one
SELECT * FROM entitlement_reservations
WHERE organization_id = $1 AND job_id = $2
FOR UPDATE;

-- name: InsertReservation :one
INSERT INTO entitlement_reservations
    (organization_id, job_id, idempotency_key, subscription_id, post_purchase_id, status, generation, reserved_at, expires_at)
VALUES ($1, $2, $3, $4, $5, 'reserved', 1, $6, $7)
RETURNING *;

-- name: RenewReservation :one
UPDATE entitlement_reservations
SET subscription_id = sqlc.narg(subscription_id), post_purchase_id = sqlc.narg(post_purchase_id),
    status = 'reserved', generation = sqlc.arg(generation), reserved_at = sqlc.arg(at),
    committed_at = NULL, released_at = NULL, expires_at = sqlc.arg(expires_at)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: SetReservationStatus :one
UPDATE entitlement_reservations
SET status = sqlc.arg(status)::varchar,
    committed_at = CASE WHEN sqlc.arg(status)::varchar = 'committed' THEN sqlc.arg(at)::timestamptz ELSE committed_at END,
    released_at = CASE WHEN sqlc.arg(status)::varchar IN ('released', 'expired') THEN sqlc.arg(at)::timestamptz ELSE released_at END
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: LedgerEntry :one
SELECT request_hash, response FROM entitlement_reservation_requests WHERE idempotency_key = $1;

-- name: AddLedgerEntry :execrows
INSERT INTO entitlement_reservation_requests (reservation_id, generation, action, idempotency_key, request_hash, response)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT DO NOTHING;

-- name: LockExpiredReservations :many
SELECT * FROM entitlement_reservations
WHERE status = 'reserved' AND expires_at < sqlc.arg(now)
ORDER BY expires_at
LIMIT sqlc.arg(lim)
FOR UPDATE SKIP LOCKED;
