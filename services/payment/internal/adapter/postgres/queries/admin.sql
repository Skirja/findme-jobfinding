-- Billing administration for the Admin service (ADR-0030 §7; FR-717–FR-719,
-- FR-722): every subscription and transaction, the plan editor and the
-- daily billing counters.

-- name: ListAdminSubscriptions :many
SELECT sqlc.embed(s), sqlc.embed(p), (t.id IS NOT NULL)::boolean AS is_trial
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
LEFT JOIN free_trials t ON t.subscription_id = s.id
WHERE (sqlc.narg(status)::varchar IS NULL OR s.status = sqlc.narg(status)::varchar)
  AND (sqlc.narg(plan_id)::uuid IS NULL OR s.plan_id = sqlc.narg(plan_id)::uuid)
  AND (sqlc.narg(organization_id)::uuid IS NULL OR s.organization_id = sqlc.narg(organization_id)::uuid)
ORDER BY s.created_at DESC, s.id DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountAdminSubscriptions :one
SELECT count(*)
FROM subscriptions s
WHERE (sqlc.narg(status)::varchar IS NULL OR s.status = sqlc.narg(status)::varchar)
  AND (sqlc.narg(plan_id)::uuid IS NULL OR s.plan_id = sqlc.narg(plan_id)::uuid)
  AND (sqlc.narg(organization_id)::uuid IS NULL OR s.organization_id = sqlc.narg(organization_id)::uuid);

-- name: ListAdminTransactions :many
-- Provider responses are never read (ADR-0030 §7).
SELECT tr.id, tr.invoice_id, i.invoice_number,
       COALESCE(s.organization_id, pp.organization_id)::uuid AS organization_id,
       (i.subscription_id IS NOT NULL)::boolean AS is_subscription,
       p.name AS plan_name, tr.amount_idr, tr.payment_method, tr.status, tr.processed_at, tr.created_at
FROM transactions tr
JOIN invoices i ON i.id = tr.invoice_id
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE (sqlc.narg(status)::varchar IS NULL OR tr.status = sqlc.narg(status)::varchar)
  AND (sqlc.narg(payment_method)::varchar IS NULL OR tr.payment_method = sqlc.narg(payment_method)::varchar)
  AND (sqlc.narg(organization_id)::uuid IS NULL
       OR COALESCE(s.organization_id, pp.organization_id) = sqlc.narg(organization_id)::uuid)
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR tr.created_at >= sqlc.narg(from_at)::timestamptz)
  AND (sqlc.narg(before_at)::timestamptz IS NULL OR tr.created_at < sqlc.narg(before_at)::timestamptz)
ORDER BY tr.created_at DESC, tr.id DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountAdminTransactions :one
SELECT count(*)
FROM transactions tr
JOIN invoices i ON i.id = tr.invoice_id
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE (sqlc.narg(status)::varchar IS NULL OR tr.status = sqlc.narg(status)::varchar)
  AND (sqlc.narg(payment_method)::varchar IS NULL OR tr.payment_method = sqlc.narg(payment_method)::varchar)
  AND (sqlc.narg(organization_id)::uuid IS NULL
       OR COALESCE(s.organization_id, pp.organization_id) = sqlc.narg(organization_id)::uuid)
  AND (sqlc.narg(from_at)::timestamptz IS NULL OR tr.created_at >= sqlc.narg(from_at)::timestamptz)
  AND (sqlc.narg(before_at)::timestamptz IS NULL OR tr.created_at < sqlc.narg(before_at)::timestamptz);

-- name: ListAdminPlans :many
SELECT sqlc.embed(p),
       (SELECT count(*) FROM subscriptions s WHERE s.plan_id = p.id AND s.status = 'active')::bigint AS active_subscriptions
FROM plans p
ORDER BY p.price_idr, p.name, p.id;

-- name: CountActivePlanSubscriptions :one
SELECT count(*) FROM subscriptions WHERE plan_id = $1 AND status = 'active';

-- name: LockPlan :one
SELECT * FROM plans WHERE id = $1 FOR UPDATE;

-- name: InsertPlan :one
INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, is_featured_allowed, is_sponsored_allowed,
                   has_analytics, has_talent_pool, features, is_active, created_at, updated_at)
VALUES (sqlc.arg(name), sqlc.arg(slug), sqlc.arg(price_idr), sqlc.arg(duration_days), sqlc.arg(post_limit),
        sqlc.arg(is_featured_allowed), sqlc.arg(is_sponsored_allowed), sqlc.arg(has_analytics), sqlc.arg(has_talent_pool),
        sqlc.arg(features), sqlc.arg(is_active), sqlc.arg(at), sqlc.arg(at))
RETURNING *;

-- name: UpdatePlan :one
UPDATE plans
SET name = sqlc.arg(name), slug = sqlc.arg(slug), price_idr = sqlc.arg(price_idr), duration_days = sqlc.arg(duration_days),
    post_limit = sqlc.arg(post_limit), is_featured_allowed = sqlc.arg(is_featured_allowed),
    is_sponsored_allowed = sqlc.arg(is_sponsored_allowed), has_analytics = sqlc.arg(has_analytics),
    has_talent_pool = sqlc.arg(has_talent_pool), features = sqlc.arg(features), is_active = sqlc.arg(is_active),
    updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: PlanUsage :one
SELECT count(*) FILTER (WHERE status IN ('pending', 'active', 'suspended'))::bigint AS open,
       count(*)::bigint AS total
FROM subscriptions
WHERE plan_id = $1;

-- name: DeletePlan :exec
DELETE FROM plans WHERE id = $1;

-- name: DailyRevenue :one
SELECT COALESCE(sum(amount_idr), 0)::bigint
FROM invoices
WHERE status = 'paid' AND paid_at >= sqlc.arg(from_at) AND paid_at < sqlc.arg(before_at);

-- name: DailyCompletedPayments :one
SELECT count(*)
FROM transactions
WHERE status = 'success' AND processed_at >= sqlc.arg(from_at) AND processed_at < sqlc.arg(before_at);

-- name: DailyNewSubscriptions :one
SELECT count(*)
FROM subscriptions
WHERE activated_at >= sqlc.arg(from_at) AND activated_at < sqlc.arg(before_at);

-- name: DailyPostCreditsSold :one
SELECT COALESCE(sum(quantity), 0)::bigint
FROM post_purchases
WHERE activated_at >= sqlc.arg(from_at) AND activated_at < sqlc.arg(before_at);

-- name: LiveSubscriptionsByPlan :many
-- Active subscriptions live on day (end_date is exclusive).
SELECT p.slug, count(*)::bigint AS subscriptions
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
WHERE s.status = 'active' AND (s.end_date IS NULL OR s.end_date > sqlc.arg(day)::date)
GROUP BY p.slug
ORDER BY p.slug;
