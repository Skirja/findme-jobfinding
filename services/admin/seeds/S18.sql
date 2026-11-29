-- S18 admin demo data. DEV ONLY. Idempotent: rows whose id, open-report
-- key, live slug or stat_date already exist are left as they are, so real
-- aggregator rows are never overwritten.
--
-- Reports (ADR-0030 §1-§3): one per status, by the S1 accounts
-- (seeker@, employer@, campus@findme.local) on S1/S17 seed targets;
-- admin@findme.local (…0004) made the decisions, with their log rows.
INSERT INTO reports (id, reporter_id, target_type, target_id, reason, description, status,
                     resolved_by, resolution_note, resolved_at, created_at, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000001801', '01990000-0000-7000-8000-000000000001', 'job',
     '01990000-0000-7000-8000-000000001742', 'fraud', 'Lowongan meminta biaya pendaftaran sebelum wawancara.',
     'pending', NULL, NULL, NULL, now() - interval '3 hours', now() - interval '3 hours'),
    ('01990000-0000-7000-8000-000000001802', '01990000-0000-7000-8000-000000000003', 'user',
     '01990000-0000-7000-8000-000000000005', 'spam', 'Mengirim pesan promosi berulang ke mahasiswa.',
     'pending', NULL, NULL, NULL, now() - interval '1 day', now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000001803', '01990000-0000-7000-8000-000000000002', 'organization',
     '01990000-0000-7000-8000-000000001721', 'inappropriate', NULL,
     'reviewed', '01990000-0000-7000-8000-000000000004', 'Sedang dicek bersama tim verifikasi.', NULL,
     now() - interval '2 days', now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000001804', '01990000-0000-7000-8000-000000000001', 'message',
     '01990000-0000-7000-8000-000000001891', 'spam', NULL,
     'dismissed', '01990000-0000-7000-8000-000000000004', 'Pesan wajar, tidak melanggar aturan.',
     now() - interval '4 days', now() - interval '5 days', now() - interval '4 days'),
    ('01990000-0000-7000-8000-000000001805', '01990000-0000-7000-8000-000000000002', 'company_review',
     '01990000-0000-7000-8000-000000001892', 'other', 'Ulasan berisi data pribadi karyawan.',
     'resolved', '01990000-0000-7000-8000-000000000004', 'Penulis ulasan diberi peringatan.',
     now() - interval '6 days', now() - interval '7 days', now() - interval '6 days')
ON CONFLICT DO NOTHING;

INSERT INTO moderation_logs (id, admin_id, action, entity_type, entity_id, old_value, new_value, note, created_at)
VALUES
    ('01990000-0000-7000-8000-000000001811', '01990000-0000-7000-8000-000000000004', 'review', 'report',
     '01990000-0000-7000-8000-000000001803', '{"status": "pending"}', '{"status": "reviewed", "action": "review"}',
     'Sedang dicek bersama tim verifikasi.', now() - interval '1 day'),
    ('01990000-0000-7000-8000-000000001812', '01990000-0000-7000-8000-000000000004', 'dismiss', 'report',
     '01990000-0000-7000-8000-000000001804', '{"status": "pending"}', '{"status": "dismissed", "action": "dismiss"}',
     'Pesan wajar, tidak melanggar aturan.', now() - interval '4 days'),
    ('01990000-0000-7000-8000-000000001813', '01990000-0000-7000-8000-000000000004', 'resolve', 'report',
     '01990000-0000-7000-8000-000000001805', '{"status": "pending"}', '{"status": "resolved", "action": "warn"}',
     'Penulis ulasan diberi peringatan.', now() - interval '6 days')
ON CONFLICT DO NOTHING;

-- CMS content (ADR-0030 §8), authored by admin@findme.local: published
-- legal pages, an about page, a help page with a FAQ child and a blog
-- draft.
INSERT INTO cms_content (id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000001821', 'about-us', 'Tentang FINDME',
     E'# Tentang FINDME\n\nFINDME adalah portal **magang** dan pekerjaan *entry-level* untuk mahasiswa dan lulusan baru.\n\n- Lowongan terverifikasi\n- Rekomendasi berbasis keahlian\n- Kemitraan kampus',
     'page', 'published', NULL,
     '{"seo_title": "Tentang FINDME - Portal Magang", "seo_description": "Kenali FINDME, portal magang dan pekerjaan entry-level."}',
     '01990000-0000-7000-8000-000000000004', now() - interval '20 days', now() - interval '21 days', now() - interval '20 days'),
    ('01990000-0000-7000-8000-000000001822', 'terms', 'Syarat dan Ketentuan',
     E'# Syarat dan Ketentuan\n\n1. Pengguna wajib memberikan data yang benar.\n2. Perusahaan dilarang memungut biaya dari pelamar.\n\nLihat juga [Kebijakan Privasi](/privacy).',
     'terms', 'published', NULL, '{"seo_title": "Syarat dan Ketentuan FINDME"}',
     '01990000-0000-7000-8000-000000000004', now() - interval '30 days', now() - interval '30 days', now() - interval '30 days'),
    ('01990000-0000-7000-8000-000000001823', 'privacy', 'Kebijakan Privasi',
     E'# Kebijakan Privasi\n\nKami hanya memproses data yang diperlukan untuk proses rekrutmen.\n\n> Data Anda tidak dijual kepada pihak ketiga.',
     'privacy', 'published', NULL, NULL,
     '01990000-0000-7000-8000-000000000004', now() - interval '30 days', now() - interval '30 days', now() - interval '30 days'),
    ('01990000-0000-7000-8000-000000001824', 'help', 'Pusat Bantuan',
     E'# Pusat Bantuan\n\nTemukan jawaban atas pertanyaan yang sering diajukan.',
     'page', 'published', NULL, NULL,
     '01990000-0000-7000-8000-000000000004', now() - interval '10 days', now() - interval '10 days', now() - interval '10 days'),
    ('01990000-0000-7000-8000-000000001825', 'cara-melamar', 'Bagaimana cara melamar lowongan?',
     E'## Cara melamar\n\n1. Lengkapi profil dan unggah CV.\n2. Buka detail lowongan lalu tekan `Lamar`.\n3. Pantau status di menu Lamaran.',
     'faq', 'published', '01990000-0000-7000-8000-000000001824', NULL,
     '01990000-0000-7000-8000-000000000004', now() - interval '9 days', now() - interval '9 days', now() - interval '9 days'),
    ('01990000-0000-7000-8000-000000001826', 'tips-wawancara-magang', 'Tips Wawancara Magang Pertama',
     E'# Tips Wawancara Magang Pertama\n\nPersiapkan cerita proyek kuliah Anda dengan metode **STAR**.\n\n```\nSituation, Task, Action, Result\n```',
     'blog', 'draft', NULL, '{"seo_description": "Panduan singkat menghadapi wawancara magang pertama."}',
     '01990000-0000-7000-8000-000000000004', NULL, now() - interval '2 days', now() - interval '1 day')
ON CONFLICT DO NOTHING;

-- Daily platform stats for the 45 complete days before today (UTC), so the
-- analytics charts and the dashboard growth show data (ADR-0030 §4-§6).
-- The figures are deterministic per day offset n (45 = oldest).
--
-- The user figures match the platform users of the auth seeds (5 seekers,
-- 4 employers, 2 campus users = 11; admins are not counted), so the analytics
-- total never exceeds the dashboard's live total_users: one user joins every
-- fourth day from n = 45 to n = 5 (11 joins: seekers first and then
-- alternating with employers, the two campus users last), and total_users is
-- the running count. c is that count, i the join's index (0 = first) and j
-- whether a user joins on day n.
WITH d AS (
    SELECT n, LEAST(11, (45 - n) / 4 + 1) AS c, (45 - n) / 4 AS i, (n % 4 = 1 AND n >= 5) AS j
    FROM generate_series(1, 45) AS n
)
INSERT INTO platform_stats (stat_date, total_users, total_seekers, total_employers, total_organizations,
                            total_jobs, total_active_jobs, total_applications, revenue_idr, extra_stats)
SELECT (now() AT TIME ZONE 'UTC')::date - n,
       c, (LEAST(c, 9) + 1) / 2, LEAST(c, 9) / 2, 8 + (46 - n) / 5,
       20 + (46 - n) * 2, 14 + (46 - n), 80 + (46 - n) * 9,
       ((n * 3) % 4) * 199000,
       jsonb_build_object(
           'new_users', j::int,
           'new_users_by_role', jsonb_build_object(
               'seeker', (j AND i < 9 AND i % 2 = 0)::int,
               'employer', (j AND i < 9 AND i % 2 = 1)::int,
               'campus', (j AND i >= 9)::int),
           'jobs_posted', 1 + (n * 5) % 6,
           'applications_submitted', 5 + (n * 13) % 17,
           'organizations_created', (n % 5 = 0)::int,
           'completed_payments', (n * 3) % 4,
           'new_subscriptions', (n * 3) % 4,
           'active_subscriptions', jsonb_build_object('total', 4 + (46 - n) / 9, 'by_plan', jsonb_build_object('basic', 3, 'pro', 1 + (46 - n) / 9)),
           'post_credits_sold', n % 3)
FROM d
ON CONFLICT (stat_date) DO NOTHING;
