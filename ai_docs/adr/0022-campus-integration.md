# ADR-0022: Campus integration rules (affiliations, campus-only audience, campus statistics)

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-11
- **Deciders:** agent (S10), pending owner review

## Context
S10 (FR-801–FR-805) ships student affiliations, campus-only jobs, the Verified Student badge and the campus dashboard. API.md §5.11, §6.1, §6.3 and §13.2 and ERD §5.10 give the endpoints, RPC names and the table, but several rules were open:
- how User checks that the target organization is a campus and that the deciding user is a member of it (the ERD says "through Job gRPC" but no RPC in the allowlist served User);
- how a seeker picks a campus and how a company targets one in the job editor (there is no campus directory endpoint);
- how the evidence file is uploaded, which types and sizes are allowed and where it is stored;
- what a seeker may submit again, how many requests they may keep, and who on the campus decides;
- how Job filters a whole search page by the caller's campuses with only `CheckCampusAudienceAccess(user, audience)`;
- what happens when User is down during a campus-only read;
- whether a verified student can apply to and save a campus-only job (the S8/S9 queries were public-only);
- what "internship statistics (total, active, completed, dropped out)" mean when FINDME has no internship record after an offer;
- where the badge is shown and how its campus name is resolved.

## Decision
1. **Job checks from User.** User calls the existing Job RPCs `GetOrganizationSummaries` (the campus exists and has `type=campus`, and its display name) and `GetMemberOrganization` (the caller's campus). User is added to both allowlists (TDD §4.2, API.md §13.2); no new Job RPC. Job unreachable is `503 SERVICE_UNAVAILABLE` for writes and the dashboard; display names fall back to `null`.
2. **Campus directory.** New public `GET /organizations/campuses?q=` (Job, `contracts/openapi/job/campus.yaml`): live campus organizations by name, substring or trigram word similarity ≥ 0.5, page-based. It backs the seeker's campus picker and the company job editor.
3. **Evidence.** `POST /users/student-affiliations/evidence/uploads` presigns a PUT (ADR-0012) for JPG, PNG, WebP or PDF up to 5 MB into the private `findme-resumes` bucket (`user/evidence/<id>`). The affiliation request confirms it (size, magic bytes). Evidence is **required**; the academic email is optional and not verified by mail. Staff download it through `GET /campus/student-affiliations/{id}/evidence` (5-minute presigned GET). An hourly sweep deletes evidence 30 days after the decision and clears `evidence_url` (ERD §15.3).
4. **Requests.** A seeker has at most one pending or verified affiliation per campus (`409 DUPLICATE_RESOURCE`, enforced by a partial unique index) and at most 10 rows (`422 LIMIT_REACHED`). A rejected request sent again with the same student number is reopened as `pending`; a new number creates a new row. `GET /users/student-affiliations` lists the seeker's own requests (added; API §5.11 had no read). Student number: 3–50 letters, digits, `.`, `-`, `/`.
5. **Decisions.** Any member of the campus organization (owner, campus_admin, staff) verifies or rejects; only a `pending` affiliation can be decided, once (`409 INVALID_STATE`). A rejection needs a 5–500 character reason, shown to the student. A verification is final: there is no revoke endpoint in S10. Another campus's affiliation is `404 NOT_FOUND`.
6. **Audience RPCs.** `CheckCampusAudienceAccess` gains the response field `verified_organization_ids` (every campus that verified the user) and accepts an empty `audience_organization_id`, so Job filters a whole search page with one call. `ListCampusStudentIDs` (spelled with `IDs`, so the Go method passes the `revive` naming rule; API.md/TDD/TODO updated) pages verified user ids by keyset on the user id, page size ≤ 1000.
7. **Reads in Job.** Search shows public jobs plus the `campus_only` jobs of the caller's verified campuses (seekers only). The detail serves a `campus_only` job only to a seeker its campus verified; everyone else, campus staff and the posting company included, gets `404` (management uses `GET /jobs/{id}`). Similar jobs, the sitemap, job alerts and AI `ListActiveJobs` stay public-only. A User outage degrades search to public jobs; a campus-only detail, apply or save is `503`.
8. **Apply and save.** A verified student can apply to and save a campus-only job of their campus; anyone else gets `404`. Saved campus-only jobs stay listed (a verification is final). The audience of a job (visibility and campus) can change only while it is a draft; changing it on a published job is `422` (field `visibility`), so saved jobs, applications and alerts keep the audience they were made for.
9. **Campus statistics.** `GET /organizations/me/campus-stats` counts applications of the campus's verified students by status within an optional Asia/Jakarta date range. `internship.total` = students who applied to an `internship` job, `internship.active` = students with an `offered` internship application; `completed` and `dropped_out` are `null` ("not tracked"), because FINDME has no internship record after the offer. `campus_only_jobs_active` counts active campus-only jobs aimed at the campus by any organization.
10. **Badge.** Campus names for badges and request lists are cached in User for 10 minutes, so profile reads rarely wait on Job.
    Each badge carries `campus_verified` (the campus organization's own admin verification, FR-228): any campus account can create an unverified campus, so its badge is shown muted as "Student · <campus> (campus not verified)", and the campus picker marks verified campuses. A reopened rejected request is dated from the resubmission. The badge itself: `Profile` and `PublicProfile` gain `verified_campuses` (`organization_id`, `name`, `verified_at`), shown as "Verified Student · <campus>" on the seeker's profile, the preview and the job seekers' public profile view.
11. **Web.** Campus staff reuse the S6/S8 job and applicant pages under `/campus/jobs` and `/campus/applicants/{id}` (an `area` prop); a campus job is fixed to `campus_only` for its own campus. The company editor gets an audience section (public or one campus) on creation only.

## Consequences
- Positive: no new service, broker, RPC or dependency; one User call per seeker search; campus-only jobs never leak through list, detail, sitemap, apply or save.
- Negative / costs: User now depends on Job at request time (two allowlisted RPCs); campus stats read every verified student id per request (fine at campus scale, revisit if a campus has tens of thousands of students); evidence is not checked against the academic email domain.
- Follow-ups: alerts for campus-only jobs (S9 matcher is public-only); revoking a verification; notifying the student of a decision (no event in the catalog); tracking internship completion for FR-805.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| New Job RPC `IsCampusMember`/`GetCampus` for User | Adds RPCs; the existing two answer the same questions |
| Search calls `CheckCampusAudienceAccess` per distinct audience on the page | One RPC per campus per search; a list field answers it in one call |
| Cache verified campuses in Valkey | Extra invalidation for little gain; verification is rare and one RPC per search is cheap |
| Evidence optional with academic email alone | An unverified email proves nothing; staff need a document to decide |
| Report `completed`/`dropped_out` as 0 | Would claim data FINDME does not have |
| Separate campus job editor | Duplicates the S6 editor; the TODO asks to reuse it with the visibility fixed |
