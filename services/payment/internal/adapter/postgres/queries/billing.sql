-- Plans, subscriptions, trials, post purchases, invoices and transactions
-- (ERD §8.1–§8.6).

-- name: ListPublicPlans :many
SELECT * FROM plans
WHERE is_active AND slug <> 'campus-partnership' AND price_idr > 0
ORDER BY price_idr, name;

-- name: GetPlan :one
SELECT * FROM plans WHERE id = $1;

-- name: GetPlanBySlug :one
SELECT * FROM plans WHERE slug = $1;

-- name: LockLiveSubscription :one
SELECT sqlc.embed(s), sqlc.embed(p), (t.id IS NOT NULL)::boolean AS is_trial
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
LEFT JOIN free_trials t ON t.subscription_id = s.id
WHERE s.organization_id = sqlc.arg(organization_id) AND s.status = 'active'
  AND (s.end_date IS NULL OR s.end_date > sqlc.arg(day)::date)
FOR UPDATE OF s;

-- name: LockSubscription :one
SELECT sqlc.embed(s), sqlc.embed(p), (t.id IS NOT NULL)::boolean AS is_trial
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
LEFT JOIN free_trials t ON t.subscription_id = s.id
WHERE s.id = $1
FOR UPDATE OF s;

-- name: CurrentSubscription :one
-- The live subscription first, else the most recently ended one. Pending
-- subscriptions, and ones cancelled before they were ever activated (a
-- rejected checkout), are never current. end_date is exclusive.
SELECT sqlc.embed(s), sqlc.embed(p), (t.id IS NOT NULL)::boolean AS is_trial
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
LEFT JOIN free_trials t ON t.subscription_id = s.id
WHERE s.organization_id = sqlc.arg(organization_id) AND s.status <> 'pending' AND s.activated_at IS NOT NULL
ORDER BY (s.status = 'active' AND (s.end_date IS NULL OR s.end_date > sqlc.arg(day)::date)) DESC,
         s.updated_at DESC, s.id DESC
LIMIT 1;

-- name: InsertSubscription :one
INSERT INTO subscriptions (organization_id, plan_id, status, posts_limit)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ActivateSubscription :exec
UPDATE subscriptions
SET status = 'active', start_date = sqlc.arg(start_date), end_date = sqlc.narg(end_date),
    activated_at = sqlc.arg(at), cancelled_at = NULL, updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: CancelSubscription :exec
UPDATE subscriptions SET status = 'cancelled', cancelled_at = sqlc.arg(at), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: ExpireSubscription :exec
UPDATE subscriptions SET status = 'expired', expired_at = sqlc.arg(at), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: MarkReminderSent :exec
UPDATE subscriptions SET expiry_reminder_sent_at = sqlc.arg(at), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: AddSubscriptionPosts :exec
UPDATE subscriptions SET posts_used = GREATEST(posts_used + sqlc.arg(delta)::int, 0), updated_at = now()
WHERE id = sqlc.arg(id);

-- name: AddTrialPosts :exec
UPDATE free_trials SET posts_used = GREATEST(posts_used + sqlc.arg(delta)::int, 0)
WHERE subscription_id = sqlc.arg(subscription_id);

-- name: ExpiringSubscriptions :many
SELECT sqlc.embed(s), sqlc.embed(p), (t.id IS NOT NULL)::boolean AS is_trial
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
LEFT JOIN free_trials t ON t.subscription_id = s.id
WHERE s.status = 'active' AND s.expiry_reminder_sent_at IS NULL
  AND s.end_date BETWEEN sqlc.arg(from_day)::date AND sqlc.arg(to_day)::date
ORDER BY s.end_date, s.id
LIMIT sqlc.arg(lim);

-- name: EndedSubscriptions :many
SELECT sqlc.embed(s), sqlc.embed(p), (t.id IS NOT NULL)::boolean AS is_trial
FROM subscriptions s
JOIN plans p ON p.id = s.plan_id
LEFT JOIN free_trials t ON t.subscription_id = s.id
WHERE s.status = 'active' AND s.end_date <= sqlc.arg(day)::date
ORDER BY s.end_date, s.id
LIMIT sqlc.arg(lim);

-- name: ProvisionCampusPlan :exec
INSERT INTO subscriptions (organization_id, plan_id, status, start_date, posts_limit, activated_at)
VALUES (sqlc.arg(organization_id), sqlc.arg(plan_id), 'active', sqlc.arg(day), 0, sqlc.arg(at))
ON CONFLICT (organization_id) WHERE status = 'active' DO NOTHING;

-- name: TrialExists :one
SELECT EXISTS (SELECT 1 FROM free_trials WHERE organization_id = $1);

-- name: InsertTrial :one
INSERT INTO free_trials (organization_id, subscription_id, start_date, end_date, posts_limit)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: EndTrial :exec
UPDATE free_trials SET is_active = false, ended_at = sqlc.arg(at)
WHERE subscription_id = sqlc.arg(subscription_id) AND is_active;

-- name: InsertPostPurchase :one
INSERT INTO post_purchases (organization_id, quantity, unit_price_idr, total_amount_idr, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: LockPostPurchase :one
SELECT * FROM post_purchases WHERE id = $1 FOR UPDATE;

-- name: ActivatePostPurchase :exec
UPDATE post_purchases SET status = 'active', activated_at = sqlc.arg(at), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id) AND status IN ('pending', 'cancelled');

-- name: CancelPostPurchase :exec
UPDATE post_purchases SET status = 'cancelled', updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id) AND status = 'pending';

-- name: LockUsableCredit :one
SELECT * FROM post_purchases
WHERE organization_id = $1 AND status = 'active' AND posts_used < quantity
ORDER BY activated_at, id
LIMIT 1
FOR UPDATE;

-- name: AddPurchasePosts :exec
UPDATE post_purchases
SET posts_used = LEAST(GREATEST(posts_used + sqlc.arg(delta)::int, 0), quantity),
    status = CASE
        WHEN status IN ('active', 'exhausted') AND LEAST(GREATEST(posts_used + sqlc.arg(delta)::int, 0), quantity) >= quantity THEN 'exhausted'
        WHEN status IN ('active', 'exhausted') THEN 'active'
        ELSE status END,
    updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: ListPostPurchases :many
SELECT * FROM post_purchases
WHERE organization_id = $1
ORDER BY created_at DESC, id DESC
LIMIT $2 OFFSET $3;

-- name: CountPostPurchases :one
SELECT count(*) FROM post_purchases WHERE organization_id = $1;

-- name: CreditsRemaining :one
SELECT COALESCE(sum(quantity - posts_used), 0)::bigint
FROM post_purchases
WHERE organization_id = $1 AND status = 'active';

-- name: NextInvoiceNumber :one
SELECT nextval('invoice_number_seq')::bigint;

-- name: InsertInvoice :one
INSERT INTO invoices (subscription_id, post_purchase_id, invoice_number, amount_idr, currency, status, due_date)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: SetInvoiceCheckout :exec
UPDATE invoices
SET provider_payment_request_id = sqlc.arg(provider_id), checkout_url = sqlc.arg(checkout_url), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: SetInvoiceProviderID :exec
UPDATE invoices SET provider_payment_request_id = sqlc.arg(provider_id), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: SetInvoiceStatus :exec
UPDATE invoices SET status = sqlc.arg(status), paid_at = COALESCE(sqlc.narg(paid_at), paid_at), updated_at = sqlc.arg(at)
WHERE id = sqlc.arg(id);

-- name: InvoiceByNumber :one
SELECT sqlc.embed(i), COALESCE(s.organization_id, pp.organization_id)::uuid AS organization_id,
       p.name AS plan_name, pp.quantity AS quantity
FROM invoices i
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE i.invoice_number = $1;

-- name: LockInvoiceByNumber :one
SELECT sqlc.embed(i), COALESCE(s.organization_id, pp.organization_id)::uuid AS organization_id,
       p.name AS plan_name, pp.quantity AS quantity
FROM invoices i
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE i.invoice_number = $1
FOR UPDATE OF i;

-- name: GetInvoice :one
SELECT sqlc.embed(i), COALESCE(s.organization_id, pp.organization_id)::uuid AS organization_id,
       p.name AS plan_name, pp.quantity AS quantity
FROM invoices i
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE i.id = sqlc.arg(id) AND COALESCE(s.organization_id, pp.organization_id) = sqlc.arg(organization_id);

-- name: ListInvoices :many
SELECT sqlc.embed(i), COALESCE(s.organization_id, pp.organization_id)::uuid AS organization_id,
       p.name AS plan_name, pp.quantity AS quantity
FROM invoices i
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE COALESCE(s.organization_id, pp.organization_id) = sqlc.arg(organization_id)
ORDER BY i.created_at DESC, i.id DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountInvoices :one
SELECT count(*)
FROM invoices i
LEFT JOIN subscriptions s ON s.id = i.subscription_id
LEFT JOIN post_purchases pp ON pp.id = i.post_purchase_id
WHERE COALESCE(s.organization_id, pp.organization_id) = $1;

-- name: ListTransactions :many
SELECT * FROM transactions WHERE invoice_id = $1 ORDER BY created_at, id;

-- name: InsertTransaction :execrows
INSERT INTO transactions (invoice_id, provider_payment_id, amount_idr, payment_method, status, provider_response, processed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (provider_payment_id) DO NOTHING;
