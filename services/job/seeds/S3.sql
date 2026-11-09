-- S3 demo organizations. DEV ONLY. The owners are the S1 demo accounts
-- employer@findme.local (a verified company) and campus@findme.local (an
-- unverified campus). Idempotent. An organization is seeded together with
-- its owner member, and only when that account belongs to no organization
-- yet (a user belongs to at most one), so no organization is left without
-- an owner.
WITH demo (id, owner_user_id, member_id, type, name, slug, description, industry, website,
           location_city, location_province, employee_count, benefits, culture, academic_metadata,
           verification_status, verified_at) AS (
    VALUES
        ('01990000-0000-7000-8000-000000000301'::uuid, '01990000-0000-7000-8000-000000000002'::uuid,
         '01990000-0000-7000-8000-000000000311'::uuid, 'company', 'FINDME Demo Tech', 'findme-demo-tech',
         'Perusahaan teknologi demo yang membuka magang dan posisi entry-level untuk lulusan baru.',
         'Teknologi Informasi', 'https://example.com', 'Jakarta Selatan', 'DKI Jakarta', 45,
         '["BPJS Kesehatan", "Laptop kerja", "Mentoring mingguan"]'::jsonb,
         '{"values": ["Belajar terus", "Kolaborasi"], "description": "Hybrid, tiga hari di kantor."}'::jsonb,
         NULL::jsonb, 'verified', now()),
        ('01990000-0000-7000-8000-000000000302'::uuid, '01990000-0000-7000-8000-000000000003'::uuid,
         '01990000-0000-7000-8000-000000000312'::uuid, 'campus', 'Universitas Demo FINDME', 'universitas-demo-findme',
         'Kampus demo untuk mencoba fitur afiliasi dan magang khusus kampus.',
         NULL, 'https://example.ac.id', 'Depok', 'Jawa Barat', NULL,
         '[]'::jsonb, NULL::jsonb,
         '{"accreditation": "Unggul", "faculties": ["Teknik", "Ekonomi dan Bisnis"], "study_programs": ["Ilmu Komputer", "Sistem Informasi", "Manajemen"], "student_count": 12000}'::jsonb,
         'unverified', NULL::timestamptz)
),
fresh AS (
    SELECT d.* FROM demo d
    WHERE NOT EXISTS (SELECT 1 FROM organizations o WHERE o.id = d.id OR o.slug = d.slug)
      AND NOT EXISTS (SELECT 1 FROM organization_members m WHERE m.user_id = d.owner_user_id)
),
orgs AS (
    INSERT INTO organizations (id, owner_user_id, type, name, slug, description, industry, website,
                               location_city, location_province, employee_count, benefits, culture,
                               academic_metadata, verification_status, verified_at)
    SELECT id, owner_user_id, type, name, slug, description, industry, website,
           location_city, location_province, employee_count, benefits, culture,
           academic_metadata, verification_status, verified_at
    FROM fresh
    RETURNING id
)
INSERT INTO organization_members (id, organization_id, user_id, role, joined_at)
SELECT f.member_id, f.id, f.owner_user_id, 'owner', now()
FROM fresh f JOIN orgs ON orgs.id = f.id;
