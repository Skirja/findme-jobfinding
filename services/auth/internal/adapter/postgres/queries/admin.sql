-- Account administration (FR-701-FR-707, ADR-0029). The effective status
-- treats a suspension whose suspended_until has passed as active (lazy
-- expiry, ADR-0029 §3).

-- name: UserByIDForUpdate :one
SELECT * FROM users WHERE id = $1 FOR UPDATE;

-- name: SetUserStatus :execrows
UPDATE users
SET status = sqlc.arg(status), suspended_until = sqlc.narg(suspended_until),
    status_reason = sqlc.narg(status_reason), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: ReactivateUser :execrows
-- Ends a lapsed suspension (lazy expiry at login or refresh).
UPDATE users
SET status = 'active', suspended_until = NULL, status_reason = NULL, updated_at = sqlc.arg(now)
WHERE id = sqlc.arg(id) AND status = 'suspended' AND suspended_until <= sqlc.arg(now);

-- name: SoftDeleteUser :execrows
UPDATE users SET deleted_at = sqlc.arg(at), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id) AND deleted_at IS NULL;

-- name: ListUsers :many
SELECT * FROM users
WHERE (sqlc.narg(role)::text IS NULL OR role = sqlc.narg(role)::text)
  AND (CASE WHEN sqlc.arg(deleted)::boolean THEN deleted_at IS NOT NULL ELSE deleted_at IS NULL END)
  AND (sqlc.narg(status)::text IS NULL OR
       (CASE WHEN status = 'suspended' AND suspended_until <= sqlc.arg(now)::timestamptz THEN 'active' ELSE status END) = sqlc.narg(status)::text)
  AND (sqlc.narg(email_pattern)::text IS NULL OR email ILIKE sqlc.narg(email_pattern)::text ESCAPE '\')
ORDER BY
  CASE WHEN sqlc.arg(sort)::text = 'created_at:asc' THEN created_at END ASC,
  CASE WHEN sqlc.arg(sort)::text = 'last_login_at:desc' THEN last_login_at END DESC NULLS LAST,
  CASE WHEN sqlc.arg(sort)::text = 'email:asc' THEN email COLLATE "C" END ASC,
  created_at DESC,
  id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountUsers :one
SELECT count(*) FROM users
WHERE (sqlc.narg(role)::text IS NULL OR role = sqlc.narg(role)::text)
  AND (CASE WHEN sqlc.arg(deleted)::boolean THEN deleted_at IS NOT NULL ELSE deleted_at IS NULL END)
  AND (sqlc.narg(status)::text IS NULL OR
       (CASE WHEN status = 'suspended' AND suspended_until <= sqlc.arg(now)::timestamptz THEN 'active' ELSE status END) = sqlc.narg(status)::text)
  AND (sqlc.narg(email_pattern)::text IS NULL OR email ILIKE sqlc.narg(email_pattern)::text ESCAPE '\');

-- name: LiveUsersByRole :many
SELECT role::text AS role, count(*) AS total FROM users WHERE deleted_at IS NULL GROUP BY role;

-- name: NewUsersByRole :many
-- Accounts created in [day_start, day_end), deleted or not.
SELECT role::text AS role, count(*) AS total FROM users
WHERE created_at >= sqlc.arg(day_start) AND created_at < sqlc.arg(day_end)
GROUP BY role;

-- name: ModeratedUserCounts :one
SELECT count(*) FILTER (WHERE status = 'suspended' AND (suspended_until IS NULL OR suspended_until > sqlc.arg(now)::timestamptz)) AS suspended,
       count(*) FILTER (WHERE status = 'banned') AS banned
FROM users WHERE deleted_at IS NULL;
