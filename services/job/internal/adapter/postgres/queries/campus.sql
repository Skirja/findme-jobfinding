-- Campus integration (API.md §6.1, §6.3, FR-801, FR-802, FR-805; slice
-- S10, ADR-0022): the public campus directory and the statistics of a
-- campus's verified students. The student ids come from User
-- (ListCampusStudentIds); only this schema is read here.

-- name: CampusMemberOrganization :one
-- The live organization of a member, with its type.
SELECT o.id, o.type
FROM organization_members m
JOIN organizations o ON o.id = m.organization_id AND o.deleted_at IS NULL
WHERE m.user_id = $1;

-- name: ListCampuses :many
-- Live campus organizations by name; q matches a substring of the name or
-- a word of it with typos (trigram word similarity).
SELECT o.id, o.name, o.slug, o.logo_url, o.verification_status, count(*) OVER () AS total
FROM organizations o
WHERE o.type = 'campus' AND o.deleted_at IS NULL
  AND (sqlc.arg(q)::text = ''
       OR o.name ILIKE '%' || sqlc.arg(pattern)::text || '%'
       OR word_similarity(sqlc.arg(q)::text, o.name) >= 0.5)
ORDER BY o.name, o.id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountCampuses :one
SELECT count(*)
FROM organizations o
WHERE o.type = 'campus' AND o.deleted_at IS NULL
  AND (sqlc.arg(q)::text = ''
       OR o.name ILIKE '%' || sqlc.arg(pattern)::text || '%'
       OR word_similarity(sqlc.arg(q)::text, o.name) >= 0.5);

-- name: CampusApplicationsByStatus :many
-- FR-801: the applications of the students, by status, applied within
-- [from, to).
SELECT a.status, count(*) AS n
FROM applications a
WHERE a.user_id = ANY (sqlc.arg(user_ids)::uuid[])
  AND (sqlc.narg(applied_from)::timestamptz IS NULL OR a.applied_at >= sqlc.narg(applied_from)::timestamptz)
  AND (sqlc.narg(applied_to)::timestamptz IS NULL OR a.applied_at < sqlc.narg(applied_to)::timestamptz)
GROUP BY a.status;

-- name: CampusStudentApplicationCounts :one
-- FR-801, FR-805: how many students applied at all, to an internship, and
-- hold an offered internship, within [from, to).
SELECT count(DISTINCT a.user_id) AS applying,
       count(DISTINCT a.user_id) FILTER (WHERE j.employment_type = 'internship') AS internship_total,
       count(DISTINCT a.user_id) FILTER (WHERE j.employment_type = 'internship' AND a.status = 'offered') AS internship_active
FROM applications a
JOIN jobs j ON j.id = a.job_id
WHERE a.user_id = ANY (sqlc.arg(user_ids)::uuid[])
  AND (sqlc.narg(applied_from)::timestamptz IS NULL OR a.applied_at >= sqlc.narg(applied_from)::timestamptz)
  AND (sqlc.narg(applied_to)::timestamptz IS NULL OR a.applied_at < sqlc.narg(applied_to)::timestamptz);

-- name: CampusOnlyJobsActive :one
-- FR-802: active campus_only jobs aimed at the campus, by any organization.
SELECT count(*)
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.visibility = 'campus_only' AND j.audience_organization_id = sqlc.arg(campus_id)::uuid
  AND j.status = 'active' AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date);
