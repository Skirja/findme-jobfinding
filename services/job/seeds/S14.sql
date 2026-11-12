-- S14 demo applicant AI signals. DEV ONLY. The S1 demo seeker
-- (seeker@findme.local, user 01990000-0000-7000-8000-000000000001), who
-- applied in S8.sql, has an ATS score of 78 for the S8 resume and the AI
-- badge 01900000-0000-7000-8000-000000001402 of the S2 skill "Go" (stable
-- id 01990000-0000-7000-8000-000000001303, score 85), the badge of the AI
-- seed S14.sql, as the job-applicant-ai consumer would store them
-- (ADR-0026 §9). The employer pipeline then shows the score and the badge.
-- The seed bypasses the events, so the source event ids stay empty.
-- Idempotent: a newer analysis and an existing badge of the skill are kept.
INSERT INTO applicant_search_projection (user_id, latest_resume_id, ats_score, ats_analyzed_at, updated_at)
VALUES ('01990000-0000-7000-8000-000000000001', '01990000-0000-7000-8000-000000000802', 78,
        TIMESTAMPTZ '2026-11-12 07:30:00+00', now())
ON CONFLICT (user_id) DO UPDATE SET
    latest_resume_id = EXCLUDED.latest_resume_id,
    ats_score = EXCLUDED.ats_score,
    ats_analyzed_at = EXCLUDED.ats_analyzed_at,
    updated_at = EXCLUDED.updated_at
WHERE applicant_search_projection.ats_analyzed_at IS NULL
   OR applicant_search_projection.ats_analyzed_at < EXCLUDED.ats_analyzed_at;

UPDATE applicant_search_projection
SET skill_badges = skill_badges || jsonb_build_array(jsonb_build_object(
        'id', '01900000-0000-7000-8000-000000001402',
        'skill_id', '01990000-0000-7000-8000-000000001303',
        'score', 85,
        'issued_at', '2026-11-12T08:00:00Z')),
    updated_at = now()
WHERE user_id = '01990000-0000-7000-8000-000000000001'
  AND NOT skill_badges @> '[{"skill_id": "01990000-0000-7000-8000-000000001303"}]';
