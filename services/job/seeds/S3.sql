-- S3 demo organizations. DEV ONLY. The owners are the S1 demo accounts
-- employer@findme.local (a verified company) and campus@findme.local (an
-- unverified campus). Idempotent: existing rows are left as they are.
INSERT INTO organizations (id, owner_user_id, type, name, slug, description, industry, website,
                           location_city, location_province, employee_count, benefits, culture,
                           academic_metadata, verification_status, verified_at)
VALUES
    ('01990000-0000-7000-8000-000000000301', '01990000-0000-7000-8000-000000000002', 'company',
     'FINDME Demo Tech', 'findme-demo-tech',
     'Perusahaan teknologi demo yang membuka magang dan posisi entry-level untuk lulusan baru.',
     'Teknologi Informasi', 'https://example.com', 'Jakarta Selatan', 'DKI Jakarta', 45,
     '["BPJS Kesehatan", "Laptop kerja", "Mentoring mingguan"]'::jsonb,
     '{"values": ["Belajar terus", "Kolaborasi"], "description": "Hybrid, tiga hari di kantor."}'::jsonb,
     NULL, 'verified', now()),
    ('01990000-0000-7000-8000-000000000302', '01990000-0000-7000-8000-000000000003', 'campus',
     'Universitas Demo FINDME', 'universitas-demo-findme',
     'Kampus demo untuk mencoba fitur afiliasi dan magang khusus kampus.',
     NULL, 'https://example.ac.id', 'Depok', 'Jawa Barat', NULL,
     '[]'::jsonb, NULL,
     '{"accreditation": "Unggul", "faculties": ["Teknik", "Ekonomi dan Bisnis"], "study_programs": ["Ilmu Komputer", "Sistem Informasi", "Manajemen"], "student_count": 12000}'::jsonb,
     'unverified', NULL)
ON CONFLICT DO NOTHING;

INSERT INTO organization_members (id, organization_id, user_id, role, joined_at)
VALUES
    ('01990000-0000-7000-8000-000000000311', '01990000-0000-7000-8000-000000000301', '01990000-0000-7000-8000-000000000002', 'owner', now()),
    ('01990000-0000-7000-8000-000000000312', '01990000-0000-7000-8000-000000000302', '01990000-0000-7000-8000-000000000003', 'owner', now())
ON CONFLICT DO NOTHING;
