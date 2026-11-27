# FINDME — Requirements Traceability Matrix

| | |
|---|---|
| Version | 1.0 |
| Date | 2026-11-06 |
| Source | Generated from [SRS](SRS.md) FR tables; slice mapping from [TODO](TODO.md) |

Each FR maps to exactly one implementation slice and one stable test ID. Every test whose name contains the ID verifies that FR, so `go test -run <ID>` and `playwright test -g <ID>` select those tests. When a slice is delivered, set **Status** from ⬜ to ✅. Do this only when every test with that ID passes in CI.

**Contract / entities:** the API and ERD sections for the slice's domain (see the slice's *Owns* and *Data* lines in TODO).

## Coverage summary

| Slice | FRs |
|---|---|
| F3 | 3 |
| S1 | 21 |
| S2 | 15 |
| S3 | 8 |
| S4 | 9 |
| S5 | 22 |
| S6 | 10 |
| S7 | 10 |
| S8 | 10 |
| S9 | 6 |
| S10 | 5 |
| S11 | 15 |
| S12 | 12 |
| S13 | 7 |
| S14 | 9 |
| S15 | 2 |
| S16 | 3 |
| S17 | 14 |
| S18 | 8 |
| S19 | 3 |
| S20 | 4 |
| **Total** | **196** |

## Matrix

| FR | Priority | Requirement (short) | Slice | Test ID | Status |
|---|---|---|---|---|---|
| FR-101 | Must | self-service account registration with email + password for the seeker, employer, a… | S1 | `TC-AUTH-101` | ✅ |
| FR-102 | Must | validate email format and password strength (min 8 characters, 1 uppercase, 1 number, 1 sym… | S1 | `TC-AUTH-102` | ✅ |
| FR-103 | Must | send a verification email after successful registration | S1 | `TC-AUTH-103` | ✅ |
| FR-104 | Must | login with email + password | S1 | `TC-AUTH-104` | ✅ |
| FR-105 | Must | issue an RS256-signed JWT access token (expires in 15 minutes) and an opaque refresh token … | S1 | `TC-AUTH-105` | ✅ |
| FR-106 | Must | deliver the refresh token only via an HttpOnly + Secure cookie and store only a hash of the… | S1 | `TC-AUTH-106` | ✅ |
| FR-107 | Must | a refresh endpoint that issues a new access token while performing refresh-token ro… | S1 | `TC-AUTH-107` | ✅ |
| FR-108 | Must | logout that revokes the session and deletes the refresh token | S1 | `TC-AUTH-108` | ✅ |
| FR-109 | Should | login via Google OAuth2 | S1 | `TC-AUTH-109` | ✅ |
| FR-110 | Should | login via LinkedIn OAuth2 | S1 | `TC-AUTH-110` | ✅ |
| FR-111 | Must | forgot password (send a reset link via email) | S1 | `TC-AUTH-111` | ✅ |
| FR-112 | Must | password reset using the token from the email | S1 | `TC-AUTH-112` | ✅ |
| FR-113 | Must | change password (with verification of the old password) | S1 | `TC-AUTH-113` | ✅ |
| FR-114 | Must | enforce Role-Based Access Control (RBAC) for 4 roles: seeker, employer, admin, campus | S1 | `TC-AUTH-114` | ✅ |
| FR-115 | Must | validate the JWT on every request that requires authentication | S1 | `TC-AUTH-115` | ✅ |
| FR-116 | Must | a get-current-user endpoint (`/auth/me`) | S1 | `TC-AUTH-116` | ✅ |
| FR-117 | Must | rate-limit the login and register endpoints (max 10 requests/minute per source IP) to preve… | S1 | `TC-AUTH-117` | ✅ |
| FR-118 | Must | hash passwords using bcrypt (cost factor 12) | S1 | `TC-AUTH-118` | ✅ |
| FR-119 | Should | support multi-device sessions (one user can be logged in on multiple devices) | S1 | `TC-AUTH-119` | ✅ |
| FR-120 | Could | revoke all sessions (logout from all devices) | S1 | `TC-AUTH-120` | ✅ |
| FR-121 | Must | The Auth Service must publish a JWKS so that every service can verify RS256 JWT signatures and claims locally | S1 | `TC-AUTH-121` | ✅ |
| FR-201 | Must | a seeker profile page with fields: full_name, phone, bio, location_city, location_p… | S2 | `TC-USER-201` | ✅ |
| FR-202 | Must | avatar upload (jpg/png/webp, max 2MB) stored in Garage S3 | S2 | `TC-USER-202` | ✅ |
| FR-203 | Must | compute profile completeness (0–100%) from the filled fields and display a progress bar | S2 | `TC-USER-203` | ✅ |
| FR-204 | Must | CRUD for education (institution, degree, field_of_study, gpa, start_date, end_date,… | S2 | `TC-USER-204` | ✅ |
| FR-205 | Must | CRUD for experience (company_name, position, employment_type, start_date, end_date,… | S2 | `TC-USER-205` | ✅ |
| FR-206 | Must | searchable skills master data (name, category, icon) | S2 | `TC-USER-206` | ✅ |
| FR-207 | Must | add/remove skill on the profile with a level (beginner, intermediate, advanced, exp… | S2 | `TC-USER-207` | ✅ |
| FR-208 | Must | resume upload (PDF/DOCX, max 5MB) with atomic auto-parse into the profile; if the f… | S2 | `TC-USER-208` | ✅ |
| FR-209 | Must | set primary resume (the main resume used for applying) | S2 | `TC-USER-209` | ✅ |
| FR-210 | Must | CRUD for portfolio links (title, url, type, description) | S2 | `TC-USER-210` | ✅ |
| FR-211 | Should | video CV upload (MP4/WebM, max 50MB, max 60 seconds) | S2 | `TC-USER-211` | ✅ |
| FR-212 | Must | a public profile page viewable by employers (with permission) | S2 | `TC-USER-212` | ✅ |
| FR-213 | Must | profile update (partial update via PATCH) | S2 | `TC-USER-213` | ✅ |
| FR-214 | Must | store job seeker preferences (employment_type, experience_level, salary_range, remote, indu… | S2 | `TC-USER-214` | ✅ |
| FR-221 | Must | create organization profile (type company or campus, name, slug, logo, description, website, location) | S3 | `TC-ORG-221` | ✅ |
| FR-222 | Must | organization logo upload (jpg/png/webp, max 2MB) | S3 | `TC-ORG-222` | ✅ |
| FR-223 | Should | upload of multiple organization photos (max 10 photos, each max 5MB) | S3 | `TC-ORG-223` | ✅ |
| FR-224 | Should | update of the organization profile extension by type (company: culture/benefits; ca… | S3 | `TC-ORG-224` | ✅ |
| FR-225 | Must | a public organization profile page (logo, description, photos, culture, benefits, a… | S3 | `TC-ORG-225` | ✅ |
| FR-226 | Should | organization member management (invite member via email; company roles owner/hr/rec… | S3 | `TC-ORG-226` | ✅ |
| FR-227 | Should | remove organization member | S3 | `TC-ORG-227` | ✅ |
| FR-228 | Must | display a verified organization badge by type once the organization is verified by an admin | S3 | `TC-ORG-228` | ✅ |
| FR-301 | Must | create job listing with fields: title, description, requirements, employment_type, … | S6 | `TC-JOB-301` | ✅ |
| FR-302 | Must | update job listing (PATCH, partial update) | S6 | `TC-JOB-302` | ✅ |
| FR-303 | Must | delete job listing (soft delete) | S6 | `TC-JOB-303` | ✅ |
| FR-304 | Must | publish job (status draft → active, set posted_at) | S6 | `TC-JOB-304` | ✅ |
| FR-305 | Must | close job (status active → closed, set closed_at) | S6 | `TC-JOB-305` | ✅ |
| FR-306 | Must | list my jobs (employer, filter by status, sort) | S6 | `TC-JOB-306` | ✅ |
| FR-307 | Should | featured listings (shown at the top of search with a "Featured" badge) for employer… | S6 | `TC-JOB-307` | ✅ |
| FR-308 | Could | sponsored listings (shown at the top of search with a "Sponsored" badge) | S6 | `TC-JOB-308` | ✅ |
| FR-309 | Should | duplicate job (copy an existing job into a new draft) | S6 | `TC-JOB-309` | ✅ |
| FR-310 | Must | validate job postings: title min 5 characters, description min 50 characters, deadline not … | S6 | `TC-JOB-310` | ✅ |
| FR-311 | Must | job search by keyword (full-text search over title + description) | S7 | `TC-JOB-311` | ✅ |
| FR-312 | Must | filters: employment_type (multi-select), experience_level (multi-select), location_… | S7 | `TC-JOB-312` | ✅ |
| FR-313 | Must | sorting: posted_at:desc (default), salary:desc, relevance | S7 | `TC-JOB-313` | ✅ |
| FR-314 | Must | pagination (default 20 per page, max 100) | S7 | `TC-JOB-314` | ✅ |
| FR-315 | Must | a job detail page with: description, requirements, organization info, apply button,… | S7 | `TC-JOB-315` | ✅ |
| FR-316 | Must | display view_count and application_count on the job detail | S7 | `TC-JOB-316` | ✅ |
| FR-317 | Must | a list of job categories (hierarchical, parent-child) | S7 | `TC-JOB-317` | ✅ |
| FR-318 | Must | implement full-text search using PostgreSQL tsvector + pg_trgm (typo-tolerant) | S7 | `TC-JOB-318` | ✅ |
| FR-319 | Must | produce SEO-friendly URLs `/jobs/{slug}` with JobPosting schema structured data | S7 | `TC-JOB-319` | ✅ |
| FR-320 | Must | make job listing and job detail pages indexable without server-side rendering: public pages… | S7 | `TC-JOB-320` | ✅ |
| FR-331 | Must | apply to job with a custom cover letter and resume selection | S8 | `TC-JOB-331` | ✅ |
| FR-332 | Must | quick apply (1 click, primary resume, no cover letter) | S8 | `TC-JOB-332` | ✅ |
| FR-333 | Must | prevent a user from applying to the same job more than once (unique constraint job_id + use… | S8 | `TC-JOB-333` | ✅ |
| FR-334 | Must | list applications (seeker, filter by status, sort) | S8 | `TC-JOB-334` | ✅ |
| FR-335 | Must | application detail (seeker, view status and application details) | S8 | `TC-JOB-335` | ✅ |
| FR-336 | Must | list applicants (employer, filter by status, sort, filter by skill, min_ats_score) | S8 | `TC-JOB-336` | ✅ |
| FR-337 | Must | update application status (employer): submitted → reviewed → shortlisted → in… | S8 | `TC-JOB-337` | ✅ |
| FR-338 | Must | send an email notification to the seeker when the application status changes | S8 | `TC-JOB-338` | ✅ |
| FR-339 | Should | bulk update of application status (employer, multiple applications at once) | S8 | `TC-JOB-339` | ✅ |
| FR-340 | Should | display the candidate's ATS score and skill badges in the applicant list (employer) | S14 | `TC-JOB-340` | ✅ |
| FR-341 | Must | store a snapshot of resume_url at apply time (if the seeker later updates the resume, older… | S8 | `TC-JOB-341` | ✅ |
| FR-351 | Must | save/bookmark job (seeker) | S9 | `TC-JOB-351` | ✅ |
| FR-352 | Must | unsave job | S9 | `TC-JOB-352` | ✅ |
| FR-353 | Must | list saved jobs (seeker) | S9 | `TC-JOB-353` | ✅ |
| FR-354 | Should | create saved search with filter_params and alert_frequency (instant, daily, weekly,… | S9 | `TC-JOB-354` | ✅ |
| FR-355 | Should | send job alerts via email when a new job matches a saved search (according to its frequency) | S9 | `TC-JOB-355` | ✅ |
| FR-356 | Should | update/delete saved search | S9 | `TC-JOB-356` | ✅ |
| FR-361 | Should | talent pool search (employer searches candidates by skill, location, min_ats_score,… | S16 | `TC-JOB-361` | ✅ |
| FR-362 | Should | invite candidate (employer sends an invitation to apply to a specific candidate) | S16 | `TC-JOB-362` | ✅ |
| FR-363 | Should | restrict talent pool access to employers whose plan supports it (has_talent_pool) | S16 | `TC-JOB-363` | ✅ |
| FR-401 | Must | a WebSocket connection for real-time chat between seeker and employer | S11 | `TC-CHAT-401` | ✅ |
| FR-402 | Must | list conversations (with last_message, unread_count, presence status) | S11 | `TC-CHAT-402` | ✅ |
| FR-403 | Must | create conversation (with optional job_id context) | S11 | `TC-CHAT-403` | ✅ |
| FR-404 | Must | send message via WebSocket (type: text, file) | S11 | `TC-CHAT-404` | ✅ |
| FR-405 | Must | send message via REST (fallback when WebSocket is unavailable) | S11 | `TC-CHAT-405` | ✅ |
| FR-406 | Must | get conversation messages (cursor-based pagination) | S11 | `TC-CHAT-406` | ✅ |
| FR-407 | Must | mark messages as read | S11 | `TC-CHAT-407` | ✅ |
| FR-408 | Must | read receipts (notify the sender when a message is read) | S11 | `TC-CHAT-408` | ✅ |
| FR-409 | Must | presence/online status (online, offline, away, last_seen) | S11 | `TC-CHAT-409` | ✅ |
| FR-410 | Should | a typing indicator ("is typing" notification) | S11 | `TC-CHAT-410` | ✅ |
| FR-411 | Should | archive conversation | S11 | `TC-CHAT-411` | ✅ |
| FR-412 | Should | block conversation (in case of harassment/spam) | S11 | `TC-CHAT-412` | ✅ |
| FR-413 | Should | send an email notification to the recipient if a message remains unread for 1 hour | S11 | `TC-CHAT-413` | ✅ |
| FR-414 | Must | store presence in Redis (TTL 30 seconds) for real-time lookup | S11 | `TC-CHAT-414` | ✅ |
| FR-415 | Must | issue a one-time WebSocket ticket with a 30-second TTL through an authenticated REST endpoi… | S11 | `TC-CHAT-415` | ✅ |
| FR-501 | Must | list plans (public, for the pricing page) | S5 | `TC-PAY-501` | ✅ |
| FR-502 | Must | subscribe (employer selects a plan; create subscription + invoice) | S5 | `TC-PAY-502` | ✅ |
| FR-503 | Must | integrate Xendit Payments API v3 through Payment Requests and return a public `checkout_url… | S5 | `TC-PAY-503` | ✅ |
| FR-504 | Must | a webhook receiver for provider-native payloads `payment.capture` (`SUCCEEDED`), `p… | S5 | `TC-PAY-504` | ✅ |
| FR-505 | Must | authenticate Xendit webhooks with `x-callback-token` and require `webhook-id`; the token is… | S5 | `TC-PAY-505` | ✅ |
| FR-506 | Must | set the subscription status to active after successful payment | S5 | `TC-PAY-506` | ✅ |
| FR-507 | Must | set the invoice status to paid and record a transaction after successful payment | S5 | `TC-PAY-507` | ✅ |
| FR-508 | Must | get current subscription (employer; active plan, posts_used, posts_remaining) | S5 | `TC-PAY-508` | ✅ |
| FR-509 | Must | list invoices (employer) | S5 | `TC-PAY-509` | ✅ |
| FR-510 | Must | get invoice detail (employer, with transaction history) | S5 | `TC-PAY-510` | ✅ |
| FR-511 | Must | cancel subscription (employer) | S5 | `TC-PAY-511` | ✅ |
| FR-512 | Should | start free trial (employer, specific plan, 14-day duration, post limit 3) | S5 | `TC-PAY-512` | ✅ |
| FR-513 | Should | limit the free trial to once per organization | S5 | `TC-PAY-513` | ✅ |
| FR-514 | Must | disable premium features (featured, sponsored, talent pool, analytics) when the subscriptio… | S5 | `TC-PAY-514` | ✅ |
| FR-515 | Should | send an email notification when a subscription is about to expire (7 days before) | S5 | `TC-PAY-515` | ✅ |
| FR-516 | Must | send an email notification when payment succeeds | S5 | `TC-PAY-516` | ✅ |
| FR-517 | Must | give every campus organization the campus partnership plan on creation or verification (unlimited campus-only postings, no payment) | S5 | `TC-PAY-517` | ✅ |
| FR-518 | Must | track posts_used and posts_limit per subscription | S5 | `TC-PAY-518` | ✅ |
| FR-519 | Should | pay-per-post / posting credit pricing as an alternative to subscription | S5 | `TC-PAY-519` | ✅ |
| FR-520 | Should | one-time purchase of post credits through Xendit and generate an invoice | S5 | `TC-PAY-520` | ✅ |
| FR-521 | Should | activate purchased post credits only after payment is verified as successful | S5 | `TC-PAY-521` | ✅ |
| FR-522 | Must | When a job is published, the system must consume entitlement deterministically: active subscription quota f… | S5 | `TC-PAY-522` | ✅ |
| FR-601 | Must | job recommendations based on the seeker profile (skills, education, experience, pre… | S13 | `TC-AI-601` | ✅ |
| FR-602 | Must | compute a match_score (0–100) for every recommendation | S13 | `TC-AI-602` | ✅ |
| FR-603 | Must | match_reasons (why the job fits: skills match, location match, experience match) | S13 | `TC-AI-603` | ✅ |
| FR-604 | Must | display matched_skills and gap_skills in recommendations | S13 | `TC-AI-604` | ✅ |
| FR-605 | Should | dismiss recommendation (seeker hides a recommendation) | S13 | `TC-AI-605` | ✅ |
| FR-606 | Must | cache recommendations in the database (regenerated every 24 hours or when the profile changes) | S13 | `TC-AI-606` | ✅ |
| FR-607 | Must | use an OpenAI-compatible endpoint for semantic assistance/matching as needed, without requi… | S13 | `TC-AI-607` | ✅ |
| FR-611 | Must | a resume analyzer that accepts a resume_id, downloads the file, and extracts text | S12 | `TC-AI-611` | ✅ |
| FR-612 | Must | compute an ATS score (0–100) based on keyword relevance, format, length, and section comp… | S12 | `TC-AI-612` | ✅ |
| FR-613 | Must | return suggestions (array: type, severity, message, suggestion) for improving the resume | S12 | `TC-AI-613` | ✅ |
| FR-614 | Must | display keywords_found and keywords_missing | S12 | `TC-AI-614` | ✅ |
| FR-615 | Should | display format_issues (resume formatting problems) | S12 | `TC-AI-615` | ✅ |
| FR-616 | Must | store resume analysis history (seeker can view previous analyses) | S12 | `TC-AI-616` | ✅ |
| FR-617 | Must | use AI (OpenAI-compatible) to analyze resume context | S12 | `TC-AI-617` | ✅ |
| FR-621 | Must | a career guide that accepts a target_role, analyzes current skills, and generates a… | S12 | `TC-AI-621` | ✅ |
| FR-622 | Must | display current_skills and gap_skills (with priority and estimated_time) | S12 | `TC-AI-622` | ✅ |
| FR-623 | Must | display a suggested_path (array of steps: step, title, description, resources, estimated_time) | S12 | `TC-AI-623` | ✅ |
| FR-624 | Should | display resources (courses, books, docs) for learning missing skills | S12 | `TC-AI-624` | ✅ |
| FR-625 | Must | store career path history (seeker can view previous suggestions) | S12 | `TC-AI-625` | ✅ |
| FR-631 | Must | list skill assessments (filter by skill) | S14 | `TC-AI-631` | ✅ |
| FR-632 | Must | start assessment (generate questions, set time_limit) | S14 | `TC-AI-632` | ✅ |
| FR-633 | Must | submit assessment (grade answers, calculate score) | S14 | `TC-AI-633` | ✅ |
| FR-634 | Must | issue a skill badge when an assessment is passed (score >= threshold) | S14 | `TC-AI-634` | ✅ |
| FR-635 | Must | mark user_skill.verified = true after the badge is issued | S14 | `TC-AI-635` | ✅ |
| FR-636 | Must | limit max_attempts per assessment (default 3) | S14 | `TC-AI-636` | ✅ |
| FR-637 | Must | list skill badges (seeker views earned badges) | S14 | `TC-AI-637` | ✅ |
| FR-638 | Must | display skill badges on the public profile and in the applicant list (employer) | S14 | `TC-AI-638` | ✅ |
| FR-641 | Could | an AI job description generator (employer inputs title + keywords; generates descri… | S15 | `TC-AI-641` | ✅ |
| FR-642 | Could | use an OpenAI-compatible endpoint to generate descriptions | S15 | `TC-AI-642` | ✅ |
| FR-701 | Must | an admin dashboard overview (total users, jobs, applications, organizations, revenu… | S17 | `TC-ADMIN-701` | ✅ |
| FR-702 | Must | list all users (admin; filter by role, status, search, sort) | S17 | `TC-ADMIN-702` | ✅ |
| FR-703 | Must | get user detail (admin) | S17 | `TC-ADMIN-703` | ✅ |
| FR-704 | Must | suspend user (admin, with reason + duration) | S17 | `TC-ADMIN-704` | ✅ |
| FR-705 | Must | ban user (admin, with reason) | S17 | `TC-ADMIN-705` | ✅ |
| FR-706 | Must | restore user (unban/unsuspend) | S17 | `TC-ADMIN-706` | ✅ |
| FR-707 | Must | delete user (soft delete) | S17 | `TC-ADMIN-707` | ✅ |
| FR-708 | Must | list pending organizations (admin, filter company/campus) | S17 | `TC-ADMIN-708` | ✅ |
| FR-709 | Must | verify organization (admin, company/campus) | S17 | `TC-ADMIN-709` | ✅ |
| FR-710 | Must | reject organization verification (admin, with reason) | S17 | `TC-ADMIN-710` | ✅ |
| FR-711 | Must | list jobs for moderation (admin, filter by status) | S17 | `TC-ADMIN-711` | ✅ |
| FR-712 | Must | approve job (admin) | S17 | `TC-ADMIN-712` | ✅ |
| FR-713 | Must | remove/flag job (admin, with reason, notify employer) | S17 | `TC-ADMIN-713` | ✅ |
| FR-714 | Must | list reports (admin, filter by status, target_type) | S18 | `TC-ADMIN-714` | ✅ |
| FR-715 | Must | resolve report (admin, with action + note) | S18 | `TC-ADMIN-715` | ✅ |
| FR-716 | Must | platform analytics (admin, chart data per date range, metric filter) | S18 | `TC-ADMIN-716` | ✅ |
| FR-717 | Must | list all subscriptions (admin) | S18 | `TC-ADMIN-717` | ✅ |
| FR-718 | Must | list all transactions (admin) | S18 | `TC-ADMIN-718` | ✅ |
| FR-719 | Must | CRUD plans (admin creates/updates/deletes subscription plans) | S18 | `TC-ADMIN-719` | ✅ |
| FR-720 | Must | a CMS (admin CRUD for content: page, blog, faq, terms, privacy) | S18 | `TC-ADMIN-720` | ✅ |
| FR-721 | Should | list moderation logs (admin; audit trail of all admin actions) | S17 | `TC-ADMIN-721` | ✅ |
| FR-722 | Should | daily platform stats (scheduled job aggregates data into platform_stats) | S18 | `TC-ADMIN-722` | ✅ |
| FR-801 | Should | a campus dashboard for organizations of type=campus (monitor students: list, statis… | S10 | `TC-CAMPUS-801` | ✅ |
| FR-802 | Should | exclusive internship postings with visibility=campus_only and audience_organization_id | S10 | `TC-CAMPUS-802` | ✅ |
| FR-803 | Should | verification of a student's affiliation with a campus organization (academic email,… | S10 | `TC-CAMPUS-803` | ✅ |
| FR-804 | Should | display a "Verified Student" badge on the profile of a seeker whose student affiliation is … | S10 | `TC-CAMPUS-804` | ✅ |
| FR-805 | Could | internship student statistics per campus (total, active, completed, dropped out) | S10 | `TC-CAMPUS-805` | ✅ |
| FR-901 | Must | in-app notifications (type: application_status, job_alert, message, system, payment… | S4 | `TC-NOTIF-901` | ✅ |
| FR-902 | Must | list notifications (user, filter by is_read, type) | S4 | `TC-NOTIF-902` | ✅ |
| FR-903 | Must | mark notification as read | S4 | `TC-NOTIF-903` | ✅ |
| FR-904 | Must | mark all as read | S4 | `TC-NOTIF-904` | ✅ |
| FR-905 | Must | delete notification | S4 | `TC-NOTIF-905` | ✅ |
| FR-906 | Must | send email notifications via Brevo for important events (application status change, payment… | S4 | `TC-NOTIF-906` | ✅ |
| FR-907 | Should | notification preferences (user toggles per type: email_notifications, application_s… | S4 | `TC-NOTIF-907` | ✅ |
| FR-908 | Must | store email_logs (recipient, subject, template, status, provider_message_id) | S4 | `TC-NOTIF-908` | ✅ |
| FR-909 | Must | consume relevant domain events from NATS JetStream to dispatch notifications | S4 | `TC-NOTIF-909` | ✅ |
| FR-1001 | Could | a blog page (public list of career tips articles) | S19 | `TC-BLOG-1001` | ✅ |
| FR-1002 | Could | a blog detail page (public, SEO-friendly) | S19 | `TC-BLOG-1002` | ✅ |
| FR-1003 | Could | CRUD for blog content (admin via CMS) | S19 | `TC-BLOG-1003` | ✅ |
| FR-1101 | Could | write company review (seeker who has interned/worked at the company) | S20 | `TC-REVIEW-1101` | ✅ |
| FR-1102 | Could | list company reviews (public, on the company profile page) | S20 | `TC-REVIEW-1102` | ✅ |
| FR-1103 | Could | company rating (1–5 stars; categories: culture, salary, work-life balance) | S20 | `TC-REVIEW-1103` | ✅ |
| FR-1104 | Could | review moderation (admin approve/reject) | S20 | `TC-REVIEW-1104` | ✅ |
| FR-1201 | Should | a multi-language toggle (ID + EN) | F3 | `TC-UI-1201` | ✅ |
| FR-1202 | Should | store the language preference in the user profile | S2 | `TC-UI-1202` | ✅ |
| FR-1203 | Should | a dark mode toggle | F3 | `TC-UI-1203` | ✅ |
| FR-1204 | Should | store the theme preference in localStorage/cookie | F3 | `TC-UI-1204` | ✅ |

## Non-functional requirements

NFRs are verified in the quality gates instead of a single slice. Some NFRs are enforced continuously by CI (lint, coverage, contract drift):

| NFR group | Verified in |
|---|---|
| NFR-1xx Performance | Q3 (k6, Lighthouse, Playwright Core Web Vitals; ADR-0035) — `TC-NFR-101`, `TC-NFR-102`, `TC-NFR-105` (`tests/perf/k6/{read,write,search}.js`), `TC-NFR-106` (Job, User, Notification by `read.js`/`search.js`, Chat by `ws.js`; Auth, AI, Payment and Admin are not driven at 100 rps: partial), `TC-NFR-109` (job-search query on 10k jobs: `services/job/internal/adapter/postgres/search_perf_integration_test.go`, build tags `integration,perf`), `TC-NFR-103` (`ai.js`), `TC-NFR-104` (`ws.js`), `TC-NFR-807` (NFR-107/108: `web-vitals-q3.e2e.ts`, `tests/perf/lighthouse`; U3 on-demand forms: the static-import guard `apps/web/src/lib/features/job-search/job-detail-imports.test.ts` and the load states in `report/ReportButton.load.svelte.test.ts` and `applications/ApplyPanel.svelte.test.ts`; U4 on-demand "application sent" moment: `applications/apply-panel-imports.test.ts`). Measured 2026-11-16 (ADR-0035 *Results*): NFR-101/105 read p95 173 ms at 1 000 users ✅, search p95 6 ms ✅, NFR-102 write p95 6.7 ms ✅, NFR-104 p95 40 ms ✅; open: NFR-103 (only the stub provider ran), the 200-applicant apply burst p95 517–596 ms (> 500 ms, Garage-bound) and the Lighthouse job-detail LCP 4.79 s |
| NFR-2xx Security | Every slice's tests + Q2 (`TC-SEC-<NFR>`, below) |
| NFR-3xx Usability / accessibility | Every slice's UI states + Q3 (axe, keyboard) — `TC-NFR-302` (`a11y-q3.e2e.ts`, `keyboard-q3.e2e.ts`; U3 report dialog focus return: `apps/web/src/lib/features/report/ReportButton.focus.svelte.test.ts`), `TC-NFR-310` (`messages.test.ts`) |
| NFR-4xx Reliability | S-slice integration tests (outbox/inbox, retries) + Q1 (✅ 2026-11-16: fresh-DB full e2e 134/134, migrations down/up for all 8 services, contract conformance; `TC-Q1-*`); NFR-410 concurrent apply under load: Q3 `TC-NFR-410` (`tests/perf/k6/apply.js`, and `TestTC_NFR_410_ConcurrentReplaysShareOneApply` in `services/job/internal/transport/http/applications_integration_test.go`) ✅ correctness |
| NFR-5xx Scalability / architecture | F2 (cross-schema test), ADRs, Q3 — `TC-NFR-503` (job-search hot-data cache: `services/job/internal/adapter/valkey/search_cache_integration_test.go`) |
| NFR-6xx Maintainability | CI (lint, coverage, contract drift) from F0 |
| NFR-7xx Portability / deployment | F2 Dockerfiles, D1, D2 |
| NFR-8xx SEO | F3 (prerender), S7, S19 |

### Q2 security gate tests

Test IDs `TC-SEC-<NFR number>`; the review and its evidence for every control is [security-review.md](security-review.md) (ADR-0034).

| NFR | Test ID | Where | Status |
|---|---|---|---|
| NFR-203 | `TC-SEC-203` | `tests/e2e/stack/security/replay.e2e.ts` | ✅ |
| NFR-204 | `TC-SEC-204` | `authz-matrix.e2e.ts` (anonymous 401 on every protected operation), `replay.e2e.ts` (WebSocket ticket) | ✅ |
| NFR-205 | `TC-SEC-205` | `authz-matrix.e2e.ts` (every operation × role), `idor.e2e.ts` | ✅ |
| NFR-206 | `TC-SEC-206` | `hardening.e2e.ts` (body limit) | ✅ (flaky from a Windows host only: security-review.md §8.1) |
| NFR-208 | `TC-SEC-208` | `tests/e2e/ui/security-csp.e2e.ts`, `hardening.e2e.ts` (headers; the page script policy is a `<meta>` tag, not a header: ADR-0034, Proposed) | ✅ |
| NFR-210 | `TC-SEC-210` | `packages/go-kit/ratelimit` (`TestTC_SEC_210_DefaultUserLimit`), `hardening.e2e.ts` | ✅ |
| NFR-211 | `TC-SEC-211` | `uploads.e2e.ts`, `packages/go-kit/s3x` integration | ✅ |
| NFR-212 | `TC-SEC-212` | `hardening.e2e.ts` (no CORS) | ✅ |
| NFR-214 | `TC-SEC-214` | `hardening.e2e.ts` (canary secrets in every container log), `scripts/security-scan.mjs logs` | ✅ |
| NFR-215 | `TC-SEC-215` | `replay.e2e.ts` (webhook) | ✅ |
| NFR-216 | — | `pnpm security:scan` (govulncheck, pnpm audit, Trivy, gitleaks) | ✅ |

## UI requirements and UX audit (U slices)

The U slices (TODO U1–U7) redesign the web app to *FINDME Expressive* and close the findings of the [UI/UX audit](ui-ux-audit.md). Their test IDs are `TC-UX-<slice><nn>` (for example `TC-UX-101` is U1 test 01). `TC-UI-*` stays reserved for FR-12xx; NFR tests keep `TC-NFR-<n>`. A row turns ✅ only when every test with its ID passes.

| Slice | Requirements | Test IDs | Audit themes / High | Status |
|---|---|---|---|---|
| U1 | UI-16, UI-17, UI-18, UI-19 (infra), UI-20 | `TC-UX-101`…`TC-UX-111` | T4 (pattern), T7, T9, T10, T11, T12, T13, T15 | ✅ |
| U2 | UI-04/05/06 (nav), UI-13, UI-19, UI-26, NFR-308 | `TC-UX-201`…`TC-UX-207`, `TC-NFR-308` | T1, T2, T3, T8, T13; H-01 | ✅ |
| U3 | UI-01, UI-02, UI-03, UI-09, UI-10, UI-12, NFR-107, NFR-312 | `TC-UX-301`…`TC-UX-314` (static build: `tests/e2e/ui/u3-*.e2e.ts`, one spec per ID; seeded stack: `tests/e2e/stack/u3-funnel.e2e.ts`; `TC-UX-309` also runs inside the `TC-UX-302` funnel), rerun `TC-NFR-807` | T6, T2/T10 (public), T12 (landing copy), T13 (landing), T15; H-03, H-04, H-05 | ✅ |
| U4 | UI-04, UI-07, UI-08, UI-27, FR-203 (display), FR-409 | `TC-UX-401`…`TC-UX-408` (seeded stack: `tests/e2e/stack/u4-seeker.e2e.ts`; `TC-UX-403` and `TC-UX-408` have two tests each, `TC-UX-406` runs on a Pixel 7 viewport in the `stack` project); rerun `TC-NFR-807` (guard `apps/web/src/lib/features/applications/apply-panel-imports.test.ts`) | T2–T5, T9, T13; H-06 | ✅ |
| U5 | UI-05, UI-23, FR-338 | `TC-UX-501`…`TC-UX-511` (seeded stack: `tests/e2e/stack/u5-employer.e2e.ts` for `TC-UX-501`, `TC-UX-502`, `TC-UX-503`, `TC-UX-504` and `TC-UX-509`, where `TC-UX-501` and `TC-UX-503` have two tests each and the changed data is a company, job and applicants the file creates; `TC-UX-505`…`TC-UX-508` and the unit parts of the others: vitest component tests beside the U5 components in `apps/web/src/lib/features/**`; `TC-UX-510` (FAB menu): `apps/web/src/lib/components/shell/Fab.svelte.test.ts` (compact) and `NavRail.svelte.test.ts` (rail, expanded and collapsed); `TC-UX-511` (glossary and en plurals): `apps/web/src/lib/features/billing/billing-copy.test.ts`; the U5 web parts of `TC-PAY-502`, `TC-PAY-510`, `TC-PAY-511` and `TC-PAY-520` (employer-10, -11, -21): `apps/web/src/lib/features/billing/BillingDialogs.svelte.test.ts` and `billing/impact.test.ts`; of `TC-JOB-362` (employer-22): `apps/web/src/lib/features/talent/InviteForm.svelte.test.ts`; campus routes that share `ApplicantsPage`, `ApplicantProfilePage`, `MyJobsPage`, `JobEditPage` and `OrganizationPage` rerun their journeys) | T2–T5, T9, T10, T12; H-02, H-07, H-08, H-09 | ✅ |
| U6 | UI-06, UI-11, FR-711…FR-713 | `TC-UX-601`…`TC-UX-606` (seeded stack: `tests/e2e/stack/u6-campus-admin.e2e.ts`, one describe block each for the CMS editor (`TC-UX-605` with `TC-UX-606`), the campus students (`TC-UX-601`, two tests) and admin moderation (`TC-UX-602`, `TC-UX-603`, `TC-UX-604`, `TC-UX-606`); static build: `tests/e2e/ui/u6-campus.e2e.ts` (`TC-UX-601`) and `tests/e2e/ui/u6-admin.e2e.ts` (`TC-UX-602`…`TC-UX-604`, `TC-UX-606`, and the U6 web parts of `TC-ADMIN-718` (campus-admin-15, -19), `TC-ADMIN-719` (campus-admin-13), `TC-ADMIN-720` and `TC-ADMIN-702` (campus-admin-11)); vitest: `apps/web/src/lib/features/campus/CampusStudentsPage.svelte.test.ts` (`TC-UX-601`), `apps/web/src/lib/features/admin/u6-admin.test.ts` (`TC-UX-602`…`TC-UX-604`, `TC-UX-606`, and the U6 web parts of `TC-ADMIN-701`, campus-admin-06, and `TC-ADMIN-718`, campus-admin-15), `apps/web/src/lib/features/admin/admin-s18.test.ts` (`TC-UX-602`), `apps/web/src/lib/features/cms/editor.test.ts`, `ContentEditor.svelte.test.ts` and `SaveActions.svelte.test.ts` (`TC-UX-605`, `TC-UX-606`); Go: `TestTC_UX_602_*`, `TestTC_UX_603_*` and `TestTC_UX_604_*` in `services/admin/internal/{app/moderation,adapter/job,adapter/user,transport/http}/u6*_test.go` and `user_test.go`, the integration tests `services/admin/internal/adapter/postgres/u6_integration_test.go` and `services/job/internal/transport/grpc/u6_integration_test.go`, plus the allowlist assertion of `TestTC_CHAT_402_GetUserSummariesRPC` in `services/user`) | T1, T2, T3, T4, T14, T15; H-10, H-11, H-12 | ✅ |
| U7 | UI-13 (320 px), audit re-run | `TC-UX-701`…`TC-UX-704` (`TC-UX-704`: whole-app JS gz ≤ 903.7 KB, CSS gz ≤ 38.2 KB, ADR-0036 Amendment U7) | T7, T12 | ⬜ |
