# ADR-0021: Saved jobs, saved searches and job alert rules

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-10
- **Deciders:** agent (S9), pending owner review

## Context
S9 (FR-351–FR-356) ships bookmarks, saved searches and job alerts. API.md §6.12, ERD §6.8–6.10 and the event catalog (API.md §14) give the endpoints and tables, but several rules were open:
- the shape of `filter_params`: the API.md example uses scalar fields (`employment_type: "internship"`), the ERD lists `{keyword, location, …}`, and the search endpoint (S7) takes multi-select arrays;
- how a job is matched to a saved search, when each frequency fires, and how "never alert the same job twice to the same search" is enforced without a dedicated table;
- what `findme.job.alert_triggered.v1` carries, given that Notification cannot read the Job schema;
- how the web knows that a job card is already saved;
- which jobs can be saved and stay listed, and whether save/unsave are idempotent;
- whether the number of saved searches is capped.

## Options considered
1. **`filter_params` shape:** (a) the API.md example (scalars), (b) the ERD key names, (c) exactly the filter parameters of `GET /jobs` (arrays for the multi-selects).
   (a) and (b) cannot hold every search the search page can express, so "save this search" would lose filters. **(c) chosen;** API.md and ERD are aligned to it.
2. **Matching:** (a) re-run the S7 search per saved search in Go, (b) one SQL predicate that reads the filters from `saved_searches.filter_params` and mirrors the S7 `WHERE` clause, (c) an external matcher.
   (a) is one query per saved search per job; (c) is outside ADR-0014. **(b) chosen:** one query per posted job (instant) and one per due saved search (digest).
3. **Dedup:** (a) a new `job_alert_jobs` table, (b) the existing `job_alerts.jobs_snapshot` with a containment check and a GIN index, (c) Redis.
   (a) adds a table the ERD does not have; (c) would hold business state (ADR-0011). **(b) chosen.**
4. **Event payload:** (a) only the catalog fields (`saved_search_id`, `user_id`, `job_ids`, `alert_frequency`), (b) add `saved_search_name` and `jobs` (`id`, `slug`, `title`, `organization_name`).
   With (a) Notification would need a new RPC to write a useful email. **(b) chosen,** like ADR-0020 did for application events.
5. **Saved state on cards:** (a) the web lists all saved jobs and builds a set, (b) a new endpoint of saved IDs, (c) an `is_saved` field on the search results and the public job detail.
   (a) breaks past one page; (b) adds an endpoint. **(c) chosen;** the handler fills it with one query for the page's job IDs.

## Decision
- **Filters:** `filter_params` holds the `GET /jobs` filters (`q`, `employment_type[]`, `experience_level[]`, `location_city`, `location_province`, `is_remote`, `salary_min`, `salary_max`, `category_id`, `organization_id`, `experience_years_min`) with the same bounds and meaning; sort and paging are not saved.
- **Matching:** a job matches when it is searchable (active, public, live organization, not rejected, deadline not passed) and passes every filter as `GET /jobs` would (full text or trigram on `q`). `campus_only` jobs are not alerted until S10.
- **Instant:** Job consumes its own `findme.job.posted.v1` (durable `job-alert-matcher`) and, in the consumer transaction, records one alert per matching `instant` search and publishes the event.
- **Daily / weekly digest:** a ticker in Job (every 15 minutes) takes each `daily` / `weekly` search whose last alert (or creation) is at least 24 hours / 7 days old, with `FOR UPDATE SKIP LOCKED` so replicas do not double-send. Its candidates are matching jobs posted after the search was created and within the 90-day retention of `job_alerts`, not alerted to it before, newest first. A search with no new match is left as it is and checked again on the next tick, so an alert is sent at most once per window.
- **Cap and dedup:** at most 20 jobs per alert (the rest wait for the next one); a job already in any `jobs_snapshot` of the search is never alerted again, also after the filters or the frequency change. `job_alerts` older than 90 days are deleted by the same ticker (ERD §15 retention).
- **Event:** `findme.job.alert_triggered.v1` adds `saved_search_name` and `jobs`. Notification creates a `job_alert` in-app notification and the bilingual `job_alert` email; both follow the `job_alerts` preference (FR-907).
- **Saved jobs:** only a job with a public page (active, closed or expired, public, live organization, not rejected) can be saved, else `404`. Save is idempotent (`201` new, `200` already saved); unsave is idempotent (`200`). The list keeps a saved job while its page exists, with its status.
- **Saved searches:** at most 20 per seeker (`422 LIMIT_REACHED`); `alert_frequency` defaults to `off` (ERD).
- **`is_saved`:** `JobListItem` and `JobDetail` carry `is_saved`, true only for the seeker who saved the job.

## Consequences
- Positive: one source of filter semantics (S7) for search, saved search and alerts; no new table, RPC or dependency.
- Negative / costs: the matching predicate is a second copy of the S7 `WHERE` clause and must stay in step with it; a daily search without matches is re-queried every tick.
- Follow-ups: S10 adds `campus_only` matching for verified students; the S7 search contract gained one field.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Scalar `filter_params` (API.md example) | Cannot hold the multi-select search filters |
| `job_alert_jobs` table | Not in the ERD; the snapshot already records the jobs |
| Advance `last_alert_at` without an alert | Misstates the column ("last alert time") |
