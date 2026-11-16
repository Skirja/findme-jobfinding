# ADR-0020: Applications and applicant tracking rules

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-10
- **Deciders:** agent (S8), pending owner review

## Context
S8 (FR-331–FR-339, FR-341) ships apply, quick apply, the seeker tracker, the employer applicant list, status changes and the employer analytics. API.md §6.9–6.13, ERD §6.5–6.6 and TDD §6.1 describe the shapes, but several rules were open:
- how the "immutable snapshot" of the resume is made, and how `resume_url` is downloaded;
- what `Idempotency-Key` means for apply when there is no idempotency table in `job`;
- which status transitions are valid, and what bulk update does on a partial failure;
- where the applicant's name, avatar, headline and completeness come from (the projection has only skills and scores);
- which analytics metrics can be computed from data that exists;
- the `note` field of a status change, which has no column;
- what the Notification consumer can say without reading the Job schema;
- that the "10/min per user" limit of `apply` and `quick-apply` (TDD §5.3, one counter each) answers `429 APPLICATION_LIMIT_REACHED` and not the generic `RATE_LIMITED`.

## Options considered
1. **Snapshot:** (a) server-side copy from User's object key, (b) download through the presigned `download_url` that `GetApplicationResume` returns, verify, and upload a Job-owned copy, (c) keep pointing at User's object.
   (c) breaks FR-341. (a) needs the source key, which the proto does not expose. **(b) chosen.**
2. **Idempotency:** (a) a new `job.idempotency_records` table like Payment, (b) two columns on `applications`, (c) Redis.
   The one-application-per-job rule already makes the key per (user, job), so a table is redundant. Redis would hold business-relevant replay state (ADR-0011). **(b) chosen.**
3. **Transitions:** (a) strictly one step at a time, (b) forward only with skips, plus `rejected` from any open state, (c) free.
   (a) forces employers through every stage. (c) makes the order meaningless. **(b) chosen.**
4. **Applicant display data:** (a) new batch RPC `GetUserSummaries` for Job, (b) the allowlisted `GetUserProfile` per row of the page, (c) copy the fields into the application at apply time.
   (a) adds an RPC to the allowlist. (c) shows stale names. **(b) chosen;** a page is at most 50 rows and the calls run concurrently.
5. **Untracked analytics:** (a) return `0`, (b) return `null` and say "not tracked yet" in the UI, (c) leave the fields out of the contract.
   (a) is false data. (c) diverges from API.md for the day tracking exists. **(b) chosen.**

## Decision
- **Snapshot (FR-341).** Job calls `GetApplicationResume`, downloads the file through its `download_url` (at most 5 MiB), checks the SHA-256 against `checksum_sha256` and the magic bytes against PDF/DOCX, and stores it in `findme-resumes` under `job/applications/<application_id>`. This needs a small `Put` helper in `go-kit/s3x`. The object is written before the row. If the transaction then fails, the object is deleted. `resume_object_version` stays `NULL`, since Garage has no versioning.
- **Snapshot download.** `resume_url` is the stable API path `/api/v1/applications/{application_id}/resume`. `GET` on it (the applicant, or a member of the job's organization) answers `{url, expires_at}`: a 5-minute presigned URL. It is JSON, not a redirect, because the Bearer token cannot ride on a plain link.
- **Apply rules.**
  - Only a `seeker` may apply, to a job that is active, `public`, live and not past its deadline. Anything else is `404 NOT_FOUND`. `campus_only` jobs join in S10.
  - `cover_letter` is at most 5,000 characters.
  - `answers` is an optional string map of at most 20 keys (key ≤ 64, value ≤ 2,000). Jobs have no custom questions yet, so the web form does not send it.
  - The apply increments `jobs.application_count` in the same transaction, as its last statement, which also re-checks under the row lock that the job still takes applications (Q3, [ADR-0035](0035-performance-and-accessibility-gate.md) decision 12).
- **Idempotency.**
  - `Idempotency-Key` is optional on apply and quick apply (1–255 chars). `applications` gains `idempotency_key` and `idempotency_request_hash`.
  - A second apply to the same job with the same key and body replays the original `201`. The same key with a different body is `409 IDEMPOTENCY_KEY_REUSED`. Anything else is `409 ALREADY_APPLIED`.
  - The unique index `(job_id, user_id)` decides races.
- **Rate limit.** `x-rate-limit` gains an optional `code` in `go-kit/ratelimit` that sets the 429 error code. Apply and quick apply each keep their own 10/min counter (TDD §5.3) and answer `APPLICATION_LIMIT_REACHED`.
- **Status transitions (FR-337).**
  - The order is `submitted → reviewed → shortlisted → interview → offered`. A change may move forward and skip stages.
  - `rejected` is reachable from any open status. `offered` and `rejected` are final.
  - The same status, a step backwards, or a change from a final status is `409 INVALID_STATE`.
  - The `note` field is removed from the contract: there is no column, and no consumer reads it.
- **Bulk update (FR-339).** It takes 1–100 distinct ids and is all-or-nothing in one transaction:
  - an id outside the caller's organization is `404` for the whole request (existence is not leaked);
  - any invalid transition is `409 INVALID_STATE`, with the offending ids in `errors`;
  - each changed application emits its own `status_changed` event.
- **Who may track.** Any member of the job's organization (`employer` or `campus`) may list applicants and change statuses. This follows S6, where every member manages the organization's jobs.
- **Applicant list (FR-336).**
  - Filtering by `status`, `skill_id` and `min_ats_score`, and sorting by `applied_at:desc` or `ats_score:desc` (nulls last), run in SQL on `applications LEFT JOIN applicant_search_projection`, before pagination.
  - Pagination is by page (default 20, max 50), like S7.
  - The display fields come from `GetUserProfile`, one call per row, concurrently. A deleted user (`NotFound`) shows without a name. A User outage is `503`.
  - The avatar is presigned by Job from `findme-media`.
- **Seeker list (FR-334).** Sort is `applied_at:desc` (default) or `status_updated_at:desc`, with page pagination. The job title and the organization name/logo are read from Job's own tables.
- **Projection.** A `job-applicant-projection` durable on `FINDME_USER` applies `findme.user.skill_profile_updated.v1` only when `profile_version` is greater than the stored one. `ats_score` and `skill_badges` stay empty until the AI slices emit their events.
- **Events.**
  - `application.submitted.v1` and `application.status_changed.v1` also carry `job_title` and `organization_name`, so Notification can write the message without reading Job.
  - `submitted` also carries `organization_owner_user_id`, the employer to notify (TDD §6.1 "notify employer + seeker").
- **Notification.** A `notification-applications` durable on `FINDME_JOB`:
  - `submitted` gives the seeker and the organization owner an in-app notification;
  - `status_changed` gives the seeker an in-app notification and an email (FR-338). Both follow the user's preferences (FR-909).
- **Analytics (API.md §6.13).**
  - Gated by the `analytics` entitlement (`403 FORBIDDEN` without it).
  - `start_date`/`end_date` filter on `applied_at`.
  - `views` is the lifetime `jobs.view_count`; views are not stored per day.
  - `conversion_rate` is applications ÷ views × 100, or `null` without views.
  - `time_to_hire_days` is the mean days from apply to `offered`.
  - `clicks`, `source_breakdown`, `profile_views` and `followers` are `null`: nothing records them yet.
- **GetApplications gRPC** (AI, S13) now returns the seeker's real applications.

## Consequences
- Job reads every resume byte once per apply. The 5 MiB cap and the 2 s gRPC deadline keep this bounded. The download itself has its own 15 s timeout.
- The snapshot bucket key prefix `job/applications/` is never expired by the lifecycle rule (which covers only `job/upload/`). A copy whose apply never stored its row (the process died, or a cancelled request whose COMMIT outcome is unknown keeps its copy on purpose) is an orphan. Job sweeps them every hour: copies under `job/applications/` older than one hour that no application refers to are deleted (`s3x.List` + one reference query per 500 keys). The hour of grace keeps a copy whose row is still being written.
- The analytics page shows "not tracked yet" for four metrics until a later ADR adds click, source and follower tracking.
- Changing a name in User shows up in applicant lists at once, at the cost of one gRPC call per row.
