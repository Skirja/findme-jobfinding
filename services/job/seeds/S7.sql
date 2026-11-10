-- S7 demo jobs for search, filters and sorting. DEV ONLY. Active jobs of the
-- S3 demo company "FINDME Demo Tech" (employer@findme.local) that differ in
-- type, level, city, remote, salary, category and experience; one is
-- featured and one sponsored, so the premium order shows. Seeded without a
-- Payment reservation (seeds bypass the publish flow). Idempotent: a job
-- whose id or slug exists is left as it is, and nothing is seeded when the
-- demo company is missing.
INSERT INTO jobs (id, organization_id, category_id, title, slug, description, requirements, employment_type,
                  experience_level, location_city, location_province, is_remote, salary_min, salary_max,
                  duration_months, application_deadline, experience_years_min, is_featured, is_sponsored,
                  status, posted_at)
SELECT d.id, o.id, d.category_id, d.title, d.slug, d.description, d.requirements, d.employment_type,
       d.experience_level, d.city, d.province, d.is_remote, d.salary_min, d.salary_max, d.duration_months,
       d.deadline, d.years, d.featured, d.sponsored, 'active', d.posted_at
FROM (VALUES
    ('01990000-0000-7000-8000-000000000711'::uuid, '01990000-0000-7000-8000-000000000614'::uuid,
     'Data Analyst Intern', 'data-analyst-intern-findme-demo-tech',
     E'Bantu tim data menganalisis perilaku pencari kerja dan membuat dashboard mingguan.\n- Menulis query SQL\n- Membuat visualisasi',
     E'- Paham SQL dasar\n- Familiar dengan Python atau spreadsheet',
     'internship', 'internship', 'Jakarta Selatan', 'DKI Jakarta', false, 3500000::bigint, 4500000::bigint, 6,
     (current_date + 30), 0, true, false, now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000000712'::uuid, '01990000-0000-7000-8000-000000000613'::uuid,
     'Mobile Engineer (Flutter)', 'mobile-engineer-flutter-findme-demo-tech',
     E'Kembangkan aplikasi mobile FINDME untuk Android dan iOS bersama tim produk.\nKamu akan menulis kode yang teruji dan mudah dirawat.',
     E'- Pernah membuat aplikasi dengan Flutter\n- Paham state management',
     'full_time', 'entry_level', 'Surabaya', 'Jawa Timur', false, 8000000::bigint, 11000000::bigint, NULL::int,
     (current_date + 40), 1, false, true, now() - interval '3 days'),
    ('01990000-0000-7000-8000-000000000713'::uuid, '01990000-0000-7000-8000-000000000631'::uuid,
     'Digital Marketing Part Time', 'digital-marketing-part-time-findme-demo-tech',
     E'Kelola kampanye media sosial dan konten untuk menjangkau mahasiswa di seluruh Indonesia.\nJam kerja fleksibel.',
     E'- Aktif di media sosial\n- Bisa menulis copy yang menarik',
     'part_time', 'entry_level', NULL, NULL, true, 2000000::bigint, 3000000::bigint, NULL::int,
     NULL::date, 0, false, false, now() - interval '4 days'),
    ('01990000-0000-7000-8000-000000000714'::uuid, '01990000-0000-7000-8000-000000000615'::uuid,
     'DevOps Engineer Contract', 'devops-engineer-contract-findme-demo-tech',
     E'Bantu kami merapikan pipeline CI/CD dan observability layanan microservices.\nKontrak enam bulan dengan kemungkinan perpanjangan.',
     E'- Paham Docker dan Linux\n- Pernah memakai GitHub Actions',
     'contract', 'entry_level', 'Bandung', 'Jawa Barat', true, 9000000::bigint, NULL::bigint, 6,
     (current_date + 60), 2, false, false, now() - interval '6 days'),
    ('01990000-0000-7000-8000-000000000715'::uuid, '01990000-0000-7000-8000-000000000651'::uuid,
     'Content Writer Freelance', 'content-writer-freelance-findme-demo-tech',
     E'Tulis artikel tips karier dan panduan magang untuk blog FINDME.\nDibayar per artikel.',
     NULL, 'freelance', 'entry_level', 'Yogyakarta', 'DI Yogyakarta', true, NULL::bigint, NULL::bigint, NULL::int,
     NULL::date, 0, false, false, now() - interval '8 days'),
    ('01990000-0000-7000-8000-000000000716'::uuid, '01990000-0000-7000-8000-000000000612'::uuid,
     'Backend Engineer Intern (Go)', 'backend-engineer-intern-go-findme-demo-tech',
     E'Magang di tim platform untuk membangun layanan Go yang andal dan cepat.\n- Menulis API\n- Menulis tes integrasi',
     E'- Paham dasar Go atau bahasa backend lain\n- Mengerti HTTP dan SQL',
     'internship', 'internship', 'Jakarta Selatan', 'DKI Jakarta', false, 4000000::bigint, 5500000::bigint, 6,
     (current_date + 25), 0, false, false, now() - interval '10 days')
) AS d (id, category_id, title, slug, description, requirements, employment_type, experience_level, city, province,
        is_remote, salary_min, salary_max, duration_months, deadline, years, featured, sponsored, posted_at)
JOIN organizations o ON o.id = '01990000-0000-7000-8000-000000000301'::uuid AND o.deleted_at IS NULL
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.id = d.id OR j.slug = d.slug);
