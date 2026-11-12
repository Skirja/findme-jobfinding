# ADR-0026: Skill assessments, badges and the applicant AI signals

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-12
- **Deciders:** agent (S14), pending owner review

## Context
S14 (FR-631–FR-638, FR-340) adds timed skill assessments and badges to AI, the idempotent User `MarkUserSkillVerified`, and the Job applicant projection feed from `findme.resume.analysis_completed.v1` and `findme.skill.badge_issued.v1`. SRS, API.md §9.5, ERD §5.6, §6.6, §9.3–9.4 and TDD §4 fix the endpoints, tables, RPC and events. Several points were open:
- where the assessment catalog comes from: `ai.skill_assessments` is per user (`user_id`, `skill_id`), but `GET /ai/assessments` lists assessments before any is started;
- how a "session" (`session_id` in API.md) and the time limit are stored, and how a reload during a test behaves;
- which question types are graded (API.md shows a `code` question, and nothing says how free code is scored);
- the pass threshold, the time limit, the question count, and the error codes for "passed", "no attempt left" and "too late";
- the badge image (`badge_url` is an object key, but nothing generates images);
- what happens when `MarkUserSkillVerified` fails after the badge is stored;
- how User shows badges on the public profile (FR-638) without calling AI (User → AI is not in the allowlist);
- how Job names the skills of a badge (the event carries only `skill_id`) and how the employer filters by badges.

## Options considered
1. **Catalog:** (a) a global catalog table of assessments per skill; (b) one assessment per skill on the seeker's profile, created lazily. Chosen: (b). It matches the ERD (per-user rows, no catalog table) and FR-635 (verify a profile skill).
2. **Question types:** (a) multiple choice and code, code graded by the LLM; (b) multiple choice only. Chosen: (b). Grading is deterministic, testable with the stub provider, and cannot be argued with; code questions can come later without a contract break (`type` is an enum).
3. **Verification after a pass:** (a) call User inside the database transaction; (b) store badge and outbox event first, call User after commit, retry failures in the background. Chosen: (b). A gRPC call must not hold a database transaction, and the RPC is idempotent, so retries are safe.
4. **Public profile badges:** (a) a new User → AI RPC; (b) User derives the badges from its own verified `user_skills` (score, time, assessment id are already stored by `MarkUserSkillVerified`). Chosen: (b), no new RPC and no cross-schema read.

## Decision
1. **Catalog** (FR-631). `GET /ai/assessments?skill_id` reads the caller's profile skills (User `GetUserProfile`) and upserts one `ai.skill_assessments` row per skill (`UNIQUE (user_id, skill_id)`, replacing the plain index of ERD §9.3), so each assessment has a stable id. The title is `"<skill name>"`; the web adds the localized "Assessment" label. A skill removed from the profile disappears from the list; its row and any badge stay.
2. **Session and time limit** (FR-632). `POST /start` generates 10 multiple-choice questions (4 options each) through the S12 `Generator` (prompt `assessment_questions`, JSON schema, retry, Valkey cache 24 h keyed by skill + language + attempt number so a retry gets new questions) in the `Accept-Language` language. The questions **with** their correct index are stored in `questions`; responses never contain the correct index. New columns on `ai.skill_assessments`: `session_id uuid`, `expires_at timestamptz`, `best_score int` (ERD §9.3 updated). The time limit is `FINDME_AI_ASSESSMENT_TIME_LIMIT_MINUTES` (default 15). `attempts_used` increases when the session is stored; an LLM failure (`502`/`503`) uses no attempt. A `start` while a session is open (not expired) returns the same session and uses no attempt, so a reload does not burn an attempt.
3. **Limits and errors** (FR-636). `max_attempts` is 3. `409 ASSESSMENT_ALREADY_PASSED` once passed; `409 MAX_ATTEMPTS_REACHED` when no attempt is left and no session is open. `submit` with another `session_id` (or none open) is `409 SESSION_NOT_ACTIVE`; after `expires_at` + 30 s grace it is `409 ASSESSMENT_TIME_EXPIRED` and the session is closed without a score (the attempt stays used). An unknown question id or out-of-range option index is `422 VALIDATION_FAILED`.
4. **Grading and badge** (FR-633, FR-634). `score = round(100 × correct / 10)`; an unanswered question is wrong. Passing is `score >= FINDME_AI_ASSESSMENT_PASS_SCORE` (default 70). On a pass, one transaction closes the session (`passed`, `score`, `best_score`, `completed_at`), inserts the badge (`UNIQUE (assessment_id)`: exactly one badge per assessment) and the outbox event `findme.skill.badge_issued.v1` (`user_id`, `skill_id`, `badge_id`, `score`, `issued_at`). A passed assessment cannot start again, so a skill gets at most one badge per user.
5. **No badge image.** `badge_url` stays `NULL` (the column is already nullable) and is not in the API; the web draws the badge. API.md §9.5 updated.
6. **Verification** (FR-635). After commit AI calls User `MarkUserSkillVerified` (5 s deadline, idempotency key `assessment:<assessment_id>`). New column `ai.skill_badges.verification_status` (`pending`, `verified`, `skill_missing`): `verified` on success, `skill_missing` when User answers `NotFound` (the skill was removed from the profile meanwhile; final), otherwise `pending`. A 1-minute worker retries `pending` badges. The submit response's `skill_verified` is `verification_status = verified`.
7. **User `MarkUserSkillVerified`** (ERD §5.6). One transaction: look up the user skill by profile + skill (`NotFound` when absent), insert the ledger row `user_profile.skill_verification_requests` (`request_hash` = SHA-256 of `user_id|skill_id|assessment_id|score`); a replay with the same key and hash returns the stored result; the same key with another hash, or the same `assessment_id` with another key, is `AlreadyExists`. It sets `verified`, `verified_at`, `verification_reference_id`, `verification_score`, `verification_idempotency_key` on the user skill, bumps `profile_version` and writes `findme.user.skill_profile_updated.v1` to the outbox. The ledger row is deleted with its user skill (`ON DELETE CASCADE`). Deleting and re-adding a skill clears the verification.
8. **Public profile badges** (FR-638). `skill_badges` in `GET /users/{id}` are the verified user skills (`assessment_id` = `verification_reference_id`, skill id/name/category, `score` = `verification_score`, `issued_at` = `verified_at`), newest first. The schema is `PublicSkillBadge`; its id is the assessment id, not the AI badge id.
9. **Job projection** (FR-340). Consumer `job-applicant-ai` on `FINDME_AI` (`findme.resume.analysis_completed.v1`, `findme.skill.badge_issued.v1`), in the consumer transaction with `processed_events`. A missing projection row is created. `analysis_completed` sets `latest_resume_id`, `ats_score`, `analysis_source_event_id` and a new column `ats_analyzed_at` only when `analyzed_at` is newer than the stored one. `badge_issued` replaces the entry with the same `skill_id` in `skill_badges` (`{id, skill_id, score, issued_at}`) and sets `badge_source_event_id`. The applicant list names badge skills through User `GetSkills` (already allowlisted for Job) and adds the filter `badge_skill_id` (applicants holding a badge for that skill). `ats_score:desc` sort and `min_ats_score` exist since S8.
10. **Erasure.** `findme.user.deleted.v1` also deletes the user's assessments and badges in AI.
11. **Rate limits** per user: list 60/min, start 10/min, submit 20/min, badges 60/min.

## Consequences
- Seekers can verify only skills they listed; a badge survives removal of the skill, but the profile shows only verified current skills.
- Question generation depends on the LLM; the stub provider gives deterministic questions for tests and dev.
- The time limit is enforced server-side; the client timer is a convenience.
- Public profile badges and Job's badge snapshot have different ids (assessment id vs badge id); both point to the same assessment through the AI badge row.
