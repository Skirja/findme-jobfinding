-- Job alert matching (FR-355; slice S9, ADR-0021). A job matches a saved
-- search when it is searchable (the SearchPublicJobs rule of search.sql:
-- active, public, live organization, not deleted, not rejected, deadline
-- not passed) and passes every filter of saved_searches.filter_params with
-- the meaning of GET /jobs. The filter block below mirrors the WHERE clause
-- of SearchPublicJobs; keep them in step. A job already named by an alert
-- of the search is never matched again. The trigram threshold is set per
-- transaction with SetSearchThreshold first.

-- name: InstantAlertMatches :many
-- The instant searches a just-posted job matches, locked.
SELECT s.id AS saved_search_id, s.user_id, s.name AS saved_search_name,
       j.id AS job_id, j.slug, j.title, o.name AS organization_name
FROM jobs j
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
JOIN saved_searches s ON s.alert_frequency = 'instant' AND s.created_at <= j.posted_at
WHERE j.id = sqlc.arg(job_id)::uuid
  AND j.status = 'active' AND j.visibility = 'public' AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date)
  AND (coalesce(s.filter_params->>'q', '') = ''
       OR j.search_vector @@ websearch_to_tsquery('simple', s.filter_params->>'q')
       OR (s.filter_params->>'q') <% j.title
       OR (s.filter_params->>'q') <% o.name)
  AND (coalesce(jsonb_array_length(s.filter_params->'employment_type'), 0) = 0
       OR j.employment_type IN (SELECT jsonb_array_elements_text(s.filter_params->'employment_type')))
  AND (coalesce(jsonb_array_length(s.filter_params->'experience_level'), 0) = 0
       OR j.experience_level IN (SELECT jsonb_array_elements_text(s.filter_params->'experience_level')))
  AND (s.filter_params->>'location_city' IS NULL OR lower(j.location_city) = lower(s.filter_params->>'location_city'))
  AND (s.filter_params->>'location_province' IS NULL OR lower(j.location_province) = lower(s.filter_params->>'location_province'))
  AND (s.filter_params->>'is_remote' IS NULL OR j.is_remote = (s.filter_params->>'is_remote')::boolean)
  AND (s.filter_params->>'salary_min' IS NULL
       OR (j.currency = 'IDR' AND coalesce(j.salary_max, j.salary_min) >= (s.filter_params->>'salary_min')::bigint))
  AND (s.filter_params->>'salary_max' IS NULL
       OR (j.currency = 'IDR' AND coalesce(j.salary_min, j.salary_max) <= (s.filter_params->>'salary_max')::bigint))
  AND (s.filter_params->>'category_id' IS NULL
       OR j.category_id = (s.filter_params->>'category_id')::uuid
       OR j.category_id IN (SELECT c.id FROM job_categories c WHERE c.parent_id = (s.filter_params->>'category_id')::uuid))
  AND (s.filter_params->>'organization_id' IS NULL OR j.organization_id = (s.filter_params->>'organization_id')::uuid)
  AND (s.filter_params->>'experience_years_min' IS NULL
       OR j.experience_years_min <= (s.filter_params->>'experience_years_min')::int)
  AND NOT EXISTS (SELECT 1 FROM job_alerts a
                  WHERE a.saved_search_id = s.id AND a.jobs_snapshot @> jsonb_build_array(jsonb_build_object('id', j.id)))
ORDER BY s.id
-- Locks the matched searches (in id order) against a concurrent digest or
-- frequency change, so no job is alerted twice to the same search.
FOR UPDATE OF s;

-- name: DueDigestSearches :many
-- Daily and weekly searches whose last alert (or creation) is at least one
-- window old, after the keyset cursor.
SELECT id FROM saved_searches
WHERE ((alert_frequency = 'daily' AND coalesce(last_alert_at, created_at) <= sqlc.arg(daily_before)::timestamptz)
    OR (alert_frequency = 'weekly' AND coalesce(last_alert_at, created_at) <= sqlc.arg(weekly_before)::timestamptz))
  AND id > sqlc.arg(after)::uuid
ORDER BY id
LIMIT sqlc.arg(page_limit);

-- name: LockDueDigestSearch :one
-- The search, if still due and not being handled by another replica.
SELECT id, user_id, name, alert_frequency, created_at
FROM saved_searches
WHERE id = sqlc.arg(id)::uuid
  AND ((alert_frequency = 'daily' AND coalesce(last_alert_at, created_at) <= sqlc.arg(daily_before)::timestamptz)
    OR (alert_frequency = 'weekly' AND coalesce(last_alert_at, created_at) <= sqlc.arg(weekly_before)::timestamptz))
FOR UPDATE SKIP LOCKED;

-- name: DigestAlertMatches :many
-- The new matches of one search: posted after the search was created and
-- after posted_after (the alert retention), newest first.
SELECT j.id AS job_id, j.slug, j.title, o.name AS organization_name
FROM saved_searches s
JOIN jobs j ON j.posted_at >= s.created_at AND j.posted_at > sqlc.arg(posted_after)::timestamptz
JOIN organizations o ON o.id = j.organization_id AND o.deleted_at IS NULL
WHERE s.id = sqlc.arg(saved_search_id)::uuid
  AND j.status = 'active' AND j.visibility = 'public' AND j.deleted_at IS NULL AND j.moderation_status <> 'rejected'
  AND (j.application_deadline IS NULL OR j.application_deadline >= sqlc.arg(today)::date)
  AND (coalesce(s.filter_params->>'q', '') = ''
       OR j.search_vector @@ websearch_to_tsquery('simple', s.filter_params->>'q')
       OR (s.filter_params->>'q') <% j.title
       OR (s.filter_params->>'q') <% o.name)
  AND (coalesce(jsonb_array_length(s.filter_params->'employment_type'), 0) = 0
       OR j.employment_type IN (SELECT jsonb_array_elements_text(s.filter_params->'employment_type')))
  AND (coalesce(jsonb_array_length(s.filter_params->'experience_level'), 0) = 0
       OR j.experience_level IN (SELECT jsonb_array_elements_text(s.filter_params->'experience_level')))
  AND (s.filter_params->>'location_city' IS NULL OR lower(j.location_city) = lower(s.filter_params->>'location_city'))
  AND (s.filter_params->>'location_province' IS NULL OR lower(j.location_province) = lower(s.filter_params->>'location_province'))
  AND (s.filter_params->>'is_remote' IS NULL OR j.is_remote = (s.filter_params->>'is_remote')::boolean)
  AND (s.filter_params->>'salary_min' IS NULL
       OR (j.currency = 'IDR' AND coalesce(j.salary_max, j.salary_min) >= (s.filter_params->>'salary_min')::bigint))
  AND (s.filter_params->>'salary_max' IS NULL
       OR (j.currency = 'IDR' AND coalesce(j.salary_min, j.salary_max) <= (s.filter_params->>'salary_max')::bigint))
  AND (s.filter_params->>'category_id' IS NULL
       OR j.category_id = (s.filter_params->>'category_id')::uuid
       OR j.category_id IN (SELECT c.id FROM job_categories c WHERE c.parent_id = (s.filter_params->>'category_id')::uuid))
  AND (s.filter_params->>'organization_id' IS NULL OR j.organization_id = (s.filter_params->>'organization_id')::uuid)
  AND (s.filter_params->>'experience_years_min' IS NULL
       OR j.experience_years_min <= (s.filter_params->>'experience_years_min')::int)
  AND NOT EXISTS (SELECT 1 FROM job_alerts a
                  WHERE a.saved_search_id = s.id AND a.jobs_snapshot @> jsonb_build_array(jsonb_build_object('id', j.id)))
ORDER BY j.posted_at DESC, j.id DESC
LIMIT sqlc.arg(page_limit);

-- name: InsertJobAlert :exec
INSERT INTO job_alerts (saved_search_id, jobs_snapshot, sent_at) VALUES ($1, $2, $3);

-- name: SetLastAlert :exec
UPDATE saved_searches SET last_alert_at = $2 WHERE id = $1;

-- name: DeleteOldJobAlerts :execrows
-- ERD §15: job_alerts are kept 90 days.
DELETE FROM job_alerts WHERE sent_at < $1;
