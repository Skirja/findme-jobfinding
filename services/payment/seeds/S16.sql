-- S16 talent pool demo plan. DEV ONLY. The company "Nusantara Talenta" (Job
-- seed S16.sql, owner talent.employer@findme.local) has an active Pro
-- subscription, whose plan has the talent pool (FR-363), from today for the
-- plan's 30 days. Idempotent: nothing is seeded while the organization has an
-- active subscription or when the Pro plan is missing.
INSERT INTO subscriptions (organization_id, plan_id, status, start_date, end_date, posts_limit, activated_at)
SELECT '01990000-0000-7000-8000-000000001611'::uuid, p.id, 'active', current_date, current_date + p.duration_days,
       p.post_limit, now()
FROM plans p
WHERE p.slug = 'pro'
  AND NOT EXISTS (SELECT 1 FROM subscriptions s
                  WHERE s.organization_id = '01990000-0000-7000-8000-000000001611' AND s.status = 'active');
