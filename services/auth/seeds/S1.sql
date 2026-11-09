-- S1 demo accounts, one per role. DEV ONLY. Password of every account:
-- DemoPass123! (bcrypt, cost 12). Idempotent: existing emails are left as they are.
-- Seeds bypass the outbox, so no findme.user.registered.v1 is published; the
-- owning slices seed their own projections for these IDs.
INSERT INTO users (id, email, password_hash, role, status, email_verified, email_verified_at,
                   age_confirmed_at, terms_version, terms_accepted_at, consent_ip, created_at, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000000001', 'seeker@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'seeker', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now()),
    ('01990000-0000-7000-8000-000000000002', 'employer@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'employer', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now()),
    ('01990000-0000-7000-8000-000000000003', 'campus@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'campus', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now()),
    ('01990000-0000-7000-8000-000000000004', 'admin@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'admin', 'active', true, now(),
     now(), 'bootstrap', now(), NULL, now(), now()),
    ('01990000-0000-7000-8000-000000000005', 'unverified@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'seeker', 'active', false, NULL,
     now(), '2026-11-07', now(), NULL, now(), now())
ON CONFLICT (email) DO NOTHING;
