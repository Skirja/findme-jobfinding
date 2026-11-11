-- S10 demo student affiliation. DEV ONLY. unverified@findme.local asks the
-- S3 demo campus "Universitas Demo FINDME" for verification, so the campus
-- queue of campus@findme.local is not empty. Seeded without an evidence
-- file (the evidence download is 404). seeker@findme.local has no
-- affiliation, so the request and verification flow can be tried end to
-- end. Idempotent.
INSERT INTO student_affiliations (id, profile_id, campus_organization_id, student_number, academic_email, status)
SELECT '01990000-0000-7000-8000-000000001001'::uuid, p.id, '01990000-0000-7000-8000-000000000302'::uuid,
       '2306000001', 'unverified@example.ac.id', 'pending'
FROM profiles p
WHERE p.user_id = '01990000-0000-7000-8000-000000000005'
ON CONFLICT DO NOTHING;
