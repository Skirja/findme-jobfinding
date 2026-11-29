-- S5 public plans (API.md §8.1). DEV ONLY: in production plans are managed
-- by admins (FR-719, S18). Idempotent: an existing slug is left as it is.
-- The feature lines are display text as an admin types it, in the primary UI
-- language (Indonesian); pricing builds its own lines from the plan flags.
INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, is_featured_allowed, is_sponsored_allowed,
                   has_analytics, has_talent_pool, features)
VALUES
    ('Starter', 'starter', 299000, 30, 5, false, false, true, false,
     '["5 lowongan", "Analitik dasar", "Dukungan email"]'::jsonb),
    ('Pro', 'pro', 999000, 30, 20, true, true, true, true,
     '["20 lowongan", "Lowongan unggulan", "Lowongan bersponsor", "Analitik lanjutan", "Akses talent pool", "Dukungan prioritas"]'::jsonb),
    ('Enterprise', 'enterprise', 2499000, 90, 100, true, true, true, true,
     '["100 lowongan selama 90 hari", "Lowongan unggulan dan bersponsor", "Analitik lanjutan", "Akses talent pool", "Dukungan khusus"]'::jsonb)
ON CONFLICT (slug) DO NOTHING;
