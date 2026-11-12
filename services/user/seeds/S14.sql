-- S14 demo skill verification. DEV ONLY. The S1 demo seeker
-- (seeker@findme.local, user 01990000-0000-7000-8000-000000000001) passed
-- the AI assessment 01900000-0000-7000-8000-000000001401 (AI seed S14.sql)
-- for the S2 skill "Go" (stable id 01990000-0000-7000-8000-000000001303)
-- with score 85, as MarkUserSkillVerified would record it (ADR-0026 §7):
-- the ledger row and the verification on the user skill, so the public
-- profile shows a skill badge (FR-638). request_hash is
-- sha256('<user_id>|<skill_id>|<assessment_id>|85'). A database whose "Go"
-- skill has a random id (seeded before S13) gets nothing; reset it.
-- Idempotent: an existing ledger row or verification is left as it is.
INSERT INTO skill_verification_requests (id, user_skill_id, assessment_id, idempotency_key, request_hash, score,
                                         verified, created_at)
SELECT '01990000-0000-7000-8000-000000001401'::uuid, us.id, '01900000-0000-7000-8000-000000001401'::uuid,
       'assessment:01900000-0000-7000-8000-000000001401',
       '90be05d3fc6b6b1c77961d0716412a330fd0619dcd88bb7a8b4034fd9e99d65f', 85, true,
       TIMESTAMPTZ '2026-11-12 08:00:00+00'
FROM user_skills us
JOIN profiles p ON p.id = us.profile_id
WHERE p.user_id = '01990000-0000-7000-8000-000000000001'
  AND us.skill_id = '01990000-0000-7000-8000-000000001303'
ON CONFLICT DO NOTHING;

UPDATE user_skills us
SET verified = true, verified_at = r.created_at, verification_reference_id = r.assessment_id,
    verification_score = r.score, verification_idempotency_key = r.idempotency_key, updated_at = r.created_at
FROM skill_verification_requests r
WHERE r.user_skill_id = us.id
  AND r.idempotency_key = 'assessment:01900000-0000-7000-8000-000000001401'
  AND NOT us.verified;
