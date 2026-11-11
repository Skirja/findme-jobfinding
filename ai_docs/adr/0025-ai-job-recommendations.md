# ADR-0025: AI job recommendations (matching score, cache freshness, display data, semantic assist)

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-12
- **Deciders:** agent (S13), pending owner review

## Context
S13 (FR-601–FR-607) adds job recommendations to the AI service. SRS §3.6.1, API.md §9.1, ERD §9.5 and TDD §4.2 fix the endpoints, the table and the two Job RPCs (`ListActiveJobs`, `GetApplications`), but several points were open:
- the score formula was not defined ("skills overlap, level, location/remote, type, preferences");
- FR-606 asks for a 24 h / profile-change refresh and API.md for a refresh on `findme.job.posted.v1`, but nothing says *who* is refreshed or how a profile change is detected (`profile_version` only versions the skills);
- the API.md §9.1 response shows the job's organization (name, slug, logo URL, verification status) and skill names, while `ListActiveJobs` returns only an `organization_id` and skill ids, and no RPC in AI's allowlist returns organization or skill display data;
- closed jobs must disappear (TODO S13 test), but there is no `job.closed` event;
- FR-607 asks for "semantic assistance as needed" without saying where it applies;
- pagination ("paginated" in TODO vs `limit` only in API.md), the dismiss response and the language of `match_reasons` were not specified.

## Options considered
1. **Refresh trigger:** (a) regenerate every seeker's list in the background every 24 h and on every `job.posted`; (b) mark lists stale (24 h age, profile change, `job.posted`) and regenerate lazily on the seeker's next read. Chosen: (b). It gives the same observable behaviour, costs nothing for idle seekers and never fans out one event into thousands of LLM calls.
2. **Profile change detection:** (a) `profile_version` from `GetUserProfile`; (b) a SHA-256 of the matching inputs (skills, educations, experiences, preferences, location). Chosen: (b), because preferences, education and location changes do not bump `profile_version`.
3. **Display data:** (a) call Job/User at every read; (b) snapshot the display fields at generation time and check only liveness at read. Chosen: (b) plus a liveness check through Job `GetJobSummaries` (title, slug and status are refreshed from it).
4. **Semantic assistance:** (a) none; (b) embeddings (needs a vector store or a large in-memory index, excluded by FR-607 and the anti-overengineering list); (c) one LLM call per regeneration that rates the top rule-based candidates. Chosen: (c).

## Decision
1. **Candidates.** On regeneration AI pages through Job `ListActiveJobs` (500 per page, at most 4 pages: the 2 000 newest active public jobs) and calls Job `GetApplications` to drop jobs the seeker applied to. Jobs the seeker dismissed are never scored again.
2. **Rule score** (FR-602, documented in `internal/app/recommend/score.go`), 0–100:
   - *skills 45:* required skills weigh 2, nice-to-have 1, matched by skill id against the profile skills; `45 × matched weight / total weight`; a job without skills gets 22.5;
   - *experience 20:* level 10 (the preferred `experience_level` contains the job's: 10; no preference: 5; else 0) + years 10 (`min(1, seeker years / experience_years_min) × 10`, 10 when the job asks for none; seeker years = the summed duration of the experiences, current ones up to today);
   - *location 15:* a remote job gets 15 when the seeker prefers remote, else 10; an on-site job in the profile's city 15, in its province 10, when the profile has no location 5, else 0;
   - *employment type 10:* preferred types contain the job's 10, no preference 5, else 0;
   - *salary 5:* the job's `salary_max` ≥ the preferred `salary_min` 5, either unset 2.5, else 0;
   - *education 5:* a word (≥ 4 letters) of an education's `field_of_study` appears in the job title, description or requirements 5, other education 2, none 0.
   `matched_skills` are the job's skills on the profile; `gap_skills` the job's required skills missing from it, then the nice-to-have ones (FR-604). Skill names come from the profile or, for gap skills, from User `GetSkills`.
3. **Semantic assist** (FR-607). The 20 best rule-scored jobs are sent in one structured LLM prompt (`job_match`: profile headline, positions, fields of study, skill names; each job's id, title, first 400 characters of the description and skill names) through the S12 `Generator` (schema validation, retry, 24 h Valkey cache). The answer is a relevance 0–100 per job; `match_score = round(0.8 × rule + 0.2 × relevance, 2)` for rated jobs, the rule score for the others. An LLM timeout, overload or invalid answer does **not** fail the request: the rule score is used and a warning is logged. No vector store is used.
4. **Reasons** (FR-603). `match_reasons` are stored as structured items (`skills`, `location`, `remote`, `experience_level`, `employment_type`, `salary`, `education`, `semantic` with values) and rendered as sentences in the request's `Accept-Language` (`en`, else Indonesian) at read time, so switching the UI language changes them.
5. **Cache and freshness** (FR-606). `ai.job_recommendations` keeps at most the 50 best jobs (score > 0) per seeker; a new table `ai.recommendation_runs (user_id PK, profile_hash, generated_at, invalidated_at)` records each regeneration. `GET /ai/recommendations` regenerates when there is no run, the run is older than 24 h, the profile hash changed, or `invalidated_at` is set. The consumer `ai-job-posted` (stream `FINDME_JOB`, `findme.job.posted.v1`, public jobs only) sets `invalidated_at` on runs generated before `posted_at`. Regeneration replaces the non-dismissed rows in one transaction that locks the run row, so concurrent reads do not duplicate rows (`UNIQUE (user_id, job_id)`). If User or Job is unreachable during a regeneration and an earlier run exists, the stored list is served; without one the request is `503` + `Retry-After: 30`.
6. **Liveness at read.** Without a regeneration, each read calls Job `GetJobSummaries` (≤ 50 ids) and `GetApplications`; jobs that are no longer `active`, are gone, or were applied to since are dropped from the answer and deleted from the cache. Title and slug come from the summary.
7. **Display data.** At generation AI stores a `job_snapshot` JSONB (slug, title, employment type, experience level, city, province, remote, salary range, organization id/type/name/logo key/verified) from `ListActiveJobs` and Job `GetOrganizationSummaries`. The organization logo is presigned (1 h) from `findme-media` at read time with the shared S3 settings, as Chat does. The response's organization has `id`, `type`, `name`, `logo_url` (nullable) and `verified` (boolean); the organization `slug` and the `verification_status` string of the API.md example are not available from `GetOrganizationSummaries` and are left out (API.md §9.1 updated).
8. **API.** `GET /ai/recommendations?limit (1–50, default 10)&min_score (0–100, default 50)&cursor` returns the list ordered by score then id, with keyset cursor meta (ADR-0014: feeds are cursor-based). `POST /ai/recommendations/{id}/dismiss` returns `200` with `{id, is_dismissed: true}`, is idempotent, and is `404` for another seeker's or an unknown id. Both are seeker-only (`403 ROLE_NOT_ALLOWED`). Rate limits per user: list 30/min, dismiss 60/min.
9. **Allowlist.** AI → Job gains `GetOrganizationSummaries` and `GetJobSummaries`; AI → User gains `GetSkills` (TDD §4.2 and API.md §13.2 updated). No new RPC.
10. **Retention and erasure.** The hourly AI retention worker deletes non-dismissed rows and runs older than 90 days after `generated_at`; dismissed rows are kept while the job stays active and are removed by the next regeneration once the job leaves `ListActiveJobs` (ERD §15.3 updated). `findme.user.deleted.v1` also deletes the user's recommendations and run.
11. **Web.** `/seeker/recommendations` (cards with score, matched/gap skills, an explanation popover with the reasons, dismiss, a minimum-score filter and "load more") and a top-3 widget on the seeker dashboard, in `#lib/features/recommendations/`.

## Consequences
- Positive: no new service, broker, library category or RPC; scores are reproducible and explainable; idle seekers cost nothing; tests run offline against the stub provider.
- Negative / costs: the first read after a refresh trigger is slower (one Job scan of up to 2 000 jobs plus at most one LLM call); only the newest 2 000 active jobs are considered; a seeker's list reflects a new job only on the next read; campus-only jobs are never recommended (`ListActiveJobs` excludes them); `industries` preferences are not used (jobs carry a category id, not an industry).
- Follow-ups: a background warm-up for active seekers if the first read is too slow; campus-only recommendations for verified students; `target_job_id` for skill gap (ADR-0024 §8) can now use `GetJobSummaries`-style reads.
