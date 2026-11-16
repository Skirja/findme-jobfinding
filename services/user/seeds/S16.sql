-- S16 talent pool demo profiles. DEV ONLY. The Auth seed S16.sql accounts:
-- the employer of "Nusantara Talenta", Siti (opted in to the talent pool) and
-- Andi (not opted in). The S1 demo seeker Budi is opted in once, so the
-- talent search has two candidates (ADR-0028). Seeds bypass the outbox, so
-- Job's projection rows come from the Job seed S16.sql. Idempotent: existing
-- profiles and lists are left as they are, and Budi is opted in only by the
-- run that first creates these profiles, so a later opt-out (stored as no
-- talent_pool key) survives a re-seed.
WITH seeded AS (
INSERT INTO profiles (user_id, role, full_name, headline, bio, location_city, location_province, language,
                      preferences, profile_completeness)
VALUES
    ('01990000-0000-7000-8000-000000001601', 'employer', 'Rina Talenta', NULL, NULL, NULL, NULL, 'id', NULL, 10),
    ('01990000-0000-7000-8000-000000001602', 'seeker', 'Siti Rahma', 'Lulusan Sistem Informasi',
     'Senang mengolah data menjadi insight untuk tim bisnis.', 'Jakarta Selatan', 'DKI Jakarta', 'id',
     '{"employment_type":["full_time","internship"],"experience_level":["entry_level"],"talent_pool":true}', 50),
    ('01990000-0000-7000-8000-000000001603', 'seeker', 'Andi Wijaya', 'Mahasiswa Teknik Elektro',
     'Tertarik pada IoT dan sistem tertanam.', 'Surabaya', 'Jawa Timur', 'id',
     '{"employment_type":["internship"],"experience_level":["internship"]}', 35)
ON CONFLICT (user_id) DO NOTHING
RETURNING user_id
)
UPDATE profiles
SET preferences = coalesce(preferences, '{}'::jsonb) || '{"talent_pool": true}'::jsonb
WHERE user_id = '01990000-0000-7000-8000-000000000001'
  AND EXISTS (SELECT 1 FROM seeded WHERE seeded.user_id = '01990000-0000-7000-8000-000000001602');

INSERT INTO user_skills (profile_id, skill_id, level)
SELECT p.id, s.id, v.level
FROM profiles p
JOIN (VALUES ('01990000-0000-7000-8000-000000001602', 'SQL', 'advanced'),
             ('01990000-0000-7000-8000-000000001602', 'Python', 'intermediate'),
             ('01990000-0000-7000-8000-000000001602', 'Microsoft Excel', 'expert'),
             ('01990000-0000-7000-8000-000000001603', 'Python', 'beginner'),
             ('01990000-0000-7000-8000-000000001603', 'Linux', 'intermediate')) AS v(user_id, name, level)
    ON p.user_id = v.user_id::uuid
JOIN skills s ON s.name = v.name
ON CONFLICT (profile_id, skill_id) DO NOTHING;

-- Q3: Siti is a verified student of the S3 demo campus "Universitas Demo
-- FINDME" (verified by campus@findme.local), and the job seed S16.sql has her
-- application to that campus's campus-only job, so the campus applicant
-- detail has seeded data for the accessibility audit (ADR-0035). Idempotent.
INSERT INTO student_affiliations (id, profile_id, campus_organization_id, student_number, academic_email, status,
                                  verified_by, verified_at)
SELECT '01990000-0000-7000-8000-000000001621'::uuid, p.id, '01990000-0000-7000-8000-000000000302'::uuid,
       '2306000002', 'siti@example.ac.id', 'verified', '01990000-0000-7000-8000-000000000003'::uuid,
       now() - interval '3 days'
FROM profiles p
WHERE p.user_id = '01990000-0000-7000-8000-000000001602'
ON CONFLICT DO NOTHING;
