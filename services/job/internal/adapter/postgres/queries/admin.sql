-- Admin queries (slice S17, ADR-0029): the organization verification queue,
-- the job moderation table and the dashboard totals. Deleted organizations
-- and jobs, and draft jobs, are never listed.

-- name: AdminListOrganizations :many
-- Oldest request first: updated_at is the time of the verification request
-- for a pending organization (FR-708).
SELECT id, owner_user_id, type, name, slug, logo_url, description, industry, website, location_city, location_province, employee_count, photos, benefits, culture, academic_metadata, verification_status, verification_note, verified_at, created_at, updated_at,
       count(*) OVER () AS total
FROM organizations
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR verification_status = sqlc.narg(status)::text)
  AND (sqlc.narg(org_type)::text IS NULL OR type = sqlc.narg(org_type)::text)
ORDER BY updated_at, id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: AdminCountOrganizations :one
SELECT count(*) FROM organizations
WHERE deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR verification_status = sqlc.narg(status)::text)
  AND (sqlc.narg(org_type)::text IS NULL OR type = sqlc.narg(org_type)::text);

-- name: AdminSetVerification :exec
UPDATE organizations SET
    verification_status = $2,
    verification_note = $3,
    verified_at = $4,
    updated_at = $5
WHERE id = $1 AND deleted_at IS NULL;

-- name: AdminListJobs :many
-- Newest first (FR-711), with the content of the moderation preview and
-- the organization slug (U6, H-12).
SELECT j.id, j.organization_id, o.name AS organization_name, o.owner_user_id, j.title, j.slug, j.status, j.moderation_status,
       j.moderation_reason, j.moderated_by, j.moderated_at, j.employment_type, j.location_city, j.posted_at, j.created_at,
       o.slug AS organization_slug, j.description, j.requirements,
       count(*) OVER () AS total
FROM jobs j
JOIN organizations o ON o.id = j.organization_id
WHERE j.deleted_at IS NULL AND j.status <> 'draft'
  AND (sqlc.narg(moderation)::text IS NULL OR j.moderation_status = sqlc.narg(moderation)::text)
  AND (sqlc.narg(organization_id)::uuid IS NULL OR j.organization_id = sqlc.narg(organization_id)::uuid)
ORDER BY j.created_at DESC, j.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: AdminCountJobs :one
SELECT count(*) FROM jobs j
WHERE j.deleted_at IS NULL AND j.status <> 'draft'
  AND (sqlc.narg(moderation)::text IS NULL OR j.moderation_status = sqlc.narg(moderation)::text)
  AND (sqlc.narg(organization_id)::uuid IS NULL OR j.organization_id = sqlc.narg(organization_id)::uuid);

-- name: AdminLockJob :one
-- A moderatable job: not deleted and not a draft.
SELECT j.id, j.organization_id, o.name AS organization_name, o.owner_user_id, j.title, j.slug, j.status, j.moderation_status,
       j.moderation_reason, j.moderated_by, j.moderated_at, j.employment_type, j.location_city, j.posted_at, j.created_at,
       o.slug AS organization_slug, j.description, j.requirements
FROM jobs j
JOIN organizations o ON o.id = j.organization_id
WHERE j.id = $1 AND j.deleted_at IS NULL AND j.status <> 'draft'
FOR UPDATE OF j;

-- name: AdminSetModeration :exec
UPDATE jobs SET
    moderation_status = $2,
    moderation_reason = $3,
    moderated_by = $4,
    moderated_at = $5,
    updated_at = $5
WHERE id = $1 AND deleted_at IS NULL;

-- name: AdminStats :one
-- Live totals and the counters of the UTC day [day_start, day_end)
-- (FR-701, FR-722). The daily counters count what happened that day,
-- including rows deleted since.
SELECT
    (SELECT count(*) FROM jobs WHERE deleted_at IS NULL AND status <> 'draft') AS total_jobs,
    (SELECT count(*) FROM jobs WHERE deleted_at IS NULL AND status = 'active' AND moderation_status <> 'rejected') AS active_jobs,
    (SELECT count(*) FROM applications) AS total_applications,
    (SELECT count(*) FROM organizations WHERE deleted_at IS NULL) AS total_organizations,
    (SELECT count(*) FROM organizations WHERE deleted_at IS NULL AND verification_status = 'pending') AS pending_verifications,
    (SELECT count(*) FROM jobs WHERE posted_at >= sqlc.arg(day_start)::timestamptz AND posted_at < sqlc.arg(day_end)::timestamptz) AS jobs_posted,
    (SELECT count(*) FROM applications WHERE applied_at >= sqlc.arg(day_start)::timestamptz AND applied_at < sqlc.arg(day_end)::timestamptz) AS applications_submitted,
    (SELECT count(*) FROM organizations WHERE created_at >= sqlc.arg(day_start)::timestamptz AND created_at < sqlc.arg(day_end)::timestamptz) AS organizations_created;
