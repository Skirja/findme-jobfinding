# ADR-0032: Company reviews

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-15
- **Deciders:** agent (S20), pending owner review

## Context
S20 (FR-1101–FR-1104) lets seekers review companies they worked or interned at, shows approved reviews and a rating breakdown on the public company page, and gives admins a moderation queue. The docs give the endpoints (API.md §6.2, §10.10), the RPCs (API.md §13, TDD §4.2) and the table `job.company_reviews` (ERD §6.11). These points are left open:
- what counts as "has interned/worked at the company" (API.md §6.2 says "application or experience evidence");
- whether a seeker may write more than one review, edit one, or write again after a rejection;
- the field limits, the public row shape (is the author shown?) and how the rating aggregate is built;
- which status transitions moderation allows, where the reject reason is kept, and whether the seeker is told;
- the review "Report" button promised by ADR-0030 §10.

## Options considered
1. **Eligibility evidence:** (a) an `offered` application at a job of the organization (Job-local data); (b) also a work-experience entry in the User profile whose company name matches (needs a new User RPC and fuzzy name matching that a seeker can game by typing any company name); (c) no check, rely on moderation. Chosen: (a). (b) adds an RPC outside the allowlist and gives weak evidence; (c) breaks FR-1101.
2. **Aggregate:** (a) stored columns on `organizations`, updated on each moderation; (b) computed on read from approved rows with the existing index. Chosen: (b); no drift, no migration on `organizations`, and the table is small per company.
3. **Author on public reviews:** (a) show the seeker's name (needs User profile lookups); (b) anonymous, labelled "Verified former intern/employee". Chosen: (b). Honest reviews about a former employer need anonymity, and Job holds no names.

## Decision
1. **Eligibility (FR-1101).** Only role `seeker`. The organization must exist, not be deleted, and have `type = 'company'`; a campus, unknown or deleted organization is `404 NOT_FOUND` on both review endpoints. The seeker must have at least one application with `status = 'offered'` to a job of that organization (the job may be closed or expired, not deleted); otherwise `403 FORBIDDEN` with the message "Only people who interned or worked at this company can review it". `application_id` stores the newest such application. Profile experience entries are not evidence (option 1b).
2. **One review per seeker per company.** A unique index on `(organization_id, user_id)` covers every status; a second review, including after a rejection, is `409 DUPLICATE_RESOURCE`. S20 has no edit or delete endpoint.
3. **Write body.** `rating_overall`, `rating_culture`, `rating_compensation`, `rating_work_life_balance`: required integers 1–5 (stricter than the nullable ERD columns, so every review feeds every category, FR-1103). `title`: optional, 1–120 characters after trim (blank becomes null). `body`: required, 20–5000 characters after trim. `422 VALIDATION_FAILED` otherwise. `201` with the stored review (`status` `pending`). Limit 10 per hour per user (`429` with `Retry-After`).
4. **Public list (FR-1102, FR-1103).** `GET /organizations/{organization_id}/reviews`, no token needed. `page`, `per_page` (default 10, max 50). Approved reviews only, newest first (`created_at DESC, id DESC`). `data` is `{summary, reviews}`: `summary` = `{count, average_overall, average_culture, average_compensation, average_work_life_balance, distribution}` over every approved review (averages rounded to one decimal, `null` when `count = 0`; `distribution` is the count of each `rating_overall` value 1–5). A review row is `{id, title, body, rating_overall, rating_culture, rating_compensation, rating_work_life_balance, created_at}`; the author is never exposed. The summary is computed on read, so an approval or rejection changes it at once.
5. **Moderation (FR-1104).** Proto `findme/job/v1/reviews.proto`, service `CompanyReviewModerationService` with `ListCompanyReviewsForModeration` and `ModerateCompanyReview`. The list filters by `status` (default `pending`) and `organization_id`, oldest first (`created_at ASC, id ASC`), page-based with `total`; a row carries the organization name and slug, the author `user_id`, `application_id`, the ratings, title, body, status, `moderated_by`, `moderated_at`, `created_at`. Approve moves `pending` or `rejected` to `approved`; reject moves `pending` or `approved` to `rejected` with a required reason (shared `ModerationReason`, 1–500). Any other move is `409 INVALID_STATE`; an unknown review is `404`. Job sets `status`, `moderated_by`, `moderated_at` and returns the previous status. The reason is not stored in Job (no column): Admin writes it to `admin.moderation_logs` as the note of an `approve`/`reject` row with `entity_type = 'company_review'`, `old_value {status}`, `new_value {status}`. Mutations are limited to 60/min per admin.
6. **No seeker notification.** No `findme.company_review.*` subject is in the event catalog, so a decision is not sent to the seeker. The write response and the form tell the seeker that the review appears after moderation.
7. **Web.** `/organizations/[slug]/reviews` (also under `/en`, SPA): rating summary with the 1–5 distribution and the three category averages, the approved reviews with numbered pagination, and for a signed-in seeker a review form (anonymous users see a sign-in link; other roles see nothing). A 403/409 answer shows its message in place of the form. Each review has the ADR-0030 §10 "Report" button (`target_type = company_review`) for signed-in users. The public organization profile gets a "Reviews" link for companies only. `/admin/reviews` is the moderation queue: status tabs, approve, reject with a reason dialog, and links to the company page and the author's admin user page.

## Consequences
- Positive: no new service, event, dependency or cross-schema read; one Job migration (table + indexes) and no Admin migration (`moderation_logs.entity_type` is free text validated in code).
- Negative / costs: a seeker who worked somewhere without applying through FINDME cannot review it; a rejected review cannot be rewritten; the seeker is not told about the decision; the reject reason lives only in the admin log.
- Follow-ups: the owner may add profile-experience evidence (new User RPC), edit/delete of an own review, or a `findme.company_review.moderated.v1` notification.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Profile experience as evidence | New User RPC, and a free-text company name is easy to fake |
| Stored aggregate columns | Drift risk and a migration on `organizations` for a small read |
| Named reviews | Discourages honest reviews; Job has no names |
| Allow a rewrite after rejection | Turns moderation into a retry loop; kept simple for a Could-priority module |
