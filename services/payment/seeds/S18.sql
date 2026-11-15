-- S18 billing administration demo data (FR-717–FR-719). DEV ONLY.
-- Idempotent: fixed IDs, invoice numbers and provider IDs; rows that exist
-- are left as they are.

-- A plan no longer offered: the admin plan editor lists it, pricing and
-- checkout hide it.
INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, has_analytics, features, is_active)
VALUES ('Basic (legacy)', 'basic-legacy', 149000, 30, 3, false, '["3 job posts"]'::jsonb, false)
ON CONFLICT (slug) DO NOTHING;

-- A paid invoice with one failed and one successful transaction for the
-- active Pro subscription of "Nusantara Talenta" (seed S16), so the admin
-- transaction table has rows. Nothing is seeded without that subscription.
INSERT INTO invoices (id, subscription_id, invoice_number, amount_idr, status, due_date, paid_at)
SELECT '01990000-0000-7000-8000-000000001801'::uuid, s.id, 'INV-2026-900001', 999000, 'paid', current_date, now()
FROM subscriptions s
WHERE s.organization_id = '01990000-0000-7000-8000-000000001611' AND s.status = 'active'
ON CONFLICT DO NOTHING;

INSERT INTO transactions (invoice_id, provider_payment_id, amount_idr, payment_method, status, processed_at, created_at)
SELECT i.id, v.provider_payment_id, 999000, v.payment_method, v.status, now() - v.age, now() - v.age
FROM invoices i
CROSS JOIN (VALUES ('seed-s18-failed', 'card', 'failed', interval '10 minutes'),
                   ('seed-s18-success', 'qris', 'success', interval '5 minutes'))
    AS v (provider_payment_id, payment_method, status, age)
WHERE i.id = '01990000-0000-7000-8000-000000001801'
ON CONFLICT DO NOTHING;
