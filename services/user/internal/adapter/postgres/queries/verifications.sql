-- MarkUserSkillVerified ledger (ERD §5.6) and user skill verification
-- (ERD §5.5; S14, ADR-0026 §7).

-- name: VerificationRequestByKey :one
SELECT * FROM skill_verification_requests WHERE idempotency_key = @idempotency_key;

-- name: VerificationRequestExists :one
SELECT EXISTS (SELECT 1 FROM skill_verification_requests WHERE assessment_id = @assessment_id);

-- name: InsertVerificationRequest :exec
INSERT INTO skill_verification_requests (user_skill_id, assessment_id, idempotency_key, request_hash, score, verified, created_at)
VALUES (@user_skill_id, @assessment_id, @idempotency_key, @request_hash, @score, @verified, @created_at);

-- name: UserSkillBySkillForUpdate :one
SELECT id FROM user_skills WHERE profile_id = @profile_id AND skill_id = @skill_id FOR UPDATE;

-- name: VerifyUserSkill :exec
UPDATE user_skills
SET verified = true, verified_at = @verified_at, verification_reference_id = @reference_id,
    verification_score = @score, verification_idempotency_key = @idempotency_key, updated_at = @verified_at
WHERE id = @id;
