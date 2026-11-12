-- Final verification status 'failed' (ADR-0026 §6): User rejected
-- MarkUserSkillVerified with a non-retryable code (AlreadyExists,
-- InvalidArgument, PermissionDenied, ...), so the badge is not retried.

-- +goose Up
ALTER TABLE skill_badges DROP CONSTRAINT skill_badges_verification_status_check;
ALTER TABLE skill_badges ADD CONSTRAINT skill_badges_verification_status_check
    CHECK (verification_status IN ('pending', 'verified', 'skill_missing', 'failed'));

-- +goose Down
-- A failed badge goes back to pending, which the verification retry picks up.
UPDATE skill_badges SET verification_status = 'pending' WHERE verification_status = 'failed';
ALTER TABLE skill_badges DROP CONSTRAINT skill_badges_verification_status_check;
ALTER TABLE skill_badges ADD CONSTRAINT skill_badges_verification_status_check
    CHECK (verification_status IN ('pending', 'verified', 'skill_missing'));
