-- Student affiliations (ERD §5.10, FR-801, FR-803, FR-804, ADR-0022).

-- name: ListProfileAffiliations :many
SELECT * FROM student_affiliations
WHERE profile_id = @profile_id
ORDER BY created_at DESC, id DESC;

-- name: CountProfileAffiliations :one
SELECT count(*) FROM student_affiliations WHERE profile_id = @profile_id;

-- name: ProfileAffiliationByNumber :one
SELECT * FROM student_affiliations
WHERE profile_id = @profile_id AND campus_organization_id = @campus_organization_id AND student_number = @student_number
FOR UPDATE;

-- name: OpenAffiliationExists :one
SELECT EXISTS (
    SELECT 1 FROM student_affiliations
    WHERE profile_id = @profile_id AND campus_organization_id = @campus_organization_id
      AND status IN ('pending', 'verified'));

-- name: InsertAffiliation :exec
INSERT INTO student_affiliations (id, profile_id, campus_organization_id, student_number, academic_email, evidence_url,
    status, created_at, updated_at)
VALUES (@id, @profile_id, @campus_organization_id, @student_number, @academic_email, @evidence_url,
    'pending', @created_at, @created_at);

-- name: ReopenAffiliation :exec
-- A rejected request sent again with the same student number: a new
-- request, so it is dated (and queued) from now.
UPDATE student_affiliations
SET status = 'pending', academic_email = @academic_email, evidence_url = @evidence_url,
    verified_by = NULL, verified_at = NULL, rejection_reason = NULL,
    created_at = @updated_at, updated_at = @updated_at
WHERE id = @id AND status = 'rejected';

-- name: CampusAffiliation :one
-- One affiliation of a campus, locked for a decision.
SELECT * FROM student_affiliations
WHERE id = @id AND campus_organization_id = @campus_organization_id
FOR UPDATE;

-- name: DecideAffiliation :exec
UPDATE student_affiliations
SET status = @status, verified_by = @verified_by, verified_at = @verified_at,
    rejection_reason = @rejection_reason, updated_at = @verified_at
WHERE id = @id AND status = 'pending';

-- name: CountCampusAffiliations :many
SELECT status, count(*) AS n FROM student_affiliations
WHERE campus_organization_id = @campus_organization_id
GROUP BY status;

-- name: ListCampusAffiliations :many
-- The campus list joined with the student's display data. The pending
-- queue is oldest first; other lists are newest first.
SELECT a.id, a.campus_organization_id, a.student_number, a.academic_email, a.evidence_url, a.status,
       a.verified_at, a.rejection_reason, a.created_at,
       p.user_id, p.full_name, p.avatar_url,
       count(*) OVER () AS total
FROM student_affiliations a
JOIN profiles p ON p.id = a.profile_id
WHERE a.campus_organization_id = @campus_organization_id
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status)::text)
  AND (@q::text = '' OR p.full_name ILIKE '%' || @q::text || '%' OR a.student_number ILIKE @q::text || '%')
ORDER BY CASE WHEN sqlc.narg(status)::text = 'pending' THEN a.created_at END ASC,
         a.created_at DESC, a.id DESC
LIMIT @page_limit OFFSET @page_offset;

-- name: CountCampusAffiliationsFiltered :one
SELECT count(*)
FROM student_affiliations a
JOIN profiles p ON p.id = a.profile_id
WHERE a.campus_organization_id = @campus_organization_id
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status)::text)
  AND (@q::text = '' OR p.full_name ILIKE '%' || @q::text || '%' OR a.student_number ILIKE @q::text || '%');

-- name: CampusStudentRow :one
SELECT a.id, a.campus_organization_id, a.student_number, a.academic_email, a.evidence_url, a.status,
       a.verified_at, a.rejection_reason, a.created_at,
       p.user_id, p.full_name, p.avatar_url
FROM student_affiliations a
JOIN profiles p ON p.id = a.profile_id
WHERE a.id = @id AND a.campus_organization_id = @campus_organization_id;

-- name: VerifiedCampusesOfUser :many
-- FR-802, FR-804: the campuses that verified a user, oldest first.
SELECT a.campus_organization_id, a.verified_at
FROM student_affiliations a
JOIN profiles p ON p.id = a.profile_id
WHERE p.user_id = @user_id AND a.status = 'verified'
ORDER BY a.verified_at, a.campus_organization_id;

-- name: CampusStudentIDs :many
-- FR-801, FR-805: users with a verified affiliation to a campus, keyset by
-- user id.
SELECT DISTINCT p.user_id
FROM student_affiliations a
JOIN profiles p ON p.id = a.profile_id
WHERE a.campus_organization_id = @campus_organization_id AND a.status = 'verified'
  AND p.user_id > @after
ORDER BY p.user_id
LIMIT @page_limit;

-- name: AffiliationsWithDueEvidence :many
-- ERD §15.3: evidence of affiliations decided before the cutoff.
SELECT id, evidence_url FROM student_affiliations
WHERE evidence_url IS NOT NULL AND status <> 'pending' AND verified_at < @cutoff
ORDER BY verified_at
LIMIT @page_limit;

-- name: ClearAffiliationEvidence :exec
-- Only the key the sweep deleted: a request reopened meanwhile keeps its new
-- evidence.
UPDATE student_affiliations SET evidence_url = NULL WHERE id = @id AND evidence_url = @evidence_url;
