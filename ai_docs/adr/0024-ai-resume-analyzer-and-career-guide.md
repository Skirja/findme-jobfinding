# ADR-0024: AI resume analyzer and career guide (LLM client, ATS scoring, history, errors)

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-11
- **Deciders:** agent (S12), pending owner review

## Context
S12 (FR-611–FR-617, FR-621–FR-625) is the first slice that gives the AI service real behaviour. SRS §3.6.2–3.6.3, API.md §9.2–9.4, ERD §9.1–9.2 and TDD §6.4 describe the endpoints and the tables, but several points were open or contradictory:
- API.md §9 says provider failures are `502 AI_SERVICE_ERROR`, while TODO S12 asks for "a graceful `503` with a retry hint" on an LLM timeout;
- no LLM client library is listed in TDD §7.3/§10, and TDD §6.4 asks for JSON-schema output, timeouts, retries and an input-hash cache;
- FR-612 scores "keyword relevance", but `POST /ai/resume-analyze` takes only `resume_id`: relevance to *what* was undefined;
- ERD §9.1 stores `resume_url` ("object key"), but User's `GetResumeForAnalysis` hands AI only metadata and a presigned URL, never the object key;
- the history endpoints had no pagination, no detail endpoint and no shape;
- `POST /ai/skill-gap` accepts `target_job_id`, but no RPC in the AI allowlist returns one job's skills (`ListActiveJobs` only pages through every active job);
- the language of free-text output (suggestions, path steps), rate/cost limits and erasure were not specified.

## Options considered
1. **LLM client:** (a) an OpenAI SDK dependency; (b) a small client on `net/http` + `encoding/json` against `POST {base}/chat/completions`, with the output validated by `santhosh-tekuri/jsonschema` (already a project dependency). Chosen: (b), no new dependency.
2. **Timeout status:** (a) everything `502`; (b) everything `503`; (c) timeout/overload `503` + `Retry-After`, other provider failures `502`. Chosen: (c), it satisfies both documents.
3. **Keyword reference for FR-612/FR-614:** (a) the seeker's profile skills only; (b) the LLM's view of the role the resume targets; (c) both, with presence checked deterministically in the text. Chosen: (c).

## Decision
1. **LLM client** (`services/ai/internal/adapter/llm`). OpenAI-compatible `POST {FINDME_AI_BASE_URL}/chat/completions` with `Authorization: Bearer FINDME_AI_API_KEY` (omitted when empty, for Ollama), `model = FINDME_AI_MODEL`, `temperature 0.2`, `max_tokens` (`FINDME_AI_MAX_OUTPUT_TOKENS`, default 2000) and `response_format: {type: json_schema, json_schema: {name, strict: true, schema}}`. Each attempt has a timeout (`FINDME_AI_TIMEOUT`, default 30 s). Network errors, `429` and `5xx` are retried up to 3 attempts with 500 ms / 1 s backoff (NFR-403); other `4xx` are not retried. The answer body is capped at 1 MiB. The JSON content is validated against the same JSON Schema; an invalid answer is retried **once** with the validation error appended to the prompt, then fails cleanly. `AI_PROVIDER=stub` (the default in `.env.example`) selects a deterministic in-process provider that derives its answer from the prompt input (used by tests, local development and e2e).
2. **Cache by input hash** (TDD §6.4). A valid LLM answer is cached in Valkey under `ai:llm:<sha256(provider|model|schema|system|user)>` for 24 hours (ephemeral, ADR-0011). The same resume version (same checksum) and language therefore cost one provider call per day; a new history row is still written each time.
3. **Errors.** An LLM attempt that times out, or a provider that stays `429`/`5xx`/unreachable after the retries, is `503 SERVICE_UNAVAILABLE` with `Retry-After: 30`. A provider `4xx` (bad key, bad model) or an answer that is still invalid after the one retry is `502 AI_SERVICE_ERROR`. User unreachable is `503 SERVICE_UNAVAILABLE`. API.md §9 and §15 are updated.
4. **Ownership** (FR-611). The caller must be a seeker (`403 ROLE_NOT_ALLOWED`). AI calls User `GetResumeForAnalysis(user_id = JWT subject, resume_id)`; `PermissionDenied`/`NotFound` become `404 NOT_FOUND`, so another seeker's resume is indistinguishable from a missing one. AI downloads the presigned URL (≤ 5 MB, 15 s), checks the SHA-256 against `checksum_sha256` (a mismatch is `503`) and the magic bytes (PDF/DOCX), then extracts text: DOCX with the standard library, PDF with `github.com/ledongthuc/pdf` (already used by User, ADR-free reuse). A file with no extractable text is `422 VALIDATION_FAILED` (field `resume_id`, code `unreadable`). The text sent to the LLM is capped at 12 000 characters.
5. **ATS score** (FR-612). `ats_score = keywords (0–40) + sections (0–25) + format (0–20) + length (0–15)`, documented in `internal/app/resume/score.go`:
   - *keywords:* reference set = the LLM's `expected_keywords` for the role the resume targets (≤ 20) ∪ the seeker's profile skills (User `GetUserProfile`), de-duplicated case-insensitively, ≤ 30. Each is searched in the text with word boundaries; `keywords_found` / `keywords_missing` (FR-614) come from this check, never from the LLM. Score = 40 × found / total (0 when the set is empty);
   - *sections:* contact (an email or a phone number) 5, and a heading for experience, education, skills and summary/profile 5 each (ID and EN headings, alone on a line or followed by a colon and content, as in "Skills: Go, SQL");
   - *format:* 20 minus 4 per deterministic issue (no email, no phone, mixed date styles, very long lines, no bullet points, text in ALL CAPS), floored at 0. `format_issues` (FR-615) = these issues plus up to 5 from the LLM;
   - *length:* 15 between 250 and 900 words, falling linearly to 0 at 0 and at 2 000 words.
   Suggestions (FR-613) = deterministic ones (missing section, length, missing keywords) + the LLM's (`type` ∈ keyword, format, length, section, content; `severity` ∈ high, medium, low), sorted by severity, at most 12.
6. **Language.** Free text (suggestions, format issues, path steps) is written in the request's `Accept-Language` (`id` default, `en`); the web sends the UI locale. A stored analysis keeps the language it was made in.
7. **Career guide** (FR-621–FR-624). `target_role` is 2–100 characters after trimming, without control characters. `current_skills` = the profile skills (name, level) from `GetUserProfile`. The LLM returns the role's required skills (with `priority` high/medium/low and `estimated_time`), a 3–8 step `suggested_path` (with resources) and general `resources`; `gap_skills` are the required skills not on the profile (case-insensitive). Resource URLs must be `http(s)`; others are dropped. `POST /ai/skill-gap` runs the same required-skills prompt and returns `required_skills`, `gap_skills` and `matched_percentage = 100 × matched / required` (one decimal); it stores nothing.
8. **`target_job_id` deferred.** No RPC in the AI allowlist returns one job's skills; adding one is S13's Job-read work. In S12 `POST /ai/skill-gap` accepts only `target_role` (API.md §9.4 updated). Follow-up recorded.
9. **History** (FR-616, FR-625). `GET /ai/resume-analyses` (optional `resume_id` filter) and `GET /ai/career-paths` are page-based (`page`, `per_page` ≤ 50, default 10), newest first, scoped to the JWT subject, and return full items. `GET /ai/resume-analyses/{id}` and `GET /ai/career-paths/{id}` were added for deep links; another seeker's id is `404`.
10. **Data.** `ai.resume_analyses.resume_url` is replaced by `resume_file_name VARCHAR(255) NOT NULL` and `resume_checksum_sha256 CHAR(64) NOT NULL` (AI never sees the object key; the checksum identifies the exact version analyzed), plus `language VARCHAR(2)`. `ai.career_paths` gets `language`. `ai_raw_response` keeps the raw LLM text and is set to NULL after 90 days by an hourly purge (ERD §15).
11. **Event.** `findme.resume.analysis_completed.v1` `{user_id, resume_id, analysis_id, ats_score, analyzed_at}` is written to the outbox in the analysis transaction (consumed by Job in S14).
12. **Limits.** Per user: analyze 10/min, career guide 10/min, skill gap 20/min (`x-rate-limit`), on top of the token caps above.
13. **Erasure.** On `findme.user.deleted.v1` (durable `ai-user-deleted`, stream `FINDME_AUTH`) AI deletes the user's analyses and career paths.
14. **Web.** `/seeker/ai/resume` (pick a resume → score gauge, suggestions by severity, found/missing keywords, format issues, history with `?analysis=<id>`) and `/seeker/ai/career` (target role → current/gap skills, step path, resources, history with `?path=<id>`). Feature code lives in `#lib/features/ai/`.

## Consequences
- Positive: no new service, broker, library category or RPC; the score is reproducible and explainable; tests run offline against the stub provider.
- Negative / costs: requests are synchronous (up to ~30 s with a slow provider, a few ms with the stub); the cache can return the same suggestions for 24 h; the stub's output is rule-based, so local development does not show real LLM quality.
- Follow-ups: `target_job_id` for skill gap (with S13's Job reads); streaming responses if real providers are too slow; per-day cost quotas if needed.
