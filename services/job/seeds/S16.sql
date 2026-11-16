-- S16 talent pool demo. DEV ONLY. The company "Nusantara Talenta" is owned by
-- talent.employer@findme.local (Auth seed S16.sql) and has one active public
-- job; its Pro plan with the talent pool is the Payment seed S16.sql. The
-- applicant search projection lists the two seekers who opted in (User seed
-- S16.sql), as the job-talent-profile consumer would store them (ADR-0028):
-- Budi Santoso (seeker@findme.local) and Siti Rahma (siti@findme.local).
-- Skill ids are the stable S2 ids. Seeds bypass the events, so the source
-- event ids stay empty and talent_version stays 0: the first real profile
-- event replaces the rows. Idempotent.
WITH fresh AS (
    SELECT '01990000-0000-7000-8000-000000001611'::uuid AS id
    WHERE NOT EXISTS (SELECT 1 FROM organizations o
                      WHERE o.id = '01990000-0000-7000-8000-000000001611' OR o.slug = 'nusantara-talenta')
      AND NOT EXISTS (SELECT 1 FROM organization_members m WHERE m.user_id = '01990000-0000-7000-8000-000000001601')
),
org AS (
    INSERT INTO organizations (id, owner_user_id, type, name, slug, description, industry, website,
                               location_city, location_province, employee_count, benefits, culture,
                               verification_status, verified_at)
    SELECT f.id, '01990000-0000-7000-8000-000000001601', 'company', 'Nusantara Talenta', 'nusantara-talenta',
           'Perusahaan analitik data demo yang aktif mencari talenta muda lewat talent pool.',
           'Teknologi Informasi', 'https://example.org', 'Jakarta Pusat', 'DKI Jakarta', 80,
           '["Asuransi kesehatan", "Kerja hybrid"]'::jsonb, NULL, 'verified', now()
    FROM fresh f
    RETURNING id
)
INSERT INTO organization_members (id, organization_id, user_id, role, joined_at)
SELECT '01990000-0000-7000-8000-000000001612', org.id, '01990000-0000-7000-8000-000000001601', 'owner', now()
FROM org;

INSERT INTO jobs (id, organization_id, title, slug, description, requirements, employment_type, experience_level,
                  location_city, location_province, is_remote, salary_min, salary_max, application_deadline, status,
                  posted_at)
SELECT '01990000-0000-7000-8000-000000001621', o.id, 'Data Analyst Intern', 'data-analyst-intern-nusantara-talenta',
       E'Bantu tim analitik kami menyiapkan dashboard dan laporan mingguan untuk klien.\nKamu akan dibimbing analis senior.\n- Membersihkan data dengan SQL\n- Membuat visualisasi\n- Menyajikan temuan',
       E'- Paham SQL dasar\n- Teliti dan komunikatif',
       'internship', 'internship', 'Jakarta Pusat', 'DKI Jakarta', false, 3500000, 5000000,
       current_date + 30, 'active', now() - interval '1 day'
FROM organizations o
WHERE o.id = '01990000-0000-7000-8000-000000001611' AND o.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.id = '01990000-0000-7000-8000-000000001621'
                                         OR j.slug = 'data-analyst-intern-nusantara-talenta');

INSERT INTO applicant_search_projection (user_id, skill_ids, verified_skill_ids, ats_score, talent_visible, full_name,
                                         headline, location_city, employment_types, experience_levels, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000000001',
     '["01990000-0000-7000-8000-000000001301", "01990000-0000-7000-8000-000000001310", "01990000-0000-7000-8000-000000001303"]',
     '["01990000-0000-7000-8000-000000001303"]', NULL, true, 'Budi Santoso', 'Mahasiswa Informatika', 'Bandung',
     '["internship"]', '["internship", "entry_level"]', now()),
    ('01990000-0000-7000-8000-000000001602',
     '["01990000-0000-7000-8000-000000001304", "01990000-0000-7000-8000-000000001311", "01990000-0000-7000-8000-000000001317"]',
     '[]', 82, true, 'Siti Rahma', 'Lulusan Sistem Informasi', 'Jakarta Selatan',
     '["full_time", "internship"]', '["entry_level"]', now())
ON CONFLICT (user_id) DO UPDATE SET
    skill_ids = CASE WHEN applicant_search_projection.skill_ids = '[]'::jsonb
                     THEN EXCLUDED.skill_ids ELSE applicant_search_projection.skill_ids END,
    talent_visible = EXCLUDED.talent_visible,
    full_name = EXCLUDED.full_name,
    headline = EXCLUDED.headline,
    location_city = EXCLUDED.location_city,
    employment_types = EXCLUDED.employment_types,
    experience_levels = EXCLUDED.experience_levels,
    updated_at = EXCLUDED.updated_at
WHERE applicant_search_projection.talent_version = 0 AND NOT applicant_search_projection.talent_visible;

-- One open invitation from Nusantara Talenta to Budi Santoso (seeker@findme.local) for the
-- seeded job, as the talent pool would store it (FR-362): the dashboard widget has
-- something to show, and the Q2 IDOR suite (ADR-0034) has a seeded invitation of seeker@
-- that another seeker must not answer. Invitations expire 30 days after sending.
INSERT INTO candidate_invitations (id, organization_id, user_id, job_id, message, status, created_at, expires_at)
SELECT '01990000-0000-7000-8000-000000001631', j.organization_id, '01990000-0000-7000-8000-000000000001', j.id,
       'Halo Budi, profilmu cocok untuk posisi Data Analyst Intern kami. Silakan lamar jika tertarik.',
       'sent', now(), now() + interval '30 days'
FROM jobs j
WHERE j.id = '01990000-0000-7000-8000-000000001621' AND j.deleted_at IS NULL
ON CONFLICT DO NOTHING;

-- Q3: Siti (a verified student of the demo campus, user seed S16.sql) applied
-- to the campus's own campus-only job of S10, so the campus applicant list
-- and detail have seeded data for the accessibility audit (ADR-0035). Like
-- S8, the resume snapshot object does not exist in Garage. Idempotent.
INSERT INTO applications (id, job_id, user_id, status, resume_id, resume_object_key, resume_file_name,
                          resume_content_type, resume_checksum_sha256, resume_url, applied_at, status_updated_at,
                          created_at, updated_at)
SELECT '01990000-0000-7000-8000-000000001622'::uuid, j.id, '01990000-0000-7000-8000-000000001602'::uuid, 'submitted',
       '01990000-0000-7000-8000-000000001623'::uuid,
       'job/applications/01990000-0000-7000-8000-000000001622', 'cv-siti-rahma.pdf', 'application/pdf',
       repeat('0', 64), '/api/v1/applications/01990000-0000-7000-8000-000000001622/resume',
       now() - interval '1 day', now() - interval '1 day', now() - interval '1 day', now() - interval '1 day'
FROM jobs j
WHERE j.id = '01990000-0000-7000-8000-000000001011'::uuid
ON CONFLICT DO NOTHING;

UPDATE jobs j SET application_count = (SELECT count(*) FROM applications a WHERE a.job_id = j.id)
WHERE j.id = '01990000-0000-7000-8000-000000001011'::uuid;
