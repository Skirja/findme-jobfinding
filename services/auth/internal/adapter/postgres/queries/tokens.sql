-- One-time email tokens (ERD §4.4, §4.5). The two tables have the same shape;
-- each query exists once per table so no SQL is built at runtime.

-- name: InsertVerificationToken :exec
INSERT INTO email_verification_tokens (id, user_id, token_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5);

-- name: ConsumeVerificationToken :one
UPDATE email_verification_tokens SET consumed_at = sqlc.arg(now)
WHERE token_hash = sqlc.arg(token_hash) AND consumed_at IS NULL AND expires_at > sqlc.arg(now)
RETURNING user_id;

-- name: InvalidateVerificationTokens :exec
UPDATE email_verification_tokens SET consumed_at = $2 WHERE user_id = $1 AND consumed_at IS NULL;

-- name: InsertResetToken :exec
INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5);

-- name: ConsumeResetToken :one
UPDATE password_reset_tokens SET consumed_at = sqlc.arg(now)
WHERE token_hash = sqlc.arg(token_hash) AND consumed_at IS NULL AND expires_at > sqlc.arg(now)
RETURNING user_id;

-- name: InvalidateResetTokens :exec
UPDATE password_reset_tokens SET consumed_at = $2 WHERE user_id = $1 AND consumed_at IS NULL;
