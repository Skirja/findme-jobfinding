-- Talent pool and candidate invitations (API.md §6.13, ERD §6.6–6.7,
-- FR-361..FR-363; slice S16, ADR-0028). Only projection rows with
-- talent_visible (the seeker opted in) are searchable or invitable.

-- name: SearchTalent :many
-- FR-361: every filter given must match; sorted by ATS score (nulls last),
-- then the most recently updated row. q is a LIKE pattern escaped by the
-- caller (backslash escapes).
SELECT p.user_id, p.ats_score, count(*) OVER () AS total
FROM applicant_search_projection p
WHERE p.talent_visible
  AND (sqlc.narg(q)::text IS NULL
       OR p.full_name ILIKE '%' || sqlc.narg(q)::text || '%'
       OR p.headline ILIKE '%' || sqlc.narg(q)::text || '%')
  AND (sqlc.narg(skill_id)::text IS NULL OR p.skill_ids @> jsonb_build_array(sqlc.narg(skill_id)::text))
  AND (sqlc.narg(badge_skill_id)::text IS NULL
       OR p.skill_badges @> jsonb_build_array(jsonb_build_object('skill_id', sqlc.narg(badge_skill_id)::text)))
  AND (sqlc.narg(min_ats_score)::int IS NULL OR p.ats_score >= sqlc.narg(min_ats_score)::int)
  AND (sqlc.narg(location_city)::text IS NULL OR lower(p.location_city) = lower(sqlc.narg(location_city)::text))
  AND (sqlc.narg(employment_type)::text IS NULL OR p.employment_types @> jsonb_build_array(sqlc.narg(employment_type)::text))
  AND (sqlc.narg(experience_level)::text IS NULL OR p.experience_levels @> jsonb_build_array(sqlc.narg(experience_level)::text))
ORDER BY p.ats_score DESC NULLS LAST, p.updated_at DESC, p.user_id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: TalentVisible :one
-- FOR SHARE keeps a concurrent opt-out from committing before the
-- invitation does.
SELECT talent_visible FROM applicant_search_projection WHERE user_id = $1 FOR SHARE;

-- name: InviteTarget :one
-- A live job of the organization; open tells whether it accepts
-- applications on today (the ApplyTarget rule of S8).
SELECT j.id, j.audience_organization_id,
       (j.status = 'active' AND j.moderation_status <> 'rejected'
        AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date))::boolean AS open
FROM jobs j
WHERE j.id = sqlc.arg(id) AND j.organization_id = sqlc.arg(organization_id) AND j.deleted_at IS NULL
FOR SHARE OF j;

-- name: InsertCandidateInvitation :one
-- FR-362: idempotent per organization, candidate and job; a repeat
-- inserts nothing (no row).
INSERT INTO candidate_invitations (id, organization_id, user_id, job_id, message, status, created_at, expires_at)
VALUES ($1, $2, $3, $4, $5, 'sent', $6, $7)
ON CONFLICT (organization_id, user_id, job_id) DO NOTHING
RETURNING id, organization_id, user_id, job_id, message, status, created_at, expires_at;

-- name: RenewCandidateInvitation :execrows
-- ADR-0028: an invitation that expired unanswered is sent again with a new
-- message and expiry; anything else changes nothing.
UPDATE candidate_invitations
SET status = 'sent', message = $2, created_at = $3, expires_at = $4, responded_at = NULL
WHERE id = $1 AND status = 'sent' AND expires_at <= $3;

-- name: CandidateInvitationOf :one
SELECT id, organization_id, user_id, job_id, message, status, created_at, expires_at
FROM candidate_invitations
WHERE organization_id = $1 AND user_id = $2 AND job_id = $3;

-- name: SeekerInvitations :many
-- The seeker's invitations to live jobs (not deleted, not rejected by
-- moderation) of live organizations, newest first, with whether the seeker
-- applied to the job.
SELECT i.id, i.organization_id, i.user_id, i.job_id, i.message, i.status, i.created_at, i.expires_at,
       j.slug AS job_slug, j.title AS job_title, j.status AS job_status, j.application_deadline AS job_deadline,
       o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key,
       EXISTS (SELECT 1 FROM applications a WHERE a.job_id = i.job_id AND a.user_id = i.user_id)::boolean AS applied,
       count(*) OVER () AS total
FROM candidate_invitations i
JOIN jobs j ON j.id = i.job_id AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
JOIN organizations o ON o.id = i.organization_id AND o.deleted_at IS NULL
WHERE i.user_id = sqlc.arg(user_id)
ORDER BY i.created_at DESC, i.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: SeekerInvitation :one
SELECT i.id, i.organization_id, i.user_id, i.job_id, i.message, i.status, i.created_at, i.expires_at,
       j.slug AS job_slug, j.title AS job_title, j.status AS job_status, j.application_deadline AS job_deadline,
       o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key,
       EXISTS (SELECT 1 FROM applications a WHERE a.job_id = i.job_id AND a.user_id = i.user_id)::boolean AS applied
FROM candidate_invitations i
JOIN jobs j ON j.id = i.job_id AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
JOIN organizations o ON o.id = i.organization_id AND o.deleted_at IS NULL
WHERE i.id = $1 AND i.user_id = $2;

-- name: LockSeekerInvitation :one
SELECT i.id, i.organization_id, i.user_id, i.job_id, i.message, i.status, i.created_at, i.expires_at
FROM candidate_invitations i
JOIN jobs j ON j.id = i.job_id AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
JOIN organizations o ON o.id = i.organization_id AND o.deleted_at IS NULL
WHERE i.id = $1 AND i.user_id = $2
FOR UPDATE OF i;

-- name: SetCandidateInvitationStatus :exec
UPDATE candidate_invitations SET status = $2, responded_at = $3 WHERE id = $1;

-- name: ApplyTalentProfile :execrows
-- ERD §12.3: applied only when the event's profile_version is newer than
-- the stored talent version; the skill, analysis and badge columns stay.
INSERT INTO applicant_search_projection (user_id, talent_visible, full_name, headline, location_city, employment_types,
                                         experience_levels, talent_version, talent_source_event_id, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (user_id) DO UPDATE SET
    talent_visible = EXCLUDED.talent_visible,
    full_name = EXCLUDED.full_name,
    headline = EXCLUDED.headline,
    location_city = EXCLUDED.location_city,
    employment_types = EXCLUDED.employment_types,
    experience_levels = EXCLUDED.experience_levels,
    talent_version = EXCLUDED.talent_version,
    talent_source_event_id = EXCLUDED.talent_source_event_id,
    updated_at = EXCLUDED.updated_at
WHERE applicant_search_projection.talent_version < EXCLUDED.talent_version;

-- name: TombstoneApplicantProjection :exec
-- findme.user.deleted.v1 (ERD §12.3, ADR-0028): the deleted user leaves
-- every search. The row stays as an empty tombstone whose versions are at
-- their end (talent_version and profile_version the largest bigint,
-- ats_analyzed_at infinity), so a talent, skill or analysis event still in
-- flight from before the deletion cannot bring the user back; ApplySkillBadge
-- skips a row whose talent_version is the largest bigint.
INSERT INTO applicant_search_projection (user_id, profile_version, ats_analyzed_at, talent_version, updated_at)
VALUES ($1, 9223372036854775807, 'infinity', 9223372036854775807, $2)
ON CONFLICT (user_id) DO UPDATE SET
    skill_ids = '[]', verified_skill_ids = '[]', latest_resume_id = NULL, ats_score = NULL,
    ats_analyzed_at = EXCLUDED.ats_analyzed_at, profile_version = EXCLUDED.profile_version,
    skill_badges = '[]', talent_visible = false, full_name = NULL, headline = NULL, location_city = NULL,
    employment_types = '[]', experience_levels = '[]', talent_version = EXCLUDED.talent_version,
    updated_at = EXCLUDED.updated_at;

-- name: DeleteCandidateInvitationsOfUser :exec
DELETE FROM candidate_invitations WHERE user_id = $1;
