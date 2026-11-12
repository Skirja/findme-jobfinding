# ADR-0027: AI job description generator

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-12
- **Deciders:** agent (S15), pending owner review

## Context
S15 (FR-641, FR-642) adds `POST /ai/generate-job-description`: an employer gives a job title and keywords and the OpenAI-compatible LLM writes a description and requirements (API.md §9.6). The S12 LLM client (ADR-0024: `Generator` with JSON Schema validation, one retry, Valkey cache, `503`/`502` mapping, `AI_PROVIDER=stub|openai`) is reused. Open points:
- who may call it: API.md says "Bearer (employer)"; campus organizations also post jobs (S10) with the same editor;
- whether the caller must belong to an organization, and where `company_name` comes from;
- the input limits, the output format and limits, the language, and whether anything is stored;
- the rate limit;
- how the web offers it ("an editor button that fills the description and requirements as an editable draft", TODO S15).

## Options considered
1. **Who:** (a) employer and campus; (b) employer only. Chosen: (b), as API.md and TDD §5.2 (the Campus row has no AI column entry) say. A campus that needs it later is a one-line role change plus docs.
2. **Organization check:** (a) require membership through Job `GetMemberOrganization` (AI would join that RPC's allowlist) and take the company name from it; (b) role check only, `company_name` is optional text from the caller. Chosen: (b). The endpoint reads and writes no organization data and stores nothing, so there is no resource to protect beyond the role; a new RPC caller would add a dependency (and a `503` path) for no security gain. The web sends the name of the caller's own organization.
3. **Caching:** (a) bypass the Valkey answer cache so each click gives a new text; (b) keep the S12 cache (24 h by input hash). Chosen: (b): cost control and deterministic results; changing the title or keywords gives a new draft.

## Decision
1. **Access** (FR-641). Only the JWT role `employer`; any other role is `403 ROLE_NOT_ALLOWED` before the use case validates the input or calls the LLM (the OpenAPI schema check runs first, API §1.5), with its own message ("only employers can generate job descriptions"; the seeker tools keep theirs). No organization membership is checked (option 2b).
2. **Input** (`JobDescriptionRequest`). `title` is required: control characters are `422 invalid`; after trimming and collapsing spaces it is 5–255 characters (`required`, `too_short`, `too_long`), the job title rule of FR-310. `keywords` is optional: at most 20 (`maxItems`), each without control characters (`invalid`), 1–50 characters after collapsing spaces (`required`, `too_long`); duplicates are dropped ignoring case. `employment_type` and `experience_level` are optional and use the job enums. `company_name` is optional, at most 255 characters after collapsing spaces, no control characters; empty means none. Unknown properties are `422`. These limits apply after normalizing, so the OpenAPI schema carries only raw size bounds (title and company 1000 characters, 100 keywords of 200 characters) and the use case returns the field codes.
3. **Output** (`JobDescriptionDraft`): `description`, `requirements` and `language` (`id`/`en` from `Accept-Language`, as in ADR-0024 §6). Both texts are plain text in the S6 format (paragraphs split by a blank line, list lines starting with `- `), trimmed, with `\n` line endings, and without control characters other than line breaks and tabs (the job service refuses them; they are dropped). A semantic check (`Prompt.Check`) requires the description to have at least 50 characters and at most 20000 UTF-16 units, and the requirements at least 1 character and at most 10000 units (the job limits; the editor counts UTF-16 units, the job service runes), so a draft always saves; an answer that fails it is retried once with a note, then `502 AI_SERVICE_ERROR`. The prompt asks for 300–3000 and 50–2000 characters, never to invent a company, salary, benefits or location, and treats the input strictly as data.
4. **Nothing is stored**: no table, no event, no migration. The S12 `Generator` caches valid answers 24 h by input hash (prompt `job_description`), so the same input answers the same draft.
5. **Stub provider** (`AI_PROVIDER=stub`): a deterministic template in the input language naming the title, the company (or "tim kami"/"our team"), the type and level, the keywords, three duties, one "Memahami <keyword>"/"Working knowledge of <keyword>" requirement per keyword and three general ones. Tests and e2e depend on it.
6. **Errors and limits.** Provider timeout/overload `503 SERVICE_UNAVAILABLE` + `Retry-After: 30`, rejection or invalid answer twice `502 AI_SERVICE_ERROR` (ADR-0024 §3). Rate limit 10 per minute per user (`x-rate-limit`), like the other LLM generations.
7. **Web.** A "Buat dengan AI / Generate with AI" button in the content section of the job editor, shown only to employers (not in the campus editor); the editor page passes the organization name. It opens a dialog seeded with the editor's title and the names of the chosen skills as keywords (comma-separated, at most 20); the employment type, experience level and the caller's organization name are sent with them. The dialog validates like the contract, shows the generated draft, warns when it replaces existing text, and "Pakai draf ini / Use this draft" puts both texts and the dialog's title into the editor fields (the dialog warns when the title changes), where they stay editable; closing the dialog cancels a running generation, and skill names longer than 50 characters or containing a comma (which the comma-separated keywords would split) are not offered as keywords; nothing is saved until the employer saves the job.

## Consequences
- An employer without an organization can call the endpoint directly (the editor page itself still requires one); this costs only LLM calls, bounded by the rate limit.
- Clicking generate again with the same input returns the same draft for 24 h; the employer edits the input or the text instead.
- The real LLM is not tested with a key (as for S12–S14); the stub covers tests and dev.
