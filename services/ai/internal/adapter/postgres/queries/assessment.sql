-- Skill assessments and badges (ERD §9.3–9.4, FR-631–FR-638, ADR-0026).

-- name: UpsertSkillAssessments :exec
INSERT INTO skill_assessments (user_id, skill_id, title)
SELECT @user_id::uuid, unnest(@skill_ids::uuid[]), unnest(@titles::text[])
ON CONFLICT (user_id, skill_id) DO UPDATE SET title = EXCLUDED.title
WHERE skill_assessments.title <> EXCLUDED.title;

-- name: ListSkillAssessments :many
SELECT id, user_id, skill_id, title, questions, score, best_score, passed, max_attempts, attempts_used,
       session_id, started_at, expires_at, completed_at
FROM skill_assessments
WHERE user_id = @user_id AND skill_id = ANY(@skill_ids::uuid[]);

-- name: GetSkillAssessment :one
SELECT id, user_id, skill_id, title, questions, score, best_score, passed, max_attempts, attempts_used,
       session_id, started_at, expires_at, completed_at
FROM skill_assessments
WHERE id = @id AND user_id = @user_id;

-- name: OpenAssessmentSession :execrows
-- Opens a session and uses an attempt, only while the row is still in the
-- state the caller read: not passed, the same attempts, no open session.
UPDATE skill_assessments
SET session_id = @session_id, questions = @questions, started_at = @started_at, expires_at = @expires_at,
    completed_at = NULL, attempts_used = attempts_used + 1
WHERE id = @id AND user_id = @user_id AND NOT passed AND attempts_used = @attempts_used
  AND attempts_used < max_attempts AND (session_id IS NULL OR expires_at <= @now);

-- name: ExpireAssessmentSession :execrows
UPDATE skill_assessments
SET session_id = NULL, expires_at = NULL, completed_at = @completed_at
WHERE id = @id AND user_id = @user_id AND session_id = @session_id;

-- name: GradeAssessmentSession :one
UPDATE skill_assessments
SET session_id = NULL, expires_at = NULL, completed_at = @completed_at, score = @score,
    best_score = GREATEST(COALESCE(best_score, @score), @score), passed = @passed
WHERE id = @id AND user_id = @user_id AND session_id = @session_id
RETURNING attempts_used, max_attempts;

-- name: InsertSkillBadge :exec
INSERT INTO skill_badges (id, assessment_id, user_id, skill_id, score, verification_status, issued_at)
VALUES (@id, @assessment_id, @user_id, @skill_id, @score, @verification_status, @issued_at);

-- name: SetSkillBadgeVerification :exec
UPDATE skill_badges SET verification_status = @verification_status WHERE id = @id;

-- name: GetAssessmentSkillBadge :one
SELECT id, assessment_id, user_id, skill_id, score, verification_status, issued_at
FROM skill_badges
WHERE assessment_id = @assessment_id AND user_id = @user_id;

-- name: ListPendingSkillBadges :many
SELECT id, assessment_id, user_id, skill_id, score, verification_status, issued_at
FROM skill_badges
WHERE verification_status = 'pending'
ORDER BY issued_at, id
LIMIT @lim;

-- name: ListSkillBadges :many
-- The assessment title is the skill name at the time it was listed, a
-- fallback when User cannot name the skill.
SELECT b.id, b.assessment_id, b.user_id, b.skill_id, b.score, b.verification_status, b.issued_at, a.title
FROM skill_badges b
JOIN skill_assessments a ON a.id = b.assessment_id
WHERE b.user_id = @user_id
ORDER BY b.issued_at DESC, b.id DESC;

-- name: DeleteUserSkillBadges :exec
DELETE FROM skill_badges WHERE user_id = @user_id;

-- name: DeleteUserSkillAssessments :exec
DELETE FROM skill_assessments WHERE user_id = @user_id;
