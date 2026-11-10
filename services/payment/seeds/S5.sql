-- S5 public plans (API.md §8.1). DEV ONLY: in production plans are managed
-- by admins (FR-719, S18). Idempotent: an existing slug is left as it is.
INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, is_featured_allowed, is_sponsored_allowed,
                   has_analytics, has_talent_pool, features)
VALUES
    ('Starter', 'starter', 299000, 30, 5, false, false, true, false,
     '["5 job posts", "Basic analytics", "Email support"]'::jsonb),
    ('Pro', 'pro', 999000, 30, 20, true, true, true, true,
     '["20 job posts", "Featured listings", "Sponsored listings", "Advanced analytics", "Talent pool access", "Priority support"]'::jsonb),
    ('Enterprise', 'enterprise', 2499000, 90, 100, true, true, true, true,
     '["100 job posts over 90 days", "Featured and sponsored listings", "Advanced analytics", "Talent pool access", "Dedicated support"]'::jsonb)
ON CONFLICT (slug) DO NOTHING;
