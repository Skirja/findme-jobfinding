-- S17 admin moderation demo data. DEV ONLY. Two organizations wait in the
-- verification queue (ADR-0029 §4): the company "Karya Digital Nusantara"
-- owned by pending.company@findme.local and the campus "Politeknik Demo
-- Nusantara" owned by pending.campus@findme.local (Auth seed S17). Three
-- active jobs wait in the moderation queue: two pending and one flagged
-- by admin@findme.local (S1). Idempotent: an organization is seeded with its
-- owner member only when neither the organization nor a membership of the
-- owner exists; a job whose id or slug exists is left as it is.
WITH demo (id, owner_user_id, member_id, type, name, slug, description, industry, website,
           location_city, location_province, employee_count, benefits, culture, academic_metadata, requested_at) AS (
    VALUES
        ('01990000-0000-7000-8000-000000001721'::uuid, '01990000-0000-7000-8000-000000001711'::uuid,
         '01990000-0000-7000-8000-000000001731'::uuid, 'company', 'Karya Digital Nusantara', 'karya-digital-nusantara',
         'Agensi digital yang membangun aplikasi web dan seluler untuk UMKM di seluruh Indonesia.',
         'Teknologi Informasi', 'https://example.co.id', 'Yogyakarta', 'DI Yogyakarta', 25,
         '["Kerja hybrid", "Pelatihan bersertifikat"]'::jsonb,
         '{"values": ["Rasa ingin tahu", "Tanggung jawab"], "description": "Tim kecil dengan mentor di setiap proyek."}'::jsonb,
         NULL::jsonb, now() - interval '2 days'),
        ('01990000-0000-7000-8000-000000001722'::uuid, '01990000-0000-7000-8000-000000001712'::uuid,
         '01990000-0000-7000-8000-000000001732'::uuid, 'campus', 'Politeknik Demo Nusantara', 'politeknik-demo-nusantara',
         'Politeknik demo dengan program vokasi teknik dan bisnis yang aktif menyalurkan mahasiswa magang.',
         NULL, 'https://poltek.example.ac.id', 'Semarang', 'Jawa Tengah', NULL,
         '[]'::jsonb, NULL::jsonb,
         '{"accreditation": "Baik Sekali", "faculties": ["Teknik", "Bisnis"], "study_programs": ["Teknik Informatika", "Akuntansi"], "student_count": 4500}'::jsonb,
         now() - interval '1 day')
),
fresh AS (
    SELECT d.* FROM demo d
    WHERE NOT EXISTS (SELECT 1 FROM organizations o WHERE o.id = d.id OR o.slug = d.slug)
      AND NOT EXISTS (SELECT 1 FROM organization_members m WHERE m.user_id = d.owner_user_id)
),
orgs AS (
    INSERT INTO organizations (id, owner_user_id, type, name, slug, description, industry, website,
                               location_city, location_province, employee_count, benefits, culture,
                               academic_metadata, verification_status, created_at, updated_at)
    SELECT id, owner_user_id, type, name, slug, description, industry, website,
           location_city, location_province, employee_count, benefits, culture,
           academic_metadata, 'pending', requested_at - interval '1 hour', requested_at
    FROM fresh
    RETURNING id
)
INSERT INTO organization_members (id, organization_id, user_id, role, joined_at)
SELECT f.member_id, f.id, f.owner_user_id, 'owner', now()
FROM fresh f JOIN orgs ON orgs.id = f.id;

INSERT INTO jobs (id, organization_id, category_id, title, slug, description, requirements, employment_type,
                  experience_level, location_city, location_province, is_remote, salary_min, salary_max,
                  duration_months, application_deadline, status, posted_at, moderation_status,
                  moderation_reason, moderated_by, moderated_at)
SELECT d.id, o.id, d.category_id, d.title, d.slug, d.description, d.requirements, d.employment_type,
       d.experience_level, d.city, d.province, d.is_remote, d.salary_min, d.salary_max, d.duration_months,
       d.deadline, 'active', d.posted_at, d.moderation, d.reason, d.moderated_by, d.moderated_at
FROM (VALUES
    ('01990000-0000-7000-8000-000000001741'::uuid, '01990000-0000-7000-8000-000000000301'::uuid,
     '01990000-0000-7000-8000-000000000614'::uuid, 'Business Intelligence Intern', 'business-intelligence-intern-findme-demo-tech',
     E'Bantu tim produk membaca data penggunaan aplikasi dan menyusun dasbor mingguan.\nKamu akan belajar SQL dan visualisasi data bersama mentor.',
     E'- Mahasiswa Statistika, Matematika atau Informatika\n- Paham dasar SQL',
     'internship', 'internship', 'Jakarta Selatan', 'DKI Jakarta', false, 2500000::bigint, 4000000::bigint, 6,
     (current_date + 30), now() - interval '1 day', 'pending', NULL::text, NULL::uuid, NULL::timestamptz),
    ('01990000-0000-7000-8000-000000001742'::uuid, '01990000-0000-7000-8000-000000000301'::uuid,
     '01990000-0000-7000-8000-000000000631'::uuid, 'Digital Marketing Intern', 'digital-marketing-intern-findme-demo-tech',
     E'Kelola kampanye media sosial dan ukur hasilnya bersama tim pemasaran.\nPelamar diminta membayar biaya pelatihan sebelum mulai.',
     NULL, 'internship', 'internship', NULL, NULL, true, NULL::bigint, NULL::bigint, 3,
     (current_date + 14), now() - interval '3 days', 'flagged', 'Deskripsi meminta biaya pelatihan dari pelamar; perlu dicek.',
     '01990000-0000-7000-8000-000000000004'::uuid, now() - interval '2 hours'),
    ('01990000-0000-7000-8000-000000001743'::uuid, '01990000-0000-7000-8000-000000001721'::uuid,
     '01990000-0000-7000-8000-000000000651'::uuid, 'Content Writer Intern', 'content-writer-intern-karya-digital-nusantara',
     E'Tulis artikel blog dan naskah media sosial untuk klien UMKM kami.\nKamu akan dibimbing editor senior setiap minggu.',
     E'- Suka menulis dalam bahasa Indonesia yang rapi\n- Punya contoh tulisan',
     'internship', 'internship', 'Yogyakarta', 'DI Yogyakarta', false, 1500000::bigint, 2500000::bigint, 4,
     (current_date + 21), now() - interval '6 hours', 'pending', NULL::text, NULL::uuid, NULL::timestamptz)
) AS d (id, org_id, category_id, title, slug, description, requirements, employment_type, experience_level, city, province,
        is_remote, salary_min, salary_max, duration_months, deadline, posted_at, moderation, reason, moderated_by, moderated_at)
JOIN organizations o ON o.id = d.org_id AND o.deleted_at IS NULL
WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.id = d.id OR j.slug = d.slug);
