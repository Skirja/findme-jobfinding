-- Company reviews (slice S20, ADR-0032).

-- name: ReviewCompanyExists :one
-- A live company; campus and deleted organizations cannot be reviewed.
SELECT EXISTS (
    SELECT 1 FROM organizations
    WHERE id = $1 AND type = 'company' AND deleted_at IS NULL
);

-- name: ReviewOfferedApplication :one
-- The newest offered application of the user to a job of the organization
-- that is not deleted (ADR-0032 §1).
SELECT a.id
FROM applications a
JOIN jobs j ON j.id = a.job_id
WHERE j.organization_id = sqlc.arg(organization_id) AND a.user_id = sqlc.arg(user_id)
  AND a.status = 'offered' AND j.deleted_at IS NULL
ORDER BY a.applied_at DESC, a.id DESC
LIMIT 1;

-- name: CompanyReviewExists :one
-- Whether the user already reviewed the organization, whatever the status
-- (ADR-0032 §2).
SELECT EXISTS (
    SELECT 1 FROM company_reviews
    WHERE organization_id = sqlc.arg(organization_id) AND user_id = sqlc.arg(user_id)
);

-- name: InsertCompanyReview :one
INSERT INTO company_reviews (organization_id, user_id, application_id, rating_overall, rating_culture,
                             rating_compensation, rating_work_life_balance, title, body)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id, organization_id, user_id, application_id, rating_overall, rating_culture, rating_compensation,
          rating_work_life_balance, title, body, status, moderated_by, moderated_at, created_at, updated_at;

-- name: ApprovedCompanyReviews :many
-- Newest first (FR-1102).
SELECT id, organization_id, user_id, application_id, rating_overall, rating_culture, rating_compensation,
       rating_work_life_balance, title, body, status, moderated_by, moderated_at, created_at, updated_at
FROM company_reviews
WHERE organization_id = $1 AND status = 'approved'
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: ApprovedCompanyReviewTotals :one
-- Sums and counts of every approved review of the company (FR-1103); the
-- averages are rounded by the use case.
SELECT count(*) AS review_count,
       coalesce(sum(rating_overall), 0)::bigint AS overall_sum,
       count(rating_overall) AS overall_n,
       coalesce(sum(rating_culture), 0)::bigint AS culture_sum,
       count(rating_culture) AS culture_n,
       coalesce(sum(rating_compensation), 0)::bigint AS compensation_sum,
       count(rating_compensation) AS compensation_n,
       coalesce(sum(rating_work_life_balance), 0)::bigint AS work_life_balance_sum,
       count(rating_work_life_balance) AS work_life_balance_n,
       count(*) FILTER (WHERE rating_overall = 1) AS overall_1,
       count(*) FILTER (WHERE rating_overall = 2) AS overall_2,
       count(*) FILTER (WHERE rating_overall = 3) AS overall_3,
       count(*) FILTER (WHERE rating_overall = 4) AS overall_4,
       count(*) FILTER (WHERE rating_overall = 5) AS overall_5
FROM company_reviews
WHERE organization_id = $1 AND status = 'approved';

-- name: AdminListCompanyReviews :many
-- Oldest first (ADR-0032 §5).
SELECT r.id, r.organization_id, o.name AS organization_name, o.slug AS organization_slug, r.user_id, r.application_id,
       r.rating_overall, r.rating_culture, r.rating_compensation, r.rating_work_life_balance, r.title, r.body,
       r.status, r.moderated_by, r.moderated_at, r.created_at, r.updated_at,
       count(*) OVER () AS total
FROM company_reviews r
JOIN organizations o ON o.id = r.organization_id
WHERE r.status = sqlc.arg(status)
  AND (sqlc.narg(organization_id)::uuid IS NULL OR r.organization_id = sqlc.narg(organization_id)::uuid)
ORDER BY r.created_at, r.id
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: AdminCountCompanyReviews :one
-- Served, like the queue, by idx_company_reviews_status_created.
SELECT count(*) FROM company_reviews r
WHERE r.status = sqlc.arg(status)
  AND (sqlc.narg(organization_id)::uuid IS NULL OR r.organization_id = sqlc.narg(organization_id)::uuid);

-- name: AdminLockCompanyReview :one
SELECT r.id, r.organization_id, o.name AS organization_name, o.slug AS organization_slug, r.user_id, r.application_id,
       r.rating_overall, r.rating_culture, r.rating_compensation, r.rating_work_life_balance, r.title, r.body,
       r.status, r.moderated_by, r.moderated_at, r.created_at, r.updated_at
FROM company_reviews r
JOIN organizations o ON o.id = r.organization_id
WHERE r.id = $1
FOR UPDATE OF r;

-- name: AdminSetCompanyReviewStatus :exec
UPDATE company_reviews SET
    status = $2,
    moderated_by = $3,
    moderated_at = $4,
    updated_at = $4
WHERE id = $1;
