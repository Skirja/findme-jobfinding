-- Q3 performance dataset (ADR-0035). DEV/PERF ONLY, never production.
-- Run as the Postgres superuser on a freshly reset dev database, in an exclusive
-- stack window: `node tests/perf/scripts/seed.mjs`. It writes into several service
-- schemas at once on purpose: it is test tooling standing in for months of real
-- traffic, like the per-service seeds but bulk, and it bypasses every outbox (no
-- events are published for these rows).
--
-- Every row has an id starting with 0199ffff-, so perf-cleanup.sql removes exactly
-- this dataset. Volumes (TODO Q3): 10 000 searchable jobs + 10 apply targets,
-- 50 000 applications, 5 000 seekers, 50 companies, 250 chat conversations.
--
-- Id layout: 0199ffff-<kind>-7000-8000-<n, 12 digits>
--   0000 seeker user · 0001 employer user · 0002 organization · 0003 job
--   0004 application · 0005 conversation · 0006 member · 0007 profile
-- Password of every perf account: DemoPass123! (the S1 demo hash, bcrypt cost 12).
\set ON_ERROR_STOP on

BEGIN;

CREATE OR REPLACE FUNCTION pg_temp.perf_id(kind text, n bigint) RETURNS uuid
    LANGUAGE sql IMMUTABLE AS $$ SELECT ('0199ffff-' || kind || '-7000-8000-' || lpad(n::text, 12, '0'))::uuid $$;

-- Auth: 5 000 seekers and 50 employers.
INSERT INTO auth.users (id, email, password_hash, role, status, email_verified, email_verified_at,
                        age_confirmed_at, terms_version, terms_accepted_at, created_at, updated_at)
SELECT pg_temp.perf_id('0000', n), format('perf-seeker-%s@perf.findme.test', n),
       '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'seeker', 'active', true, now(),
       now(), '2026-11-07', now(), now(), now()
FROM generate_series(1, 5000) AS n
UNION ALL
SELECT pg_temp.perf_id('0001', n), format('perf-employer-%s@perf.findme.test', n),
       '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'employer', 'active', true, now(),
       now(), '2026-11-07', now(), now(), now()
FROM generate_series(1, 50) AS n
ON CONFLICT DO NOTHING;

-- User: a profile per account (Job reads seeker display data through GetUserProfile).
INSERT INTO user_profile.profiles (id, user_id, role, full_name, headline, location_city, profile_completeness)
SELECT pg_temp.perf_id('0007', n), pg_temp.perf_id('0000', n), 'seeker', format('Perf Seeker %s', n),
       'Mahasiswa tingkat akhir', (ARRAY['Jakarta', 'Bandung', 'Surabaya', 'Yogyakarta', 'Medan'])[1 + n % 5], 40
FROM generate_series(1, 5000) AS n
UNION ALL
SELECT pg_temp.perf_id('0007', 100000 + n), pg_temp.perf_id('0001', n), 'employer', format('Perf Recruiter %s', n),
       NULL, 'Jakarta', 40
FROM generate_series(1, 50) AS n
ON CONFLICT DO NOTHING;

-- Job: 50 verified companies, each owned by one perf employer.
INSERT INTO job.organizations (id, owner_user_id, type, name, slug, description, industry, location_city,
                               location_province, verification_status, verified_at)
SELECT pg_temp.perf_id('0002', n), pg_temp.perf_id('0001', n), 'company', format('Perf Company %s', n),
       format('perf-company-%s', n), 'Perusahaan data uji performa.', 'Teknologi Informasi',
       (ARRAY['Jakarta Selatan', 'Bandung', 'Surabaya', 'Yogyakarta', 'Medan'])[1 + n % 5],
       (ARRAY['DKI Jakarta', 'Jawa Barat', 'Jawa Timur', 'DI Yogyakarta', 'Sumatera Utara'])[1 + n % 5],
       'verified', now()
FROM generate_series(1, 50) AS n
ON CONFLICT DO NOTHING;

INSERT INTO job.organization_members (id, organization_id, user_id, role, joined_at)
SELECT pg_temp.perf_id('0006', n), pg_temp.perf_id('0002', n), pg_temp.perf_id('0001', n), 'owner', now()
FROM generate_series(1, 50) AS n
ON CONFLICT DO NOTHING;

-- 10 000 active, approved, public jobs spread over the companies, cities, types,
-- levels, salaries and the last 30 days, plus jobs 10 001–10 010: apply targets
-- that no seeded application uses (k6 apply.js).
INSERT INTO job.jobs (id, organization_id, title, slug, description, requirements, employment_type,
                      experience_level, location_city, location_province, is_remote, salary_min, salary_max,
                      duration_months, application_deadline, status, moderation_status, visibility,
                      is_featured, is_sponsored, posted_at, created_at, updated_at)
SELECT pg_temp.perf_id('0003', n),
       pg_temp.perf_id('0002', 1 + n % 50),
       t.title,
       format('perf-%s-%s', lower(replace(t.title, ' ', '-')), n),
       format('%s di Perf Company %s. Kamu akan bekerja dengan %s dan %s bersama mentor setiap minggu.',
              t.title, 1 + n % 50, t.skill_a, t.skill_b),
       format('- Paham %s' || E'\n' || '- Mau belajar %s', t.skill_a, t.skill_b),
       (ARRAY['internship', 'full_time', 'part_time', 'contract', 'freelance'])[1 + n % 5],
       CASE WHEN n % 3 = 0 THEN 'entry_level' ELSE 'internship' END,
       (ARRAY['Jakarta Selatan', 'Bandung', 'Surabaya', 'Yogyakarta', 'Medan', 'Semarang', 'Denpasar'])[1 + n % 7],
       (ARRAY['DKI Jakarta', 'Jawa Barat', 'Jawa Timur', 'DI Yogyakarta', 'Sumatera Utara', 'Jawa Tengah', 'Bali'])[1 + n % 7],
       n % 4 = 0,
       (2 + n % 6) * 1000000::bigint,
       (3 + n % 6 + n % 8) * 1000000::bigint,
       CASE WHEN n % 5 = 0 THEN 6 END,
       current_date + 30 + n % 60,
       'active', 'approved', 'public',
       n % 97 = 0, n % 89 = 0,
       now() - make_interval(mins => (n * 7) % 43200),
       now() - make_interval(mins => (n * 7) % 43200),
       now() - make_interval(mins => (n * 7) % 43200)
FROM generate_series(1, 10010) AS n
CROSS JOIN LATERAL (
    SELECT (ARRAY['Frontend Developer Intern', 'Backend Engineer', 'Data Analyst Intern', 'UI UX Designer',
                  'Mobile Developer Flutter', 'DevOps Engineer Intern', 'Digital Marketing Intern',
                  'Quality Assurance Engineer', 'Product Manager Associate', 'Machine Learning Intern',
                  'Customer Success Associate', 'Accounting Intern'])[1 + n % 12] AS title,
           (ARRAY['Svelte', 'Go', 'SQL', 'Figma', 'Dart', 'Docker', 'SEO', 'Playwright', 'Roadmap',
                  'Python', 'CRM', 'Excel'])[1 + n % 12] AS skill_a,
           (ARRAY['TypeScript', 'PostgreSQL', 'Python', 'Riset pengguna', 'Firebase', 'Kubernetes',
                  'Copywriting', 'k6', 'Analitik', 'PyTorch', 'Komunikasi', 'Pajak'])[1 + n % 12] AS skill_b
) AS t
ON CONFLICT DO NOTHING;

-- 50 000 applications: seeker s applied to the 10 consecutive jobs starting at
-- ((s - 1) * 10) mod 10 000 + 1, so every job 1..10 000 has 5 applicants.
INSERT INTO job.applications (id, job_id, user_id, status, cover_letter, resume_id, resume_object_key,
                              resume_file_name, resume_content_type, resume_checksum_sha256, resume_url,
                              applied_at, status_updated_at, created_at, updated_at)
SELECT pg_temp.perf_id('0004', (s - 1) * 10 + k + 1),
       pg_temp.perf_id('0003', ((s - 1) * 10 + k) % 10000 + 1),
       pg_temp.perf_id('0000', s),
       (ARRAY['submitted', 'reviewed', 'shortlisted', 'interview', 'offered', 'rejected'])[1 + (s + k) % 6],
       NULL,
       pg_temp.perf_id('0000', s),
       'job/applications/' || pg_temp.perf_id('0004', (s - 1) * 10 + k + 1),
       'cv-perf.pdf', 'application/pdf', repeat('0', 64),
       '/api/v1/applications/' || pg_temp.perf_id('0004', (s - 1) * 10 + k + 1) || '/resume',
       now() - make_interval(hours => (s + k) % 600),
       now() - make_interval(hours => (s + k) % 300),
       now() - make_interval(hours => (s + k) % 600),
       now() - make_interval(hours => (s + k) % 300)
FROM generate_series(1, 5000) AS s
CROSS JOIN generate_series(0, 9) AS k
ON CONFLICT DO NOTHING;

UPDATE job.jobs j SET application_count = c.n
FROM (SELECT job_id, count(*) AS n FROM job.applications WHERE id::text LIKE '0199ffff-%' GROUP BY job_id) c
WHERE j.id = c.job_id;

-- Chat: seeker i talks to the owner of company i % 50 about job i (k6 ws.js).
INSERT INTO chat.conversations (id, seeker_id, employer_id, organization_id, job_id, status, created_at, updated_at)
SELECT pg_temp.perf_id('0005', i), pg_temp.perf_id('0000', i), pg_temp.perf_id('0001', 1 + i % 50),
       pg_temp.perf_id('0002', 1 + i % 50), pg_temp.perf_id('0003', i), 'active', now(), now()
FROM generate_series(1, 250) AS i
ON CONFLICT DO NOTHING;

COMMIT;

ANALYZE auth.users;
ANALYZE user_profile.profiles;
ANALYZE job.organizations;
ANALYZE job.jobs;
ANALYZE job.applications;
ANALYZE chat.conversations;

SELECT (SELECT count(*) FROM job.jobs WHERE id::text LIKE '0199ffff-%') AS perf_jobs,
       (SELECT count(*) FROM job.applications WHERE id::text LIKE '0199ffff-%') AS perf_applications,
       (SELECT count(*) FROM auth.users WHERE id::text LIKE '0199ffff-%') AS perf_users,
       (SELECT count(*) FROM chat.conversations WHERE id::text LIKE '0199ffff-%') AS perf_conversations;
