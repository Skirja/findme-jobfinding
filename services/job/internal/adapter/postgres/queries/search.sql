-- Public job search and detail (API.md §6.3, §6.4, FR-311..FR-318, slice
-- S7, ADR-0014). A searchable job is active, public, not deleted, not
-- rejected, of a live organization and not past its deadline (the hourly
-- expiry may lag). campus_only jobs join for the campuses that verified the
-- caller (campuses, empty for everyone else; S10, ADR-0022).
--
-- q is matched by full text (websearch_to_tsquery over the weighted
-- search_vector, idx_jobs_search) or by trigram word similarity on the title
-- (idx_jobs_title_trgm) and the organization name (idx_organizations_name_trgm),
-- which tolerates typos and prefixes. An empty q, an empty array and a NULL
-- filter mean "no filter". Salary filters and the salary order use IDR jobs
-- only (the amounts the UI asks for are rupiah). SearchPublicJobs returns the page with the total
-- of all matches (one pass); CountPublicJobs serves a page past the end.
-- They share their WHERE clause; keep them in step. The keyword candidates are a union of
-- three index scans, so no row is matched by trigram one at a time.

-- name: SetSearchThreshold :exec
-- The word similarity a trigram match needs, for the rest of the
-- transaction (pg_trgm default 0.6 misses one dropped letter in a short
-- word: "tokopdia" ~ "Tokopedia" is 0.58).
SELECT set_config('pg_trgm.word_similarity_threshold', sqlc.arg(threshold)::text, true);

-- name: SearchPublicJobs :many
SELECT j.id, j.organization_id, j.category_id, j.title, j.slug, j.description, j.requirements, j.employment_type, j.experience_level, j.location_city, j.location_province, j.is_remote, j.salary_min, j.salary_max, j.currency, j.duration_months, j.start_date, j.application_deadline, j.experience_years_min, j.required_skills, j.nice_to_have_skills, j.is_featured, j.is_sponsored, j.status, j.moderation_status, j.visibility, j.audience_organization_id, j.view_count, j.application_count, j.posted_at, j.closed_at, j.created_at, j.updated_at,
       o.type AS org_type, o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key, o.verification_status AS org_verification_status,
       count(*) OVER () AS total
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.status = 'active' AND (j.visibility = 'public' OR (j.visibility = 'campus_only' AND j.audience_organization_id = ANY (sqlc.arg(campuses)::uuid[]))) AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date)
  AND (sqlc.arg(q)::text = '' OR j.id IN (
           SELECT k.id FROM jobs k WHERE k.search_vector @@ websearch_to_tsquery('simple', sqlc.arg(q)::text)
           UNION
           SELECT k.id FROM jobs k WHERE sqlc.arg(q)::text <% k.title
           UNION
           SELECT k.id FROM jobs k JOIN organizations m ON m.id = k.organization_id
           WHERE sqlc.arg(q)::text <% m.name))
  AND (cardinality(sqlc.arg(employment_types)::text[]) = 0 OR j.employment_type = ANY (sqlc.arg(employment_types)::text[]))
  AND (cardinality(sqlc.arg(experience_levels)::text[]) = 0 OR j.experience_level = ANY (sqlc.arg(experience_levels)::text[]))
  AND (sqlc.narg(city)::text IS NULL OR lower(j.location_city) = lower(sqlc.narg(city)::text))
  AND (sqlc.narg(province)::text IS NULL OR lower(j.location_province) = lower(sqlc.narg(province)::text))
  AND (sqlc.narg(is_remote)::boolean IS NULL OR j.is_remote = sqlc.narg(is_remote)::boolean)
  AND (sqlc.narg(salary_min)::bigint IS NULL OR (j.currency = 'IDR' AND coalesce(j.salary_max, j.salary_min) >= sqlc.narg(salary_min)::bigint))
  AND (sqlc.narg(salary_max)::bigint IS NULL OR (j.currency = 'IDR' AND coalesce(j.salary_min, j.salary_max) <= sqlc.narg(salary_max)::bigint))
  AND (sqlc.narg(category_id)::uuid IS NULL
       OR j.category_id = sqlc.narg(category_id)::uuid
       OR j.category_id IN (SELECT c.id FROM job_categories c WHERE c.parent_id = sqlc.narg(category_id)::uuid))
  AND (sqlc.narg(organization_id)::uuid IS NULL OR j.organization_id = sqlc.narg(organization_id)::uuid)
  AND (sqlc.narg(experience_years)::int IS NULL OR j.experience_years_min <= sqlc.narg(experience_years)::int)
-- FR-307, FR-308: sponsored, then featured first in every order (FR-313).
ORDER BY j.is_sponsored DESC, j.is_featured DESC,
    CASE WHEN sqlc.arg(sort)::text = 'relevance' AND sqlc.arg(q)::text <> '' THEN
        ts_rank_cd(j.search_vector, websearch_to_tsquery('simple', sqlc.arg(q)::text))
        + word_similarity(sqlc.arg(q)::text, j.title)
    END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort)::text = 'salary' AND j.currency = 'IDR' THEN coalesce(j.salary_max, j.salary_min) END DESC NULLS LAST,
    j.posted_at DESC, j.id DESC
LIMIT sqlc.arg(page_limit) OFFSET sqlc.arg(page_offset);

-- name: CountPublicJobs :one
SELECT count(*)
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.status = 'active' AND (j.visibility = 'public' OR (j.visibility = 'campus_only' AND j.audience_organization_id = ANY (sqlc.arg(campuses)::uuid[]))) AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date)
  AND (sqlc.arg(q)::text = '' OR j.id IN (
           SELECT k.id FROM jobs k WHERE k.search_vector @@ websearch_to_tsquery('simple', sqlc.arg(q)::text)
           UNION
           SELECT k.id FROM jobs k WHERE sqlc.arg(q)::text <% k.title
           UNION
           SELECT k.id FROM jobs k JOIN organizations m ON m.id = k.organization_id
           WHERE sqlc.arg(q)::text <% m.name))
  AND (cardinality(sqlc.arg(employment_types)::text[]) = 0 OR j.employment_type = ANY (sqlc.arg(employment_types)::text[]))
  AND (cardinality(sqlc.arg(experience_levels)::text[]) = 0 OR j.experience_level = ANY (sqlc.arg(experience_levels)::text[]))
  AND (sqlc.narg(city)::text IS NULL OR lower(j.location_city) = lower(sqlc.narg(city)::text))
  AND (sqlc.narg(province)::text IS NULL OR lower(j.location_province) = lower(sqlc.narg(province)::text))
  AND (sqlc.narg(is_remote)::boolean IS NULL OR j.is_remote = sqlc.narg(is_remote)::boolean)
  AND (sqlc.narg(salary_min)::bigint IS NULL OR (j.currency = 'IDR' AND coalesce(j.salary_max, j.salary_min) >= sqlc.narg(salary_min)::bigint))
  AND (sqlc.narg(salary_max)::bigint IS NULL OR (j.currency = 'IDR' AND coalesce(j.salary_min, j.salary_max) <= sqlc.narg(salary_max)::bigint))
  AND (sqlc.narg(category_id)::uuid IS NULL
       OR j.category_id = sqlc.narg(category_id)::uuid
       OR j.category_id IN (SELECT c.id FROM job_categories c WHERE c.parent_id = sqlc.narg(category_id)::uuid))
  AND (sqlc.narg(organization_id)::uuid IS NULL OR j.organization_id = sqlc.narg(organization_id)::uuid)
  AND (sqlc.narg(experience_years)::int IS NULL OR j.experience_years_min <= sqlc.narg(experience_years)::int);

-- name: PublicJobBySlug :one
-- FR-315: an active, closed or expired job of a live organization; drafts,
-- deleted and rejected jobs are not public. A campus_only job is returned
-- too: the use case serves it only to a verified student of its campus
-- (S10).
SELECT j.id, j.organization_id, j.category_id, j.title, j.slug, j.description, j.requirements, j.employment_type, j.experience_level, j.location_city, j.location_province, j.is_remote, j.salary_min, j.salary_max, j.currency, j.duration_months, j.start_date, j.application_deadline, j.experience_years_min, j.required_skills, j.nice_to_have_skills, j.is_featured, j.is_sponsored, j.status, j.moderation_status, j.visibility, j.audience_organization_id, j.view_count, j.application_count, j.posted_at, j.closed_at, j.created_at, j.updated_at,
       o.type AS org_type, o.name AS org_name, o.slug AS org_slug, o.logo_url AS org_logo_key, o.verification_status AS org_verification_status,
       c.name AS category_name, c.slug AS category_slug
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
LEFT JOIN job_categories c ON c.id = j.category_id
WHERE j.slug = $1 AND j.deleted_at IS NULL
  AND j.status IN ('active', 'closed', 'expired') AND j.moderation_status <> 'rejected';

-- name: SimilarPublicJobs :many
-- FR-315: other searchable jobs, same category first, then the same
-- employment type, newest first.
SELECT j.id, j.slug, j.title, o.name AS organization_name, j.employment_type, j.location_city, j.is_remote, j.posted_at
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE j.id <> sqlc.arg(id)::uuid
  AND j.status = 'active' AND j.visibility = 'public' AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date)
  AND ((sqlc.narg(category_id)::uuid IS NOT NULL AND j.category_id = sqlc.narg(category_id)::uuid)
       OR j.employment_type = sqlc.arg(employment_type)::text)
ORDER BY coalesce(j.category_id = sqlc.narg(category_id)::uuid, false) DESC,
    j.posted_at DESC, j.id DESC
LIMIT sqlc.arg(page_limit);

-- name: AddJobView :one
-- FR-316: one deduplicated view. updated_at is left alone: it is the
-- content's last change (sitemap lastmod).
UPDATE jobs SET view_count = view_count + 1
WHERE id = $1 AND deleted_at IS NULL
RETURNING view_count;
