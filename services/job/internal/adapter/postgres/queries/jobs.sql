-- Job and category queries (ERD §6.3, §6.4, slice S6). Soft-deleted jobs
-- are invisible to every read. Every job read is scoped by organization
-- except JobByID (admin reads) and the AI listing.

-- name: InsertJob :exec
INSERT INTO jobs (
    id, organization_id, category_id, title, slug, description, requirements, employment_type,
    experience_level, location_city, location_province, is_remote, salary_min, salary_max, currency,
    duration_months, start_date, application_deadline, experience_years_min, required_skills,
    nice_to_have_skills, is_featured, is_sponsored, status, moderation_status, visibility,
    audience_organization_id, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $28
);

-- name: JobSlugsWithPrefix :many
-- The base slug and its numeric variants base-<n>; deleted jobs keep theirs.
SELECT slug FROM jobs
WHERE slug = sqlc.arg(base)::text
   OR (slug LIKE sqlc.arg(base)::text || '-%' AND slug ~ ('^' || sqlc.arg(base)::text || '-[0-9]+$'));

-- name: JobInOrganization :one
SELECT id, organization_id, category_id, title, slug, description, requirements, employment_type, experience_level, location_city, location_province, is_remote, salary_min, salary_max, currency, duration_months, start_date, application_deadline, experience_years_min, required_skills, nice_to_have_skills, is_featured, is_sponsored, status, moderation_status, visibility, audience_organization_id, view_count, application_count, posted_at, closed_at, created_at, updated_at
FROM jobs WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL;

-- name: LockJobInOrganization :one
SELECT id, organization_id, category_id, title, slug, description, requirements, employment_type, experience_level, location_city, location_province, is_remote, salary_min, salary_max, currency, duration_months, start_date, application_deadline, experience_years_min, required_skills, nice_to_have_skills, is_featured, is_sponsored, status, moderation_status, visibility, audience_organization_id, view_count, application_count, posted_at, closed_at, created_at, updated_at
FROM jobs WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL FOR UPDATE;

-- name: JobByID :one
SELECT id, organization_id, category_id, title, slug, description, requirements, employment_type, experience_level, location_city, location_province, is_remote, salary_min, salary_max, currency, duration_months, start_date, application_deadline, experience_years_min, required_skills, nice_to_have_skills, is_featured, is_sponsored, status, moderation_status, visibility, audience_organization_id, view_count, application_count, posted_at, closed_at, created_at, updated_at
FROM jobs WHERE id = $1 AND deleted_at IS NULL;

-- name: UpdateJob :exec
UPDATE jobs SET
    category_id = $2, title = $3, description = $4, requirements = $5, employment_type = $6,
    experience_level = $7, location_city = $8, location_province = $9, is_remote = $10, salary_min = $11,
    salary_max = $12, currency = $13, duration_months = $14, start_date = $15, application_deadline = $16,
    experience_years_min = $17, required_skills = $18, nice_to_have_skills = $19, is_featured = $20,
    is_sponsored = $21, status = $22, visibility = $23, audience_organization_id = $24, posted_at = $25,
    closed_at = $26, updated_at = $27
WHERE id = $1 AND deleted_at IS NULL;

-- name: SoftDeleteJob :execrows
UPDATE jobs SET deleted_at = $3, updated_at = $3
WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL;

-- name: ListOrganizationJobs :many
-- FR-306. Sort posted: newest posted first, drafts (no posted_at) last by
-- creation; sort applications: most applications first.
SELECT id, organization_id, category_id, title, slug, description, requirements, employment_type, experience_level, location_city, location_province, is_remote, salary_min, salary_max, currency, duration_months, start_date, application_deadline, experience_years_min, required_skills, nice_to_have_skills, is_featured, is_sponsored, status, moderation_status, visibility, audience_organization_id, view_count, application_count, posted_at, closed_at, created_at, updated_at
FROM jobs
WHERE organization_id = sqlc.arg(organization_id) AND deleted_at IS NULL
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status)::text)
ORDER BY
    CASE WHEN sqlc.arg(by_applications)::boolean THEN application_count END DESC,
    posted_at DESC NULLS LAST, created_at DESC, id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountOrganizationJobsByStatus :many
SELECT status, count(*) AS n FROM jobs
WHERE organization_id = $1 AND deleted_at IS NULL
GROUP BY status;

-- name: ListActiveJobs :many
-- Active public jobs of live organizations for AI matching (FR-601),
-- keyset-paged by (posted_at, id) descending; rejected jobs are left out.
-- Campus-only jobs are included only for the named campus organizations
-- (S13, ADR-0025).
SELECT id, organization_id, category_id, title, slug, description, requirements, employment_type, experience_level, location_city, location_province, is_remote, salary_min, salary_max, currency, duration_months, start_date, application_deadline, experience_years_min, required_skills, nice_to_have_skills, is_featured, is_sponsored, status, moderation_status, visibility, audience_organization_id, view_count, application_count, posted_at, closed_at, created_at, updated_at
FROM jobs j
WHERE j.status = 'active' AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.visibility = 'public'
       OR (j.visibility = 'campus_only' AND j.audience_organization_id = ANY(sqlc.arg(campus_ids)::uuid[])))
  AND EXISTS (SELECT 1 FROM organizations o WHERE o.id = j.organization_id AND o.deleted_at IS NULL)
  AND (sqlc.narg(posted_since)::timestamptz IS NULL OR posted_at >= sqlc.narg(posted_since)::timestamptz)
  AND (sqlc.narg(after_posted)::timestamptz IS NULL
       OR (posted_at, id) < (sqlc.narg(after_posted)::timestamptz, sqlc.arg(after_id)::uuid))
ORDER BY posted_at DESC, id DESC
LIMIT sqlc.arg(page_limit);

-- name: ExpireJobs :execrows
-- An active job whose application deadline is before today (Asia/Jakarta,
-- given by the caller) becomes expired.
UPDATE jobs SET status = 'expired', updated_at = sqlc.arg(at)
WHERE status = 'active' AND deleted_at IS NULL AND application_deadline < sqlc.arg(today)::date;

-- name: ClearPremiumFlags :execrows
-- FR-514: drop the flags the organization's plan no longer allows.
UPDATE jobs SET
    is_featured = is_featured AND NOT sqlc.arg(clear_featured)::boolean,
    is_sponsored = is_sponsored AND NOT sqlc.arg(clear_sponsored)::boolean,
    updated_at = sqlc.arg(at)
WHERE organization_id = sqlc.arg(organization_id) AND deleted_at IS NULL
  AND ((is_featured AND sqlc.arg(clear_featured)::boolean) OR (is_sponsored AND sqlc.arg(clear_sponsored)::boolean));

-- name: PublicActiveJobs :many
-- The active public jobs of an organization for its public profile;
-- rejected jobs are left out (the caller reads a live organization).
SELECT id, slug, title FROM jobs
WHERE organization_id = $1 AND status = 'active' AND visibility = 'public' AND deleted_at IS NULL
  AND moderation_status <> 'rejected'
ORDER BY is_featured DESC, posted_at DESC, id DESC
LIMIT $2;

-- name: ListCategories :many
SELECT id, name, slug, parent_id FROM job_categories ORDER BY name;

-- name: CategoryByID :one
SELECT id, name, slug, parent_id FROM job_categories WHERE id = $1;

-- name: JobSummaries :many
-- Display data of live jobs for Chat (GetJobSummaries, S11, ADR-0023).
-- AI also reads the skills and visibility (skill gap against a job, S13).
SELECT j.id, j.organization_id, j.title, j.slug, j.status, j.required_skills, j.nice_to_have_skills, j.visibility,
       j.audience_organization_id,
       (j.status = 'active' AND j.moderation_status <> 'rejected'
        AND EXISTS (SELECT 1 FROM organizations o WHERE o.id = j.organization_id AND o.deleted_at IS NULL))::boolean AS listed
FROM jobs j
WHERE j.id = ANY(@ids::uuid[]) AND j.deleted_at IS NULL;
