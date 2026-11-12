-- name: InsertModerationLog :exec
INSERT INTO moderation_logs (admin_id, action, entity_type, entity_id, old_value, new_value, note)
VALUES (@admin_id, @action, @entity_type, @entity_id,
        sqlc.narg('old_value')::jsonb, sqlc.narg('new_value')::jsonb, sqlc.narg('note')::text);

-- name: ListModerationLogs :many
SELECT id, admin_id, action, entity_type, entity_id, old_value, new_value, note, created_at
FROM moderation_logs
WHERE (sqlc.narg('admin_id')::uuid IS NULL OR admin_id = sqlc.narg('admin_id')::uuid)
  AND (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action')::text)
  AND (sqlc.narg('entity_type')::text IS NULL OR entity_type = sqlc.narg('entity_type')::text)
  AND (sqlc.narg('entity_id')::uuid IS NULL OR entity_id = sqlc.narg('entity_id')::uuid)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::bigint OFFSET sqlc.arg(row_offset)::bigint;

-- name: CountModerationLogs :one
SELECT count(*)
FROM moderation_logs
WHERE (sqlc.narg('admin_id')::uuid IS NULL OR admin_id = sqlc.narg('admin_id')::uuid)
  AND (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action')::text)
  AND (sqlc.narg('entity_type')::text IS NULL OR entity_type = sqlc.narg('entity_type')::text)
  AND (sqlc.narg('entity_id')::uuid IS NULL OR entity_id = sqlc.narg('entity_id')::uuid);
