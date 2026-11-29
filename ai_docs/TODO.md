# FINDME — TODO (Work Slices)

| | |
|---|---|
| Version | 1.0 |
| Date | 2026-11-06 |
| Rule | Work happens **only** in the slices below, in dependency order. A slice is done only when its **Done when** list is fully checked. |

How to read this file:
- **F** slices build the foundation. Run them in order: F0 → F1 → F2 → F3.
- **S** slices are **vertical feature slices**. Each one delivers a set of FRs end to end: contract → tests → migration → service → UI → e2e.
- **Q** slices are quality gates over the whole system.
- **D** slices handle deployment and **always come last**.
- Every FR in the [SRS](SRS.md) belongs to exactly one slice. Coverage is listed in [TRACEABILITY.md](TRACEABILITY.md).
- Agents follow the per-slice workflow in [AGENTS.md](../AGENTS.md).

---

## 0. Dependency graph and parallel lanes

```mermaid
graph LR
    F0 --> F1 --> F2 --> F3 --> S1
    S1 --> S2 & S3 & S4 & S11
    S3 --> S5
    S5 --> S6
    S3 --> S6
    S6 --> S7 --> S9
    S2 & S6 --> S8
    S2 & S3 & S6 --> S10
    S2 --> S12
    S2 & S7 --> S13
    S2 & S8 --> S14
    S6 --> S15
    S2 & S5 & S6 --> S16
    S1 & S3 & S6 --> S17 --> S18 --> S19
    S3 & S17 --> S20
    S8 & S12 & S14 --> S14b[S14 includes FR-340]
    S20 & S19 & S16 & S15 & S14 & S13 & S10 & S9 & S11 & S4 --> Q1 --> Q2 --> Q3 --> U1 --> U2 --> U3 --> U4 --> U5 --> U6 --> U7 --> Q4 --> D1 --> D2
```

**U** slices (added 2026-11-25, owner decision) redesign the web UI, UX and layout to the *FINDME Expressive* design language (Material Design 3 Expressive). They run strictly in order, one PR each, and close every finding of the [UI/UX audit](ui-ux-audit.md). The design reference is [design/findme-expressive.md](design/findme-expressive.md); its §0 (owner decisions) and §Z (review corrections) override the rest of it.

Parallel lanes after S1. Different agents or sessions can take these at the same time:

| Lane | Slices (in order) | Main paths |
|---|---|---|
| A — Seeker & AI | S2 → S12 → S13 → S14 | `services/user`, `services/ai` |
| B — Organizations & Jobs | S3 → S5 → S6 → S7 → S8 → S9 | `services/job`, `services/payment` |
| C — Realtime | S11 | `services/chat` |
| D — Notification | S4 (then one consumer file per event, added by the producing slice) | `services/notification` |
| E — Admin & content | S17 → S18 → S19 → S20 (after S3 + S6) | `services/admin` |

### 0.1 Conflict-free rules for parallel slices

These rules let two slices work in the same service without merge conflicts:
1. **OpenAPI is split per sub-domain**, for example `contracts/openapi/job/organizations.yaml`, `jobs.yaml`, `applications.yaml`, `saved.yaml` and `talent.yaml`. Each slice edits only its own files. `<service>.yaml` is the root and only `$ref`s paths, so a slice may add **one line** there.
2. **Proto:** one file per RPC group, `contracts/proto/findme/<svc>/v1/<group>.proto`.
3. **Events:** one schema file per event, `contracts/events/<aggregate>/<action>.v1.schema.json`, matching the subject `findme.<aggregate>.<action>.v1`.
4. **Go code is split per sub-domain package** inside a service: `internal/app/<subdomain>/`, `internal/adapter/postgres/queries/<subdomain>.sql`, and `internal/transport/http/<subdomain>_handlers.go`.
5. **Migrations use goose timestamp versions** (`goose create <name> sql`, the default timestamp mode), so two slices never collide on a number.
6. **Notification consumers use one file per event**: `services/notification/internal/transport/events/<event>.go`. The slice that **produces** the event also adds its Notification consumer and template.
7. **Frontend routes are owned per slice** (listed in each slice). Shared UI components go in `apps/web/src/lib/components/ui` (shadcn) and are added only with `shadcn-svelte add`; once added, their variants (`tv()`) may be customised in place (U1). Shared non-shadcn building blocks go in `apps/web/src/lib/components/{patterns,state,shape,illustrations,shell}/`. Feature components go in `apps/web/src/lib/features/<feature>/`.
8. **i18n messages use one file per feature namespace**: `apps/web/messages/{id,en}/<feature>.json`. If the Paraglide setup requires a single file, keys are prefixed by feature.
9. **Seeds use one file per slice**: `services/<svc>/seeds/<slice>.sql`.

---

## F0 — Repository and toolchain bootstrap

**Goal:** an empty but runnable monorepo, created with the official CLIs. The full command list is in [TDD §11](TDD.md#11-project-initialization-official-clis).

- [x] `git init`, `.gitignore` (Node, Go, env, build, `.turbo`), `.editorconfig`, `.gitattributes` (LF), MIT/owner license.
- [x] Root `pnpm init`. Set `"private": true`, `"packageManager": "pnpm@<installed>"` and `"engines": { "node": ">=22.17" }`.
- [x] `pnpm add -Dw turbo`. Create `pnpm-workspace.yaml` (`apps/*`, `packages/*`, `services/*`, `contracts`, `tests/*`) and `turbo.json` ([TDD §12.2](TDD.md#122-turbojson)).
- [x] Web: `pnpm dlx sv create apps/web` with TypeScript, Tailwind, ESLint, Prettier, Vitest, Playwright and **adapter-static**. Then `sv add paraglide` and `shadcn-svelte init`. Commit the CLI output unchanged.
- [x] Go: run `go mod init` for the 8 services and for `packages/go-kit` and `packages/contracts-go`. Run `go work init` at the root with all 10 modules. Run `go get -tool` for sqlc, oapi-codegen, goose and air in each service.
- [x] Contracts: create `contracts/` and run `buf config init`, with `buf.yaml` lint `STANDARD` and breaking `FILE`. Add `buf.gen.yaml` v2 that outputs to `packages/contracts-go`. Add `contracts/package.json` with `gen`, `lint` and `breaking` scripts.
- [x] Add a wrapper `package.json` to every Go module ([TDD §9](TDD.md#9-repository-layout)).
- [x] Root scripts: `dev`, `dev:docker`, `build`, `test`, `test:e2e`, `lint`, `typecheck`, `gen`, `infra:up|down|logs|ps`, `db:migrate|seed|reset`.
- [x] `compose.yaml`, profile `infra`: postgres:18, valkey:9, nats:2.15 (JetStream, file store), garage v2 + bucket init, traefik:v3 (file provider, :8080, dashboard :8081) and mailpit. Add health checks and named volumes.
- [x] `infra/postgres/init/00-roles-schemas.sql` creates the 8 schemas and 8 roles. Each role owns only its schema, and the extensions `pg_trgm` and `unaccent` are installed.
- [x] `.env.example` lists every variable from [TDD §17](TDD.md#17-configuration).
- [x] GitHub: `ci.yml` skeleton with the jobs from [TDD §14.1](TDD.md#141-ciyml--on-pull-request-and-push-to-main), all wired even if suites are empty. Add a PR template carrying the DoD checklist. No automated dependency-update bot (owner decision): versions come from the official CLIs and are upgraded deliberately.
- [x] Root `README.md` covers quick start, prerequisites (Go, Node, pnpm, Docker), and links to `ai_docs/` and `AGENTS.md`.

**Done when**
- [x] `pnpm install && pnpm infra:up && pnpm build && pnpm test && pnpm lint` all pass on a clean clone.
- [x] `pnpm dev` starts Vite and every Go service. Each service answers `GET /healthz` (a stub is acceptable at this point).
- [x] CI is green on the first PR.

---

## F1 — Contract skeleton and codegen pipeline

**Goal:** writing a contract immediately produces compile-checked Go and TS code.

- [x] `contracts/openapi/shared/` holds the components: `ErrorEnvelope`, `ValidationError`, `SuccessEnvelope`, `PaginationMeta`/cursor meta, the `bearerAuth` security scheme, and the common parameters and headers (`Idempotency-Key`, `Retry-After`, `X-Request-Id`). Use OpenAPI **3.1**, and avoid multi-type unions ([ADR-0005](adr/0005-chi-and-openapi-first.md)).
- [x] One root spec per service (`contracts/openapi/<svc>.yaml`) containing only `info` and a health-free `paths` placeholder. Add `redocly.yaml` that bundles per service (`dist/<svc>.yaml`) and globally (`dist/findme.yaml`).
- [x] `oapi-codegen.yaml` per service generates the chi strict server and models into `internal/transport/http/gen`.
- [x] `contracts/events/_envelope/cloudevent.v1.schema.json`, plus a validator test helper (`packages/go-kit/eventschema`).
- [x] `contracts/websocket/v1/client-frame.schema.json` and `server-frame.schema.json` (`{type, request_id?, data}`), as named in [API §12](API.md#12-websocket-protocol).
- [x] `contracts/proto/findme/common/v1/context.proto`: actor context and pagination messages.
- [x] `pnpm gen` runs Redocly bundle → oapi-codegen (all services) → `openapi-typescript` (web) → `buf generate` → sqlc (all services).
- [x] The contract steps of the CI job `ci` ([TDD §14.1](TDD.md#141-ciyml--on-pull-request-and-push-to-main)) run: Redocly lint, `buf lint`, `buf breaking` (against `main`), JSON Schema meta-validation, then `pnpm gen && git diff --exit-code`.

**Done when** (verified locally; CI on the PR)
- [x] An example endpoint added to a spec breaks the Go build until it is implemented, the TS type appears in `schema.d.ts`, and CI catches contract drift.

---

## F2 — Shared Go kit, service template, infra bootstrap

**Goal:** all 8 services share the same skeleton, so S-slices write only domain code.

- [x] `packages/go-kit`. Each package below ships with unit tests:
  - `log`: slog JSON, request/trace IDs, and a redaction helper.
  - `config`: env parsing, validation and fail-fast startup.
  - `httpx`: chi base router; middleware for request ID, recover, logging, body limit and OpenAPI request validation; the error envelope writer with `400`/`422` mapping; health handlers.
  - `authjwt`: JWKS fetch and cache, RS256 verification, claims (`iss`, `aud`, `sub`, `sid`, `role`, `nbf`, `exp`), the context accessor, and a `RequireRole` helper.
  - `ratelimit`: Redis sliding window, per-user or per-IP key, `429` + `Retry-After`.
  - `grpcx`: server and client with a service-token interceptor, per-RPC allowlist, deadlines, and the status-code mapping from [TDD §4.2](TDD.md#42-grpc-synchronous).
  - `outbox`: in-transaction writer plus dispatcher, `Nats-Msg-Id`.
  - `natsx`: stream and consumer provisioning, an idempotent consumer wrapper backed by `processed_events`, and DLQ.
  - `s3x`: presign PUT/GET, HEAD confirmation, magic-byte sniffing.
  - `testkit`: testcontainers helpers for Postgres 18, NATS, Valkey and Garage (ADR-0012 amended: MinIO images are no longer pullable); an RSA test key and a JWT minting helper.
  - Also added: `pgtx` (one-transaction runner shared by outbox and consumers) and `service` (the shared `serve|migrate|seed|healthcheck` entrypoint).
- [x] Service template applied to all 8 services:
  - `cmd/<svc>` with subcommands `serve`, `migrate up|down|status`, `seed` and `healthcheck`;
  - config;
  - `/healthz` and `/readyz`;
  - goose embed;
  - the `outbox_events` and `processed_events` migrations (in every schema, per ERD §13; a service without producers or consumers keeps them empty);
  - `sqlc.yaml` (`pgx/v5`);
  - `.air.toml`;
  - a multi-stage distroless `Dockerfile` (build context = repo root).
- [x] `compose.yaml` profiles `services`, `web` and `all`, with `develop.watch`. Traefik dynamic config implements every route in [TDD §12.4](TDD.md#124-gateway-routes-dev-and-prod-identical), templated by `FINDME_UPSTREAM`. The `web` profile itself is added with the web image in F3 (it needs `apps/web/Dockerfile`); until then the Traefik web route points to Vite on the host.
- [x] NATS: stream definitions per domain created at service start (idempotent). Garage: bucket bootstrap script.
- [x] Test: each service role **cannot** read another schema (integration test in `packages/go-kit/testkit` or `tests/integration`).
- [x] `pnpm db:migrate|seed|reset` iterate over all services.

**Done when:** `pnpm dev:docker` brings the full stack up healthy, `curl :8080/api/v1/<svc>/…` reaches each service through Traefik, and the cross-schema test passes in CI.

---

## F3 — Web application shell

**Goal:** the SPA frame that every feature slice plugs into. Covers FR-1201, FR-1203 and FR-1204.

- [x] SvelteKit 3 config in `vite.config.ts`: adapter-static `{ fallback: '200.html', strict: true }`. Root `+layout.ts` sets `ssr=false, prerender=false`. The `(marketing)` group sets `ssr=true, prerender=true`.
- [x] Route groups and empty guarded areas: `(marketing)`, `(public)`, `(auth)`, `seeker`, `employer`, `campus`, `admin` ([TDD §7.2](TDD.md#72-route-groups)).
- [x] Design tokens in the Tailwind v4 CSS theme. Base shadcn-svelte components: button, input, form, card, dialog, dropdown, table, tabs, badge, skeleton, toast (sonner), pagination.
- [x] Shared state components: `<Loading>`, `<Empty>`, `<ErrorState retry>`, `<Forbidden>`, plus a form error mapping from `ValidationError[]`.
- [x] `src/lib/api/client.ts`: openapi-fetch with the auth middleware (in-memory token, single-flight refresh on `401`) and error envelope mapping. Add the TanStack Query provider.
- [x] `src/lib/session.svelte.ts`: session bootstrap through `/auth/refresh`, the current user, role, and a `logout()` function. The calls are stubbed until S1.
- [x] i18n with Paraglide, `id` (default) and `en`, plus a language switcher (FR-1201). Owner decision: locale in the URL (`id` unprefixed, `en` under `/en`), explicit choice remembered in localStorage ([TDD §7.1](TDD.md#71-rendering-model)). Theme toggle with mode-watcher, stored in localStorage (FR-1203, FR-1204).
- [x] Prerendered marketing pages: landing, about, pricing (static copy; plan data loaded client-side in S5), help/FAQ, terms and privacy. Each has meta and Open Graph tags.
- [x] Vite dev proxy ([TDD §7.4](TDD.md#74-api-client)).
- [x] Web `Dockerfile` (Node build → Caddy) and `Caddyfile` with SPA fallback and cache headers.
- [x] Tests: Vitest for the client middleware and the session store. Playwright `TC-UI-1201`, `TC-UI-1203` and `TC-UI-1204`, plus a smoke test that marketing pages are prerendered HTML (fetching the raw HTML shows the content).

**Done when** (verified locally; CI runs on `main` after the merge)
- [x] `pnpm --filter web build` outputs static files, marketing pages contain their full HTML, every guarded area redirects anonymous users to `/login`, and the language and theme toggles persist.

---

## Slice template (every S-slice follows this)

1. **Read:** the FRs listed in the SRS, the matching API and ERD sections, and the relevant ADRs.
2. **Contract:** write or extend OpenAPI, proto and event schemas for this slice only. Run `pnpm gen`.
3. **Tests first**, with names containing `TC-<DOMAIN>-<FR>`:
   - API contract tests (happy path, `400`, `422`, `401`, `403`, `404`, `409`, `429` where relevant);
   - app-layer unit tests;
   - repository integration tests;
   - gRPC and event tests;
   - Playwright journey tests.

   The new tests must **fail** (red) before implementation starts.
4. **Migrations** (goose, Up and Down sections), then sqlc queries.
5. **Backend:** domain → app → adapters → transport. Outbox for every event produced.
6. **Frontend:** routes, feature components, Zod schemas that mirror the contract, query hooks, and every mandatory UI state ([TDD §7.5](TDD.md#75-mandatory-ui-states)). Add `id` and `en` messages.
7. **Seeds** for the slice's demo data.
8. **Run** `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`, the integration tests for touched services, and `pnpm test:e2e --grep <slice tests>`. Fix the **code**, not the tests.
9. Update [TRACEABILITY.md](TRACEABILITY.md) status to ✅ for the delivered FRs. If behaviour clarified a requirement, update SRS/API/ERD in the same PR.

**Done when (every slice):** all FRs listed are implemented and their tests pass in CI; authorization is verified for every role; all UI states exist; there are no TODOs or placeholders in shipped code; docs are in sync.

---

## S1 — Authentication and sessions

- **FRs:** FR-101 → FR-121 (21)
- **Depends on:** F3
- **Owns:** `services/auth/**`, `contracts/openapi/auth/**`, `contracts/proto/findme/auth/v1/**`, `contracts/events/auth/**`, `contracts/events/user/{registered,deleted}.v1.schema.json`, `services/notification/internal/transport/grpc/**`, `apps/web/src/routes/(auth)/**`, `apps/web/src/lib/features/auth/**`, `services/notification/internal/transport/events/user_registered.go` (contact projection only)
- **Data:** `auth.users`, `auth.sessions`, `auth.oauth_accounts`, the email verification and password reset token tables (see ERD), `auth.outbox_events`
- **Events produced:** `findme.user.registered.v1`, `findme.auth.session_revoked.v1`, `findme.user.deleted.v1`

Tasks
- [x] Contract: register, login, refresh, logout, verify email, resend verification, forgot password, reset password, change password, `/auth/me`, OAuth start and callback (Google, LinkedIn), JWKS, and revoke-all sessions.
- [x] Contract: proto `AdminUserService` (for S17: `GetAllUsers`, `GetUser`, `SuspendUser`, `BanUser`, `RestoreUser`, `DeleteUser`, plus `GetDailyStats` for S18 as listed in API §13.2). Define it now, implement it in S17/S18.
- [x] Tests. These must include:
  - refresh rotation and reuse revokes the token family;
  - concurrent refreshes, where only one succeeds;
  - cookie flags;
  - `iss`/`aud`/`nbf` rejection;
  - the login rate limit (10/min);
  - registering as `admin` is rejected;
  - OAuth `state` replay, expiry and mismatch.
- [x] RSA key loading, a JWKS endpoint with `kid`, and a documented key rotation procedure.
- [x] Email verification and password reset tokens (`auth.email_verification_tokens`, `auth.password_reset_tokens`): hashed, single use and with a TTL. Mail is sent through the Notification `SendTransactionalEmail` gRPC call. Implement the RPC in `services/notification/internal/transport/grpc/` in this slice; tokens never go through NATS.
- [x] Age confirmation at registration (`age_confirmed_at`, users must be 17 or older). Registration via email or first OAuth sign-up without the confirmation is rejected with `422` (test under `TC-AUTH-101`).
- [x] OAuth redirect flow exactly as in [TDD §5.1](TDD.md#51-authentication-adr-0009): `role` and `next` parameters, the Lax binding cookie, a 302 to `/oauth/callback`, and a 302 to `/login?error=` on failure.
- [x] Emit `findme.auth.session_revoked.v1` on logout, revoke-all, ban and suspend. Also emit `findme.user.deleted.v1` on deletion (consumers are added by the owning slices, or in Q1 for erasure).
- [x] `auth admin create` bootstrap command (FR-101 admin provisioning).
- [x] Multi-device sessions (FR-119) and revoke-all (FR-120), which sets the `auth:revoked_sid:*` markers.
- [x] Web: login, register (role choice seeker/employer/campus), forgot/reset password, verify email, the OAuth callback page, change password (in the account settings shell) and a session list with revoke-all. Real session bootstrap and guards.
- [x] Playwright: register → verify (via Mailpit API) → login → refresh after reload → logout.

**Done when:** template DoD, plus every protected endpoint of every later service can rely on `go-kit/authjwt` with zero calls to Auth.

Delivered note (2026-11-09): the Notification `user_registered.go` contact projection listed in *Owns* moves to S4, because `notification.recipient_contacts` is an S4 table; token emails carry the address in the RPC and do not need it (ERD §11.2).

---

## S2 — Seeker profile

- **FRs:** FR-201 → FR-214, FR-1202 (15)
- **Depends on:** S1
- **Owns:** `services/user/**` (except the `affiliation` sub-domain), `contracts/openapi/user/profile*.yaml`, `contracts/proto/findme/user/v1/profile.proto`, `contracts/events/user/skill_profile_updated.v1.schema.json`, `apps/web/src/routes/seeker/profile/**`, `apps/web/src/routes/seeker/settings/**`, `apps/web/src/lib/features/profile/**`
- **Data:**
  - `user_profile.profiles`, `educations`, `experiences`, `skills`, `user_skills`, `resumes`, `portfolios`, `video_cvs`
  - `user_profile.processed_events` and `outbox_events`
- **Events:** consumes `findme.user.registered.v1` (create the empty profile). Produces `findme.user.skill_profile_updated.v1`.

Tasks
- [x] Contract:
  - profile `GET`/`PATCH`;
  - avatar presign + confirm;
  - CRUD for educations, experiences, portfolios and user skills;
  - skills master search;
  - resumes: presign/confirm, list, delete, set primary, retry parse;
  - video CV: presign/confirm, list, delete;
  - the authorized seeker profile read `GET /users/{id}`;
  - preferences, including the language preference.
- [x] Contract: proto `GetUserProfile`, `GetApplicationResume`, `GetResumeForAnalysis`, `MarkUserSkillVerified`, `CheckCampusAudienceAccess` (the last one is implemented in S10). Implement the first three here; `MarkUserSkillVerified` is implemented in S14.
- [x] Tests:
  - profile completeness calculation;
  - upload type, size and magic-byte rejection;
  - an atomic resume parse, where a failure writes **nothing** to the profile;
  - the primary resume is unique;
  - an anonymous `GET /users/{id}` returns `401` (no token; `bearerAuth`), and a reader without `seeker_profile:read` (a seeker) returns `403`;
  - a seeker can only access their own records (IDOR).
- [x] Resume parser (PDF/DOCX text extraction + heuristics; LLM-assisted parsing is optional behind an interface).
- [x] Skills master seed (IT, design, business, etc.).
- [x] Web: the profile editor (sections, completeness meter), the skills picker, the resume manager (parse status, retry), portfolio, video CV recorder/upload, the public profile preview, and the preferences and language preference (FR-1202 syncs to the profile when logged in).

Delivered note (2026-11-09): owner decisions — `seeker_profile:read` is the employer/campus/admin role (TDD §5.2); uploads are presign + confirm (ADR-0012, API §1.8 corrected); resume parsing is asynchronous in-process (TDD §6.4); completeness weights are in SRS FR-203. ERD §5 gained `profiles.role`, `profiles.profile_version`, `resumes.checksum_sha256` and `resumes.updated_at`, and `experiences.organization_name` became `company_name`. The employer/campus routes that render another seeker's profile (`PublicProfileView`) come with S8/S16.

---

## S3 — Organizations (company and campus)

- **FRs:** FR-221 → FR-228 (8)
- **Depends on:** S1
- **Owns:** `services/job/internal/**/organization*`, `contracts/openapi/job/organizations.yaml`, `contracts/proto/findme/job/v1/organization.proto`, `contracts/events/organization/**`, `apps/web/src/routes/employer/organization/**`, `apps/web/src/routes/campus/organization/**`, `apps/web/src/routes/(public)/organizations/**`, `services/notification/internal/transport/events/organization_verification_updated.go`
- **Data:** `job.organizations`, `job.organization_members` (plus photo and culture extension tables per the ERD)
- **Events:** `findme.organization.verification_updated.v1` (emitted when an admin verifies or rejects, in S17; the schema and consumer are defined here)

Tasks
- [x] Contract:
  - create organization (`company` | `campus`);
  - get my organization and update;
  - logo and photos presign/confirm;
  - culture and benefits;
  - public profile by slug;
  - members: list, invite by email (with Notification email), accept invite, remove.
- [x] Proto (implemented in S17): `ListOrganizationsForAdmin` and `ReviewOrganization`. Proto implemented here: `GetOrganizationBillingInfo`, `GetOrganizationSummaries` (for Chat), and `SendTransactionalEmail` usage for member invites.
- [x] Tests:
  - slug uniqueness;
  - a member's role limits (only owner/admin can manage members);
  - the verification badge appears only when `verification_status = verified`;
  - the campus type rejects company-only fields.
- [x] Web: onboarding wizard after register (employer → company, campus → campus), the organization profile editor, the photo gallery, member management and the public organization page (SPA + JSON-LD `Organization`).

Delivered note (2026-11-09): owner decisions — invitations are stored in `job.organization_invitations` (ERD §6.2.1) with a hashed single-use token valid 7 days; holding the token proves the address (the access token carries no email), and the accepting account must match the type and belong to no organization; member roles follow SRS FR-226 (managers: owner + hr / owner + campus_admin); the owner requests verification (`unverified`/`rejected` → `pending`); campus academic metadata is `academic_metadata` JSONB. Uploads are presign + confirm (logo 2 MB, photos 5 MB, `job/upload/` staging). The public profile is `GET /organizations/by-slug/{slug}`; the invitation link is `/invitations/accept` (a public route outside *Owns*). New error codes: `ORGANIZATION_NOT_FOUND`, `INVALID_STATE`, `INVITE_INVALID`. Deferred: the Notification `organization_verification_updated.go` consumer moves to S4 (it needs `notification.notifications`; the event is produced only from S17), FR-517 campus plan provisioning to S5, verification documents to S17.

---

## S4 — Notification core

- **FRs:** FR-901 → FR-909 (9)
- **Depends on:** S1
- **Owns:** `services/notification/**` (core; event consumer files are added by producing slices), `contracts/openapi/notification/**`, `apps/web/src/routes/*/notifications/**`, `apps/web/src/lib/features/notifications/**`
- **Data:** `notification.notifications`, `recipient_contacts`, `notification_preferences`, `email_logs`, `processed_events`

Tasks
- [x] Contract: list (filter `is_read`, type), mark read, mark all read, delete, and get/update preferences.
- [x] Email adapter interface with Brevo (`POST /v3/smtp/email`) and Mailpit/SMTP (dev) implementations. Templates are localized `id`/`en`.
- [x] Event dispatch framework: consumer → preference check → in-app row and/or email → `email_logs`. Delivery is idempotent on the event ID.
- [x] The `findme.user.registered.v1` consumer builds the contact projection (with S1). Add `GET` and `PATCH` for preferences; the bell polls every 30 s (no WebSocket push).
- [x] Tests: preference opt-out is respected; a duplicate event is delivered only once; a Brevo failure is logged and retried with backoff; a user cannot read another user's notifications.
- [x] Web: the notification bell with an unread count (poll or query refetch), the notification center page and the preferences page.

Delivered note (2026-11-10): owner delegated the open decisions to the agent ("decide with your best recommendation"); recorded here and in API §11, ERD §11 and TDD §4.3.
- **Preferences:** `email_notifications` is the master switch of event emails; a type toggle that is off drops both the in-app notification and the email of that type; `payment` and `organization_verified` have no toggle (always in-app; email still follows the master switch). A missing row means all `true`.
- **List:** page-based (`page`, `per_page` ≤ 100, API §1.6); `meta` is `PageMeta` plus `unread_count` (all unread of the caller, independent of filters). `POST …/read` returns the notification; `read-all` returns `{updated}`; `DELETE` is a hard delete (`MessageEnvelope`). Another user's notification is `404 NOT_FOUND`.
- **Dispatch:** consumer → preferences → in-app row + `email_logs` row `queued` in the consumer transaction (idempotent through `processed_events`). An email worker (5 s poll) claims due rows with a 2-min lease (`FOR UPDATE SKIP LOCKED`), retries a transient failure after 30 s / 2 min / 10 min and marks `failed` after 4 attempts or a permanent (4xx) error (NFR-403). ERD additions: `email_logs.attempt_count`, `email_logs.next_attempt_at`.
- **Email adapter:** Brevo (`POST /v3/smtp/email`, `api-key`) when `FINDME_NOTIFICATION_BREVO_API_KEY` is set, SMTP/Mailpit otherwise; the same adapter sends `SendTransactionalEmail`, which now also writes `email_logs` (template variables without the link). Event emails are bilingual (id, then en) because events carry no language; in-app rows store Indonesian text plus `data.kind`, which the web renders in the UI language.
- **Consumers:** `notification-contacts` on `FINDME_AUTH` (`user.registered` → contact + welcome, `user.deleted` → erase notifications, contact and preferences, ERD §15.4; one durable keeps their order) and `notification-organization-verification` on `FINDME_JOB` (moved from S3). Retention purge hourly (notifications 180 d, email logs 90 d).
- **Web:** one route for every role, `/notifications` and `/notifications/preferences` (like `/account`); the bell sits in the site header. `#lib/nav.ts` `localized()` now returns `LocalizedPath` (one route ID): `$app/types` `Path` grew past ~24 routes and TypeScript could no longer match `resolve()` against the union.

---

## S5 — Plans, subscriptions, payments, entitlements

- **FRs:** FR-501 → FR-522 (22)
- **Depends on:** S3
- **Owns:** `services/payment/**`, `contracts/openapi/payment/**`, `contracts/proto/findme/payment/v1/**`, `contracts/events/{payment,subscription}/**`, `apps/web/src/routes/employer/billing/**`, `apps/web/src/lib/features/billing/**`, the pricing data in `apps/web/src/routes/(marketing)/pricing/**`, `services/notification/internal/transport/events/{payment_completed,subscription_expiring,subscription_expired}.go`
- **Data:** `payment.plans`, `subscriptions`, `post_purchases`, `invoices`, `transactions`, `free_trials`, `idempotency_records`, `entitlement_reservations`, `entitlement_reservation_requests`, `webhook_receipts`, `outbox_events`

Tasks
- [x] Contract:
  - list plans (public), current subscription, subscribe and start free trial;
  - list invoices and invoice detail, cancel subscription;
  - pay-per-post pricing, purchase credits, list purchases;
  - the Xendit webhook `POST /webhooks/xendit`.
- [x] Proto: `ReserveJobPublishEntitlement`, `CommitJobPublishEntitlement`, `ReleaseJobPublishEntitlement` and `GetOrganizationEntitlements` (Job → Payment). Campus organizations get the campus partnership plan automatically (FR-517). Admin RPCs are implemented in S18.
- [x] Xendit adapter (Payments API v3, `api-version: 2024-11-11`) and a stub adapter.
- [x] Tests, required:
  - idempotent subscribe with the same key returns the same result;
  - an ambiguous timeout leads to `reconciling` with no retry;
  - webhook token mismatch returns `401`;
  - the same `webhook-id` with the same hash is a no-op;
  - the same `webhook-id` with a different hash returns `409`;
  - an amount or currency mismatch is rejected;
  - `paid` is terminal against a later failure;
  - capture after expiry promotes the invoice;
  - the free trial is allowed once per organization;
  - entitlement: subscription quota is consumed before credits, generation-checked commit/release, a stale generation is rejected, an orphaned reservation expires;
  - premium features are disabled after expiry (FR-514);
  - the campus plan (FR-517).
- [x] Schedulers: reservation expiry; the daily `findme.subscription.expiring.v1` (7 days before) and `findme.subscription.expired.v1` (Job consumes it to unfeature listings).
- [x] Web: the pricing page plan cards (client-loaded), the checkout redirect, the payment result page (polls the invoice status), the billing dashboard (plan, usage `posts_used/posts_limit`, invoices, credits) and cancellation.
- [x] Playwright with the stub provider: subscribe → webhook simulated → active subscription shown.

---

## S6 — Job posting and management

- **FRs:** FR-301 → FR-310 (10)
- **Depends on:** S3, S5 (entitlement RPCs)
- **Owns:** `services/job/internal/**/jobs*`, `contracts/openapi/job/jobs.yaml`, `contracts/proto/findme/job/v1/jobs.proto`, `contracts/events/job/posted.v1.schema.json`, `apps/web/src/routes/employer/jobs/**`, `apps/web/src/lib/features/jobs-manage/**`
- **Data:** `job.jobs`, `job.job_categories`, `outbox_events`
- **Events:** `findme.job.posted.v1`

Tasks
- [x] Contract: create (draft), update (PATCH), soft delete, publish, close, duplicate, list my jobs (status filter and sort), and categories.
- [x] Proto (implemented here): `ListActiveJobs` (for S13) and `GetApplications` (for S13/S12; may return empty until S8). Proto for admin moderation is implemented in S17.
- [x] Publish flow: Reserve → persist active + `posted_at` + outbox → Commit, with Release on failure ([TDD §6.2](TDD.md#62-publish-a-job-entitlement)). Featured and sponsored flags only with an entitled plan (FR-307, FR-308).
- [x] Validation rules (FR-310) in both the contract and the domain.
- [x] Tests: the state machine (`draft→active→closed`, invalid transitions return `409`); entitlement failure leaves the job as a draft; a duplicate is created as a draft without counts; only organization members can manage the organization's jobs.
- [x] Web: the job editor (rich text description, skills, salary range, location/remote, type/level, deadline, visibility), the my-jobs table (filters, actions) and the publish confirmation showing remaining quota.

Delivered note (2026-11-10): owner delegated the open decisions to the agent; recorded in API §6.8.1, §13.2, §14, §15, TDD §4.2 and ERD §6.4. Additions outside *Owns*, kept minimal: User `GetSkills` RPC (proto, query, gRPC handler; skills are user_profile data), `GET /jobs/entitlements` (publish confirmation), the Job consumer of `findme.subscription.expired.v1` (FR-514, announced in S5), `active_jobs` on the public organization profile (S3 left it for S6), the category tree shipped in the migration (master data), the hourly expiry of jobs past their deadline, nav links (account menu, employer dashboard) and the `jobs`/`posted` adapters (`adapter/payment`, `adapter/user`, `transport/events`). The description is plain text with paragraphs and `- ` bullets instead of a rich-text editor (no new dependency); the employer editor posts public jobs, campus targeting UI comes with S10. The demo seed has no skills (skill ids differ per environment). The decisions were checked against ADR-0006/0007/0008/0011/0014/0015 (API §6.8.1); ERD §14.3 had the job search weights B=description, against ADR-0014, and was corrected (A title, B requirements as skills/keywords, C description).

---

## S7 — Job search, detail and SEO

- **FRs:** FR-311 → FR-320 (10)
- **Depends on:** S6
- **Owns:** `services/job/internal/**/search*`, `services/job/internal/**/seo*`, `contracts/openapi/job/search.yaml`, `apps/web/src/routes/(public)/jobs/**`, `apps/web/src/lib/features/job-search/**`
- **Data:** the `job.jobs` tsvector column + GIN, `pg_trgm` indexes, view counter

Tasks
- [x] Contract: list/search jobs (keyword, filters, sort, cursor/page pagination, audience-aware), job detail by slug (increments `view_count`, dedup per viewer/IP per day), `GET /sitemap.xml`, `GET /sitemaps/jobs.xml`, `GET /sitemaps/organizations.xml` and `GET /robots.txt`.
- [x] Migration: generated weighted `tsvector`, GIN index, and trigram indexes on title and organization name.
- [x] Tests: relevance order; typo tolerance ("enginer" finds "engineer"); every filter and combination; the page size cap of 100; closed or expired jobs are excluded from search and from the sitemap; the sitemap XML validates against the schema; p95 < NFR target on the seeded 10k jobs (perf test).
- [x] Web: the search page (filters in the URL query, infinite or paged results, empty state), the job detail (organization card, apply CTA placeholder until S8, share), JSON-LD `JobPosting` with `validThrough`, a canonical URL and Open Graph tags through `<svelte:head>`.

Delivered note (2026-11-10): owner delegated the open decisions to the agent; recorded in API §6.3, §6.4, §6.4.1, §6.14 and TDD §6.5. No new migration was needed: the weighted `search_vector`, its GIN index and the trigram indexes on `jobs.title` and `organizations.name` shipped with S3/S6; view dedup markers live in Redis and the counter in `jobs.view_count`. Pagination is page-based (FR-314; ADR-0014 keyset is for feeds). `campus_only` jobs are omitted until S10 implements `CheckCampusAudienceAccess`. Additions outside *Owns*, kept minimal: optional bearer auth in `go-kit/authjwt` (`security: [{}, bearerAuth]`), the search operation on the shared `/jobs` path item in `jobs.yaml`, the `Deps.Search/Views/Logos` and `Options.WebOrigin` wiring (`service.go`, `server.go`, `main.go`, `config.go` comment), `adapter/valkey` and `adapter/s3/search_logos.go`, `jobstest/search.go`, the header "Jobs" nav link and seed `S7.sql`. The apply button is a placeholder until S8. Query parameters outside the schema are `422 VALIDATION_FAILED` (API §1).

---

## S8 — Applications and applicant tracking

- **FRs:** FR-331 → FR-339, FR-341 (10). FR-340 is delivered in S14.
- **Depends on:** S2, S6
- **Owns:** `services/job/internal/**/application*`, `contracts/openapi/job/applications.yaml`, `contracts/openapi/job/analytics.yaml`, `contracts/events/application/**`, `apps/web/src/routes/seeker/applications/**`, `apps/web/src/routes/employer/applicants/**`, `apps/web/src/routes/employer/analytics/**`, `services/notification/internal/transport/events/application_{submitted,status_changed}.go`
- **Data:** `job.applications`, `job.applicant_search_projection` (skills portion, fed by `user.skill_profile_updated`)
- **Events:** produces `findme.application.submitted.v1` and `findme.application.status_changed.v1`; consumes `findme.user.skill_profile_updated.v1`

Tasks
- [x] Contract: apply (cover letter + resume choice, `Idempotency-Key`), quick apply, seeker list/detail, employer list applicants (filters, skills, sort), update status, bulk update, and the employer analytics (listing performance, hiring funnel, profile analytics) behind the premium gate.
- [x] Apply calls User `GetApplicationResume` and stores an immutable snapshot (FR-341).
- [x] Tests: a duplicate apply returns `409` (unique constraint, and also under concurrency); the apply rate limit is 10/min; an invalid status transition returns `409`; a seeker cannot read another seeker's application; an employer cannot read another organization's applicants; status changes produce an email (FR-338) via a Notification consumer test; a resume change after apply does not alter the snapshot.
- [x] Web: the apply dialog and quick apply on the job detail, the seeker application tracker (timeline), the employer applicant pipeline (kanban or table, bulk actions, filters) and the analytics dashboard (LayerChart).

Delivered note (2026-11-10): owner delegated the open decisions to the agent; recorded in ADR-0020 and API §6.9–6.13, §14, ERD §6.5. The resume snapshot is a Job-owned copy in `findme-resumes` (`job/applications/<id>`), downloaded through `GET /applications/{id}/resume` (JSON presigned URL). `Idempotency-Key` is optional and replays through two new `applications` columns. Transitions move forward (skips allowed), `rejected` from any open status, `offered`/`rejected` final; the `note` field was dropped. Bulk is all or nothing. Applicant display data comes from `GetUserProfile` per row. Analytics are employer-only behind the `analytics` plan feature (granted answers cached 60 s); clicks, sources, profile views and followers are `null` ("not tracked yet"). `GET /applications?job_id=` lets the job page show "already applied". Additions outside *Owns*, kept minimal: `go-kit/ratelimit` `x-rate-limit.code` (429 `APPLICATION_LIMIT_REACHED`), `go-kit/s3x.Put`, `jobs.Entitlements.Analytics` + Payment adapter mapping, `jobs.Service.Applications` (GetApplications for AI now reads real data), wiring in `cmd/job` and `cmd/notification`, the notification email template, `notifications/text.ts` kinds, the apply panel in `JobDetailView`, "Applicants (n)" links in the S6 job pages, role menu/dashboard links, seed `S8.sql`, and LayerChart (TDD §10). Campus members are allowed by the API but have no pipeline page yet (campus routes, S10).

---

## S9 — Saved jobs, saved searches, job alerts

- **FRs:** FR-351 → FR-356 (6)
- **Depends on:** S7
- **Owns:** `services/job/internal/**/saved*`, `services/job/internal/**/alert*`, `contracts/openapi/job/saved.yaml`, `contracts/events/job/alert_triggered.v1.schema.json`, `apps/web/src/routes/seeker/saved/**`, `services/notification/internal/transport/events/job_alert_triggered.go`
- **Data:** `job.saved_jobs`, `job.saved_searches`, `job.job_alerts`
- **Events:** `findme.job.alert_triggered.v1`

Tasks
- [x] Contract: save, unsave, list saved jobs; saved search CRUD with `filter_params` and `alert_frequency` (`instant` | `daily` | `weekly` | `off`, SRS FR-354).
- [x] Alert matcher: on `findme.job.posted.v1` (instant) and on a scheduled digest (daily/weekly). Job evaluates the criteria; Notification only delivers.
- [x] Tests: idempotent save; frequency windows; the same job is never alerted twice to the same search.
- [x] Web: the bookmark toggle on cards and detail, the saved jobs page, "save this search" from the search page, and saved-search management.

---

## S10 — Campus integration

- **FRs:** FR-801 → FR-805 (5)
- **Depends on:** S2, S3, S6
- **Owns:** `services/user/internal/**/affiliation*`, `services/job/internal/**/campus*`, `contracts/openapi/user/affiliations.yaml`, `contracts/openapi/job/campus.yaml`, `apps/web/src/routes/campus/**` (except organization), `apps/web/src/routes/seeker/campus/**`
- **Data:** `user_profile.student_affiliations`; `job.jobs.visibility` / `audience_organization_id`

Tasks
- [x] Contract: the seeker requests affiliation (student ID, campus organization, evidence upload); campus staff list, approve and reject affiliation; the campus dashboard; campus internship statistics; creating campus-only jobs.
- [x] Implement User `CheckCampusAudienceAccess` and `ListCampusStudentIDs`. Job search and detail enforce `campus_only` visibility, and campus statistics in Job use `ListCampusStudentIDs`.
- [x] Tests: anonymous users and non-affiliated seekers never see campus-only jobs in list, detail or sitemap; only staff of that campus can verify; the verified badge shows on the profile (FR-804).
- [x] Web: the seeker affiliation request page, the campus dashboard (students, verification queue, internship stats) and the campus job creation flow (reuses the S6 editor with visibility fixed).

Delivered note (2026-11-11): owner delegated the open decisions to the agent; recorded in ADR-0022 and API §5.11, §6.1, §6.3, §6.8.1, §13.2, TDD §4.2 and ERD §5.10. User checks campuses through the existing Job RPCs `GetOrganizationSummaries` and `GetMemberOrganization` (User added to their allowlists); `CheckCampusAudienceAccess` also returns `verified_organization_ids`; the second RPC is spelled `ListCampusStudentIDs`. Added endpoints: `GET /users/student-affiliations`, the evidence presign and download, and the public `GET /organizations/campuses`. Badges carry `campus_verified` (a campus no admin verified shows a muted badge). A job's audience is fixed once published. Internship `completed`/`dropped_out` are `null` (not tracked). Additions outside *Owns*, kept minimal: `profile-schemas.yaml` (`verified_campuses`), user `ports.go`/`service.go`/`uploads.go`/`profile.go` wiring, job search/apply/save queries and use cases (audience), job `Update` audience lock, `go-kit/service` seed files run in slice order (S10 sorts after S2/S3), the `area` prop of the S6/S8 job and applicant pages, the job editor audience section, profile badge display, account menu links, `PublishDialog` text for unlimited plans, `OrganizationPrompt` touch target, compose/.env wiring of User→Job gRPC, seeds `S10.sql` and the S3 seed test count.

---

## S11 — Chat (realtime)

- **FRs:** FR-401 → FR-415 (15)
- **Depends on:** S1 (S6 is optional, for job context)
- **Owns:** `services/chat/**`, `contracts/openapi/chat/**`, `contracts/websocket/v1/**`, `contracts/events/message/**`, `apps/web/src/routes/*/messages/**`, `apps/web/src/lib/features/chat/**`, `services/notification/internal/transport/events/message_unread.go`
- **Data:** `chat.conversations`, `chat.messages`, `chat.presence` (+ Redis presence keys)
- **Events:** `findme.message.unread.v1`; consumes `findme.auth.session_revoked.v1`

Delivered note (2026-11-11): owner delegated the open decisions to the agent; recorded in ADR-0023 and API §7, §12, §13.2, §14, TDD §4.2, §5.4 and ERD §7. A conversation is one seeker and one employer (roles from the new User RPC `GetUserSummaries`); the employer's company comes from Job `GetMemberOrganization` (Chat added to its allowlist) and is stored in `chat.conversations.organization_id`; the job context is checked with the new Job RPC `GetJobSummaries`. The conversation list is cursor-based with a `status` filter; added `GET /chat/conversations/{id}` and `POST /chat/conversations/{id}/attachments` (findme-chat, ≤5 MB). Fan-out uses per-user Valkey channels `chat:user:<id>`; sockets live 15 minutes and close with 4001 on session revocation. FR-413 emails once per unread burst (`messages.unread_notified_at`). The web uses one shared route set `/messages`. Additions outside *Owns*, kept minimal: User `GetUserSummaries` (query, use case, gRPC handler, test), Job `GetJobSummaries` and allowlist (query, use case, handler, test; the S5 test now expects Chat to be allowed `GetMemberOrganization`), Notification template `message_unread` + consumer wiring, web notification text for `message_unread`, the "Kirim pesan" button on the employer applicant page, the header "Pesan" link, garage-init CORS/lifecycle for `findme-chat`, compose/.env wiring, and the Redocly ignore for the 101 response.

Tasks
- [x] Contract: WS ticket, list conversations (`last_message`, `unread_count`, presence), create conversation (optional `job_id`), messages (cursor), REST send fallback, mark read, archive, block, presence. WebSocket frame schemas: `message`, `read`, `typing`, `ping`/`pong`, `presence`, `read_receipt`, `error`.
- [x] Participant display via User `GetUserSummaries` and Job `GetOrganizationSummaries` (cached). coder/websocket server, ticket consume + origin check, per-frame authorization, Redis Pub/Sub fan-out, presence TTL of 30 s, attachments via presigned upload.
- [x] Unread policy: `findme.message.unread.v1` after N minutes unread (FR-413).
- [x] Tests: ticket reuse, expiry and wrong origin are rejected; a non-member cannot send or read; a blocked conversation rejects sends; the connection closes on logout/session revoke; messages are ordered; the REST fallback is equivalent to the WS path.
- [x] Web: the inbox with presence dots, the conversation view (infinite history, read receipts, typing indicator, attachment upload), auto-reconnect with a fresh ticket, and the REST fallback when WS fails.

---

## S12 — AI resume analyzer and career guide

- **FRs:** FR-611 → FR-617, FR-621 → FR-625 (12)
- **Depends on:** S2
- **Owns:** `services/ai/internal/**/{resume,career,llm}*`, `contracts/openapi/ai/{resume,career}.yaml`, `contracts/events/resume/analysis_completed.v1.schema.json`, `apps/web/src/routes/seeker/ai/{resume,career}/**`
- **Data:** `ai.resume_analyses`, `ai.career_paths`
- **Events:** `findme.resume.analysis_completed.v1` (consumed by Job for the applicant projection, wired in S14)

Delivered note (2026-11-12): owner delegated the open decisions to the agent; recorded in ADR-0024 and API §9, §15, ERD §9.1–9.2, TDD §6.4. LLM client on `net/http` (OpenAI-compatible, JSON-schema output validated with one retry, Valkey input-hash cache 24 h, `AI_PROVIDER` required: `stub` or `openai`); timeout/overload `503` + `Retry-After: 30`, provider rejection or invalid JSON twice `502 AI_SERVICE_ERROR`. Deterministic ATS score (keywords 40 from LLM keywords + profile skills checked in the text, sections 25, format 20, length 15). History page-based with detail endpoints added. `ai.resume_analyses` stores file name + checksum instead of an object key. `POST /ai/skill-gap` takes only `target_role` (`target_job_id` deferred). AI erases its data on `findme.user.deleted.v1`. Additions outside *Owns*, kept minimal: AI service wiring (`cmd`, `config`, `domain`, `adapter/{user,postgres}`, `transport/{http,events}`), `contracts/openapi/ai/schemas.yaml`, `apps/web/src/lib/features/ai/**`, the two dashboard links, compose/.env.

Tasks
- [x] LLM client (OpenAI-compatible, configurable base URL and model, JSON-schema structured output, timeout, retry, cost/size limits) and a deterministic stub provider for tests.
- [x] Contract: analyze resume, analysis history, career guide (target role), career path history, skill gap analysis.
- [x] ATS scoring: deterministic sub-scores (keywords, format, length, sections) combined with LLM suggestions. The algorithm is documented in code docs.
- [x] Tests: ownership is enforced through `GetResumeForAnalysis`; an LLM timeout returns a graceful `503` with a retry hint; the output is schema-validated (an invalid LLM JSON is retried once, then fails cleanly); history is scoped to its owner.
- [x] Web: the ATS analyzer (pick a resume → score gauge, suggestions by severity, found/missing keywords, format issues, history) and the career guide (target role → gap skills with priority/time, step path, resources, history).

---

## S13 — AI job recommendations

- **FRs:** FR-601 → FR-607 (7)
- **Depends on:** S2, S7
- **Owns:** `services/ai/internal/**/recommend*`, `contracts/openapi/ai/recommendations.yaml`, `apps/web/src/routes/seeker/recommendations/**`, the dashboard widget in `apps/web/src/lib/features/recommendations/**`
- **Data:** `ai.job_recommendations`

Delivered note (2026-11-12): owner delegated the open decisions to the agent; recorded in ADR-0025 and API §9.1, §13.2, ERD §9.5–9.6, §15, TDD §4.2. Rule score (skills 45, experience 20, location 15, type 10, salary 5, education 5) blended 80/20 with an LLM relevance for the 20 best (own 10 s deadline, rule score on failure). The 50 best are cached; a new table `ai.recommendation_runs` holds a profile hash and is invalidated by `findme.job.posted.v1` (consumer `ai-job-posted`); the list regenerates lazily on the first page read after 24 h, a profile change or an invalidation, and continuation pages (cursor) are served from the stored list. Each read checks liveness with Job `GetJobSummaries` and `GetApplications`. `job_snapshot` JSONB holds display data; logos are presigned by AI from `findme-media`; the organization has `verified` (boolean) and no slug. Row ids are stable across regenerations. Additions outside *Owns*, kept minimal: AI wiring (`cmd`, `config`, `domain/recommend.go`, `adapter/{job,logo,user,postgres}`, `transport/{http,events}`), the Job allowlist (`GetOrganizationSummaries`, `GetJobSummaries` for AI) and User allowlist (`GetSkills` for AI) with their tests, the shadcn `popover` component, the seeker dashboard widget and button, compose env, messages. Follow-ups delivered in the same PR (ADR-0025 §5, §10, §12, §13): stale lists are served at once and regenerated in the background (on the service lifecycle, panic-safe); old dismissals of gone jobs are purged daily; campus-only jobs are recommended to students their campus verified (`ListActiveJobs` takes `campus_organization_ids`, AI may call User `CheckCampusAudienceAccess`, runs keep `campus_org_ids`); `POST /ai/skill-gap` accepts `target_job_id` (Job `JobSummary` gains skills, visibility and `listed`) with a "Skill gap" dialog on recommendation cards; `industries` reach the semantic prompt; `FINDME_AI_RECOMMEND_MAX_JOBS`; the web no longer retries errors that carry `Retry-After`. Seeds: the User S2 seed gives the demo jobs' skills stable ids and the Job S13 seed lists them on the demo jobs.

Tasks
- [x] Contract: get recommendations (paginated, with match score, reasons, matched and gap skills) and dismiss.
- [x] Matching: rule/feature score (skills overlap, level, location/remote, type, preferences), with optional LLM/embedding assistance behind an interface. Recommendations are cached and regenerated every 24 h, on `findme.job.posted.v1`, or on a profile change. Already-applied jobs are excluded through Job `GetApplications`.
- [x] Tests: a deterministic score for fixture profiles and jobs; dismissed jobs never reappear; closed jobs are excluded.
- [x] Web: the recommendations page and the seeker dashboard widget, with an explanation popover.

---

## S14 — Skill assessments, badges, and the applicant AI signals

- **FRs:** FR-631 → FR-638, FR-340 (9)
- **Depends on:** S2, S8, S12
- **Owns:** `services/ai/internal/**/assessment*`, `contracts/openapi/ai/assessments.yaml`, `contracts/events/skill/badge_issued.v1.schema.json`, `services/user/internal/**/verification*`, `services/job/internal/**/projection*`, `apps/web/src/routes/seeker/assessments/**`, the applicant list badge/ATS columns in `apps/web/src/lib/features/applicants/**`
- **Data:** `ai.skill_assessments`, `ai.skill_badges`, `user_profile.skill_verification_requests`, `job.applicant_search_projection` (ATS + badges)
- **Events:** `findme.skill.badge_issued.v1`. Job consumes `findme.resume.analysis_completed.v1` and `findme.skill.badge_issued.v1`.

Tasks
- [x] Contract: list assessments, start (generated questions, time limit), submit, list badges.
- [x] Implement User `MarkUserSkillVerified` (idempotent).
- [x] Tests: `max_attempts` (3) is enforced; a submission after the time limit is rejected; a pass issues the badge exactly once; the badge appears on the public profile and in the applicant list; the projection updates from events (FR-340).
- [x] Web: the assessment catalog, the timed test runner, the result page and the badges on the profile. Employer applicant list columns: ATS score and badges with sort and filter.

Delivered note (2026-11-12): owner delegated the open decisions to the agent; recorded in ADR-0026 and API §5.4, §6 (applicants), §9.5, ERD §6.6, §9.3–9.4, TDD §10. One assessment per profile skill, created lazily; 10 multiple-choice questions per attempt generated through the S12 Generator (cache per assessment and attempt, semantic check before caching), 15 min limit with 30 s grace, pass at 70, 3 attempts; an open session is resumed without using an attempt and the session/list carry server-measured remaining seconds. A pass stores the badge and `findme.skill.badge_issued.v1` in one transaction, then calls User `MarkUserSkillVerified` (ledger `user_profile.skill_verification_requests`); statuses pending/verified/skill_missing/failed, pending retried every minute, a re-added skill is re-verified. No badge image (`badge_url` stays null). Public profile badges are derived by User from verified user skills (`PublicSkillBadge`). Job consumes both AI events into `applicant_search_projection` (new `ats_analyzed_at`), names badges via User `GetSkills` (degrades to no badges when User is down) and adds the `badge_skill_id` filter. Additions outside *Owns*, kept minimal: AI wiring (`cmd`, `config`, `domain`, `adapter/{llm,user,postgres}`, `transport/{http,events}`), User grpc transport/allowlist, Job applications app/adapter/handler, public profile, applicant profile page and preview components, seeker dashboard link and profile badges section, compose env, messages. The applicant list links to an applicant profile page (`/{employer|campus}/applicants/{job_id}/{user_id}`, `GET /users/{id}`) that shows the badges (FR-638).

---

## S15 — AI job description generator

- **FRs:** FR-641, FR-642 (2)
- **Depends on:** S6, S12 (LLM client)
- **Owns:** `services/ai/internal/**/jobdesc*`, `contracts/openapi/ai/jobdesc.yaml`, the "Generate with AI" control in `apps/web/src/lib/features/jobs-manage/ai-generate.svelte`

Delivered note (2026-11-12): owner delegated the open decisions to the agent; recorded in ADR-0027 and API §9.6, TDD §6.4. `POST /ai/generate-job-description` is employer only (no organization check, nothing stored), rate limited 10/min per user, reuses the S12 Generator (JSON Schema, one retry, 24 h cache by input hash) and answers `description`, `requirements` and `language`. Title 5–255, ≤20 keywords of 1–50 characters, optional type/level/company, limits checked after normalizing (the schema carries only raw size bounds). Drafts are plain text without control characters, description ≥50 characters and ≤20000 UTF-16 units, requirements ≤10000, so they always save. The deterministic stub writes a template from the input. Web: "Buat dengan AI" dialog in the job editor (employers only) seeded from the editor title and skills, with replace/title warnings; "Pakai draf ini" fills title, description and requirements for editing; closing or leaving cancels the call. Additions outside *Owns*, kept minimal: AI wiring (`cmd/ai/main.go`, `transport/http/server.go`, the stub dispatch in `adapter/llm/stub.go`, the shared integration test env, the `ErrRoleNotAllowed` comment), `contracts/openapi/ai.yaml` `$ref`, `ai-generate.ts`/`ai-generate.test.ts` beside the component, the `JobEditor`/`JobEditPage` wiring, messages, the e2e `jobdesc-journey`.

Tasks
- [x] Contract, tests (employer only, rate limited, stub-provider determinism), and an editor button that fills the description and requirements as an editable draft.

---

## S16 — Talent pool and candidate invitations

- **FRs:** FR-361 → FR-363 (3)
- **Depends on:** S2, S5, S6
- **Owns:** `services/job/internal/**/talent*`, `contracts/openapi/job/talent.yaml`, `apps/web/src/routes/employer/talent/**`
- **Data:** `job.candidate_invitations`, `job.applicant_search_projection` (search)

Tasks
- [x] Contract: candidate search (skill, location, education, badges), invite a candidate to a job, and the seeker's view of invitations.
- [x] The plan gate uses `has_talent_pool` (via a Payment entitlement/plan read).
- [x] Tests: a non-entitled employer gets `403`; only seekers who opted in to discoverability appear (per SRS); invitations are idempotent per candidate+job.
- [x] Web: the talent search with filters, candidate cards (profile via the authorized read), an invite dialog, and invitations shown on the seeker dashboard with an apply CTA.

Delivered note (2026-11-12): owner delegated the open decisions to the agent; recorded in ADR-0028 and SRS §3.3.5, API §5.2, §6.13, §14, ERD §5.1, §6.6–6.7, §12.3, TDD §4.3. Discoverability is an opt-in `preferences.talent_pool` on the User profile (off by default); User publishes the new `findme.user.talent_profile_updated.v1` when what the pool shows changes, and Job keeps name, headline, city and job preferences in `applicant_search_projection` (durable `job-talent-profile`) plus a deletion tombstone from `findme.user.deleted.v1` (durable `job-user-deleted`). Search filters: `q`, `skill_id`, `badge_skill_id`, `min_ats_score`, `location_city`, `employment_type`, `experience_level` (no education filter: FR-361 lists none). Gate: employer role, company member, plan feature `talent_pool` (granted cached 60 s). Invitations: open job of the company (campus-only needs a verified student), message ≤ 1000, idempotent per organization/candidate/job (repeat 200 before any check; an expired one is renewed), 30-day expiry; the seeker lists them (`GET /talent-pool/invitations`) and accepts or declines (`PATCH /talent-pool/invitations/{id}`) from the dashboard widget. Additions outside *Owns*, kept minimal: Job wiring (`cmd`, `server.go`, migration, seeds, `adapter/{payment,user}/talent.go`, `app/talent`), the root `$ref` lines, the User opt-in field and event (`domain`, `app/profile`, `transport/http/convert.go`, stream subject), `infra/nats/nats.conf` publish permission, seeds for Auth/User/Payment, the seeker dashboard widget, the preferences checkbox, the employer dashboard and account menu links, messages, e2e `talent-journey`.

---

## S17 — Admin: users, organization verification, job moderation

- **FRs:** FR-701 → FR-713, FR-721 (14)
- **Depends on:** S1, S3, S6
- **Owns:** `services/admin/**` (core), `contracts/openapi/admin/{dashboard,users,organizations,jobs,logs}.yaml`, the gRPC servers for `AdminUserService` (auth), and the admin RPCs in the job proto. The edits in `services/auth` and `services/job` are limited to `internal/transport/grpc/admin*` and `internal/app/admin*`. Also owns `apps/web/src/routes/admin/{dashboard,users,organizations,jobs,logs}/**`.
- **Data:** `admin.moderation_logs`

Tasks
- [x] Contract: the dashboard overview; users (list, detail, suspend with reason and duration, ban, restore, soft delete); pending organizations, verify, reject with reason; job moderation list, approve, flag/remove with reason (notifies the employer); moderation logs.
- [x] Every admin mutation writes `admin.moderation_logs` (audit trail).
- [x] Ban and suspend revoke sessions immediately (Auth sets the revoked-sid markers). Verifying or rejecting an organization emits `findme.organization.verification_updated.v1`.
- [x] Tests: only `admin` can call these endpoints; every action is logged; the gRPC allowlist rejects non-admin callers; a suspended user cannot log in and active tokens stop working within the revocation check.
- [x] Web: the admin dashboard (KPIs), the user table with filters and an action dialog, the organization verification queue with document preview, the job moderation queue and the audit log viewer.

Delivered note (2026-11-13): owner delegated the open decisions to the agent; recorded in ADR-0029 and API §10.1–10.4, §10.11, §13.2, §14, ERD §4.1, §6.4, §10.2, TDD event table. Auth `AdminUserService` (only `admin`; actor must be a live admin; admin accounts and the actor itself are `409`), new columns `auth.users.suspended_until`/`status_reason` with lazy expiry at password/OAuth sign-in, refresh and forgot-password; suspend/ban/delete revoke every session in the same transaction (markers set detached from the request). Job admin RPCs (`ListOrganizationsForAdmin`, `ReviewOrganization` with `organization.verification_updated` through the outbox, new `JobModerationService` `GetAllJobs`/`ModerateJob`/`GetDailyStats`), new columns `jobs.moderation_reason`/`moderated_by`/`moderated_at`; flag only from pending/approved, remove → `rejected` (hidden from public listings), approve from pending/flagged. New event `findme.job.moderated.v1` (Job → Notification, durable `notification-job-moderated`, in-app `system` kind `job_moderated` + email). Admin writes `admin.moderation_logs` after every successful mutation (actions incl. `restore`, `flag`; status-only old/new values; mutation RPC detached from the request with a 15 s timeout). Dashboard reads Auth and Job `GetDailyStats` live; `total_users` = seekers + employers + campus; revenue, pending reports and growth stay `null` until S18. User search is by email only (names live in User). "Document preview" = the organization's submitted profile material (no document store). Additions outside *Owns*, kept minimal: Auth login/refresh/OAuth/forgot-password lazy expiry and migration, Job migration and wiring, Notification consumer/template, compose env for Admin, seeds for Auth/User/Job/Notification, the admin layout nav and the notification text for `job_moderated`, e2e `admin-journey`.

---

## S18 — Admin: reports, analytics, billing administration, CMS

- **FRs:** FR-714 → FR-720, FR-722 (8)
- **Depends on:** S17, S5
- **Owns:** `services/admin/internal/**/{reports,analytics,cms,stats}*`, `contracts/openapi/admin/{reports,analytics,billing,cms}.yaml`, the admin RPCs in `services/payment/internal/transport/grpc/admin*`, `apps/web/src/routes/admin/{reports,analytics,billing,cms}/**`, and the user-facing "Report" action in `apps/web/src/lib/features/report/**`
- **Data:** `admin.reports`, `admin.cms_content`, `admin.platform_stats`

Tasks
- [x] Contract: create a report (any authenticated user, targeting a job, organization, review, user or message), list and resolve reports, platform analytics (date range, metrics), list all subscriptions and transactions, plan CRUD (through Payment gRPC), and CMS CRUD (page, blog, faq, terms, privacy).
- [x] Daily stats aggregator (FR-722): a scheduled job, idempotent per date, that calls `GetDailyStats` on Auth, Job and Payment (implement those RPCs here). The admin dashboard (S17) reads `platform_stats` plus live counts from the same RPCs.
- [x] Tests: resolving a report applies the chosen action and logs it; plan deletion is blocked while active subscriptions use the plan; CMS slugs are unique; published/draft status.
- [x] Web: the reports queue, the analytics charts, the billing admin tables, the plan editor, the CMS editor (markdown + preview), and the "Report" button on jobs, organizations, reviews and profiles.

Delivered note (2026-11-15): owner delegated the open decisions to the agent; recorded in ADR-0030 and API §10.1, §10.5–10.8, §13.2, §15, ERD §10, TDD §4.2/§12.4/§17. `POST /reports` on Admin for any signed-in role (10/hour, one open report per reporter and target, no target existence check), routed by Traefik. Resolve actions review/dismiss/warn/suspend_user/ban_user/remove_job/flag_job with target-type rules; the side action runs first in Auth/Job, then the report update and log rows in one transaction (the side action's log row is still written if the update loses a race); new `moderation_logs.action` values `review`, `dismiss`, `resolve`. Daily aggregator in Admin (`FINDME_ADMIN_STATS_INTERVAL`, default 1h, retry after 1 min on failure) for today and yesterday; the scheduled run uses the nil actor, accepted by Auth/Job/Payment `GetDailyStats` only; yesterday keeps its totals. Analytics series are the day's new counts with `null` days. Dashboard: open reports (pending + reviewed), month revenue (stats rows + Payment for today and missing days), growth as daily averages. Payment `PaymentAdminService` (new RPC `GetAllPlans`, Admin only); plan delete is blocked while pending/active/suspended subscriptions use it, else hard delete when unreferenced or deactivation; campus partnership immutable. CMS: live-unique slug, `GET /admin/content/{id}`, parent loops and deletes with live children refused, in-house escape-first markdown preview (no new dependency). The "Report" button is on public jobs, organizations and the public profile view; reviews get it when the company-review UI ships (none exists yet). Additions outside *Owns*, kept minimal: Auth and Job `DailyStats` nil-actor rule, Traefik route, compose/env, seeds for Admin/Payment, S17 log labels and e2e assertion (`revenue_this_month` now filled).

---

## S19 — Blog and career resources (public)

- **FRs:** FR-1001 → FR-1003 (3)
- **Depends on:** S18
- **Owns:** `services/admin/internal/**/blog*`, `contracts/openapi/admin/blog.yaml`, `apps/web/src/routes/(public)/blog/**`
- [x] Contract: the public blog list and detail by slug, plus `GET /sitemaps/blog.xml`. The CMS CRUD from S18 covers FR-1003.
- [x] Tests: only published posts are public; the sitemap lists only published posts.
- [x] Web: the blog index (categories, pagination) and the article page with JSON-LD `Article`, canonical URL and Open Graph tags.

---

## S20 — Company reviews

- **FRs:** FR-1101 → FR-1104 (4)
- **Depends on:** S3, S17
- **Owns:** `services/job/internal/**/review*`, `contracts/openapi/job/reviews.yaml`, the review moderation in `contracts/openapi/admin/reviews.yaml` + `apps/web/src/routes/admin/reviews/**`, the review section in `apps/web/src/routes/(public)/organizations/[slug]/reviews/**`
- **Data:** `job.company_reviews`
- [x] Implement Job `ListCompanyReviewsForModeration` and `ModerateCompanyReview` (Admin → Job).
- [x] Contract: write a review (only seekers with an eligible application/work history per SRS, one per organization), list approved reviews (public), the rating aggregate by category, and admin approve/reject.
- [x] Tests: eligibility; one review per seeker per organization; pending reviews are not public; the aggregate is recomputed on approval.
- [x] Web: the review form, the reviews list with rating breakdown on the organization page, and the admin moderation queue.

---

## Q1 — Full end-to-end journeys and regression

- [x] Playwright journeys (all roles, desktop + mobile viewport) against `pnpm dev:docker` with seeded data:
  - **Seeker:** register → verify → profile + resume → search → apply → track status → chat → notifications → ATS analysis → career guide → assessment → badge → campus affiliation.
  - **Employer:** register → organization → subscribe (stub) → post job → review applicants → status changes → talent pool invite → analytics → chat.
  - **Campus:** organization → verify students → campus-only internship → statistics.
  - **Admin:** verify organization → moderate job → handle report → manage plan → CMS post → review moderation → user suspend/restore.
- [x] A fresh database (`pnpm db:reset`) passes the full suite. Migrations run down then up for every service.
- [x] Contract conformance: all API tests validate responses against the bundled OpenAPI spec.

Delivered note (2026-11-16, [ADR-0033](adr/0033-e2e-journeys-and-contract-conformance.md), Proposed): the journeys are `tests/e2e/journeys/*.journey.e2e.ts` (projects `journeys` and `journeys-mobile`); conformance is `testkit.ConformResponses` around every Go transport test (26 operations gained their `422`); the down-then-up check is `services/*/migrations/roundtrip_integration_test.go` on a throw-away Postgres plus `pnpm db:roundtrip` for the compose database. Gate run (2026-11-16, exclusive stack access, stack built from this branch): `pnpm db:reset`, `pnpm db:roundtrip` (32 Down sections across the 8 services, then up and seeds) and `pnpm test:e2e` passed 134/134 (all five projects, including the 8 journeys on desktop and mobile), and a second run on the same data passed 134/134. The full run uses a raised gateway per-IP limit (ADR-0033 decision 9).

## Q2 — Security gate

- [x] OWASP Top 10 (2025) review checklist filled in `ai_docs/security-review.md`.
- [x] ASVS 5.0 L2 controls for authentication, session, access control, validation, files and API, each verified with a test or evidence.
- [x] IDOR/authorization matrix test: every endpoint × every role × own/other resource.
- [x] Refresh-token replay, WS ticket replay, webhook replay, upload abuse (polyglot files, oversize, wrong MIME), rate limits.
- [x] Secrets/log leakage scan; `govulncheck`, `pnpm audit`, Trivy images: no high or critical findings unaddressed.

Delivered note (2026-11-16): owner delegated the open decisions to the agent; recorded in ADR-0034 and `security-review.md`. Fixes: Go 1.27.4 (GO-2026-6859), default 100 req/min per user per service (NFR-210), page CSP via SvelteKit hash mode + Traefik security headers (NFR-208), Traefik access log without paths and Garage at `warn` (NFR-214), upload magic must match the declared type (NFR-211), reviewed Caddy exceptions in `.trivyignore`. Tests: `tests/e2e/stack/security/*` and `tests/e2e/ui/security-csp.e2e.ts` (`TC-SEC-<NFR>`), `pnpm security:scan`. The third and fourth boxes were closed on 2026-11-16 after the stack was rebuilt from this branch: `pnpm security:scan` 36/36 PASS, `security` project 31/31, stack journeys 38/38 (security-review.md §8.1). Additions outside a slice: compose (web build arg, Garage log level), Traefik static/dynamic config, `apps/web` CSP wiring and the required `FINDME_S3_PUBLIC_ENDPOINT` web build arg (CI image build passes it), root `security:scan` script, a Playwright `security` project (one worker, after `stack`). The IDOR part covers the resources listed in `security-review.md` §4; the few it does not reach are covered by the slice tests named there.

## Q3 — Performance and accessibility gate

- [ ] k6: the critical read p95 and write p95 targets from the SRS NFRs on seeded data (10k jobs, 50k applications); search p95; concurrent apply; WebSocket basic concurrency; AI latency measured separately. Scripts, perf dataset and runner are in `tests/perf` (ADR-0035); the job-search query bound (NFR-109) is a Go integration test on 10k jobs (`TC-NFR-109`, build tags `integration,perf`, not run by CI). Ran in the exclusive window of 2026-11-16 (numbers in ADR-0035 *Results*): read at 1 000 users, search, write and WebSocket pass, and concurrent apply is correct, after three fixes the run found (search hot-data cache, apply row lock taken last, concurrent copies of one apply share one execution). Still open: the 200-applicant apply burst is p95 517–596 ms against 500 ms (bound by the dev Garage's resume copies; measure again on D1), and AI latency ran only with the stub provider (no OpenAI key here).
- [ ] Lighthouse/Core Web Vitals (LCP, INP, CLS) on the landing, search and job detail pages meet the NFRs. Playwright (`TC-NFR-807`) passes; Lighthouse's simulated slow 4G still puts the job detail LCP above 2.5 s on the dev stack (ADR-0035 follow-up).
- [ ] WCAG 2.2 AA: axe-core checks in Playwright on every page, keyboard-only walkthrough, contrast in light and dark modes, `id`/`en` completeness (no missing keys). The suites passed before the review round; after it they also audit the OAuth callback, the campus applicant detail and the invoice detail, fail on axe's undecided contrast results and compare focused with blurred styles for 2.4.7, and must pass again on the stack before this box is ticked.

## U1 — Design system, primitives, shape and motion foundation

- **Requirements:** UI-16 (rewritten: M3 Expressive), UI-17, UI-18, UI-19 (infrastructure), UI-20; audit themes T4 (pattern), T7, T9, T10, T11, T12 (glossary), T13 (tokens/loader/skeleton), T15 (state components)
- **Depends on:** Q3
- **Owns:** `apps/web/src/routes/layout.css`, `apps/web/src/lib/design/**`, `apps/web/src/lib/components/{ui,patterns,state,shape,illustrations}/**`, `apps/web/scripts/shapes/**`, `apps/web/messages/{id,en}.json` (`state_*`, `common_*`, plus every key whose copy the glossary changes: `kamu`, CV, Perekrut, Tagihan …), `ai_docs/design/**`, `ai_docs/glossary-id.md`, `ai_docs/adr/0036-*.md`; minimal touch: feature files that use raw emerald/amber colours, pages that render `Forbidden` as their only heading (`asPageHeading`), and e2e literals of copy the glossary changed (all listed in the PR)
- [x] Baseline before any change: bundle size (gz), Lighthouse `/`, `/jobs`, job detail, vitals, screenshots 320/768/1280 light/dark (`ai_docs/design/baseline.md`).
- [x] Tokens: M3 colour roles light/dark (teal seed, orange tertiary) mapped onto the shadcn variables, semantic `success`/`warning`/`info`, shape radius scale, type scale, elevation, state layer, focus outline, `forced-colors`, motion easing/duration.
- [x] Primitives: button sizes (40/56 px, hero), touch targets ≥44 px on compact, icon buttons 40 px with a 48 px target, badge tones, toaster `richColors` + close; shadcn `tooltip`, `sheet`, `toggle-group`, `breadcrumb`, `select` added with the CLI. Wiring the tooltip onto every icon button (design-system-22) moves to U2.
- [x] Patterns: numbered `Pager`, `ConfirmAction`, `undoToast`, `SubmitError`, `NativeSelect`; state components with heading levels, humane error mapping (never the server message) and content-shaped skeletons.
- [x] Shape library (build-time port of RoundedPolygon, Apache-2.0 attribution), `ShapeClip`, `ShapeIcon`, `ShapeMorph`, `LoadingIndicator`, `ProgressShape`; 10 SVG illustrations; Svelte motion presets with reduced-motion fallback.
- [x] Glossary (`kamu` everywhere) and `state_*`/`common_*` messages.
- [x] Tests `TC-UX-101`…`TC-UX-111` red first, then green; a11y-q3 (light/dark), keyboard-q3, i18n-theme, journeys still green (a11y-q3 campus/admin areas fail identically on `main` with a fresh seed: pre-existing Q3 issue, tracked as a follow-up).
- [x] Docs: SRS UI-16/UI-19, ADR-0036, TDD §7.3/§7.6/§7.8, TRACEABILITY.

## U2 — Adaptive AppShell, navigation and interaction infrastructure

- **Requirements:** UI-04/05/06 (navigation), UI-13, UI-19 (page transitions), UI-26 (new), NFR-308; themes T1, T2 (helper), T3 (helper), T8, T13 (splash, progress, view transitions)
- **Depends on:** U1
- **Owns:** `apps/web/src/lib/components/shell/**`, `apps/web/src/lib/nav.ts`, `apps/web/src/lib/{url-state,unsaved}.svelte.ts`, `apps/web/src/routes/+layout.svelte`, `apps/web/src/routes/{seeker,employer,campus,admin}/+layout.svelte`, `apps/web/src/lib/features/auth/AccountMenu.svelte`, `apps/web/src/lib/features/admin/AdminNav.svelte`, `apps/web/static/splash.*`, `apps/web/src/app.html`
- [x] AppShell: top app bar (one row at 320 px), navigation rail (collapsible, groups, badges), bottom bar 4 + More sheet, FAB per role, `PageHeader`; one `<main>`, nav outside it; public "Main" nav stays visible on compact.
- [x] Tooltips on every icon button of the shell (design-system-22): `Tooltip.Provider` mounted in the root layout and a shared icon-button pattern that always carries one. The icon buttons inside feature pages adopt it in their owning slice (U4 chat, notifications, profile; U5 jobs-manage, organization; ADR-0037 follow-ups).
- [x] `urlState`/`backHref` and `unsavedGuard` helpers; language switch respects the guard.
- [x] Same-document view transitions (fade-through, ≤250 ms, skipped on first load and reduced motion), navigation progress, external splash for SPA cold load.
- [x] Tests `TC-UX-201`…`TC-UX-207`, `TC-NFR-308`; keyboard-q3, i18n-theme, journeys (desktop + mobile) green.
- [x] Docs: SRS UI-26, ADR-0037, TDD §7.7/§7.9.

## U3 — Public pages, conversion funnel and auth

- **Requirements:** UI-01, UI-02, UI-03, UI-09, UI-10, UI-12, NFR-107/NFR-312; themes T6, T2/T10 (public), T12 (landing copy), T13 (landing), T15 (404/500); H-03, H-04, H-05
- **Depends on:** U2
- **Owns:** `apps/web/src/routes/{(marketing),(public)}/**`, `apps/web/src/routes/(auth)/{login,register,forgot-password,reset-password,verify-email,oauth}/**`, `apps/web/src/routes/+error.svelte` (and its test `routes/error-page.svelte.test.ts`), `apps/web/src/lib/features/{job-search,blog,reviews,report,landing,organization/PublicOrganizationView.svelte,applications/{ApplyPanel.svelte,guest-links.ts},saved/SaveJobButton.svelte}`, the auth forms in `apps/web/src/lib/features/auth/**` (except `AccountMenu`, `SessionList`, `ChangePasswordForm`), `apps/web/messages/{id,en}.json` (the keys of these pages: `home_*`, `search_*`, `auth_*`, `blog_*`, `help_*`, `pricing_*`, `review_*`, `report_*`, `org_accept_*`, `error_page_*`, `apps_guest_*`), `tests/e2e/ui/u3-*.e2e.ts`, `tests/e2e/stack/u3-funnel.e2e.ts`; minimal touch: `components/patterns/Pager.svelte` (optional `href` for crawlable links), `components/ui/sonner/sonner.svelte` (offset above the CTA bar), `features/job-search/OrgLogo.svelte` users outside U3 unchanged, `ai_docs/glossary-id.md` (one exception), existing e2e specs whose copy changed (listed in the PR)
- [x] Landing (display hero, shape mosaic, search form, audience cards, how-it-works, featured jobs carousel from real data; testimonials hidden until real content exists).
- [x] `/jobs` list-detail with `?selected`, active filter chips, salary input `5.000.000`, shared pager, filter sheet on mobile.
- [x] Job detail supporting pane + sticky mobile CTA; guest apply/save keep `next` through login and register; organisation jobs clickable.
- [x] Auth split layout, password visibility + strength checklist, "check your email" screen, request-new-link CTAs; 404/500; pricing, blog, help, invitations copy; reviews eligibility hint and kept input.
- [x] Tests `TC-UX-301`…`TC-UX-310`; rerun `TC-NFR-807` and Lighthouse.

## U4 — Seeker area and communication

- **Requirements:** UI-04, UI-07, UI-08, UI-27 (new), FR-203 (display), FR-409 (`last_seen`), UC-04 (60 % becomes advice); themes T2–T5, T9, T13 for seeker and chat; H-06
- **Depends on:** U3
- **Owns:** `apps/web/src/routes/seeker/**`, `apps/web/src/routes/(auth)/{messages,notifications,account}/**`, `apps/web/src/lib/features/{profile,applications,saved,recommendations,assessments,ai,campus,chat,notifications}/**`, `apps/web/src/lib/features/auth/{SessionList,ChangePasswordForm}.svelte`, `contracts/openapi/user/profile-schemas.yaml`, `contracts/openapi/ai/assessments.yaml`, the matching handlers in `services/user/**` and `services/ai/**`
- [x] Gamified dashboard (progress shape ring, tiers, missions from server `profile_completeness_items`, momentum without streaks, earned badges, threshold celebration with reduced-motion fallback, dismissible).
- [x] Profile section navigation, applications timeline with shape markers, "application sent" moment, confirm/undo for destructive actions, assessment metadata + timer + guard, AI progress panel, chat list-detail polish, notifications URL state.
- [x] Tests `TC-UX-401`…`TC-UX-408` plus contract tests for user and ai; integration tests for touched services.
- [x] Docs: SRS UI-27 + UC-04, ADR-0038, API.md.

Delivered note (2026-11-26, branch `slice/U4-seeker-area`, rebased on U3 `0afca59`): verified on the compose stack built from this branch (user, ai, web images), with `pnpm db:reset` and a Valkey flush before each group. Go integration: user 7 packages / 51 tests, ai 14 packages / 142 tests, all pass. E2E on the final build (`d39fd5e`): `stack` 80/80, `journeys` + `journeys-mobile` 8/8, `chromium` + `mobile` 300/300; `vitals` 3/3 and `security` 31/31 on `bf66e1c`, whose web code differs only in the waiting title of the apply dialog (in the `bf66e1c` full pass `TC-NFR-308` seeker and the landing INP of `TC-NFR-807`, 208 ms, failed once each and passed when run alone after a reset). `pnpm lint` and `pnpm typecheck` pass; web unit tests 1 213/1 213. The verification found and fixed: the chat "Mode cadangan" never showing while the socket kept retrying (`TC-CHAT-405`), the saved-list remove action named "Tersimpan" instead of after its job (`TC-UX-407`), a dashboard CLS of 0.12 from a one-row skeleton (`TC-UX-203`), and the "application sent" moment (shape morph) on every guest's job detail (now on demand, guard `applications/apply-panel-imports.test.ts`). Lighthouse and bundle numbers: `ai_docs/design/baseline.md` *After U4*. Additions outside *Owns*, kept minimal: `components/patterns/{ConfirmAction.svelte,focus-wrap.ts}` and their tests, `components/ui/{dialog/dialog-content,sheet/sheet-content}.svelte` (focus wrap), `apps/web/messages/{id,en}.json`, `apps/web/src/lib/messages-copy.test.ts`, `features/reviews/ReviewForm.svelte.test.ts` (fills the fields in one event instead of typing key by key, which timed out under a full suite; no assertion changed), the e2e helper `tests/e2e/stack/a11y.ts` (a sign-in rate-limit wait extends the test timeout) and the e2e specs whose copy changed (`journeys/employer.journey.e2e.ts`, `stack/{auth,recommendations}-journey.e2e.ts`).

Review follow-up (2026-11-26): the notification center steps back from a page that no longer exists by replacing the history entry (Back no longer bounces), and "Tandai dibaca" keeps focus on the notification or moves it on like a delete; the saved-list remove action shows "Hapus" so its visible label starts its name; the AI progress live region gets its first stage after it exists; a tier crossing seen while the progress card is hidden, or a celebration whose card was hidden, is not replayed when the card is shown again (ADR-0038 rules 4 and 5); the progress card says applying is open below Siap Melamar; the momentum card says "lamaran diperbarui statusnya oleh pemberi kerja", since it counts applications, not updates (ADR-0038 rule 3); the apply panel's preload no longer retries a failed "application sent" fetch on its own (tests for the on-demand moment added). Test change: `TC-UX-408` keeps the check introduced in `57bb0bd` (the CV name on whichever page shows it, since the profile returns to the job right after the first upload) and again asserts that `#resumes` on the profile lists the upload, by opening the profile after the return.

## U5 — Employer area

- **Requirements:** UI-05, UI-23, FR-338 (status email confirmation); themes T2–T5, T9, T10, T12 for employer; H-02, H-07, H-08, H-09
- **Depends on:** U4
- **Owns:** `apps/web/src/routes/employer/**`, `apps/web/src/lib/features/{jobs-manage,talent,billing}/**`, `apps/web/src/lib/features/organization/**` (except `PublicOrganizationView.svelte`), the employer applicant components in `apps/web/src/lib/features/applications/**` (with `AnalyticsPage.svelte`, `FunnelChart.svelte` and the additive `applicantsParams`/`analyticsParams` in `list-params.ts`/`params.ts`), `apps/web/messages/{id,en}.json` (the keys of these pages: `employer_*`, `jobs_*`, `apps_*`, `billing_*`, `org_*`, `talent_*`, `analytics_*`, `shell_fab_*`), `tests/e2e/stack/u5-employer.e2e.ts`; minimal touch: `components/shell/{Fab,FabMenu,NavRail}.svelte` and `lib/nav.ts` (the employer FAB menu, design doc §Z, on the compact FAB and on the rail from 768 px), `components/patterns/{ConfirmAction.svelte,focus.ts}` (an optional focus target, callers without it unchanged), `lib/api/client.ts` (a request body goes out as bytes instead of a teed stream, so browser tooling and the e2e can read it; the retry is unchanged), existing e2e specs whose copy changed (H-08 status confirmation, glossary; listed in the PR)
- [x] Status dashboard, applicant list-detail and board with URL state and confirmed status changes, job editor stepper with live preview and split button, FAB menu, talent filter sheet, billing dialogs, organisation member flows, analytics funnel labels.
- [x] Tests `TC-UX-501`…`TC-UX-511`; campus routes that share components still green.

Delivered note (2026-11-26, branch `slice/U5-employer-area`, rebased on U4 `da28291`): verified on the compose stack built from the branch (every image rebuilt with `--build`; only `web` carries U5 code), with `pnpm db:reset` and a Valkey `FLUSHALL` before each group. Web unit tests 1 409/1 409, `pnpm lint`, `pnpm typecheck`, `pnpm gen` (no drift) and `pnpm check` pass. E2E on `e1f77a8`: `stack` 85/87 on the first pass, and the two failures passed when run alone after a reset (`TC-CAMPUS-803`: the student-affiliation request got a 503 after a 2 s gRPC timeout under load; `TC-UX-401`: the shared sign-in helper read the rate-limit alert before its text was set); `journeys` + `journeys-mobile` 8/8; `chromium` + `mobile` 300/300; `vitals` 3/3; `security` 30/31, where `TC-SEC-206` hangs in the Playwright client on the 1 MiB body while the gateway answers `413` in 3 ms (checked with curl): the known client issue, not U5. The earlier e2e rounds of this slice found and fixed seven bugs in U5 code and one in the API client (request body sent as bytes, see *Owns*). Lighthouse and bundle numbers: `ai_docs/design/baseline.md` *After U5*. Additions outside the U5 paths are the minimal touches listed in *Owns*: `components/shell/{Fab,FabMenu,NavRail}.svelte` and their tests, `lib/nav.ts`, `components/patterns/{ConfirmAction.svelte,focus.ts}`, `lib/api/client.ts`, the e2e specs and helper whose flow changed with H-08 (every status change is confirmed) and the list-detail chat button from 1280 px (`journeys/{employer,seeker}.journey.e2e.ts`, `journeys/support.ts`, `stack/{applications,billing,chat,jobs,search}-journey.e2e.ts`), and `ai_docs/design/findme-expressive.md`. Re-verified on 2026-11-27 at `8088581`, after the review refix that moved the applied date and the resume, chat and letter buttons into the applicant cell, put the status under the name below 1024 px and the compact filters in a bottom sheet below 768 px: `web` image rebuilt, reset before each group; web unit tests 1 436/1 436 on the first run, `pnpm lint`, `pnpm typecheck`, `pnpm test` and `pnpm check` pass; E2E `stack` 88/88, `journeys` + `journeys-mobile` 8/8, `chromium` + `mobile` 300/300, `vitals` + `security` 34/34 (no flake on this pass), with no spec change needed for the moved buttons and columns; Lighthouse in `ai_docs/design/baseline.md` *After U5*.

## U6 — Campus area and admin

- **Requirements:** UI-06, UI-11, FR-711…FR-713 (moderation with context); themes T1 (campus), T2, T3 (CMS), T4 (admin dialogs), T14, T15; H-10, H-11, H-12
- **Depends on:** U5
- **Owns:** `apps/web/src/routes/{campus,admin}/**`, `apps/web/src/lib/features/{campus,admin,cms}/**` (campus added in U6 to match design doc §C U6), `contracts/openapi/admin/{reports,jobs,logs}.yaml`, `contracts/proto/findme/job/v1/moderation.proto`, `services/admin/**`, the moderation subdomain of `services/job/**`, the Admin allowlist rows in TDD §4.2 and API.md
- [x] Campus tablist, URL state, verification list-detail; admin dense tables with detail sheet, report targets resolved server-side through existing batch RPCs, job moderation preview, masked actor email in logs, CMS guard and split button, destructive dialogs with Cancel.
- [x] Tests `TC-UX-601`…`TC-UX-606`; contract conformance and integration tests for admin and job; Q2 IDOR checks for changed endpoints.

Delivered note (2026-11-27, branch `slice/U6-campus-admin`, rebased on U5 `738c261`): verified on the compose stack built from the branch (`admin`, `job`, `user` and `web` rebuilt with `--build`; `.env` carries `admin:dev-admin-service-token` in `FINDME_USER_GRPC_CALLER_TOKENS` like `.env.example`), with `pnpm db:reset` and a Valkey `FLUSHALL` before each group. Go integration (`-race -p 1 -tags=integration`, uncached): admin 14 packages / 224 tests, job 11 / 250, user 7 / 91, all pass. `pnpm lint`, `pnpm typecheck` and `pnpm gen` (no drift) pass; web unit tests 1 504/1 504. E2E on the final build: `stack` 95/95, `journeys` + `journeys-mobile` 8/8, `chromium` + `mobile` 348/348, `vitals` + `security` 33/34, where `TC-SEC-206` hangs in the Playwright client on the 1 MiB body while the gateway answers `413` in 4 ms (checked with curl): the known client issue, not U6. The Q2 role checks of the changed endpoints (`GET /admin/reports`, `POST /admin/reports/{id}/resolve`, `GET /admin/jobs`, `GET /admin/moderation-logs`) are rows of `tests/e2e/stack/security/authz-matrix.e2e.ts` (`TC-SEC-204` anonymous 401, `TC-SEC-205` seeker, employer and campus 403 `ROLE_NOT_ALLOWED`), green, and were also checked by hand with curl. A manual check on the stack: reports against a user, a public job, a `campus_only` job, an organization, a message and a deleted job came back `resolved` with the name and `/admin/users/{id}`, `resolved` with the title and `/jobs/{slug}`, `resolved` with the title and a null ref, `resolved` with the name and `/organizations/{slug}`, `generic`, and `missing`; every moderation-log `actor_email` is masked (`a***@findme.local`) and `admin_email` filters case-insensitively. The verification found and fixed: the CMS save bar sat under the bottom-right toaster, so the "Konten dibuat." toast covered "Simpan & terbitkan" and stayed while hovered (`TC-ADMIN-720`, guard `cms/SaveActions.svelte.test.ts`), and the campus search box was cleared when a tab change reached the URL while the search still waited (`TC-UX-601`). Test change: `TC-ADMIN-720` (S18) now expects the CMS delete to land on the filtered list it came from (`/admin/cms?status=published`, `backHref`), since U6 leaves the editor to that list; no assertion was dropped. Lighthouse and bundle numbers: `ai_docs/design/baseline.md` *After U6*. Additions outside *Owns*, kept minimal: the files listed in design doc §C U6 (*Deviasi U6*), `lib/url-state.svelte.ts`, `apps/web/messages/{id,en}.json`, the proto, generated code and gRPC handlers of the summary RPCs in `services/{job,user}`, `compose.yaml` and `.env.example` (the admin caller token of User gRPC), and the S18 e2e spec above.

## U7 — Polish and audit re-run

- **Requirements:** remaining audit findings; T7 sweep, T12 (English plurals); Q3 a11y/vitals re-run
- **Depends on:** U6
- **Owns:** small fixes across `apps/web/src/lib/features/**` limited to audit findings, `tests/e2e/playwright.config.ts` (`mobile-320` project), `ai_docs/ui-ux-audit-followup.md`
- [x] `mobile-320` Playwright project; touch-target, terminology and plural sweep; remaining empty-state illustrations.
- [x] Closure table for all 141 findings (fixed / deferred with reason / owner).
- [x] Tests `TC-UX-701`…`TC-UX-704`; rerun `TC-NFR-302`, `TC-NFR-310`, `TC-NFR-807`. `TC-UX-704` budget (owner decision 2026-11-27, ADR-0036 Amendment U7, locked): whole-app JS gz ≤ 903.7 KB (baseline + 130 KB) and CSS gz ≤ 38.2 KB (baseline + 15 KB).

---

## Q4 — Owner UAT

- [ ] The owner runs every journey manually. Issues are logged as GitHub issues labelled `uat`, fixed with a regression test each, and the owner signs off.

---

## D1 — Production build artifacts

- [ ] Finalize the Dockerfiles (non-root, health checks, labels, small images) and `release.yml` (GHCR matrix, semver tags, SBOM/provenance).
- [ ] `compose.prod.yaml`:
  - images pinned by `${FINDME_VERSION}`;
  - Traefik labels mirroring the gateway routes;
  - named volumes;
  - one-shot `migrate` jobs;
  - health checks;
  - profiles (`core`, `chat`, `payments`, `ai`) so components are selectable.
- [ ] Production `.env` template, a secret list and a key generation script (RSA JWT keys, service tokens, Xendit callback token).
- [ ] Backup: a scheduled `pg_dump` with retention, a Garage snapshot procedure and a documented restore test.
- [ ] Tag `v1.0.0-rc.1` → images published to GHCR.

## D2 — Coolify deployment (last)

- [ ] Provision the VPS and do baseline hardening (SSH keys, firewall 22/80/443, unattended upgrades). Install Coolify.
- [ ] Coolify: connect GHCR (registry login), create a Docker Compose resource from `compose.prod.yaml`, set the domain(s), env/secrets and persistent volumes.
- [ ] `deploy.yml`: `workflow_dispatch` → Coolify deploy webhook (Bearer API token with deploy permission) → `/readyz` smoke check. Use the GitHub environment `production` with a required reviewer.
- [ ] Production smoke:
  - HTTPS web, API and WSS;
  - auth, search and apply;
  - NATS → notification email;
  - file upload;
  - the Xendit test-mode callback;
  - the AI provider;
  - backup and restore.
- [ ] Rollback drill: redeploy the previous tag.

---

## Definition of Done — project

- [ ] Every FR in the SRS has the status ✅ in [TRACEABILITY.md](TRACEABILITY.md) with passing tests.
- [ ] All NFR gates (Q2, Q3) pass. UAT (Q4) is signed off.
- [ ] CI is green on `main`, and release images exist for the final tag.
- [ ] The deployment artifacts (D1) exist. D2 has run successfully if the owner chooses to deploy.
