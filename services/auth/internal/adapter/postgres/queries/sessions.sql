-- Refresh-token sessions (ERD §4.2). One row per refresh token; the session
-- (JWT sid) is the token_family_id, which stays the same across rotations.

-- name: InsertSessionToken :exec
INSERT INTO sessions (id, user_id, refresh_token_hash, token_family_id, ip_address, user_agent, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: SessionTokenByHashForUpdate :one
SELECT * FROM sessions WHERE refresh_token_hash = $1 FOR UPDATE;

-- name: MarkTokenRotated :execrows
UPDATE sessions SET rotated_at = $2 WHERE id = $1 AND rotated_at IS NULL;

-- name: RevokeFamily :exec
UPDATE sessions SET revoked_at = $2 WHERE token_family_id = $1 AND revoked_at IS NULL;

-- name: ListActiveSessions :many
-- The live token of each family carries the latest IP, user agent and expiry;
-- the family's first token carries the sign-in time.
SELECT live.token_family_id AS id,
       live.ip_address,
       live.user_agent,
       (SELECT min(s.created_at) FROM sessions s WHERE s.token_family_id = live.token_family_id)::timestamptz AS signed_in_at,
       live.created_at AS last_used_at,
       live.expires_at
FROM sessions live
WHERE live.user_id = $1
  AND live.revoked_at IS NULL
  AND live.rotated_at IS NULL
  AND live.expires_at > $2
ORDER BY signed_in_at DESC;

-- name: RevokeUserFamilies :many
-- Revokes every active session of the user except one family (uuid.Nil keeps
-- none) and returns the family of each revoked row (callers dedupe).
UPDATE sessions AS t
SET revoked_at = sqlc.arg(revoked_at)
WHERE t.user_id = sqlc.arg(user_id)
  AND t.revoked_at IS NULL
  AND t.token_family_id <> sqlc.arg(except_family)
  AND t.token_family_id IN (
      SELECT a.token_family_id FROM sessions a
      WHERE a.user_id = sqlc.arg(user_id) AND a.revoked_at IS NULL AND a.rotated_at IS NULL AND a.expires_at > sqlc.arg(revoked_at))
RETURNING t.token_family_id;

-- name: RevokeUserFamily :execrows
-- Revokes one active session of the user; 0 rows when it is not the user's
-- or no longer active.
UPDATE sessions AS t
SET revoked_at = sqlc.arg(revoked_at)
WHERE t.user_id = sqlc.arg(user_id)
  AND t.token_family_id = sqlc.arg(family)
  AND t.revoked_at IS NULL
  AND EXISTS (
      SELECT 1 FROM sessions a
      WHERE a.token_family_id = sqlc.arg(family) AND a.revoked_at IS NULL AND a.rotated_at IS NULL AND a.expires_at > sqlc.arg(revoked_at));
