# FINDME — Security Review (Q2 gate)

| | |
|---|---|
| Version | 1.0 |
| Date | 2026-11-16 |
| Scope | All 8 services, `packages/go-kit`, the web app, Traefik/Garage/compose configuration, dependencies and images on branch `slice/Q2-security-gate` |
| Baselines | OWASP Top 10 (2025), OWASP ASVS 5.0 level 2 for authentication, session, access control, validation, files and API (SRS NFR-216, TDD §5.6) |
| Decisions | [ADR-0034](adr/0034-security-gate.md) (Proposed) |

This is the Q2 checklist of [TODO.md](TODO.md). Each control points to the test or file that shows it. Test IDs `TC-SEC-<NFR>` are the gate's own tests; `TC-<DOMAIN>-<FR>` are slice tests that already cover a control. ASVS references are by chapter of ASVS 5.0 (V1 Encoding and Sanitization … V17 WebRTC); the gate does not claim compliance with any requirement outside the chapters listed below.

## 1. Method

1. Read the security design (TDD §5, API.md §1–§2, ADR-0009/0010/0011/0012/0015) and every middleware in `packages/go-kit` (`authjwt`, `ratelimit`, `httpx`, `log`, `s3x`, `uploadticket`, `grpcx`).
2. Executable checks against the running stack (`tests/e2e/stack/security/*`, Playwright `stack` project) and the static build (`tests/e2e/ui/security-csp.e2e.ts`), plus Go unit and integration tests for the fixes.
3. Scans: `pnpm security:scan` ([scripts/security-scan.mjs](../scripts/security-scan.mjs)) — govulncheck, pnpm audit, Trivy, gitleaks, container log search.
4. Every defect found was fixed in code with a regression test (section 2).

## 2. Findings

| ID | Finding | Severity | Fix | Regression test |
|---|---|---|---|---|
| Q2-01 | GO-2026-6859: net/http `MaxBytesReader` header race can crash an HTTP/1 server; reachable through `httpx.BodyLimit` on every service (Go 1.27.3) | High | Go 1.27.4 in all modules, `go.work`, Dockerfiles | `govulncheck` per module: no vulnerability |
| Q2-02 | NFR-210 default of 100 requests/minute per authenticated user not enforced (`ratelimit.Default` unused) | Medium | `ratelimit.SpecMiddleware` applies it per user per service (ADR-0034 §1) | `TestTC_SEC_210_DefaultUserLimit` (go-kit); e2e `TC-SEC-210 … default limit` |
| Q2-03 | No Content Security Policy, `Permissions-Policy` or HSTS (NFR-208, TDD §5.6) | Medium | SvelteKit hash-mode CSP `<meta>`, theme script moved to a file, Zod `jitless`, Traefik `headers`/`api-headers` (ADR-0034 §2) | `TC-SEC-208` (UI: policy present, no violation on 9 pages, theme before paint; stack: headers) |
| Q2-04 | Traefik access log wrote full URLs: one-time tokens (`verify-email`, `reset-password`, `invitations/accept`, `ws?ticket`, OAuth `code`/`state`) in a log (NFR-214, LOG-03) | Medium | JSON access log without `RequestPath` | `TC-SEC-214` (canaries through every channel, all container logs searched); `security-scan.mjs logs` |
| Q2-05 | Garage logged every presigned URL with its signature at `info` | Low | `RUST_LOG=warn` on the Garage container | `security-scan.mjs logs` (presigned signature pattern); manual check of a throwaway Garage container |
| Q2-06 | Upload confirm accepted bytes of any allowed kind, not of the declared kind: a DOCX declared PDF, or a PNG declared JPEG, was stored and served under the declared type (NFR-211) | Low | `s3x.Confirm` requires the stored `Content-Type` to be the MIME of the detected magic | `TestPresignedUploadAndConfirm` (go-kit integration); e2e `TC-SEC-211 a polyglot image …` |
| Q2-07 | Two HIGH findings in the `caddy` binary of the web image (CVE-2026-116587 go-jose, CVE-2026-78661 x/net/html) | Accepted | Not reachable: static file server only, admin API, automatic HTTPS, ACME, templates and markdown off; `.trivyignore` with reason and expiry 2027-02-28 | `security-scan.mjs trivy` |

No broken access control, IDOR, replay, injection or token-handling defect was found: the matrix, IDOR, replay and upload tests passed against the running stack on their first complete run (section 5).

## 3. OWASP Top 10 (2025) checklist

| Category | Status | Controls in FINDME | Evidence |
|---|---|---|---|
| A01 Broken Access Control | ✅ | JWT verified locally in every service; role, ownership and organization membership checked in the app layer; Traefik never authorizes; IDs are UUIDv7; other users' resources answer 403/404; no CORS allowance | `TC-SEC-204`, `TC-SEC-205` matrix (195 operations × anonymous + 4 roles) and IDOR suite; `TC-SEC-212`; slice tests `TC-*` per FR |
| A02 Security Misconfiguration | ✅ | Security headers and CSP (Q2-03); Caddy admin off; unknown API paths answer the JSON 404 envelope, not the SPA; no `Server`/`X-Powered-By`; secrets only from env, `.env.example` documented; dev-only keys gitignored | `TC-SEC-208`; `TestUnknownAPIPathUsesEnvelope`; `infra/traefik/dynamic/routes.yml`; gitleaks |
| A03 Software Supply Chain Failures | ✅ | Lockfile (`pnpm-lock.yaml`, `go.sum`); pinned tool versions (govulncheck, Trivy, gitleaks images); no update bots; Go toolchain current (Q2-01); image base scan | `pnpm security:scan` (section 6) |
| A04 Cryptographic Failures | ✅ | bcrypt cost 12 (72-byte limit); RS256 JWT with pinned algorithm, issuer, audience, `exp` required; refresh tokens 256-bit random, stored as SHA-256; one-time tokens hashed; HSTS + TLS 1.3 in production (D1/D2) | `TC-AUTH-118`, `TC-AUTH-115`, `TC-AUTH-106` (hash), `TestVerify` |
| A05 Injection | ✅ | sqlc parameterized queries only (no string-built SQL); OpenAPI request validation (`additionalProperties: false`, formats); Svelte output encoding; the CMS markdown renderer escapes first and allows only http(s)/relative links; CSP blocks inline and foreign scripts | `TestOpenAPIValidator`; markdown tests (`lib/features/cms`); `TC-SEC-208` |
| A06 Insecure Design | ✅ | Threat-driven design in TDD §5 (ticketed WebSocket, presigned uploads with single-use tickets, transactional outbox, idempotent webhooks with invariant checks, refresh-family revocation); rate limits per operation | ADR-0009/0011/0012/0015/0023; `TC-SEC-203`, `TC-SEC-215` |
| A07 Authentication Failures | ✅ (residual R1) | Uniform `401 INVALID_CREDENTIALS`; password policy; login/register/forgot 10/min per IP; refresh rotation and reuse detection; OAuth state + PKCE + binding cookie; sessions list/revoke; password reset revokes sessions | `TC-AUTH-102`, `-104`, `-107`, `-109`, `-112`, `-113`, `-117`, `-119`, `-120`; `TC-SEC-203` |
| A08 Software or Data Integrity Failures | ✅ | Xendit webhook: constant-time token before parsing, `webhook-id` + payload hash replay policy, reference/amount/currency/status invariants before mutation; JetStream dedup + `processed_events`; CloudEvents schema validation | `TC-SEC-215`, `TC-PAY-504`/`-505`, `TestProcess_DuplicateHandledOnce`, `TestValidateEvent` |
| A09 Security Logging and Alerting Failures | ✅ | Structured JSON logs with request ID, trace ID and user ID; redaction by attribute key (secrets, emails, phones); no query strings or headers logged (Q2-04/05); refresh reuse and admin actions audited (`moderation_logs`) | `TestRedaction`, `TC-SEC-214`, `security-scan.mjs logs`, `TC-ADMIN-721` |
| A10 Mishandling of Exceptional Conditions | ✅ | Panic recovery to a 500 envelope without internals; rate limiter fails open with a warning (Redis holds only ephemeral data); bounded body sizes; context deadlines on gRPC; outbox retries | `TestRecover`, `TestMiddleware_AllowsAndFailsOpen`, `TestBodyLimit`, `TC-SEC-206`, `TestDial_DefaultDeadline` |

## 4. ASVS 5.0 level 2 controls

| Area (ASVS 5.0 chapter) | Control | Evidence | Result |
|---|---|---|---|
| Authentication (V6) | Passwords ≥ 8 with upper case, digit and symbol; at most 72 bytes; bcrypt 12 | `TestTC_AUTH_102_PasswordPolicy`, `TestTC_AUTH_118_*` | ✅ |
| | Same answer for unknown email and wrong password; unverified users may sign in | `TestTC_AUTH_104_LoginFailures` | ✅ |
| | Anti-automation on credential endpoints (10/min per IP, separate buckets) | `TestTC_AUTH_117_RateLimit`, `TestTC_AUTH_117_SeparateBuckets` | ✅ (R1) |
| | Reset and verification tokens single use, hashed, 30 min / 24 h; a new one cancels the old one; reset revokes all sessions | `TestTC_AUTH_103_*`, `TestTC_AUTH_111_*`, `TestTC_AUTH_112_*`, `TestTC_AUTH_113_ChangePasswordInvalidatesResetLinks` | ✅ |
| | Forgot-password does not reveal whether an account exists | `TestTC_AUTH_111_ForgotPassword` | ✅ |
| | Admin accounts are never self-registered | `TestTC_AUTH_101_SelfServiceRoles`, `TestTC_AUTH_101_CreateAdmin` | ✅ |
| Session management (V7) | Refresh cookie `__Host-`, `HttpOnly`, `Secure`, `SameSite=Strict`, `Path=/`; access token in memory only | `TestTC_AUTH_106_RefreshCookieFlags`; web session tests | ✅ |
| | Rotation on every refresh; replay after 10 s revokes the family; the revoked session is refused by every service | `TestTC_AUTH_107_*`, `TC-SEC-203` | ✅ Go tests and `TC-SEC-203` on the rebuilt stack (§8.1) |
| | Logout, revoke one, revoke all; password change revokes other sessions; suspend/ban revokes | `TestTC_AUTH_108_*`, `TestTC_AUTH_119_*`, `TestTC_AUTH_120_RevokeAll`, `TestTC_ADMIN_704_SuspendRevokesSessions` | ✅ |
| | Absolute lifetimes: access 15 min, refresh 7 days, WebSocket 15 min | `TestTC_AUTH_105_TokenLifetimes`, ADR-0023 | ✅ |
| Self-contained tokens (V9) | RS256 only, `kid` required, issuer/audience/expiry checked, leeway 30 s, JWKS refetch rate limited | `TestTC_AUTH_115_JWTValidation`, `TestVerify*`, `TestJWKS_*` | ✅ |
| OAuth (V10) | State single use (Redis `GETDEL`), PKCE S256, binding cookie checked before the code exchange; unverified provider email never linked; `next` validated | `TestTC_AUTH_109_*`, `TestTC_AUTH_110_OAuthLinksVerifiedEmail` | ✅ |
| Authorization (V8) | Every protected operation refuses anonymous callers (401) | `TC-SEC-204` (every bearer operation of the contract) | ✅ rebuilt stack (§8.1) |
| | Function-level: a role outside the operation's roles is refused with `403 ROLE_NOT_ALLOWED` (three documented exceptions in the matrix, each with status and code); an allowed role is checked on reads only | `TC-SEC-205` matrix per role | ✅ rebuilt stack (§8.1) |
| | Object-level (IDOR): profile items, resumes, video CVs, confirming another user's pending upload, saved searches, applications (single and bulk status), notifications, career paths, recommendations, assessments (start, submit), talent-pool invitations, sessions, conversations, jobs, applicants, members, organization photos and invitations, invoices, affiliations | `TC-SEC-205` IDOR suite (state re-read after each attempt) | ✅ rebuilt stack, round 1 and 2 cases included (§8.1) |
| | Object-level, slice tests only: resume analyses (`TestTC_AI_616_History`), analysing another seeker's resume (`TestTC_AI_611_Ownership`), organization invitation revoke across organizations (`TestTC_ORG_226_InviteAndAccept`, integration); presence of a user who is neither oneself nor a conversation partner is `404` (`TestTC_CHAT_409_414_Presence`, integration); listing analytics for another organization's `job_id` is `403 FORBIDDEN` (`TestTC_JOB_336_EmployerAnalytics`, integration); inviting a seeker outside the talent pool (not opted in, or unknown) is `404 NOT_FOUND` (`TestTC_JOB_362_InviteCandidate`, integration) | unit and integration tests | ✅ |
| | gRPC: caller token + per-method allowlist, streaming RPCs authenticated | `TestServer_AuthAndAllowlist`, `TestServer_MethodMissingFromAllowlistIsDenied`, `TestServer_StreamingRPCsAreAuthenticated` | ✅ |
| Validation and business logic (V2) | Schema validation before the handler (400 malformed, 422 semantic), domain validation in the app layer | `TestOpenAPIValidator`, `TestDeferredValidation`, slice tests | ✅ |
| | Business limits: one application per job, idempotency keys on payments, single-use tickets, per-operation rate limits | `TC-JOB-331`, `TC-PAY-502`, `TC-SEC-210` | ✅ |
| Encoding and frontend (V1, V3) | Output encoding (Svelte), escape-first markdown, CSP without inline scripts or eval, `frame-ancestors 'none'`, `nosniff`, referrer policy | markdown tests, `TC-SEC-208` | ✅ |
| File handling (V5) | Allowlisted type and size before a ticket; presigned PUT bound to type and length; magic bytes must match the declared type; server-generated keys (original name never used in the path); single-use confirm; staging prefix expires in 1 day | `TC-SEC-211` (5 tests), `TestSniffMagic`, `TestPresignedUploadAndConfirm`, `TestPresignPut` | ✅ |
| | Downloads only through 5-minute presigned GET after an ownership check | IDOR suite (`applications/{id}/resume`), `TC-JOB-341` | ✅ |
| API and web service (V4) | Same-origin only, no CORS headers; JSON body ≤ 1 MiB (413); uniform error envelope; webhook authenticated before parsing | `TC-SEC-212`, `TC-SEC-206`, `TestBodyLimit`, `TC-SEC-215` | ✅ |
| | WebSocket: one-time ticket (30 s, `GETDEL`), origin bound, frames authorized per conversation | `TC-SEC-204` (ticket replay, expiry, garbage), `TestTC_CHAT_415_Tickets` | ✅ |
| | Rate limits: per operation (`x-rate-limit`), default 100/min per user, gateway per IP; 429 with `Retry-After` | `TC-SEC-210` (2 tests), `TestTC_SEC_210_DefaultUserLimit` | ✅ |
| Logging and errors (V16) | No secrets, tokens, cookies, full emails/phones in logs; no stack traces to clients | `TestRedaction`, `TC-SEC-214`, `TestRecover` | ✅ |
| Configuration (V13) | Secrets from env only; `.env` and keys gitignored; no secrets in history | gitleaks (section 6) | ✅ |

## 5. Authorization matrix and attack tests

| Test file | What it covers | Result (2026-11-16) |
|---|---|---|
| `tests/e2e/stack/security/authz-matrix.e2e.ts` | The table classifies all 195 operations of `contracts/openapi/dist/findme.yaml` and matches each operation's declared security; every bearer operation refuses anonymous callers; for each of seeker, employer, campus, admin every disallowed operation answers `403 ROLE_NOT_ALLOWED` (documented exceptions: `updateOrganizationAcademic` for a company and `updateOrganizationCulture` for a campus answer `422 invalid_value`, API.md §6.1; `getApplicationResume` answers `404 NOT_FOUND` to anyone else, API.md §6.10) and no allowed read is refused for its role | 6/6 passed on the rebuilt stack (section 8) |
| `idor.e2e.ts` | Own vs other resource, with a re-read of the owner's state after every attempt; a foreign confirm of a still-pending upload is `422 UPLOAD_NOT_FOUND`; a foreign id in a bulk status change makes the request `404 NOT_FOUND` | 11/11 passed on the rebuilt stack (section 8), round 1 and round 2 cases included |
| `replay.e2e.ts` | Refresh replay (grace 409, then family revoked everywhere), WebSocket ticket replay/garbage/expiry, webhook token, invariants and replay | 4/4 passed on the rebuilt stack (section 8), refresh-cookie assertions included |
| `uploads.e2e.ts` | Disallowed type/size gets no ticket, storage refuses a larger or retyped body, magic checked on confirm (HTML, EXE, PNG as PDF), single-use confirm, server-side renaming, polyglot image served as `image/png` and refused when relabelled | 5/5 passed on the rebuilt stack (section 8), relabelled polyglot included |
| `hardening.e2e.ts` | Per-user limit with `Retry-After` and separate buckets; default 100/min; headers; no CORS; 1 MiB body limit; canary secrets absent from every container log | 6/6 passed on the rebuilt stack (section 8), default limit, SPA-route headers and log canaries through the stack's own Traefik included. `TC-SEC-206` is flaky from a Windows host only: see section 8 |
| `tests/e2e/ui/security-csp.e2e.ts` | Page policy on 9 pages (prerendered and SPA), the SPA fallback `200.html` that static hosting serves for app routes, no violation while the app runs, theme applied without inline script | 11/11 passed per browser project (chromium and mobile, 22 runs) against the static build of this branch (section 8) |

Earlier rounds ran against the shared stack built from `main` and a private gateway (`findme-q2-gateway`, port 18080). The results above are from the stack rebuilt from this branch (section 8).

## 6. Scans

Run with `pnpm security:scan` (or one of `govulncheck audit trivy gitleaks logs`).

| Scan | Tool | Result (2026-11-16) |
|---|---|---|
| Go vulnerabilities | `govulncheck@v1.9.0`, 10 modules | Go 1.27.3: GO-2026-6859 in every module (Q2-01). Go 1.27.4: no vulnerability |
| npm dependencies | `pnpm audit` | No high or critical; production dependencies clean; dev only: 1 moderate (minimatch via eslint), 1 low (deepmerge via vite-plugin-svelte, no patch) |
| Images | Trivy 0.69.3, HIGH/CRITICAL | 8 service images (debian 12 + Go binary): 0. Web image: 2 HIGH in `caddy`, accepted (Q2-07). Rescanned 2026-11-16 on the images rebuilt from this branch (Go 1.27.4): all 9 PASS |
| Secrets in git | gitleaks 8.24.3, full history, `.gitleaks.toml` | No leak |
| Secrets in logs | container log search (JWT, bearer, refresh cookie, presigned signature, one-time token in URL, seeded passwords, private keys) | On `main`: Traefik (one-time tokens in URLs, Q2-04) and Garage (presigned signatures, Q2-05). On the rebuilt stack (2026-11-16): all 15 containers clean |
| Static log review | `grep` of every `slog` call | Attribute keys are identifiers, counts or error strings; no `fmt.Print`/`console.log` in shipped code |

## 7. Residual risks and follow-ups

| ID | Risk | Why accepted / next step |
|---|---|---|
| R1 | No per-account login throttle: a distributed attacker can try passwords from many IPs (10/min per IP) | Password policy + bcrypt 12; owner to decide an account-level throttle or lockout (needs an API change) |
| R2 | Revocation markers live only in Valkey (15 min). If Valkey loses its data (restart without persistence), an access token of a revoked session stays valid until it expires (at most 15 min); an unreachable Valkey fails closed (the request is refused) | Tokens are short-lived; refresh tokens are revoked in PostgreSQL, so the session cannot be extended |
| R3 | `style-src 'unsafe-inline'` and `img-src https:` in the page policy | Scripts stay strict; inline styles are needed by component libraries; images cannot run code |
| R4 | Caddy findings accepted until 2027-02-28 (Q2-07) | Re-scan when a Caddy release ships x/net ≥ 0.62.0 |
| R5 | The LLM validation warning logs up to 300 characters of the provider's invalid answer, which may quote resume text | Logged only on provider misbehaviour; consider dropping the excerpt |
| R6 | Firefox and WebKit not covered by the CSP check | Chromium only in the UI suite (known limit of the e2e setup); `connect-src` names the `ws:`/`wss:` socket origin so WebKit without CSP Level 3 `'self'` matching still reaches the chat socket |

## 8. Re-verification on the rebuilt stack

The shared dev stack must be rebuilt from this branch once, with exclusive access (it restarts every container):

1. `FINDME_UPSTREAM=docker docker compose --profile all up -d --build --wait` (all eight services for Go 1.27.4 and the go-kit fixes, the web image for the CSP, Traefik for the headers and access log, Garage for `RUST_LOG=warn`). Recreate Traefik and Garage explicitly if compose keeps them: `docker compose --profile all up -d --force-recreate --no-deps traefik garage`.
2. `pnpm security:scan` — every scan passes (Trivy then scans the rebuilt images).
3. `pnpm --filter @findme/e2e exec playwright test --project security --no-deps` — all of section 5 passes (the suite reads `contracts/openapi/dist/findme.yaml`: run `pnpm gen` first; the manual CI e2e job bundles it in its own step), including the default limit, the relabelled polyglot, the page `<meta>` policy and the log canaries. The `security` project runs with one worker (the suite signs in seven seeded accounts and registers a few seekers, within the 10/min per IP limits) and, in a full run, only after the `stack` journeys.
4. Rerun the full stack suite once (`pnpm test:e2e`) to confirm no journey crosses the default per-user limit or the page policy.

### 8.1 Result (2026-11-16, exclusive stack access)

| Step | Result |
|---|---|
| 1. Rebuild | `docker compose --profile all up -d --build --wait` exit 0, all 15 containers healthy; Traefik and Garage force-recreated; payment, chat and ai restarted. The service images came from the build cache of this branch (the deployed `auth` binary reports `go1.27.4`); the web image was rebuilt |
| 2. `pnpm security:scan` | 36/36 PASS: govulncheck 10 modules, pnpm audit, Trivy 9 images, gitleaks, log leakage 15 containers (Traefik and Garage included) |
| 3. `security` project | 31/31 passed (1.9 min, one worker) |
| 4. Full suite | `chromium` + `mobile`: 104/106 in each of 3 runs; the 2 failures are two of `TC-UI-1201`, `TC-UI-1203`, `TC-UI-1204` (`ui/i18n-theme.e2e.ts`), which fail the same way on a build of `main` (3 runs) (a click before hydration under parallel load; they pass alone). `stack` in one parallel run: about 22 journeys hit the per-IP `Login`/`Register` limit (10/min, `429` in the login form), the known limit of the suite (CURRENT_STATE). Run per file with the per-IP keys cleared between files (the per-user buckets kept): 38/38 passed in 20 files, no `429 RATE_LIMITED` from the default per-user limit and no CSP violation |

`TC-SEC-206` from the Windows host is flaky: the gateway answers `413` within a millisecond (Traefik access log), but Docker Desktop's port forwarding sometimes never delivers it to a client that sends the whole 1 MiB body without `Expect: 100-continue` (the client times out). The same request from a container on the compose network got `413` in 6/6 tries, and `curl` with its default `Expect: 100-continue` gets `413` every time. In the 31/31 run it passed; `--repeat-each=5` passed 1/5. This is a limit of the dev host, not of the product: the test is unchanged.
