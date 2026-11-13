-- S17 admin moderation demo accounts. DEV ONLY. Password of every account:
-- DemoPass123! (the S1 bcrypt hash). suspended@findme.local is suspended for
-- 30 days from the seed run and banned@findme.local is banned, so the admin
-- user table shows every status (ADR-0029 §2); log in as admin@findme.local
-- (S1) to restore them. Their User profiles and Notification delivery
-- contacts come from the User and Notification seeds S17.sql. Idempotent:
-- existing emails are left as they are.
INSERT INTO users (id, email, password_hash, role, status, email_verified, email_verified_at,
                   age_confirmed_at, terms_version, terms_accepted_at, consent_ip, created_at, updated_at,
                   suspended_until, status_reason)
VALUES
    ('01990000-0000-7000-8000-000000001701', 'suspended@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'seeker', 'suspended', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now(),
     now() + interval '30 days', 'Mengirim spam ke banyak perusahaan'),
    ('01990000-0000-7000-8000-000000001702', 'banned@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'employer', 'banned', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now(),
     NULL, 'Lowongan palsu yang meminta biaya pendaftaran'),
    -- Active owners of the pending organizations of the Job S17 seed.
    ('01990000-0000-7000-8000-000000001711', 'pending.company@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'employer', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now(),
     NULL, NULL),
    ('01990000-0000-7000-8000-000000001712', 'pending.campus@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'campus', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now(),
     NULL, NULL)
ON CONFLICT (email) DO NOTHING;
