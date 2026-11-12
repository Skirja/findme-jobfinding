-- S14 demo skill assessment and badge. DEV ONLY. The S1 demo seeker
-- (seeker@findme.local, user 01990000-0000-7000-8000-000000000001) passed
-- the assessment of the S2 skill "Go" (stable id
-- 01990000-0000-7000-8000-000000001303) on the first attempt with score 85,
-- and its badge is verified: the User seed S14.sql records the same
-- verification (verification_reference_id = this assessment id), so the
-- badge, the verified profile skill and the public profile agree
-- (ADR-0026 §4, §6–§8). The seed bypasses the outbox, so no
-- findme.skill.badge_issued.v1 is emitted. The questions of the closed
-- session are not kept.
-- Idempotent: existing rows are left as they are.
INSERT INTO skill_assessments (id, user_id, skill_id, title, questions, score, best_score, passed, max_attempts,
                               attempts_used, started_at, completed_at, created_at)
VALUES ('01900000-0000-7000-8000-000000001401', '01990000-0000-7000-8000-000000000001',
        '01990000-0000-7000-8000-000000001303', 'Go', '[]', 85, 85, true, 3, 1,
        TIMESTAMPTZ '2026-11-12 07:50:00+00', TIMESTAMPTZ '2026-11-12 08:00:00+00',
        TIMESTAMPTZ '2026-11-12 07:45:00+00')
ON CONFLICT DO NOTHING;

INSERT INTO skill_badges (id, assessment_id, user_id, skill_id, score, verification_status, issued_at, created_at)
SELECT '01900000-0000-7000-8000-000000001402', a.id, a.user_id, a.skill_id, 85, 'verified',
       TIMESTAMPTZ '2026-11-12 08:00:00+00', TIMESTAMPTZ '2026-11-12 08:00:00+00'
FROM skill_assessments a
WHERE a.id = '01900000-0000-7000-8000-000000001401' AND a.passed
ON CONFLICT DO NOTHING;
