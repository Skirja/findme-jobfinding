-- S6 demo jobs. DEV ONLY. They belong to the S3 demo company "FINDME Demo
-- Tech" (employer@findme.local) and cover the lifecycle: one active job,
-- one draft and one closed job. The active job is seeded without a Payment
-- reservation (seeds bypass the publish flow). Skills are left empty: skill
-- ids live in user_profile and differ per environment. Idempotent: a job
-- whose id or slug exists is left as it is, and nothing is seeded when the
-- demo company is missing.
INSERT INTO jobs (id, organization_id, category_id, title, slug, description, requirements, employment_type,
                  experience_level, location_city, location_province, is_remote, salary_min, salary_max,
                  duration_months, start_date, application_deadline, status, posted_at, closed_at)
SELECT d.id, o.id, d.category_id, d.title, d.slug, d.description, d.requirements, d.employment_type,
       d.experience_level, d.city, d.province, d.is_remote, d.salary_min, d.salary_max, d.duration_months,
       d.start_date, d.deadline, d.status, d.posted_at, d.closed_at
FROM (VALUES
    ('01990000-0000-7000-8000-000000000701'::uuid, '01990000-0000-7000-8000-000000000611'::uuid,
     'Frontend Developer Intern', 'frontend-developer-intern-findme-demo-tech',
     E'Bergabunglah dengan tim produk kami untuk membangun antarmuka web yang cepat dan mudah diakses.\nKamu akan bekerja bersama mentor senior setiap minggu.\n- Membangun komponen dengan Svelte\n- Menulis tes otomatis\n- Ikut code review',
     E'- Mahasiswa tingkat akhir atau lulusan baru\n- Paham HTML, CSS dan JavaScript\n- Mau belajar TypeScript',
     'internship', 'internship', 'Jakarta Selatan', 'DKI Jakarta', false, 3000000::bigint, 5000000::bigint, 6,
     (current_date + 30), (current_date + 21), 'active', now() - interval '2 days', NULL::timestamptz),
    ('01990000-0000-7000-8000-000000000702'::uuid, '01990000-0000-7000-8000-000000000612'::uuid,
     'Junior Backend Engineer', 'junior-backend-engineer-findme-demo-tech',
     E'Kami mencari backend engineer entry-level untuk mengembangkan layanan API yang andal.\nKamu akan belajar arsitektur microservices dan praktik observability.',
     E'- Lulusan S1 Informatika atau setara\n- Pernah membuat REST API',
     'full_time', 'entry_level', NULL, NULL, true, 7000000::bigint, 10000000::bigint, NULL::int,
     NULL::date, (current_date + 45), 'draft', NULL::timestamptz, NULL::timestamptz),
    ('01990000-0000-7000-8000-000000000703'::uuid, '01990000-0000-7000-8000-000000000621'::uuid,
     'UI/UX Design Intern', 'ui-ux-design-intern-findme-demo-tech',
     E'Magang desain untuk merancang alur pengguna dan prototipe aplikasi pencarian kerja kami.\nPosisi ini sudah ditutup.',
     NULL, 'internship', 'internship', 'Bandung', 'Jawa Barat', false, 2500000::bigint, 4000000::bigint, 3,
     NULL::date, NULL::date, 'closed', now() - interval '20 days', now() - interval '5 days')
) AS d (id, category_id, title, slug, description, requirements, employment_type, experience_level, city, province,
        is_remote, salary_min, salary_max, duration_months, start_date, deadline, status, posted_at, closed_at)
JOIN organizations o ON o.id = '01990000-0000-7000-8000-000000000301'::uuid AND o.deleted_at IS NULL
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.id = d.id OR j.slug = d.slug);
