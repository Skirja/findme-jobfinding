-- Public blog (S19, ADR-0031 §1): a public article is a live, published
-- blog row. A published row always has published_at (ADR-0030 §8); the
-- output still falls back to updated_at so a row can never miss its date.
-- Rows are ordered by the stored column, which
-- idx_cms_content_type_status (type, status, published_at DESC) serves.

-- name: ListPublishedBlog :many
SELECT slug, title,
       left(body, sqlc.arg(body_prefix)::int)::text                     AS body_prefix,
       (char_length(body) > sqlc.arg(body_prefix)::int)::boolean          AS body_cut,
       metadata,
       COALESCE(published_at, updated_at)::timestamptz                    AS published_at,
       updated_at
FROM cms_content
WHERE type = 'blog' AND status = 'published' AND deleted_at IS NULL
  AND (sqlc.narg('category')::text IS NULL OR metadata ->> 'category' = sqlc.narg('category')::text)
ORDER BY cms_content.published_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::bigint OFFSET sqlc.arg(row_offset)::bigint;

-- name: CountPublishedBlog :one
SELECT count(*)
FROM cms_content
WHERE type = 'blog' AND status = 'published' AND deleted_at IS NULL
  AND (sqlc.narg('category')::text IS NULL OR metadata ->> 'category' = sqlc.narg('category')::text);

-- name: GetPublishedBlog :one
SELECT slug, title, body, metadata,
       COALESCE(published_at, updated_at)::timestamptz AS published_at,
       updated_at
FROM cms_content
WHERE slug = @slug AND type = 'blog' AND status = 'published' AND deleted_at IS NULL;

-- name: BlogSitemap :many
SELECT slug, updated_at
FROM cms_content
WHERE type = 'blog' AND status = 'published' AND deleted_at IS NULL
ORDER BY published_at DESC, id DESC
LIMIT sqlc.arg(row_limit)::int;
