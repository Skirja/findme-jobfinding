-- S4 demo data. DEV ONLY. The S1 demo accounts are seeded without an event,
-- so their delivery contacts are seeded here, together with a few in-app
-- notifications for the notification center. Idempotent (fixed IDs).
INSERT INTO recipient_contacts (user_id, email, source_event_id, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000000001', 'seeker@findme.local', '01990000-0000-7000-8000-000000000401', now()),
    ('01990000-0000-7000-8000-000000000002', 'employer@findme.local', '01990000-0000-7000-8000-000000000402', now()),
    ('01990000-0000-7000-8000-000000000003', 'campus@findme.local', '01990000-0000-7000-8000-000000000403', now()),
    ('01990000-0000-7000-8000-000000000004', 'admin@findme.local', '01990000-0000-7000-8000-000000000404', now()),
    ('01990000-0000-7000-8000-000000000005', 'unverified@findme.local', '01990000-0000-7000-8000-000000000405', now())
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO notifications (id, user_id, type, title, body, data, channel, is_read, read_at, sent_at, created_at)
VALUES
    ('01990000-0000-7000-8000-000000000411', '01990000-0000-7000-8000-000000000001', 'system',
     'Selamat datang di FINDME', 'Akun kamu sudah siap. Lengkapi profil untuk mulai memakai FINDME.',
     '{"kind": "welcome", "role": "seeker"}'::jsonb, 'both', false, NULL, now(), now()),
    ('01990000-0000-7000-8000-000000000412', '01990000-0000-7000-8000-000000000002', 'system',
     'Selamat datang di FINDME', 'Akun kamu sudah siap. Lengkapi profil untuk mulai memakai FINDME.',
     '{"kind": "welcome", "role": "employer"}'::jsonb, 'both', true, now(), now() - interval '1 day', now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000000413', '01990000-0000-7000-8000-000000000002', 'organization_verified',
     'Organisasi kamu sudah terverifikasi', 'Organisasi kamu kini menampilkan lencana terverifikasi.',
     '{"kind": "organization_verified", "organization_id": "01990000-0000-7000-8000-000000000301", "organization_type": "company", "status": "verified"}'::jsonb,
     'both', false, NULL, now(), now()),
    ('01990000-0000-7000-8000-000000000414', '01990000-0000-7000-8000-000000000003', 'system',
     'Selamat datang di FINDME', 'Akun kamu sudah siap. Lengkapi profil untuk mulai memakai FINDME.',
     '{"kind": "welcome", "role": "campus"}'::jsonb, 'both', false, NULL, now(), now())
ON CONFLICT (id) DO NOTHING;
