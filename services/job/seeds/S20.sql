-- S20 company reviews demo. DEV ONLY. The company "Nusantara Talenta" (Job
-- seed S16.sql) gets a closed internship, "Business Intelligence Intern",
-- with an offered application from four seeded seekers (ADR-0032 §1: an
-- offered application is the evidence, and a closed job still counts):
--   siti@findme.local       (Auth S16) approved review, public;
--   andi@findme.local       (Auth S16) pending review, in the admin queue;
--   suspended@findme.local  (Auth S17) rejected review, hidden;
--   seeker@findme.local     (Auth S1)  eligible and NOT reviewed yet, so a
--                                     browser test can write a review at
--                                     /organizations/nusantara-talenta/reviews.
-- Every seeded account uses the password DemoPass123!. The approved and
-- rejected reviews name admin@findme.local as the moderator. Seeds bypass
-- the resume snapshot (as S8.sql). Idempotent: nothing is seeded when the
-- company is missing, and existing rows are left as they are.
INSERT INTO jobs (id, organization_id, title, slug, description, requirements, employment_type, experience_level,
                  location_city, location_province, is_remote, salary_min, salary_max, status, moderation_status,
                  posted_at, closed_at, created_at, updated_at)
SELECT '01990000-0000-7000-8000-000000002001', o.id, 'Business Intelligence Intern',
       'business-intelligence-intern-nusantara-talenta',
       E'Magang enam bulan di tim business intelligence: menyiapkan dashboard penjualan dan laporan bulanan.\n- Menulis query SQL\n- Membuat dashboard\n- Presentasi ke tim bisnis',
       E'- Paham SQL dasar\n- Teliti',
       'internship', 'internship', 'Jakarta Pusat', 'DKI Jakarta', false, 3000000, 4500000, 'closed', 'approved',
       now() - interval '200 days', now() - interval '150 days', now() - interval '200 days', now() - interval '150 days'
FROM organizations o
WHERE o.id = '01990000-0000-7000-8000-000000001611' AND o.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.id = '01990000-0000-7000-8000-000000002001'
                                         OR j.slug = 'business-intelligence-intern-nusantara-talenta');

INSERT INTO applications (id, job_id, user_id, status, cover_letter, resume_id, resume_object_key, resume_file_name,
                          resume_content_type, resume_checksum_sha256, resume_url, applied_at, status_updated_at,
                          created_at, updated_at)
SELECT s.id, j.id, s.user_id, 'offered', 'Saya ingin belajar business intelligence di tim yang berpengalaman.',
       s.resume_id, 'job/applications/' || s.id::text, 'cv-demo.pdf', 'application/pdf', repeat('0', 64),
       '/api/v1/applications/' || s.id::text || '/resume',
       now() - interval '190 days', now() - interval '170 days', now() - interval '190 days', now() - interval '170 days'
FROM jobs j
CROSS JOIN (VALUES
    ('01990000-0000-7000-8000-000000002011'::uuid, '01990000-0000-7000-8000-000000001602'::uuid, '01990000-0000-7000-8000-000000002031'::uuid),
    ('01990000-0000-7000-8000-000000002012'::uuid, '01990000-0000-7000-8000-000000001603'::uuid, '01990000-0000-7000-8000-000000002032'::uuid),
    ('01990000-0000-7000-8000-000000002013'::uuid, '01990000-0000-7000-8000-000000001701'::uuid, '01990000-0000-7000-8000-000000002033'::uuid),
    ('01990000-0000-7000-8000-000000002014'::uuid, '01990000-0000-7000-8000-000000000001'::uuid, '01990000-0000-7000-8000-000000002034'::uuid)
) AS s (id, user_id, resume_id)
WHERE j.id = '01990000-0000-7000-8000-000000002001' AND j.deleted_at IS NULL
ON CONFLICT DO NOTHING;

UPDATE jobs j SET application_count = (SELECT count(*) FROM applications a WHERE a.job_id = j.id)
WHERE j.id = '01990000-0000-7000-8000-000000002001';

INSERT INTO company_reviews (id, organization_id, user_id, application_id, rating_overall, rating_culture,
                             rating_compensation, rating_work_life_balance, title, body, status, moderated_by,
                             moderated_at, created_at, updated_at)
SELECT r.id, j.organization_id, a.user_id, a.id, r.overall, r.culture, r.compensation, r.work_life_balance, r.title, r.body,
       r.status, CASE WHEN r.status = 'pending' THEN NULL ELSE '01990000-0000-7000-8000-000000000004'::uuid END,
       CASE WHEN r.status = 'pending' THEN NULL ELSE now() - r.age + interval '1 day' END,
       now() - r.age, now() - r.age
FROM (VALUES
    ('01990000-0000-7000-8000-000000002021'::uuid, '01990000-0000-7000-8000-000000001602'::uuid, 5, 5, 4, 4,
     'Mentor sabar dan proyek nyata',
     'Selama magang saya langsung memegang dashboard penjualan yang dipakai tim bisnis. Mentor sabar menjelaskan cara menulis query yang efisien dan rutin memberi masukan tiap minggu.',
     'approved', interval '30 days'),
    ('01990000-0000-7000-8000-000000002022'::uuid, '01990000-0000-7000-8000-000000001603'::uuid, 4, 4, 3, 5,
     'Jam kerja fleksibel',
     'Jam kerja fleksibel dan tim saling membantu. Uang saku cukup untuk transport, tetapi pekerjaan kadang menumpuk menjelang akhir bulan.',
     'pending', interval '3 days'),
    ('01990000-0000-7000-8000-000000002023'::uuid, '01990000-0000-7000-8000-000000001701'::uuid, 1, 1, 1, 1,
     NULL,
     'Ulasan ini ditolak moderator karena menyebut nama dan nomor telepon karyawan secara lengkap.',
     'rejected', interval '10 days')
) AS r (id, user_id, overall, culture, compensation, work_life_balance, title, body, status, age)
JOIN applications a ON a.user_id = r.user_id AND a.job_id = '01990000-0000-7000-8000-000000002001' AND a.status = 'offered'
JOIN jobs j ON j.id = a.job_id AND j.deleted_at IS NULL
ON CONFLICT DO NOTHING;
