-- Saved jobs and saved searches (API.md §6.12, FR-351..FR-354, FR-356;
-- slice S9, ADR-0021). A job can be saved, and stays listed, while its
-- public page exists: active, closed or expired, public, not deleted, not
-- rejected, of a live organization (the PublicJobBySlug rule of S7). A
-- campus_only job is savable by a verified student of its campus (the use
-- case checks; S10) and stays listed: a verification is final.

-- name: SavableJob :one
-- The job's audience campus; NULL for a public job.
SELECT j.audience_organization_id
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.id = $1 AND j.deleted_at IS NULL
  AND j.status IN ('active', 'closed', 'expired') AND j.moderation_status <> 'rejected';

-- name: InsertSavedJob :one
-- FR-351: a second save of the same job inserts nothing (no row).
INSERT INTO saved_jobs (user_id, job_id, saved_at)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, job_id) DO NOTHING
RETURNING saved_at;

-- name: SavedJobOf :one
SELECT saved_at FROM saved_jobs WHERE user_id = $1 AND job_id = $2;

-- name: DeleteSavedJob :exec
DELETE FROM saved_jobs WHERE user_id = $1 AND job_id = $2;

-- name: ListSavedJobs :many
-- FR-353: newest save first, with the total of the listed rows.
SELECT j.id, j.slug, j.title, j.employment_type, j.experience_level, j.location_city, j.location_province, j.is_remote,
       j.salary_min, j.salary_max, j.currency, j.application_deadline, j.status, j.posted_at, j.created_at,
       o.id AS org_id, o.type AS org_type, o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key,
       o.verification_status AS org_verification_status,
       s.saved_at,
       count(*) OVER () AS total
FROM saved_jobs s
JOIN jobs j ON j.id = s.job_id
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE s.user_id = sqlc.arg(user_id) AND j.deleted_at IS NULL
  AND j.status IN ('active', 'closed', 'expired') AND j.moderation_status <> 'rejected'
ORDER BY s.saved_at DESC, s.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountSavedJobs :one
SELECT count(*)
FROM saved_jobs s
JOIN jobs j ON j.id = s.job_id
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE s.user_id = $1 AND j.deleted_at IS NULL
  AND j.status IN ('active', 'closed', 'expired') AND j.moderation_status <> 'rejected';

-- name: SavedAmong :many
-- is_saved of a page of search results or a job detail.
SELECT job_id FROM saved_jobs WHERE user_id = $1 AND job_id = ANY (sqlc.arg(job_ids)::uuid[]);

-- name: LockUserSavedSearches :exec
-- Serializes the saved-search cap check of one user (FR-354).
SELECT pg_advisory_xact_lock(hashtextextended('job.saved_searches:' || sqlc.arg(user_id)::uuid::text, 0));

-- name: CountSavedSearches :one
SELECT count(*) FROM saved_searches WHERE user_id = $1;

-- name: InsertSavedSearch :exec
INSERT INTO saved_searches (id, user_id, name, filter_params, alert_frequency, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $6);

-- name: ListSavedSearches :many
SELECT id, user_id, name, filter_params, alert_frequency, last_alert_at, created_at, updated_at
FROM saved_searches WHERE user_id = $1
ORDER BY created_at DESC, id DESC;

-- name: SavedSearchOf :one
-- The user's saved search, locked against a concurrent update or alert.
SELECT id, user_id, name, filter_params, alert_frequency, last_alert_at, created_at, updated_at
FROM saved_searches WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: UpdateSavedSearch :exec
UPDATE saved_searches SET name = $2, filter_params = $3, alert_frequency = $4, updated_at = $5
WHERE id = $1;

-- name: DeleteSavedSearch :execrows
DELETE FROM saved_searches WHERE id = $1 AND user_id = $2;
