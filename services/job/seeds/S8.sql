-- S8 demo application. DEV ONLY. The S1 demo seeker (seeker@findme.local)
-- has applied to the S7 job "Data Analyst Intern" of FINDME Demo Tech and is
-- shortlisted, so the seeker tracker, the employer pipeline and the
-- analytics show data on a fresh stack. SQL cannot create the resume
-- snapshot object in Garage, so downloading this application's resume
-- answers a URL whose object does not exist; applications made through the
-- app have a real snapshot (ADR-0020). Idempotent: nothing is seeded when
-- the job is missing, and an existing application is left as it is.
INSERT INTO applications (id, job_id, user_id, status, cover_letter, resume_id, resume_object_key, resume_file_name,
                          resume_content_type, resume_checksum_sha256, resume_url, applied_at, status_updated_at,
                          created_at, updated_at)
SELECT '01990000-0000-7000-8000-000000000801'::uuid, j.id, '01990000-0000-7000-8000-000000000001'::uuid, 'shortlisted',
       'Saya tertarik dengan analisis data dan sudah terbiasa memakai SQL.',
       '01990000-0000-7000-8000-000000000802'::uuid,
       'job/applications/01990000-0000-7000-8000-000000000801', 'cv-demo-seeker.pdf', 'application/pdf',
       repeat('0', 64), '/api/v1/applications/01990000-0000-7000-8000-000000000801/resume',
       now() - interval '2 days', now() - interval '1 day', now() - interval '2 days', now() - interval '1 day'
FROM jobs j
WHERE j.id = '01990000-0000-7000-8000-000000000711'::uuid
ON CONFLICT DO NOTHING;

UPDATE jobs j SET application_count = (SELECT count(*) FROM applications a WHERE a.job_id = j.id)
WHERE j.id = '01990000-0000-7000-8000-000000000711'::uuid;
