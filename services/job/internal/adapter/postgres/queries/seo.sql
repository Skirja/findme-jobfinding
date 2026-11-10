-- Sitemap sources (API.md §6.14, FR-320, NFR-803, slice S7).

-- name: SitemapJobs :many
-- The searchable jobs (search.sql): active, public, not deleted or
-- rejected, of a live organization, not past the deadline.
SELECT j.slug, j.updated_at
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.status = 'active' AND j.visibility = 'public' AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date)
ORDER BY j.posted_at DESC, j.id DESC
LIMIT sqlc.arg(page_limit);

-- name: SitemapOrganizations :many
-- Every live organization has a public profile (FR-225).
SELECT slug, updated_at
FROM organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit);
