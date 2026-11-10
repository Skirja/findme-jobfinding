-- S9 demo saved jobs and saved searches. DEV ONLY. The S1 demo seeker
-- (seeker@findme.local) has bookmarked two S7 jobs and keeps two saved
-- searches (a daily "Magang Jakarta" and an instant "Remote"), so the saved
-- pages show data on a fresh stack. Idempotent: a missing job is skipped
-- and existing rows are left as they are.
INSERT INTO saved_jobs (user_id, job_id, saved_at)
SELECT '01990000-0000-7000-8000-000000000001'::uuid, j.id, now() - d.ago
FROM (VALUES
    ('01990000-0000-7000-8000-000000000711'::uuid, interval '1 hour'),
    ('01990000-0000-7000-8000-000000000712'::uuid, interval '1 day')
) AS d(id, ago)
JOIN jobs j ON j.id = d.id
ON CONFLICT (user_id, job_id) DO NOTHING;

INSERT INTO saved_searches (id, user_id, name, filter_params, alert_frequency, created_at, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000000901'::uuid, '01990000-0000-7000-8000-000000000001'::uuid, 'Magang Jakarta',
     '{"employment_type": ["internship"], "location_province": "DKI Jakarta"}'::jsonb, 'daily', now(), now()),
    ('01990000-0000-7000-8000-000000000902'::uuid, '01990000-0000-7000-8000-000000000001'::uuid, 'Remote',
     '{"is_remote": true}'::jsonb, 'instant', now(), now())
ON CONFLICT (id) DO NOTHING;
