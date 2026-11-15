-- name: InsertReport :one
INSERT INTO reports (reporter_id, target_type, target_id, reason, description)
VALUES (@reporter_id, @target_type, @target_id, @reason, sqlc.narg('description')::text)
RETURNING id, reporter_id, target_type, target_id, reason, description, status,
          resolved_by, resolution_note, resolved_at, created_at, updated_at;

-- name: GetReport :one
SELECT id, reporter_id, target_type, target_id, reason, description, status,
       resolved_by, resolution_note, resolved_at, created_at, updated_at
FROM reports
WHERE id = @id;

-- name: ListReports :many
SELECT id, reporter_id, target_type, target_id, reason, description, status,
       resolved_by, resolution_note, resolved_at, created_at, updated_at
FROM reports
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('target_type')::text IS NULL OR target_type = sqlc.narg('target_type')::text)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::bigint OFFSET sqlc.arg(row_offset)::bigint;

-- name: CountReports :one
SELECT count(*)
FROM reports
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('target_type')::text IS NULL OR target_type = sqlc.narg('target_type')::text);

-- name: CountOpenReports :one
SELECT count(*) FROM reports WHERE status IN ('pending', 'reviewed');

-- name: DecideReport :one
-- Applies an admin decision when the report is still in one of the allowed
-- statuses (ADR-0030 §3); no row means the status changed meanwhile.
UPDATE reports
SET status          = @new_status::text,
    resolved_by     = @admin_id,
    resolution_note = sqlc.narg('note')::text,
    resolved_at     = CASE WHEN @new_status::text IN ('resolved', 'dismissed') THEN now() ELSE resolved_at END,
    updated_at      = now()
WHERE id = @id AND status = ANY (@from_statuses::text[])
RETURNING id, reporter_id, target_type, target_id, reason, description, status,
          resolved_by, resolution_note, resolved_at, created_at, updated_at;
