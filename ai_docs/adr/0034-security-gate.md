# ADR-0034: Security gate (Q2) — hardening decisions and how the gate is verified

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-16
- **Deciders:** agent (Q2), pending owner review

## Context
Q2 (TODO.md) asks for an OWASP Top 10 (2025) review, ASVS 5.0 L2 evidence for authentication, session, access control, validation, files and API, an authorization matrix over every endpoint, replay and upload-abuse tests, rate limits, a secrets/log leakage scan and clean dependency/image scans (NFR-201–NFR-220, LOG-03). The review ([security-review.md](../security-review.md)) found gaps the documents already required but the code did not deliver, and points the documents leave open:
- NFR-210 and API.md §2.4 promise a default of 100 requests/minute per authenticated user; `go-kit/ratelimit.Default` existed but was never applied, so only operations with `x-rate-limit` were limited.
- NFR-208 and TDD §5.6 require a strict Content Security Policy and `Permissions-Policy`/HSTS from Traefik; none existed. A static SPA has inline bootstrap scripts, so a header-only `script-src 'self'` would break it.
- The Traefik access log printed full request URLs, so one-time tokens in query strings (`/verify-email?token=`, `/reset-password?token=`, `/invitations/accept?token=`, `/ws?ticket=`, OAuth `code`/`state`) reached the log (NFR-214, LOG-03). Garage logged every presigned URL with its signature.
- An upload was confirmed when its magic bytes were any allowed kind, not the declared one: a PNG declared `image/jpeg`, or a DOCX declared `application/pdf`, was stored and later served under the declared type.
- `govulncheck` reported GO-2026-6859 (net/http `MaxBytesReader` header race, HTTP/1 server crash) in Go 1.27.3, reachable through `httpx.BodyLimit`.
- Trivy reports two HIGH findings in the `caddy` binary of the web image (latest `caddy:2-alpine`, v2.11.9): CVE-2026-116587 (go-jose, no fix) and CVE-2026-78661 (x/net/html, fixed in x/net 0.62.0, no Caddy release yet).
- How the authorization matrix is defined and kept complete, and how the scans run on a machine without Trivy or gitleaks installed.

## Options considered
1. **Default rate limit scope:** (a) one bucket per user across all services (shared Valkey key); (b) one bucket per user per service, for authenticated requests to operations without their own `x-rate-limit`; (c) leave it to Traefik per IP. Chosen: (b). Each service protects its own resources (OWASP API4 unrestricted resource consumption) without a cross-service counter that a busy page (several services per view) would exhaust; operations with a declared limit already have a stricter one; anonymous traffic stays with the gateway per IP (API.md §2.4). (c) is what NFR-210 rules out.
2. **CSP delivery:** (a) header from Traefik with `script-src 'self' 'unsafe-inline'`; (b) header with per-build hashes copied into Traefik; (c) SvelteKit `kit.csp` in `hash` mode, which hashes the scripts it generates and writes the policy as a `<meta>` tag into every prerendered page and the SPA fallback, plus a Traefik header for what a `<meta>` policy cannot carry (`frame-ancestors`). Chosen: (c). (a) defeats the purpose; (b) breaks on every build.
3. **Access log:** (a) drop the access log; (b) JSON access log without `RequestPath`; (c) a log processor that strips query strings. Chosen: (b). Services already log method, route pattern, status and duration (LOG-01); Traefik keeps status, router, timing and client address. (c) adds a component.
4. **Declared type vs magic:** (a) accept any allowed kind (old behaviour); (b) require the stored `Content-Type` (bound into the presigned PUT) to be the MIME of the detected kind. Chosen: (b), in `go-kit/s3x.Confirm`, so every service gets it.
5. **Caddy findings:** (a) build Caddy with `xcaddy` and a pinned x/net; (b) replace Caddy; (c) accept with a reachability analysis and an expiring `.trivyignore`. Chosen: (c) for now. The web image only serves static files with the admin API, automatic HTTPS, ACME, templates and markdown off, so neither code path runs; (a) adds a Go build stage to the web image for no reachable risk. The entries expire on 2027-02-28 so the finding comes back if Caddy has not shipped the fix.
6. **Authorization matrix source:** (a) a role extension in the OpenAPI contract (`x-roles`); (b) a table in the test, checked against the bundled contract so an unclassified operation fails. Chosen: (b). (a) changes every contract file for test metadata the services do not read.

## Decision
1. **Default limit (NFR-210).** `go-kit/ratelimit.SpecMiddleware` applies `ratelimit.Default` (100 requests/minute, sliding window, rule name `default`) to every request with verified claims to an operation that declares no `x-rate-limit`, keyed by the user (`<service prefix>:default:u:<sub>`): one bucket per user per service. Anonymous requests to such operations pass to the gateway's per-IP limit. A rejection is the usual `429 RATE_LIMITED` with `Retry-After`.
2. **Content Security Policy (NFR-208).**
   - Pages: SvelteKit `csp` (hash mode) in `apps/web/vite.config.ts`: `default-src 'self'; script-src 'self' <hashes>; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https: <storage>; media-src 'self' blob: <storage>; connect-src 'self' <storage>; font-src 'self' data:; object-src 'none'; base-uri 'self'; form-action 'self'; worker-src 'self' blob:; manifest-src 'self'`. `<storage>` is the origin of `FINDME_S3_PUBLIC_ENDPOINT` at build time (a new web build arg; presigned uploads and downloads go there). `https:` images allow CMS covers and organization media entered as any https URL. Inline `style` attributes stay allowed (component libraries set them); scripts never.
   - The mode-watcher inline theme script is replaced by the same-origin `static/theme-init.js` loaded from `app.html` (`<ModeWatcher disableHeadScriptInjection />`), so the saved theme still applies before the first paint.
   - Zod is configured `jitless` in `src/hooks.client.ts`: it would otherwise compile parsers with `new Function`, and even its probe is reported as a violation.
   - Traefik `headers` (web router): `Content-Security-Policy: frame-ancestors 'none'; object-src 'none'; base-uri 'self'` (policies intersect, so it only narrows the page policy), `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy: camera=(self), microphone=(self), geolocation=(), payment=(), usb=()` (video CV recording, FR-211), HSTS one year with subdomains (Traefik sends it on HTTPS only).
   - Traefik `api-headers` (every API, webhook, WebSocket and SEO router): `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'`, the same `nosniff`, frame, referrer and HSTS headers, and `Permissions-Policy` denying every feature.
3. **No secrets in logs (NFR-214).** Traefik writes its access log as JSON without `RequestPath` and `ClientUsername` (headers were already dropped). Garage runs with `RUST_LOG=warn`. `scripts/security-scan.mjs logs` and the e2e test `TC-SEC-214` (canary secrets through every channel, then `docker logs` of every `findme-*` container) guard it.
4. **Uploads (NFR-211).** `s3x.Confirm` refuses (`ErrInvalidFile` → `422 INVALID_FILE`) an object whose magic bytes are not of its stored `Content-Type`, the type declared for the ticket.
5. **Toolchain.** Go 1.27.4 in every `go.mod`, `go.work` and service Dockerfile (GO-2026-6859).
6. **Scans.** `pnpm security:scan` (`scripts/security-scan.mjs`) runs `govulncheck@v1.9.0` per module, `pnpm audit --audit-level high`, Trivy (`aquasec/trivy:0.69.3` docker image, `.trivyignore`) on the local `findme-*` images, gitleaks (`zricethezav/gitleaks:v8.24.3` docker image, `.gitleaks.toml`) on the git history, and the container log search. No scanner is installed or added as a dependency. `.trivyignore` holds only reviewed findings, each with its reason and an expiry.
7. **Gate tests.** `tests/e2e/stack/security/` (Playwright `stack` project, plain API calls, unique data per run): `authz-matrix` (every contract operation × anonymous and the four roles; the table must classify every operation of `contracts/openapi/dist/findme.yaml`; a well-formed request is generated from the schema; documented non-403 refusals are listed with their API.md reference), `idor` (own vs other resource for every id-taking operation, with an unchanged-state check), `replay`, `uploads` and `hardening`; `tests/e2e/ui/security-csp.e2e.ts` checks the page policy and that the app raises no violation. Test IDs are `TC-SEC-<NFR number>`.
8. **New test dependency.** `yaml` (eemeli/yaml, `devDependencies` of `@findme/e2e` only): the matrix reads the bundled OpenAPI YAML at run time. It is a minor test helper with no runtime footprint and no transitive dependencies; the alternatives were a hand-written YAML parser or a second JSON bundle in the contracts pipeline.

## Consequences
- Positive: NFR-208, NFR-210, NFR-211 and NFR-214 are now delivered as written; every endpoint has an executable authorization expectation; a new endpoint cannot ship without a matrix row.
- Negative / costs: a user making more than 100 requests a minute to one service is refused (no real page does that; the e2e suites stay below it); the Traefik access log no longer shows paths; the web build needs the storage origin, and a policy change needs a rebuild; images from an `https:` origin are allowed.
- Follow-ups: the shared stack must be rebuilt (all services, web) and Traefik and Garage recreated before the stack e2e of this gate pass there (see the Q2 steps-done note); drop the Caddy `.trivyignore` entries when Caddy ships x/net ≥ 0.62.0 or go-jose is fixed; owner decision on a per-account login throttle next to the per-IP limit (security-review.md, residual risks).

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Shared cross-service user bucket | One page view touches several services; a global 100/min is easy to reach legitimately |
| `script-src 'unsafe-inline'` header | No protection against injected scripts |
| Per-build hashes in Traefik | Breaks on every build, couples gateway config to the web build |
| Dropping the Traefik access log | Loses status/timing/router data that carries no secret |
| Rebuilding Caddy with xcaddy | Extra build stage for code paths the static server never runs |
| `x-roles` in the contract | Touches every contract file for metadata no service reads |
