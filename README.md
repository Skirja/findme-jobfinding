# FINDME

FINDME is a web job portal for internships and entry-level jobs in Indonesia. It serves four audiences from one product: **seekers**, **employers**, **campuses** and **administrators**.

The repository is a contract-first monorepo. A SvelteKit static single-page app talks to eight Go microservices through a Traefik gateway, with PostgreSQL, NATS JetStream, Valkey and Garage S3 behind them. The OpenAPI, protobuf, event and WebSocket schemas in `contracts/` are the source of truth; the Go handlers and the typed web client are generated from them.

**Project status (December 2026):** feature slices S1–S20 and the FINDME Expressive UI series U1–U7 are merged. Quality gate Q1 (end-to-end journeys and contract conformance) and Q2 (security) are complete. Q3 (performance and accessibility) is partially open, and Q4 (owner UAT) plus the deployment slices D1–D2 are next. See [Project status](#project-status).

## Contents

- [What it does](#what-it-does)
- [Tech stack](#tech-stack)
- [Architecture](#architecture)
- [Repository layout](#repository-layout)
- [Prerequisites](#prerequisites)
- [Getting started](#getting-started)
- [Demo accounts](#demo-accounts)
- [Local URLs and ports](#local-urls-and-ports)
- [Configuration](#configuration)
- [Command reference](#command-reference)
- [Development workflow](#development-workflow)
- [Testing](#testing)
- [Project status](#project-status)
- [CI/CD and deployment](#cicd-and-deployment)
- [Troubleshooting](#troubleshooting)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [License](#license)

## What it does

### Seekers

- Email/password and OAuth registration, email verification, password reset, session management.
- Profile with avatar, bio, location, education, experience, skills, resume upload and parsing.
- Job search with filters, job detail pages, saved jobs, saved searches and email alerts.
- Applications with a status timeline and one-click quick apply from a saved resume.
- Chat with employers; in-app notifications and email.
- AI resume analysis with an ATS score and suggestions, a career guide, personalized job recommendations and skill-gap analysis.
- Skill assessments (10 multiple-choice questions, 70 % to pass) with verified skill badges.
- Campus affiliation for campus-only internships, and company reviews after an `offered` application.

### Employers

- Company profile with logo, photos, culture, benefits and verification.
- Plans, free trial, subscription checkout (Xendit or a local stub), job-post credits and entitlements.
- Job posting and lifecycle management, AI job-description drafts, public job pages with SEO metadata.
- Applicant tracking with list, detail and board views, filters, confirmed status changes, resume download and analytics.
- Talent pool with invitations (plan-gated), chat and email notifications.

### Campuses

- Campus organization profile and student affiliation verification.
- Campus-only internship posting and applicant management.
- Campus internship statistics (students who applied, active placements).

### Administrators

- User moderation (suspend, ban, restore, delete), organization verification and job moderation.
- Report queue, daily platform statistics and analytics, plan and subscription administration.
- CMS pages and blog, company-review moderation, and an audit log of moderation actions.

### Platform

- English/Indonesian UI with URL-based locale (`/en`), light/dark themes, layouts from 320 px up, and WCAG 2.2 AA as the accessibility target.
- SEO: canonical URLs, hreflang, Open Graph, JSON-LD and sitemaps.
- Notification center with per-type preferences and an email master switch.
- Refresh token in an HttpOnly cookie, access token in memory only, CSP, per-user rate limits, upload validation by size, MIME type and magic bytes.
- Transactional outbox, idempotent NATS consumers and a dead-letter queue.

## Tech stack

| Area | Choice |
|---|---|
| Web | SvelteKit 3, Svelte 5 (runes), adapter-static, TypeScript, Tailwind CSS 4, shadcn-svelte, TanStack Query 6, Superforms 3 + Zod 4, Paraglide i18n |
| API | Go 1.27, chi v5, oapi-codegen (OpenAPI 3.1 strict server), sqlc + pgx, goose |
| RPC and events | gRPC (protobuf, buf), NATS JetStream + CloudEvents, transactional outbox |
| Data | PostgreSQL 18 (one schema and one role per service), Valkey 9, Garage S3 |
| Gateway | Traefik v3 (the same gateway in dev and in the planned production setup) |
| Tooling | pnpm workspaces + Turborepo, Go workspace; CLIs are run through `go tool` |
| Tests | Go `test` with `-race`, testcontainers, Vitest browser mode, Playwright, axe-core, k6 |
| CI | GitHub Actions on pushes to `main` and manual runs; release/deploy (GHCR + Coolify) is planned in D1–D2 |

## Architecture

```mermaid
flowchart TB
    Browser["Browser"]
    Traefik["Traefik gateway :8080"]
    Web["SvelteKit web (static)"]
    subgraph Services
        Auth
        User
        Job
        Chat
        Payment
        AI
        Admin
        Notification
    end
    subgraph Infrastructure
        PG[(PostgreSQL)]
        NATS[(NATS JetStream)]
        Valkey[(Valkey)]
        Garage[(Garage S3)]
        Mail["Mailpit (dev) / Brevo"]
    end
    Browser --> Traefik
    Traefik --> Web
    Traefik --> Services
    Services --> PG
    Services <--> NATS
    Services --> Valkey
    Services --> Garage
    Notification --> Mail
```

The gateway routes `/api/v1/...`, `/webhooks/...`, `/ws`, `/.well-known/...`, `/sitemap.xml`, `/sitemaps/...` and `/robots.txt`; everything else is the web app. The Vite dev server proxies the same paths to Traefik, so the browser sees one origin.

### Service catalog

| Service | HTTP | gRPC | Responsibility |
|---|---|---|---|
| `auth` | 8001 | 9001 | Registration, login, OAuth, JWT/JWKS, sessions, email verification, password reset, account status |
| `user` | 8002 | 9002 | Seeker profiles, resumes and parsing, skills, uploads, campus affiliation, talent-pool opt-in |
| `job` | 8003 | 9003 | Organizations, jobs, search, applications, saved searches and alerts, talent pool, company reviews |
| `chat` | 8004 | — | Conversations, messages, attachments, presence, WebSocket connection |
| `payment` | 8005 | 9005 | Plans, trials, subscriptions, invoices, webhooks, job-post credits and entitlements |
| `ai` | 8006 | — | Resume analysis, career guide, recommendations, skill-gap analysis, skill assessments, job-description drafts |
| `admin` | 8007 | — | Moderation, reports, platform statistics, billing administration, CMS and blog, audit log |
| `notification` | 8008 | 9008 | In-app notifications, preferences and transactional/event email |

Every service also exposes `GET /healthz` and `GET /readyz` on its HTTP port. Service ports can be overridden in `.env` (`FINDME_<SVC>_HTTP_PORT`, and `FINDME_<SVC>_GRPC_PORT` where a gRPC server exists).

### Architecture rules

- **One schema per service.** A service reads and writes only its own PostgreSQL schema. There are no cross-schema queries or foreign keys.
- **Shared code is limited.** Services share `packages/go-kit` (non-business utilities) and `packages/contracts-go` (generated code), never another service's packages.
- **Synchronous calls are gRPC.** Each service defines an explicit caller allowlist for its RPCs and verifies the caller token.
- **Asynchronous calls are NATS JetStream.** Events go through the transactional outbox; subjects follow `findme.<aggregate>.<action>.v1`; consumers are idempotent through `processed_events`.
- **Valkey holds ephemeral data only.** Cache, rate limits, presence, tickets and revoked-session markers never replace the source of truth.
- **HTTP is OpenAPI-first.** Handlers implement the strict generated interface and use the shared error envelope; validation returns `400` for malformed requests and `422` for semantic failures.
- **Authorization is in the app layer.** Every service verifies the JWT locally against JWKS, then checks role, ownership and organization membership itself. Traefik never authorizes.
- **The web app is a static SPA.** There are no server load functions or form actions. Data goes through the generated typed client and TanStack Query; forms use Superforms with Zod schemas that mirror the contract.

## Repository layout

```text
apps/web               SvelteKit 3 SPA (adapter-static, prerendered marketing pages)
services/*             auth, user, job, chat, payment, ai, admin, notification
  cmd/<svc>            service entrypoint (serve | migrate | seed | healthcheck)
  internal/domain      domain types and rules
  internal/app         use cases and ports
  internal/adapter     PostgreSQL (sqlc), storage, external providers
  internal/transport   HTTP, gRPC and NATS event transports
  migrations           goose migrations (Up + Down)
  seeds                dev seeds, one file per slice
packages/go-kit        shared non-business Go utilities
packages/contracts-go  buf-generated Go code
contracts              OpenAPI, protobuf, event and WebSocket schemas
infra                  Postgres init, NATS, Garage, Traefik configuration
tests/e2e              Playwright tests (UI, stack, journeys, security, vitals)
tests/perf             k6 scripts, perf dataset and Lighthouse runner
scripts                repository tooling (dev stack, DB reset, keys, security scan)
ai_docs                specification: SRS, TDD, ERD, API, ADRs, TODO, traceability
```

## Prerequisites

| Tool | Version | Install |
|---|---|---|
| Go | 1.27.x; `go.work` pins **1.27.4** | [go.dev/dl](https://go.dev/dl/) |
| Node.js | ≥ 22.17; **Node 26 LTS** is the development target | [nodejs.org](https://nodejs.org/en/download) |
| pnpm | **12.18.0** (pinned in `package.json` → `packageManager`) | `npm install -g pnpm@12.18.0` or [pnpm.io/installation](https://pnpm.io/installation) |
| Docker | Docker Engine or Docker Desktop with **Compose v2** | [docs.docker.com/get-docker](https://docs.docker.com/get-docker/) |
| Git | A recent version | [git-scm.com/downloads](https://git-scm.com/downloads) |
| golangci-lint | **2.15.0** (only needed for `pnpm lint`) | [golangci-lint.run/welcome/install](https://golangci-lint.run/welcome/install/) or `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` |

Check the installed versions:

```bash
go version            # go1.27.x
node --version        # v22.17 or newer
pnpm --version        # 12.18.0
docker --version
docker compose version
golangci-lint --version
```

Notes:

- Docker must be running before `pnpm infra:up` or `pnpm dev:docker`. On Windows, use Docker Desktop with the WSL 2 backend.
- Among the Go tooling, only `golangci-lint` is installed by hand; the `go install` form puts it in the `bin` directory under `go env GOPATH`, so add that directory to `PATH`. `sqlc`, `oapi-codegen`, `goose` and `air` are declared in each service's `go.mod` `tool` block and run through `go tool`. `buf` and Redocly are npm dev dependencies installed by `pnpm install`; no global install is needed.
- The first setup downloads npm packages, Go modules, Docker images and the Playwright browser, so it needs an internet connection.
- Make sure these ports are free before starting: **5173, 8080, 8081, 5432, 6379, 4222, 8222, 1025, 8025, 3900, 3903, 8001–8008** and **9001, 9002, 9003, 9005, 9008**. Stop any other local stack that uses them.
- Commands in this README use bash/POSIX syntax. On Windows, they work in PowerShell; where an environment-variable prefix is required, the PowerShell form is shown explicitly.

Optional: a local OpenAI-compatible model (for example Ollama) and Xendit test credentials. The default configuration uses deterministic stubs and does not need either. To only run the application, you can skip `golangci-lint` and the Playwright browser; they are needed for lint and tests.

## Getting started

### Quick start

For an experienced setup on a machine with the prerequisites installed and Docker running:

```bash
git clone https://github.com/Skirja/findme-jobfinding.git
cd findme-jobfinding
pnpm install
cp .env.example .env
pnpm --filter @findme/web exec playwright install chromium
pnpm infra:up
pnpm db:migrate
pnpm db:seed
pnpm dev
```

Then open http://localhost:5173. The detailed steps below explain each command and the alternatives.

### 1. Clone and install

```bash
git clone https://github.com/Skirja/findme-jobfinding.git
cd findme-jobfinding
pnpm install
```

### 2. Create the environment file

```bash
cp .env.example .env
```

Every value in `.env.example` is a dev-only placeholder and the defaults work locally. `.env` is gitignored and must never be committed. Services read the root `.env`; Vite also reads it (`envDir` is the repository root).

The files in `secrets/` are gitignored too. A development RS256 key is generated automatically by `pnpm dev`, or explicitly with:

```bash
pnpm keys:dev
```

### 3. Install the Chromium browser for tests

```bash
pnpm --filter @findme/web exec playwright install chromium
```

This is required by Vitest browser mode; the Playwright e2e suite uses the same browser. On Linux, add `--with-deps` to install the required system libraries (it needs `sudo`):

```bash
pnpm --filter @findme/web exec playwright install --with-deps chromium
```

### 4. Start the infrastructure

```bash
pnpm infra:up
```

This starts PostgreSQL 18.6, Valkey 9, NATS 2.15 with JetStream, Garage S3 (plus bucket initialization), Traefik and Mailpit. Use `pnpm infra:ps`, `pnpm infra:logs` and `pnpm infra:down` to inspect or stop them.

The Postgres volume creates eight login roles and eight schemas on first boot. Changing role passwords later requires removing the volume.

### 5. Migrate and seed the database

```bash
pnpm db:migrate
pnpm db:seed
```

For a clean database, `pnpm db:reset` drops and recreates the eight schemas, then migrates and seeds every service. `pnpm db:roundtrip` additionally checks every migration's Down section, then migrates and seeds again. Both commands destroy the local dev data; never run them against a shared or production database.

### 6. Run the application

Native processes with hot reload (infra stays in Docker):

```bash
pnpm dev
```

`pnpm dev` makes sure the dev JWT key exists, starts the infra profile, runs codegen and then starts Vite and all eight services. Vite runs on http://localhost:5173 and proxies the gateway paths to http://localhost:8080. It expects `FINDME_UPSTREAM=host` (the `.env.example` default), so Traefik routes to the native processes.

The whole stack in containers:

```bash
pnpm dev:docker
```

This builds the service and web images, forces `FINDME_UPSTREAM=docker`, runs the one-shot `<svc>-migrate` jobs and watches for changes. It does not seed the database; run `pnpm db:seed` once, or `pnpm db:reset` for a clean database.

One service and its dependencies:

```bash
pnpm dev --filter=@findme/svc-job...
```

Do not run `pnpm dev` and `pnpm dev:docker` at the same time; they use the same ports. Migrations are never run automatically by a service on startup. In container mode the compose migrate jobs handle them; in native mode run `pnpm db:migrate`. Run it again after pulling new migration files.

### 7. Verify the setup

1. Open http://localhost:5173 (or http://localhost:8080 through the gateway).
2. Sign in with `seeker@findme.local` and the password `DemoPass123!`.
3. Check the infrastructure with `pnpm infra:ps`, or a service health endpoint such as `curl http://localhost:8001/healthz`.

To stop a native run, press `Ctrl+C` and then run `pnpm infra:down`. To stop the container stack, press `Ctrl+C` and then run `docker compose --profile all down`.

## Demo accounts

The dev seeds create one account per role and several accounts for the later slices. Every account uses the password **`DemoPass123!`**.

| Email | Role | Purpose |
|---|---|---|
| `seeker@findme.local` | seeker | Complete demo profile, resume, applications, saved jobs and assessments |
| `employer@findme.local` | employer | Owns the verified company “FINDME Demo Tech”; no active plan, so it demos the entitlement gate |
| `campus@findme.local` | campus | Owns a demo campus organization |
| `admin@findme.local` | admin | Moderation, reports, CMS and analytics |
| `unverified@findme.local` | seeker | Email not verified, for the verification flow |
| `talent.employer@findme.local` | employer | Pro plan and talent-pool demo (owns “Nusantara Talenta”) |
| `siti@findme.local` | seeker | Opted in to the talent pool |
| `andi@findme.local` | seeker | Not opted in to the talent pool |
| `suspended@findme.local` | seeker | Suspended account (login blocked) |
| `banned@findme.local` | employer | Banned account (login blocked) |
| `pending.company@findme.local` | employer | Organization awaiting verification |
| `pending.campus@findme.local` | campus | Campus organization awaiting verification |

Seeds are idempotent and run in slice order. They are for local development only.

### Suggested demo flow

1. **Seeker:** sign in as `seeker@findme.local`, search at `/jobs`, open a job and apply, then check the seeker dashboard, applications, AI resume analysis and messages.
2. **Employer:** sign in as `employer@findme.local`, review the dashboard and applicants, change an application status, and edit a seeded job. To create a new job, use `talent.employer@findme.local` (Pro plan); `employer@findme.local` intentionally has no plan.
3. **Campus:** sign in as `campus@findme.local`, review the student verification queue and open the campus-only internship.
4. **Admin:** sign in as `admin@findme.local`, verify an organization, moderate a job, resolve a report and open the CMS.

The `pending.*`, `suspended@` and `banned@` accounts exercise the moderation states; the `talent.*`, `siti@` and `andi@` accounts exercise the talent pool.

## Local URLs and ports

| What | URL / port |
|---|---|
| Web (Vite dev server) | http://localhost:5173 |
| Gateway (Traefik) | http://localhost:8080 |
| Traefik dashboard | http://localhost:8081 |
| Mailpit (email UI) | http://localhost:8025 |
| Mailpit SMTP | `localhost:1025` |
| NATS client / monitoring | `localhost:4222` / http://localhost:8222 |
| Garage S3 API / admin | http://localhost:3900 / http://localhost:3903 |
| PostgreSQL | `localhost:5432` |
| Valkey | `localhost:6379` |

The individual service HTTP and gRPC ports are in the [service catalog](#service-catalog).

## Configuration

Configuration comes from environment variables, read from `.env` in development. The naming convention is `FINDME_<SERVICE>_<KEY>` for service-specific values and `FINDME_<KEY>` for shared ones. Every variable and its default is documented in [`.env.example`](.env.example) and in TDD §17.

The defaults are designed for local development:

| Area | Default | How to change it |
|---|---|---|
| AI | `AI_PROVIDER=stub`, deterministic, no key | Set `AI_PROVIDER=openai` plus `FINDME_AI_BASE_URL`, `FINDME_AI_API_KEY` and `FINDME_AI_MODEL` |
| Payments | `PAYMENT_PROVIDER=stub`; checkout returns to the result page and webhooks use `dev-xendit-callback-token` | Set `PAYMENT_PROVIDER=xendit` plus the Xendit secret and callback token |
| Email | SMTP to Mailpit on `127.0.0.1:1025` | Set `FINDME_NOTIFICATION_BREVO_API_KEY` to send through Brevo |
| OAuth | Disabled while the client IDs are empty | Set the Google/LinkedIn client IDs and secrets, and `VITE_FINDME_OAUTH_PROVIDERS` at web build time |
| Object storage | Garage on `localhost:3900` | Change the `FINDME_S3_*` variables; the browser origin is `FINDME_S3_PUBLIC_ENDPOINT` |

Some web values are fixed at build time, not runtime: `FINDME_WEB_ORIGIN`, `FINDME_S3_PUBLIC_ENDPOINT` and `VITE_FINDME_OAUTH_PROVIDERS`. The Dockerfile takes them as build arguments, so rebuild the web image after changing them.

## Command reference

All commands run from the repository root.

| Task | Command |
|---|---|
| Install dependencies | `pnpm install` |
| Install the Playwright Chromium browser | `pnpm --filter @findme/web exec playwright install chromium` |
| Full dev: infra in Docker, apps native with hot reload | `pnpm dev` |
| Everything in containers | `pnpm dev:docker` |
| One service and its dependencies | `pnpm dev --filter=@findme/svc-<name>...` |
| Infrastructure only | `pnpm infra:up` / `infra:down` / `infra:logs` / `infra:ps` |
| Stop the container stack | `docker compose --profile all down` |
| Bundle specs and generate Go/TS code, proto and sqlc | `pnpm gen` |
| Build everything | `pnpm build` |
| Lint / typecheck / unit tests | `pnpm lint` / `pnpm typecheck` / `pnpm test` |
| End-to-end tests (Playwright) | `pnpm test:e2e` |
| Migrate / seed / reset the database | `pnpm db:migrate` / `db:seed` / `db:reset` |
| Check every migration Down and Up | `pnpm db:roundtrip` |
| Generate the dev JWT key | `pnpm keys:dev` |
| Security scan (govulncheck, audit, Trivy) | `pnpm security:scan` |
| Perf seed / tokens / k6 / Lighthouse | `pnpm --filter @findme/perf seed` / `tokens` / `k6` / `lighthouse` |

Every service binary supports `serve`, `migrate up|down|status`, `seed` and `healthcheck`. For example:

```bash
go run ./services/job/cmd/job migrate status
go run ./services/job/cmd/job seed
```

The auth service also has an `admin create` command.

## Development workflow

The project is developed in vertical slices. One slice is one branch and one pull request (see [AGENTS.md](AGENTS.md)):

1. **Contract.** Edit only this slice's OpenAPI, proto, event or WebSocket files, then run `pnpm gen`. The generated contract code must compile; handlers are implemented in the later steps.
2. **Tests.** Write tests named after the requirement (`TC-<DOMAIN>-<FR>`), and make them fail before implementing.
3. **Migration.** Create a goose migration with a working Down section, then sqlc queries.
4. **Backend.** domain → app (use cases and ports) → adapters → transport.
5. **Frontend.** Routes, feature components, Zod schemas mirroring the contract, query hooks, all mandatory UI states, and `id`/`en` messages.
6. **Seeds.** Add `services/<svc>/seeds/<slice>.sql`.
7. **Verify.** Run codegen, lint, typecheck, tests, integration tests, and the slice's e2e specs. Update traceability and TODO checkboxes.
8. **Docs.** Keep the specification in `ai_docs/` in sync with any decision change.

### Contracts and code generation

```bash
pnpm gen
```

The command bundles the OpenAPI documents with Redocly, generates Go handlers with oapi-codegen and the TypeScript client with openapi-typescript, generates Go protobuf code with buf, and runs sqlc for every service.

Generated paths (`**/gen/**`, `**/sqlc/**`, `apps/web/src/lib/api/schema.d.ts`, `packages/contracts-go`) are never edited by hand. Change the source contract and regenerate.

Source-of-truth precedence when documents disagree: **ADRs → SRS → machine contracts (`contracts/`) → ERD → TDD → API.md → TODO.md**.

### Database changes

```bash
cd services/<svc>
go tool goose -dir migrations create <name> sql
```

Write both Up and Down. Migrations are kept backward compatible for one release (expand → migrate → contract). SQL lives in sqlc query files; there is no ORM and no string-built SQL.

## Testing

| Layer | Command | Notes |
|---|---|---|
| Web unit and component | `pnpm --filter @findme/web test` | Vitest in Node and Chromium browser mode, plus the bundle-budget check |
| Go unit | `cd services/<svc>; go test -race ./...` | Run one requirement with `-run TC-JOB-331` |
| Go integration | `cd services/<svc>; go test -race -tags=integration ./...` | testcontainers; Docker must be running |
| End-to-end | `pnpm test:e2e` | Stack must be running; the UI projects build and preview the web app themselves |
| Single e2e test | `pnpm test:e2e -g TC-JOB-331` | Selects by test title |
| Migration round-trip | `pnpm db:roundtrip` | Down then Up for all eight services, then seeds |
| Security scans | `pnpm security:scan` | Docker images and pinned Go tools; `.trivyignore` entries need a reason and expiry |
| Performance (k6, Lighthouse) | `pnpm --filter @findme/perf k6` / `lighthouse` | Seed the perf dataset first; see ADR-0035 |

Run `pnpm gen` at least once before the e2e suite: the `security` project reads the bundled spec at `contracts/openapi/dist/findme.yaml`, and the web build uses the generated types. `pnpm dev` runs codegen automatically. Seed the database first; `pnpm db:reset` is the reproducible starting point for the full suite.

The Playwright configuration has these projects:

- `chromium` and `mobile` — UI tests against the static build, no backend.
- `stack` — journeys against the running gateway (`E2E_STACK_URL`, default `http://localhost:8080`) and Mailpit.
- `journeys` and `journeys-mobile` — full role journeys on desktop and mobile viewports.
- `mobile-320` — the narrowest supported layout (320 × 640) and an overflow sweep.
- `vitals` — Core Web Vitals under a 4× CPU slowdown, run serially after `stack`.
- `security` — the Q2 security gate, one worker, after the journeys.

The full local suite sends everything from one IP. Raise the gateway limits to `FINDME_GATEWAY_RATELIMIT_AVERAGE=3000` and `FINDME_GATEWAY_RATELIMIT_BURST=1000`, and run with `--workers=2` (the e2e guide in ADR-0033). Keep `300/100` for normal development. Rebuild every service image from the branch under test before a stack run; seeds are embedded in the images.

On Windows, testcontainers needs Ryuk disabled and serial packages:

```powershell
$env:TESTCONTAINERS_RYUK_DISABLED = "true"
cd services/job
go test -race -tags=integration -p 1 ./...
```

## Project status

| Area | Status |
|---|---|
| Foundation (F0–F3) | Done |
| Feature slices (S1–S20) | Done and merged |
| Q1 — journeys and contract conformance | Done |
| Q2 — security gate | Done (ADR-0034 remains Proposed for owner review) |
| Q3 — performance and accessibility | **Partial**: k6 read/search/write/WebSocket runs pass; AI latency was measured with the stub provider only; the 200-applicant apply burst is above its 500 ms target; the job-detail Lighthouse LCP is above 2.5 s on slow 4G; and the final accessibility re-run is still open |
| U1–U7 — FINDME Expressive UI | Done and merged (bundle budget locked at JS ≤ 903.7 KB gzip, CSS ≤ 38.2 KB gzip) |
| Q4 — owner UAT | Not started |
| D1 — production build artifacts | Not started |
| D2 — Coolify deployment | Not started |

The latest `main` CI run was green on 2026-12-02. Detailed state, decisions and known limitations live in [`ai_docs/CURRENT_STATE.md`](ai_docs/CURRENT_STATE.md) and the session archives in [`ai_docs/steps_done/`](ai_docs/steps_done/).

## CI/CD and deployment

- CI runs on pushes to `main` and on manual dispatch, not on pull requests (owner decision). Local verification, including integration tests, is the gate before merging.
- The `ci` job lints contracts (`buf`, Redocly, JSON Schema), checks generated-code drift, runs lint/typecheck/unit/build, Go integration tests and the image security scan.
- The e2e suite runs only in a manual workflow run. Release images and the Coolify deployment are the D1–D2 slices and are not implemented yet.

## Troubleshooting

**`pnpm dev` stops at startup and names missing variables.** Copy the template first: `cp .env.example .env`. Native services read the root `.env` and refuse to start without it.

**Postgres reports a missing role or a wrong password.** The data volume was created with different role passwords. For local development only, recreate it (this deletes all local dev data):

```bash
pnpm infra:down
docker compose --profile infra down -v
pnpm infra:up
pnpm db:migrate
pnpm db:seed
```

**A port is already in use.** Check `pnpm infra:ps` and `docker compose ps`, stop the other stack, or change the port in `.env`. The default ports are listed in [Prerequisites](#prerequisites) and [Local URLs and ports](#local-urls-and-ports).

**`golangci-lint: command not found` or a version error.** Install version 2.15.0, the version CI uses, and make sure `$(go env GOPATH)/bin` is on `PATH`. The other Go tools are managed by `go tool`.

**Playwright reports a missing browser.** Install Chromium once: `pnpm --filter @findme/web exec playwright install chromium`.

**`429` during sign-in or e2e.** Login and registration are limited to 10 attempts per minute per IP. Wait for `Retry-After`, or for a full local e2e run raise the gateway limit as described in [Testing](#testing) and use `--workers=2`.

**Gateway returns `502` after switching between native and container mode.** Traefik was created with the wrong `FINDME_UPSTREAM`. `pnpm dev` expects `FINDME_UPSTREAM=host` (Vite on `127.0.0.1:5173`); `pnpm dev:docker` forces `docker`. Recreate the Traefik container after switching.

**Docker Desktop port forwarding is stuck.** If requests to Traefik, Mailpit or Garage fail with connection reset or `curl` code `000`, recreate those containers:

```bash
# bash, Git Bash or WSL
FINDME_UPSTREAM=docker docker compose --profile all up -d --force-recreate --no-deps traefik mailpit garage
```

```powershell
# PowerShell
$env:FINDME_UPSTREAM = "docker"
docker compose --profile all up -d --force-recreate --no-deps traefik mailpit garage
```

**`garage-init` exited before creating the buckets.** The one-shot container installs `curl`, `jq` and `openssl` at start and can fail on a network hiccup. Rerun it with `docker compose --profile infra up garage-init` (or `--profile all`).

**Payment webhooks fail locally.** Leave `FINDME_PAYMENT_XENDIT_CALLBACK_TOKEN=dev-xendit-callback-token` when `PAYMENT_PROVIDER=stub`, or set the real token when using Xendit.

**Vitest browser mode cannot bind its default port.** Some machines reject the default port. Point `browser.api.port` at a free port in a local config; do not commit the override.

**A consumer cannot start.** Consumers wait for their producer's JetStream stream. Start the producing service first; the consumer retries with backoff until the stream exists.

## Documentation

- [`ai_docs/README.md`](ai_docs/README.md) — index of the specification and source-of-truth precedence.
- [`ai_docs/SRS.md`](ai_docs/SRS.md) — functional and non-functional requirements.
- [`ai_docs/TDD.md`](ai_docs/TDD.md) — architecture, communication, security, frontend, data, toolchain, local dev, testing, CI/CD.
- [`ai_docs/ERD.md`](ai_docs/ERD.md) — schemas, tables, constraints, indexes and retention.
- [`ai_docs/API.md`](ai_docs/API.md) — human-readable REST, WebSocket, gRPC and event reference.
- [`ai_docs/TODO.md`](ai_docs/TODO.md) — the work slices and their checkboxes.
- [`ai_docs/TRACEABILITY.md`](ai_docs/TRACEABILITY.md) — requirement → slice → test → status.
- [`ai_docs/adr/`](ai_docs/adr/) — Architecture Decision Records.
- [`ai_docs/CURRENT_STATE.md`](ai_docs/CURRENT_STATE.md) — what the last session did and what is open.
- [`AGENTS.md`](AGENTS.md) — contributor and AI-agent rules: workflow, architecture, Definition of Done.

## Contributing

- Read [`AGENTS.md`](AGENTS.md) before touching code.
- Work on one slice at a time. Branch name: `slice/<id>-<short-name>`.
- Follow the contract-first workflow and keep generated code out of manual edits.
- Write tests from the requirement and the contract, never from the implementation. A failing test is fixed in the code, not weakened.
- Use Conventional Commits with the slice and requirement in the scope, for example `feat(job): S6 publish job with entitlement reservation [FR-304, FR-522]`.
- Do not commit to `main` directly. Ask the owner before pushing a slice branch and opening its pull request.
- Run the relevant verification locally; CI on `main` is not a substitute for the pre-merge gate.

## License

Proprietary. Copyright © 2026 Skirja. All rights reserved. See [LICENSE](LICENSE) and [NOTICE](NOTICE) for third-party attributions.
