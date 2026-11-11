-- S10 demo campus-only jobs. DEV ONLY. One posted by the S3 demo campus
-- "Universitas Demo FINDME" for its own students and one by the demo
-- company "FINDME Demo Tech" aimed at that campus. Only students the campus
-- verified see them. Seeded without a Payment reservation (seeds bypass the
-- publish flow). Idempotent; nothing is seeded when an organization is
-- missing.
INSERT INTO jobs (id, organization_id, title, slug, description, requirements, employment_type, experience_level,
                  location_city, location_province, is_remote, salary_min, salary_max, duration_months,
                  application_deadline, status, visibility, audience_organization_id, posted_at)
SELECT d.id, o.id, d.title, d.slug, d.description, d.requirements, 'internship', 'internship',
       'Depok', 'Jawa Barat', false, d.salary_min, d.salary_max, 6, current_date + 30, 'active', 'campus_only',
       '01990000-0000-7000-8000-000000000302'::uuid, now() - d.age
FROM (VALUES
    ('01990000-0000-7000-8000-000000001011'::uuid, '01990000-0000-7000-8000-000000000302'::uuid,
     'Asisten Laboratorium Komputer', 'asisten-laboratorium-komputer-universitas-demo-findme',
     E'Bantu pengelolaan laboratorium komputer kampus dan dampingi praktikum mahasiswa baru.\n- Menyiapkan perangkat praktikum\n- Menjawab pertanyaan peserta',
     E'- Mahasiswa aktif Universitas Demo FINDME\n- Paham dasar jaringan komputer',
     1500000::bigint, 2000000::bigint, interval '1 day'),
    ('01990000-0000-7000-8000-000000001012'::uuid, '01990000-0000-7000-8000-000000000301'::uuid,
     'Magang Software Engineer Khusus Kampus Demo', 'magang-software-engineer-khusus-kampus-demo-findme-demo-tech',
     E'Program magang eksklusif bagi mahasiswa Universitas Demo FINDME di tim produk FINDME Demo Tech.\nKamu akan membangun fitur web bersama mentor.',
     E'- Mahasiswa terverifikasi Universitas Demo FINDME\n- Paham dasar JavaScript',
     4000000::bigint, 5000000::bigint, interval '2 days')
) AS d (id, org_id, title, slug, description, requirements, salary_min, salary_max, age)
JOIN organizations o ON o.id = d.org_id AND o.deleted_at IS NULL
JOIN organizations c ON c.id = '01990000-0000-7000-8000-000000000302'::uuid AND c.type = 'campus' AND c.deleted_at IS NULL
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.id = d.id OR j.slug = d.slug);
