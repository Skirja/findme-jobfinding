-- Application queries (ERD §6.5, §6.6; slice S8, ADR-0020). Applications
-- are read by their applicant or through the organization of their job;
-- the applicant projection is joined, never another schema.

-- name: ApplyTarget :one
-- A job that accepts applications on today: the S7 public set (ADR-0019),
-- and campus_only jobs, which the use case opens to verified students of
-- the audience campus only (S10, ADR-0022).
-- It takes no lock: the use case reads it before copying the resume, and
-- CountApplication checks the same rule again under the row lock as the
-- last statement of the apply.
SELECT j.id, j.organization_id, j.title, o.name AS organization_name, o.owner_user_id, j.audience_organization_id
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.id = sqlc.arg(id) AND j.status = 'active' AND j.deleted_at IS NULL
  AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date);

-- name: InsertApplication :exec
INSERT INTO applications (
    id, job_id, user_id, status, cover_letter, resume_id, resume_object_key, resume_file_name,
    resume_content_type, resume_checksum_sha256, resume_url, answers, idempotency_key,
    idempotency_request_hash, applied_at, status_updated_at, created_at, updated_at
) VALUES (
    $1, $2, $3, 'submitted', $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $14, $14, $14
);

-- name: ApplicationOf :one
SELECT id, job_id, user_id, status, cover_letter, resume_id, resume_object_key, resume_file_name, resume_content_type, resume_checksum_sha256, answers, idempotency_key, idempotency_request_hash, applied_at, status_updated_at
FROM applications WHERE job_id = $1 AND user_id = $2;

-- name: CountApplication :execrows
-- Adds one to application_count if the job still accepts applications on
-- today (the ApplyTarget rule); no row means it closed or went away meanwhile.
-- Its row lock keeps the job from closing or being deleted until the apply
-- commits and serializes the applies of one job. It is the last statement of
-- the apply, so the lock is held only for this update and the commit
-- (NFR-410, NFR-102; ADR-0035).
UPDATE jobs j SET application_count = j.application_count + 1
FROM organizations o
WHERE j.id = sqlc.arg(id) AND o.id = j.organization_id AND o.deleted_at IS NULL
  AND j.status = 'active' AND j.deleted_at IS NULL
  AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date);

-- name: SeekerApplications :many
-- FR-334: the seeker's applications with their job, newest first by the
-- chosen time.
SELECT a.id, a.job_id, a.user_id, a.status, a.cover_letter, a.resume_id, a.resume_object_key, a.resume_file_name, a.resume_content_type, a.resume_checksum_sha256, a.answers, a.idempotency_key, a.idempotency_request_hash, a.applied_at, a.status_updated_at,
       j.slug AS job_slug, j.title AS job_title, j.status AS job_status,
       o.id AS org_id, o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key,
       count(*) OVER () AS total
FROM applications a
JOIN jobs j ON j.id = a.job_id
JOIN organizations o ON o.id = j.organization_id
WHERE a.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status)::text)
  AND (sqlc.narg(job_id)::uuid IS NULL OR a.job_id = sqlc.narg(job_id)::uuid)
ORDER BY
    CASE WHEN sqlc.arg(by_status_update)::boolean THEN a.status_updated_at END DESC,
    a.applied_at DESC, a.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: SeekerApplication :one
SELECT a.id, a.job_id, a.user_id, a.status, a.cover_letter, a.resume_id, a.resume_object_key, a.resume_file_name, a.resume_content_type, a.resume_checksum_sha256, a.answers, a.idempotency_key, a.idempotency_request_hash, a.applied_at, a.status_updated_at,
       j.slug AS job_slug, j.title AS job_title, j.status AS job_status,
       o.id AS org_id, o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key
FROM applications a
JOIN jobs j ON j.id = a.job_id
JOIN organizations o ON o.id = j.organization_id
WHERE a.id = $1 AND a.user_id = $2;

-- name: ApplicationResumeAccess :one
SELECT a.id, a.job_id, a.user_id, a.status, a.cover_letter, a.resume_id, a.resume_object_key, a.resume_file_name, a.resume_content_type, a.resume_checksum_sha256, a.answers, a.idempotency_key, a.idempotency_request_hash, a.applied_at, a.status_updated_at,
       j.organization_id
FROM applications a
JOIN jobs j ON j.id = a.job_id
WHERE a.id = $1;

-- name: JobOfOrganization :one
SELECT id FROM jobs WHERE id = $1 AND organization_id = $2 AND deleted_at IS NULL;

-- name: Applicants :many
-- FR-336, FR-340: filtering and sorting run on the projection before the
-- page is cut; applicants without a projection row have no skills, no
-- score and no badges.
SELECT a.id, a.job_id, a.user_id, a.status, a.cover_letter, a.resume_id, a.resume_object_key, a.resume_file_name, a.resume_content_type, a.resume_checksum_sha256, a.answers, a.idempotency_key, a.idempotency_request_hash, a.applied_at, a.status_updated_at,
       p.ats_score, coalesce(p.skill_badges, '[]'::jsonb)::jsonb AS skill_badges,
       count(*) OVER () AS total
FROM applications a
LEFT JOIN applicant_search_projection p ON p.user_id = a.user_id
WHERE a.job_id = sqlc.arg(job_id)
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status)::text)
  AND (sqlc.narg(skill_id)::text IS NULL OR p.skill_ids @> jsonb_build_array(sqlc.narg(skill_id)::text))
  AND (sqlc.narg(min_ats_score)::int IS NULL OR p.ats_score >= sqlc.narg(min_ats_score)::int)
  AND (sqlc.narg(badge_skill_id)::text IS NULL
       OR p.skill_badges @> jsonb_build_array(jsonb_build_object('skill_id', sqlc.narg(badge_skill_id)::text)))
ORDER BY
    CASE WHEN sqlc.arg(by_ats_score)::boolean THEN p.ats_score END DESC NULLS LAST,
    a.applied_at DESC, a.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: LockOrgApplications :many
-- The applications among ids whose job belongs to the organization, locked
-- in id order so concurrent bulk changes cannot deadlock.
SELECT a.id, a.job_id, a.user_id, a.status, a.cover_letter, a.resume_id, a.resume_object_key, a.resume_file_name, a.resume_content_type, a.resume_checksum_sha256, a.answers, a.idempotency_key, a.idempotency_request_hash, a.applied_at, a.status_updated_at,
       j.title AS job_title, o.name AS org_name
FROM applications a
JOIN jobs j ON j.id = a.job_id
JOIN organizations o ON o.id = j.organization_id
WHERE a.id = ANY (sqlc.arg(ids)::uuid[]) AND j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL
ORDER BY a.id
FOR UPDATE OF a;

-- name: SetApplicationStatus :exec
UPDATE applications SET status = $2, status_updated_at = $3, updated_at = $3 WHERE id = $1;

-- name: ApplySkillProfile :execrows
-- ERD §12.3: applied only when the event's profile_version is newer.
INSERT INTO applicant_search_projection (user_id, skill_ids, verified_skill_ids, profile_version, profile_source_event_id, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO UPDATE SET
    skill_ids = EXCLUDED.skill_ids,
    verified_skill_ids = EXCLUDED.verified_skill_ids,
    profile_version = EXCLUDED.profile_version,
    profile_source_event_id = EXCLUDED.profile_source_event_id,
    updated_at = EXCLUDED.updated_at
WHERE applicant_search_projection.profile_version < EXCLUDED.profile_version;

-- name: ApplyResumeAnalysis :execrows
-- ADR-0026 §9: applied only when the analysis is newer than the stored one;
-- the skill and badge columns stay as they are.
INSERT INTO applicant_search_projection (user_id, latest_resume_id, ats_score, ats_analyzed_at, analysis_source_event_id, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO UPDATE SET
    latest_resume_id = EXCLUDED.latest_resume_id,
    ats_score = EXCLUDED.ats_score,
    ats_analyzed_at = EXCLUDED.ats_analyzed_at,
    analysis_source_event_id = EXCLUDED.analysis_source_event_id,
    updated_at = EXCLUDED.updated_at
WHERE applicant_search_projection.ats_analyzed_at IS NULL
   OR applicant_search_projection.ats_analyzed_at < EXCLUDED.ats_analyzed_at;

-- name: ApplySkillBadge :execrows
-- ADR-0026 §9: the badge replaces the entry of the same skill_id, so the
-- array keeps one badge per skill; the other entries keep their order. A
-- deleted user's tombstone (talent_version the largest bigint, S16) takes
-- no badge.
INSERT INTO applicant_search_projection (user_id, skill_badges, badge_source_event_id, updated_at)
VALUES (sqlc.arg(user_id), jsonb_build_array(sqlc.arg(badge)::jsonb), sqlc.arg(badge_source_event_id), sqlc.arg(updated_at))
ON CONFLICT (user_id) DO UPDATE SET
    skill_badges = coalesce((
        SELECT jsonb_agg(b.entry ORDER BY b.ord)
        FROM jsonb_array_elements(applicant_search_projection.skill_badges) WITH ORDINALITY AS b(entry, ord)
        WHERE b.entry->>'skill_id' IS DISTINCT FROM EXCLUDED.skill_badges->0->>'skill_id'
    ), '[]'::jsonb) || EXCLUDED.skill_badges,
    badge_source_event_id = EXCLUDED.badge_source_event_id,
    updated_at = EXCLUDED.updated_at
WHERE applicant_search_projection.talent_version < 9223372036854775807;

-- name: ListingStats :many
-- Listing analytics: one row per published job of the organization, with
-- its applications in the date range, its offers and their summed days
-- from apply to offer (the mean is computed by the caller).
SELECT j.id, j.title, j.view_count,
       count(a.id) AS applications,
       count(a.id) FILTER (WHERE a.status = 'offered') AS offers,
       coalesce(sum(EXTRACT(EPOCH FROM (a.status_updated_at - a.applied_at)) / 86400.0)
           FILTER (WHERE a.status = 'offered'), 0)::float8 AS offer_days
FROM jobs j
LEFT JOIN applications a ON a.job_id = j.id
    AND (sqlc.narg(from_date)::date IS NULL OR a.applied_at >= sqlc.narg(from_date)::date)
    AND (sqlc.narg(to_date)::date IS NULL OR a.applied_at < sqlc.narg(to_date)::date + 1)
WHERE j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL AND j.status <> 'draft'
  AND (sqlc.narg(job_id)::uuid IS NULL OR j.id = sqlc.narg(job_id)::uuid)
GROUP BY j.id
ORDER BY j.posted_at DESC NULLS LAST, j.id DESC;

-- name: FunnelByStatus :many
SELECT a.status, count(*) AS n
FROM applications a
JOIN jobs j ON j.id = a.job_id
WHERE j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL
  AND (sqlc.narg(from_date)::date IS NULL OR a.applied_at >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR a.applied_at < sqlc.narg(to_date)::date + 1)
GROUP BY a.status;

-- name: FunnelOffers :one
-- The offers in the range and their summed days from apply to offer.
SELECT count(*) AS offers,
       coalesce(sum(EXTRACT(EPOCH FROM (a.status_updated_at - a.applied_at)) / 86400.0), 0)::float8 AS offer_days
FROM applications a
JOIN jobs j ON j.id = a.job_id
WHERE j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL AND a.status = 'offered'
  AND (sqlc.narg(from_date)::date IS NULL OR a.applied_at >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR a.applied_at < sqlc.narg(to_date)::date + 1);

-- name: OrganizationTotals :one
SELECT
    (SELECT count(*) FROM jobs j WHERE j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL) AS total_jobs,
    (SELECT count(*) FROM jobs j WHERE j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL AND j.status = 'active') AS active_jobs,
    (SELECT count(*) FROM applications a JOIN jobs j ON j.id = a.job_id
     WHERE j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL) AS total_applications;

-- name: ReferencedSnapshotKeys :many
-- The resume copies among keys an application refers to (orphan sweep).
SELECT resume_object_key FROM applications WHERE resume_object_key = ANY (sqlc.arg(keys)::text[]);

-- name: SeekerApplicationRefs :many
-- GetApplications for AI (FR-601): every job the seeker applied to.
SELECT id, job_id, status, applied_at FROM applications WHERE user_id = $1 ORDER BY applied_at DESC;
