-- S17 admin moderation demo profiles. DEV ONLY. The Auth seed S17.sql accounts
-- are seeded without an event, so no findme.user.registered.v1 creates their
-- profiles (as S2.sql does for the S1 accounts): the suspended seeker, the
-- banned employer and the owners of the pending organizations of the Job
-- seed S17.sql. Idempotent: existing profiles are left as they are.
INSERT INTO profiles (user_id, role, full_name, headline, bio, location_city, location_province, language,
                      preferences)
VALUES
    ('01990000-0000-7000-8000-000000001701', 'seeker', 'Seeker Ditangguhkan', NULL, NULL, NULL, NULL, 'id', NULL),
    ('01990000-0000-7000-8000-000000001702', 'employer', 'Employer Diblokir', NULL, NULL, NULL, NULL, 'id', NULL),
    ('01990000-0000-7000-8000-000000001711', 'employer', 'Pemilik Perusahaan Tertunda', NULL, NULL, NULL, NULL, 'id', NULL),
    ('01990000-0000-7000-8000-000000001712', 'campus', 'Pengelola Kampus Tertunda', NULL, NULL, NULL, NULL, 'id', NULL)
ON CONFLICT (user_id) DO NOTHING;
