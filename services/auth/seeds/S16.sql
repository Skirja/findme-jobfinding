-- S16 talent pool demo accounts. DEV ONLY. Password of every account:
-- DemoPass123! (the S1 bcrypt hash). talent.employer@findme.local owns the
-- company "Nusantara Talenta" (Job seed S16.sql) whose Pro plan has the talent
-- pool (Payment seed S16.sql); employer@findme.local keeps no plan, so it
-- sees the plan gate (FR-363). siti@findme.local opted in to the talent pool,
-- andi@findme.local did not (User seed S16.sql). Idempotent: existing emails
-- are left as they are.
INSERT INTO users (id, email, password_hash, role, status, email_verified, email_verified_at,
                   age_confirmed_at, terms_version, terms_accepted_at, consent_ip, created_at, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000001601', 'talent.employer@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'employer', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now()),
    ('01990000-0000-7000-8000-000000001602', 'siti@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'seeker', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now()),
    ('01990000-0000-7000-8000-000000001603', 'andi@findme.local',
     '$2a$12$fUgOVnZ4nEGVUG.YgZVEdOqcxNKgz7yyL4PvdbMnNiXdMmuKQ2nyq', 'seeker', 'active', true, now(),
     now(), '2026-11-07', now(), NULL, now(), now())
ON CONFLICT (email) DO NOTHING;
