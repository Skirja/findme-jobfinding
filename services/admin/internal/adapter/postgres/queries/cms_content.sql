-- name: InsertContent :one
INSERT INTO cms_content (slug, title, body, type, status, parent_id, metadata, author_id, published_at)
VALUES (@slug, @title, @body, @type, @status, sqlc.narg('parent_id')::uuid, sqlc.narg('metadata')::jsonb,
        @author_id, sqlc.narg('published_at')::timestamptz)
RETURNING id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at;

-- name: GetLiveContent :one
SELECT id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at
FROM cms_content
WHERE id = @id AND deleted_at IS NULL;

-- name: GetLiveContentForUpdate :one
SELECT id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at
FROM cms_content
WHERE id = @id AND deleted_at IS NULL
FOR UPDATE;

-- name: LiveContentExists :one
SELECT EXISTS (SELECT 1 FROM cms_content WHERE id = @id AND deleted_at IS NULL);

-- name: ListContent :many
SELECT id, slug, title, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at
FROM cms_content
WHERE deleted_at IS NULL
  AND (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type')::text)
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('q')::text IS NULL OR strpos(lower(title), lower(sqlc.narg('q')::text)) > 0)
ORDER BY updated_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::bigint OFFSET sqlc.arg(row_offset)::bigint;

-- name: CountContent :one
SELECT count(*)
FROM cms_content
WHERE deleted_at IS NULL
  AND (sqlc.narg('type')::text IS NULL OR type = sqlc.narg('type')::text)
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('q')::text IS NULL OR strpos(lower(title), lower(sqlc.narg('q')::text)) > 0);

-- name: UpdateContent :one
UPDATE cms_content
SET slug         = @slug,
    title        = @title,
    body         = @body,
    type         = @type,
    status       = @status,
    parent_id    = sqlc.narg('parent_id')::uuid,
    metadata     = sqlc.narg('metadata')::jsonb,
    published_at = sqlc.narg('published_at')::timestamptz,
    updated_at   = now()
WHERE id = @id AND deleted_at IS NULL
RETURNING id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at;

-- name: SoftDeleteContent :execrows
UPDATE cms_content SET deleted_at = now(), updated_at = now()
WHERE id = @id AND deleted_at IS NULL;
