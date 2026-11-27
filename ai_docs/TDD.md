# FINDME — Technical Design Document (TDD)

| | |
|---|---|
| Version | 1.0 |
| Date | 2026-11-06 |
| Owner | Muhammad Irza Arifin |
| Status | Baseline for implementation |
| Related | [SRS](SRS.md) · [ERD](ERD.md) · [API](API.md) · [ADRs](adr/) · [TODO](TODO.md) · [Traceability](TRACEABILITY.md) |

This document describes **how** FINDME is built: runtime architecture, service boundaries, communication, security flows, repository layout, toolchain, local development, testing, CI/CD and deployment. *What* the system must do lives in the [SRS](SRS.md). Every non-obvious choice links to an ADR.

---

## 1. System context

FINDME is a web job portal for internships and entry-level jobs in Indonesia with four roles: **seeker**, **employer** (company organization member), **campus** (campus organization member) and **admin**.

```mermaid
graph TB
    subgraph Users
        SEEKER[Seeker]
        EMPLOYER[Employer]
        CAMPUS[Campus staff]
        ADMIN[Admin]
    end

    subgraph Edge
        TRAEFIK["Traefik gateway<br/>routing · TLS · rate limit · headers"]
    end

    WEB["Web app (static)<br/>SvelteKit + adapter-static"]

    subgraph Services["Go microservices"]
        AUTH[Auth]
        USER[User]
        JOB[Job]
        CHAT[Chat]
        PAY[Payment]
        AI[AI]
        ADM[Admin]
        NOTIF[Notification]
    end

    subgraph Data
        PG[("PostgreSQL 18<br/>schema per service")]
        REDIS[("Redis protocol (Valkey)<br/>cache · presence · tickets")]
        NATS[("NATS JetStream<br/>domain events")]
        S3[("Garage<br/>S3 object storage")]
    end

    subgraph External
        OAUTH[Google / LinkedIn OAuth]
        XENDIT[Xendit Payments v3]
        BREVO[Brevo email]
        LLM[OpenAI-compatible LLM]
    end

    SEEKER & EMPLOYER & CAMPUS & ADMIN --> TRAEFIK
    TRAEFIK -->|"/"| WEB
    TRAEFIK -->|"/api/v1/*"| Services
    TRAEFIK -->|"/ws"| CHAT
    Services --> PG
    AUTH & JOB & CHAT & NOTIF --> REDIS
    Services <--> NATS
    USER & JOB & CHAT & AI --> S3
    AUTH --> OAUTH
    PAY --> XENDIT
    NOTIF --> BREVO
    AI --> LLM
```

Everything is served from **one origin**. The browser loads static files from `/` and calls the API at `/api/v1/...` and the WebSocket at `/ws`. Because the origin is the same, CORS is unnecessary and the refresh cookie can be `SameSite=Strict`.

---

## 2. Architectural principles

1. **Microservices with strict ownership** ([ADR-0001](adr/0001-microservices-architecture.md)). There are 8 services. Each one owns its schema, its contracts and its behaviour.
2. **Contract first** ([ADR-0005](adr/0005-chi-and-openapi-first.md), [ADR-0006](adr/0006-grpc-with-buf.md), [ADR-0007](adr/0007-nats-jetstream-events.md)). OpenAPI, Protobuf and event/WebSocket JSON Schemas are written before code. Server stubs and clients are generated from them.
3. **Test first** ([ADR-0018](adr/0018-test-first-strategy.md)). Tests derive from SRS acceptance criteria and contracts, never from implementation.
4. **Layered (clean) services.** Dependencies point inward: transport → application → domain. Adapters implement ports declared by the application layer.
5. **No speculative infrastructure.** Kubernetes, service mesh, Kafka, a second broker, CQRS/event sourcing, saga orchestrators, a vector DB, an external search engine and a shared business-logic library all need a demonstrated requirement first.

---

## 3. Services

| Service | HTTP port | gRPC port | Schema | Responsibility |
|---|---|---|---|---|
| **Auth** | 8001 | 9001 | `auth` | Registration, login, OAuth (Google, LinkedIn), JWT issuing + JWKS, refresh-token rotation, password reset, email verification, account state (suspend/ban/restore/delete), RBAC claims |
| **User** | 8002 | 9002 | `user_profile` | Seeker profile, education, experience, skills, resumes (upload + parse), portfolio, video CV, student affiliation + campus verification |
| **Job** | 8003 | 9003 | `job` | Organizations (`company` \| `campus`), members, jobs, applications/ATS pipeline, applicant search projection, saved jobs, saved searches + alerts, talent pool/invites, company reviews, analytics, sitemap |
| **Chat** | 8004 | — | `chat` | Conversations, messages, attachments, read receipts, presence, WebSocket gateway |
| **Payment** | 8005 | 9005 | `payment` | Plans, subscriptions, free trial, pay-per-post credits, invoices, Xendit Payment Requests + webhooks, job-publish entitlements |
| **AI** | 8006 | — | `ai` | Job recommendations, resume ATS analysis, career guide, skill assessments + badges, job-description generation |
| **Admin** | 8007 | — | `admin` | User administration, organization verification, job/review moderation, reports, CMS/blog, platform analytics |
| **Notification** | 8008 | 9008 | `notification` | In-app notifications, email (Brevo), transactional email RPC (verification/reset/invite links), preferences, delivery log |

Only services that **provide** gRPC RPCs expose a gRPC port. gRPC ports are reachable on the internal Docker network only and are never routed by Traefik.

Each service also exposes `GET /healthz` (liveness) and `GET /readyz` (readiness) on its HTTP port. `/readyz` checks only the dependencies the service actually uses: Postgres and Redis for every service, plus NATS for every service except Admin (which neither produces nor consumes events). These paths are not routed publicly. The shared entrypoint `go-kit/service` gives every binary the subcommands `serve`, `migrate up|down|reset|status` (`reset` runs every Down section back to an empty schema, dev and CI only, and refuses to run without `--confirm=<schema>` naming the service's own schema, Q1 [ADR-0033](adr/0033-e2e-journeys-and-contract-conformance.md)), `seed` and `healthcheck`, and `service.Run` holds the common wiring (Postgres, Redis, NATS streams, outbox dispatcher, processed_events retention, HTTP, gRPC). A service passes a `service.Spec`; slices add gRPC services and consumers through its `Setup` hook.

### 3.1 Internal layout of a service

```
services/<name>/
├── cmd/<name>/main.go              # wiring only: config → adapters → app → transports
├── internal/
│   ├── config/                     # env parsing + validation
│   ├── domain/                     # entities, value objects, domain errors (no I/O imports)
│   ├── app/                        # use cases; declares ports (interfaces) it needs
│   ├── transport/
│   │   ├── http/                   # chi router, strict-server handlers, middleware
│   │   │   └── gen/                # oapi-codegen output (generated, committed)
│   │   ├── grpc/                   # gRPC server implementation (providers only)
│   │   └── events/                 # NATS consumers → app use cases
│   └── adapter/
│       ├── postgres/
│       │   ├── queries/*.sql       # sqlc input
│       │   └── sqlc/               # sqlc output (generated, committed)
│       ├── outbox/                 # outbox writer (in-tx) + dispatcher
│       ├── grpcclient/             # clients for other services
│       └── <external>/             # redis, s3, xendit, brevo, llm, oauth …
├── migrations/                     # goose SQL migrations, embedded with go:embed
├── sqlc.yaml
├── oapi-codegen.yaml
├── Dockerfile
├── package.json                    # turbo task wrappers (dev/build/test/lint/gen)
└── go.mod
```

Rules:
- `domain` imports nothing from `app`, `transport` or `adapter`.
- `app` depends only on `domain` and its own port interfaces.
- A service never imports another service's `internal/`. Go enforces this because each service is a separate module.
- Only generated contract code (`packages/contracts-go`) and non-business utilities (`packages/go-kit`) are shared.

---

## 4. Communication

### 4.1 Overview

| Path | Protocol | Contract | Auth |
|---|---|---|---|
| Browser → service | REST/JSON over HTTPS via Traefik | `contracts/openapi` | none (public) or Bearer access JWT |
| Browser → Chat realtime | WebSocket `/ws` via Traefik | `contracts/websocket/v1` | one-time ticket |
| Service → service (sync) | gRPC (HTTP/2, internal network) | `contracts/proto` | service token + caller allowlist ([ADR-0006](adr/0006-grpc-with-buf.md)) |
| Service → service (async) | NATS JetStream, CloudEvents JSON | `contracts/events` | NATS user per service, with per-subject publish permissions (`infra/nats/nats.conf`, §4.3) |
| Xendit → Payment | HTTPS webhook `/webhooks/xendit` | `contracts/openapi/payment.yaml` | `x-callback-token` + `webhook-id` |

### 4.2 gRPC (synchronous)

Use gRPC only when the caller **needs an answer now**. Prefer events for everything else.

| Caller → Provider | RPCs | Purpose (FR) |
|---|---|---|
| Job → User | `GetUserProfile`, `GetApplicationResume`, `CheckCampusAudienceAccess`, `ListCampusStudentIDs`, `GetSkills` | apply snapshot (FR-209, FR-331, FR-332, FR-341); campus-only visibility (FR-802); campus statistics (FR-801, FR-805); skills of a job posting, checked on write and named on read (FR-301; S6) |
| AI → User | `GetUserProfile`, `GetResumeForAnalysis`, `MarkUserSkillVerified`, `GetSkills`, `CheckCampusAudienceAccess` | recommendations, ATS analysis (FR-611), assessment result (FR-635); names of recommended jobs' skills (FR-604) and the seeker's verified campuses for campus-only recommendations (FR-601; S13, ADR-0025) |
| Chat → User | `GetUserSummaries` (batch name + avatar + role, cached 10 min) | conversation participants and the recipient's role (FR-402, FR-403; S11) |
| Admin → User | `GetUserSummaries` (batch) | label of a report's user target (FR-714, FR-715; U6, H-11) |
| AI → Job | `ListActiveJobs`, `GetApplications`, `GetJobSummaries` (batch), `GetOrganizationSummaries` (batch) | matching input; excludes jobs already applied to (FR-601); drops cached jobs that are no longer active and shows the organization of recommended jobs (FR-601, FR-606; S13, ADR-0025) |
| Chat → Job | `GetOrganizationSummaries` (batch), `GetJobSummaries` (batch), `GetMemberOrganization` | employer participant display, the job context and the employer's company (FR-402, FR-403; S11, ADR-0023) |
| User → Job | `GetOrganizationSummaries`, `GetMemberOrganization` | the campus of a student affiliation exists and is a campus, its name; the deciding user's campus (FR-801, FR-803, FR-804; S10, ADR-0022) |
| Payment → Job | `GetOrganizationBillingInfo`, `GetMemberOrganization` | invoice data and billing contact; the caller's organization and billing permission (FR-502, FR-508; S5) |
| Job → Payment | `ReserveJobPublishEntitlement`, `CommitJobPublishEntitlement`, `ReleaseJobPublishEntitlement`, `GetOrganizationEntitlements` (read fresh for the job-posting gates, S6) | quota hold before publish (FR-522); plan feature gates (FR-307, FR-308, FR-363, FR-514) |
| Auth → Notification | `SendTransactionalEmail` | verification and reset links (FR-103, FR-111); one-time tokens never travel through NATS |
| Job → Notification | `SendTransactionalEmail` | organization member invitations (FR-226) |
| Admin → Auth | `GetAllUsers`, `GetUser`, `SuspendUser`, `BanUser`, `RestoreUser`, `DeleteUser`, `GetDailyStats` | FR-701–FR-707, FR-722 |
| Admin → Job | `GetAllJobs`, `ListOrganizationsForAdmin`, `ModerateJob`, `ReviewOrganization`, `ListCompanyReviewsForModeration`, `ModerateCompanyReview`, `GetDailyStats`, `GetJobSummaries` (batch), `GetOrganizationSummaries` (batch) | FR-708–FR-713, FR-1104, FR-722; label and link of a report's job or organization target (FR-714, FR-715; U6, H-11) |
| Admin → Payment | `GetAllSubscriptions`, `GetAllTransactions`, `GetAllPlans`, `CreatePlan`, `UpdatePlan`, `DeletePlan`, `GetDailyStats` (`PaymentAdminService`, S18, ADR-0030 §7) | FR-701, FR-717–FR-719, FR-722 |

This table is an **allowlist**. A provider rejects any caller/RPC pair that is not listed:

| Situation | gRPC status |
|---|---|
| Missing or invalid service token | `Unauthenticated` |
| Valid service, RPC not in its allowlist | `PermissionDenied` |
| Actor context missing, not permitted, or resource outside scope (existence not leaked) | `PermissionDenied` |
| Malformed context/arguments | `InvalidArgument` |
| Resource visible to caller but absent | `NotFound` |

Every RPC carries the actor/resource context declared in its `.proto` (for example `actor_user_id`, `organization_id`). The provider still runs its own ownership and permission checks. Deadlines are mandatory: the default is 2 s, set by the caller. Retries are only allowed for idempotent RPCs.

**Service tokens (owner decision 2026-11-07).** A caller sends its own token from `FINDME_<SVC>_SERVICE_TOKEN`. A provider reads `FINDME_<SVC>_GRPC_CALLER_TOKENS="caller:token,..."`, maps the presented token to a caller name with a constant-time comparison, and then checks the per-RPC allowlist kept in code (`grpcAllowlist` in `cmd/<svc>`). The variable is per service rather than one shared `FINDME_SERVICE_TOKEN`, because natively run services (`pnpm dev`) share one environment. Clients dial `FINDME_<SVC>_GRPC_ADDR`; providers listen on `FINDME_<SVC>_GRPC_PORT`. Implemented by `go-kit/grpcx`: unary **and** streaming RPCs pass through the same recover → authenticate → allowlist → log chain (rejected calls are logged at warn, tokens never), and the client propagates `x-request-id` and `traceparent`.

Chat, AI and Admin **provide** no gRPC API; they are clients only. Admin builds its dashboard and `platform_stats` from the `GetDailyStats` RPCs and never reads other schemas. It labels report targets (U6, H-11) by calling `GetJobSummaries`, `GetOrganizationSummaries` and `GetUserSummaries` once per target type for each page of reports; a failed lookup marks those rows `unavailable` instead of failing the list, and message and company review targets are not looked up (`generic`). The moderation log shows each admin's email masked (`b***@example.com`) from Auth `GetUser`, and its `admin_email` filter resolves through Auth `GetAllUsers` (role `admin`). Its stats aggregator (S18, ADR-0030 §4) runs in the Admin process every `FINDME_ADMIN_STATS_INTERVAL` (default `1h`, first run at start) for today and yesterday (UTC) and upserts one `platform_stats` row per date; a run where one of the three RPCs fails writes nothing for that date. The scheduled run calls the RPCs with the nil UUID as the acting admin, which Auth, Job and Payment accept for `GetDailyStats` only because the caller allowlist admits Admin alone.

### 4.3 Events (asynchronous)

- **Broker:** NATS JetStream. One stream per producing service (`FINDME_AUTH`, `FINDME_USER`, `FINDME_JOB`, `FINDME_PAYMENT`, `FINDME_AI`, `FINDME_CHAT`), with subjects `findme.<aggregate>.<action>.v1`. The producer creates its stream at startup, idempotently (`CreateOrUpdateStream`): file storage, 1 replica, `max_age` 7 days, duplicate window 2 minutes. Streams list exact subjects where aggregates are shared (`FINDME_AUTH` holds `findme.auth.>`, `findme.user.registered.v1` and `findme.user.deleted.v1`; `FINDME_USER` holds `findme.user.skill_profile_updated.v1` and `findme.user.talent_profile_updated.v1`) so no two streams overlap.
- **Envelope:** CloudEvents 1.0 structured JSON. `id` is a UUIDv7 that stays stable across retries, `source` is `findme/<service>`, `type` equals the subject, and `data` is validated against JSON Schema 2020-12 in `contracts/events`.
- **Publishing:** always through the **transactional outbox**. The domain change and the `<schema>.outbox_events` row are written in the same DB transaction. A dispatcher goroutine publishes with `Nats-Msg-Id = event id` (JetStream deduplication) and marks the row sent.
- **Consuming:** durable pull consumers named `<svc>-<purpose>` with explicit ack, `AckWait` 30 s and a budget of 5 deliveries. The budget is enforced by `go-kit/natsx`, not by the server (the server-side consumer has no `MaxDeliver` limit), so a message whose dead-lettering fails is retried instead of dropped. A panicking handler is recovered, its transaction rolled back, and the delivery counted as a failure. Handlers are idempotent through `<schema>.processed_events` (PK `(consumer, event_id)`, ERD §13.2), inserted in the same transaction as the side effect. A failed delivery is redelivered after 1 s, 5 s, 30 s and 2 min; after the 5th delivery, or at once for an undecodable/permanent failure, the message goes to the dead-letter subject `findme.dlq.<consumer>` in the shared stream `FINDME_DLQ` (`max_age` 14 days, created by every consuming service). Implemented by `go-kit/outbox` and `go-kit/natsx` (owner decision 2026-11-07).
- **Notification delivery (S4):** Notification consumes `FINDME_AUTH` with one durable `notification-contacts` (`user.registered`, `user.deleted`, so a deletion follows its registration) and one durable per other producer stream. A consumer writes the in-app row and a `queued` `email_logs` row in the event's transaction; an in-process email worker sends due rows (5 s poll, 2-min lease, `SKIP LOCKED`) through Brevo or SMTP and retries with backoff (API §11.2). A new durable starts at the beginning of its stream, so a first deployment welcomes the accounts of the last 7 days (`max_age`). Notification retries creating a consumer with backoff (1 s doubling to 30 s) until the producer's stream exists, so the services can start in any order. Deleting an account also fails the emails still queued to its contact and leaves a 30-day tombstone (`erased_users`), so late or redelivered events about that user re-create nothing. The bell polls every 3 s for 30 s after a sign-in or registration, so the welcome shows within seconds.
- **NATS users:** one per service except Admin. A producer may publish only its own subjects and manage only its own stream. A consumer may create, inspect, pull from and ack consumers only on the streams of its consume catalog (the table below), create `FINDME_DLQ` and publish to `findme.dlq.>`. Nobody may delete streams or consumers. Everyone receives replies on `_INBOX.>`. Passwords: `FINDME_NATS_<SVC>_PASSWORD`. Granularity is per stream: NATS wildcards match whole tokens, so a durable-name prefix cannot be enforced.

| Subject | Producer | Consumers |
|---|---|---|
| `findme.user.registered.v1` | Auth | User (create profile), Notification (contact projection, welcome) |
| `findme.user.deleted.v1` | Auth | User, Job, Chat, AI, Notification, Payment (anonymize/erase per retention) |
| `findme.auth.session_revoked.v1` | Auth | Chat (close WebSocket connections of that `sid`) |
| `findme.user.skill_profile_updated.v1` | User | Job (applicant projection) |
| `findme.user.talent_profile_updated.v1` | User | Job (talent pool projection, S16, ADR-0028) |
| `findme.job.posted.v1` | Job | AI (recommendation refresh), Job alert matcher |
| `findme.job.alert_triggered.v1` | Job | Notification |
| `findme.application.submitted.v1` | Job | Notification |
| `findme.application.status_changed.v1` | Job | Notification |
| `findme.organization.verification_updated.v1` | Job | Notification |
| `findme.job.moderated.v1` | Job | Notification (S17, ADR-0029) |
| `findme.resume.analysis_completed.v1` | AI | Job (applicant projection) |
| `findme.skill.badge_issued.v1` | AI | Job (applicant projection) |
| `findme.payment.completed.v1` | Payment | Notification |
| `findme.subscription.expiring.v1` | Payment | Notification |
| `findme.subscription.expired.v1` | Payment | Notification, Job (unfeature listings) |
| `findme.message.unread.v1` | Chat | Notification |

The full payload catalog is in [API §Events](API.md).

### 4.4 Versioning

- REST: `/api/v1`. A breaking change creates `/api/v2` and both run in parallel until clients migrate.
- Protobuf: package `findme.<service>.v1`. A breaking change creates `.v2`, and `buf breaking` runs in CI against `main`.
- Events and WebSocket: a breaking change gets a new `.v2` subject or schema, and producers dual-publish during migration.

### 4.5 REST conventions (summary — full detail in [API](API.md))

- JSON uses `snake_case`. IDs are UUIDv7 strings. Timestamps are RFC 3339 UTC.
- Success envelope: `{ "success": true, "data": …, "meta"?: { pagination } }`.
- Error envelope: `{ "success": false, "message": "...", "error": { "code": "..." }, "errors"?: [{ "field", "code", "message" }] }`.
- Status codes: `400` for malformed syntax or encoding, `422` for semantic validation failures, `401` for unauthenticated, `403` for forbidden, `404`, `409` for conflicts, `429` with `Retry-After`.
- Pagination: cursor-based for feeds and search, page/limit for admin tables (per endpoint in OpenAPI).
- Idempotency: payment and apply mutations accept an `Idempotency-Key` header.

---

## 5. Security design

### 5.1 Authentication ([ADR-0009](adr/0009-auth-tokens.md))

- **Access token:** RS256 JWT with a 15-minute lifetime. Claims are `iss=findme-auth`, `aud=findme-api`, plus `sub`, `sid`, `role`, `iat`, `nbf`, `exp`, `jti`. The access token is held in memory in the SPA only, never in `localStorage`.
- **JWKS:** `GET /.well-known/jwks.json`, served by Auth through Traefik. Each service verifies tokens **locally** with `packages/go-kit/authjwt` (cached JWKS refreshed on unknown `kid`), so there is no per-request call to Auth. Keys rotate with overlapping `kid`s: the `kid` is the RFC 7638 thumbprint, `FINDME_AUTH_JWT_PRIVATE_KEY_PATH` signs and the optional `FINDME_AUTH_JWT_PREVIOUS_KEY_PATH` stays in the JWKS until its tokens expired (procedure in `services/auth/README.md`).
- **Refresh token:** opaque, 256-bit random, lifetime 7 days. Sent only as the cookie `__Host-findme_rt` (`HttpOnly; Secure; SameSite=Strict; Path=/`). The database stores only its SHA-256 hash. Each refresh **consumes** the token and issues a successor in the same family within one transaction (`SELECT … FOR UPDATE`). Reusing a consumed token revokes the whole family (RFC 9700), except within 10 s of its rotation, which is a concurrent refresh from another tab of the same browser: `409 REFRESH_IN_PROGRESS`, nothing revoked, cookie untouched, and the SPA retries. One `auth.sessions` row per refresh token; the family ID is the session ID carried in `sid`, so it stays stable across rotations (owner decision 2026-11-09). Every revocation also sets `auth:revoked_sid:<sid>` in Redis for the access-token lifetime; Auth's own protected endpoints check it, other services may (`authjwt.WithRevocation`).
- **SPA bootstrap:** on load the app calls `POST /api/v1/auth/refresh`. A `200` restores the session; a `401` means anonymous.
- **Session hint:** `localStorage["findme.session.hint"] = "1"` while the browser has a signed-in session. It is set when the session becomes authenticated and removed whenever the session is cleared. It holds no token, id, email or role, is never sent to the server and grants nothing. It only tells a cold load whether the bootstrap is likely to find a session, so the shell holds a role-dependent frame and the API client holds public reads only for returning signed-in browsers (ADR-0037, *Amendment U3*).
- **Logout:** revokes the session identified by the JWT `sid` and clears the cookie.
- **Sessions:** `GET /auth/sessions`, `DELETE /auth/sessions/{id}` and `POST /auth/sessions/revoke-all` (all other sessions) deliver FR-119/FR-120. Reset password revokes every session; change password revokes every other session.
- **OAuth (Google, LinkedIn):** authorization code flow, redirect-based so it fits the SPA.
  1. `GET /api/v1/auth/oauth/{provider}?role=…&next=…&age_confirmed=…` stores a random `state` in Redis (300 s, single use, keyed by its hash, together with the role, next path, age confirmation, the hash of the binding value and the PKCE verifier). It sets the binding cookie `__Host-findme_oauth` (`HttpOnly; Secure; SameSite=Lax`, 300 s) and redirects with `302` to the provider.
  2. The callback validates the state and the cookie **before** the code exchange. It then finds or creates the user, using the stored role for a first login (default `seeker`), sets the refresh cookie, and redirects with `302` to the web route `/oauth/callback?next=…`.
  3. The SPA then calls `/auth/refresh`.
  4. On any error the callback redirects to `/login?error=<code>`.
- **Transactional emails** (verification, reset, invites) are sent through the Notification `SendTransactionalEmail` RPC, so one-time tokens never enter the event stream.
- **Age and consent:** registration (email or first OAuth sign-up) requires confirming the user is at least 17 and accepting the terms; Auth records `age_confirmed_at`, `terms_accepted_at`, `terms_version` and `consent_ip` (SRS C18, LEG-04).
- **Passwords:** bcrypt, cost 12 (FR-118). Reset tokens are single use, hashed (SHA-256), and expire after 30 minutes; email verification tokens likewise, expiring after 24 hours. Login answers `401 INVALID_CREDENTIALS` for a wrong email or password alike; unverified users may log in.

```mermaid
sequenceDiagram
    participant SPA
    participant GW as Traefik
    participant AUTH as Auth
    participant DB as PostgreSQL
    SPA->>GW: POST /api/v1/auth/login {email,password}
    GW->>AUTH: forward (rate limit 10/min/IP)
    AUTH->>DB: verify user + bcrypt
    AUTH->>DB: INSERT session (refresh hash, family)
    AUTH-->>SPA: 200 {access_token} + Set-Cookie __Host-findme_rt
    Note over SPA: later, access token expires
    SPA->>GW: POST /api/v1/auth/refresh (cookie)
    GW->>AUTH: forward
    AUTH->>DB: BEGIN; SELECT session FOR UPDATE
    alt active token
        AUTH->>DB: consume + insert successor; COMMIT
        AUTH-->>SPA: 200 {access_token} + rotated cookie
    else consumed token replayed
        AUTH->>DB: revoke family; COMMIT
        AUTH-->>SPA: 401 + clear cookie
    end
```

### 5.2 Authorization

- Roles: `seeker`, `employer`, `campus`, `admin`. Organization membership roles are owned by Job (SRS FR-226): company `owner`/`hr`/`recruiter`, campus `owner`/`campus_admin`/`staff`. Owner and hr (company) or owner and campus_admin (campus) manage the profile, members and invitations; only the owner requests verification. A user belongs to at most one organization, of the type matching the account role (employer → company, campus → campus).
- **Every service enforces authorization itself** in its application layer. Traefik never makes authorization decisions.
- Public registration accepts only `seeker`, `employer` and `campus`. Admin accounts are created by the protected bootstrap command `auth admin create`.
- Reading a seeker profile (`GET /users/{id}`) requires the `seeker_profile:read` permission. Owner decision 2026-11-09 (S2): the permission **is the role** — employer, campus and admin readers have it; there is no permissions claim in the JWT and User owns no employer–seeker relationship data. Anonymous reads are `401`, seekers `403`. The response carries no contact data or files. Narrower rules (applicants only, talent pool) can be added by S8/S16.
- Campus-only jobs are visible only to seekers whose verified affiliation matches `audience_organization_id`. Job checks this through User `CheckCampusAudienceAccess`.

| Role | Auth | User | Job | Chat | Payment | AI | Admin |
|---|---|---|---|---|---|---|---|
| Guest | register, login | — | public listing/detail | — | view plans | — | — |
| Seeker | session | own profile CRUD | search, save, apply, review | with employers | — | all seeker AI | — |
| Employer | session | read seeker profile (permission) | org, jobs, applicants, talent pool | with seekers | subscribe, pay | job-description generation | — |
| Campus | session | read student profile (permission), verify affiliation | campus org, exclusive internships, stats | — | — | — | — |
| Admin | session | read/administer | moderate | — | manage plans | — | full |

### 5.3 Rate limiting

Two layers:
1. **Traefik** `ratelimit` middleware, coarse and per source IP, protects all of `/api` from floods.
2. **Service level** (`go-kit/ratelimit`, Redis sliding window). Every authenticated request to an operation without its own limit counts against a default of 100 req/min per user in each service (one bucket per user per service, ADR-0034); anonymous requests are limited per IP by Traefik. Login, register and forgot-password (per IP, in Auth), resend-verification and change-password (per user), and apply and quick-apply are limited to 10 req/min each. Limits are declared in the contract with the operation extension `x-rate-limit: {per: ip|user, limit, window, code?}` (`code` sets the 429 error code, ADR-0020) and enforced by `go-kit/ratelimit.SpecMiddleware`, one counter per operation. Rejections return `429` with `Retry-After` (seconds).

### 5.4 WebSocket

1. `POST /api/v1/chat/ws-ticket` (Bearer) → Chat stores `ws_ticket:<random>` = `{user_id, session_id, origin}` in Redis with `SET NX EX 30`.
2. Browser opens `wss://<host>/ws?ticket=…`. Chat consumes the ticket atomically (`GETDEL`), checks the `Origin` header against the bound origin and the allowlist, then upgrades the connection.
3. Every frame is authorized against the current conversation membership. Logout, revoke-all, ban/suspend or session expiry closes the connection: Chat consumes `findme.auth.session_revoked.v1` and also checks the `auth:revoked_sid:<sid>` marker on every frame.4. Frames use `{ "type", "request_id"?, "data" }` and are validated against `contracts/websocket/v1`.
5. Multi-instance fan-out uses Redis Pub/Sub on per-user channels `chat:user:<user_id>` (the server addresses both participants; ADR-0023 §12), and `chat:control` carries session closes. This is ephemeral. Durable history is always written to PostgreSQL first. Sockets live at most 15 minutes and are closed with code 4001 on session revocation; the client reconnects with a new ticket.
6. In-app notifications are **not** pushed over this socket. The SPA polls them (30 s refetch plus refetch on window focus).

### 5.5 Files

- Uploads go to Garage through **presigned PUT URLs** issued by the owning service after validating type and size. The service confirms the upload with a `HEAD` request and checks the magic bytes before persisting metadata; the bytes must be of the declared type that the presigned PUT was bound to (ADR-0034).
  - The service records each issued upload as a single-use ticket in Redis keyed by user and object key (10 minutes, ADR-0011), so confirm accepts only keys issued to the caller (S2). Confirm reads the ticket, checks the object, moves it from the staging prefix `<svc>/upload/<kind>/` (`user/upload/`, S2; `job/upload/` for organization logos and photos, S3) to its final key `<svc>/<kind>/` (server-side copy), and only then consumes the ticket; a transient storage error keeps both, so the client can retry.
  - A bucket lifecycle rule (set by `garage-init`) expires objects under `user/upload/` and `job/upload/` after one day, so presigned uploads that are never confirmed, or are rejected, do not accumulate.
  - Presigned GET URLs handed to other services over gRPC (`GetApplicationResume`, `GetResumeForAnalysis`) are signed for `FINDME_S3_ENDPOINT`, the host services reach (`s3x.PresignGetInternal`); only browser URLs use the public endpoint.
  - Presigned URLs are signed for `FINDME_S3_PUBLIC_ENDPOINT`, the host browsers reach (dev: `http://localhost:3900`); services talk to `FINDME_S3_ENDPOINT`. The buckets browsers touch (`findme-media`, `findme-resumes`, `findme-video`) get a CORS rule for `FINDME_S3_CORS_ORIGINS`, set by `garage-init`.
- Limits: resume PDF/DOCX ≤ 5 MB; avatar and organization logo ≤ 2 MB; organization photos ≤ 5 MB each, at most 10; video CV ≤ 50 MB (per SRS).
- Downloads use short-lived presigned GET URLs issued after an ownership check.
- Buckets: `findme-resumes`, `findme-media`, `findme-chat`, `findme-video`. All are private. Public images are served through presigned or cached URLs.

### 5.6 Other controls

- Security headers are set by a Traefik middleware: HSTS (sent on HTTPS only), `X-Frame-Options: DENY`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, and `Content-Security-Policy` (ADR-0034). API, webhook and SEO responses get `default-src 'none'; frame-ancestors 'none'`. Pages get their policy from SvelteKit (`kit.csp`, hash mode) as a `<meta>` tag in every prerendered page and the SPA fallback: scripts only from `'self'` plus the hashes of SvelteKit's own inline scripts (no inline script, no eval), images/media/connections also from the object storage origin (`FINDME_S3_PUBLIC_ENDPOINT` at build time); Traefik adds `frame-ancestors 'none'`, which a `<meta>` policy cannot carry. The Xendit checkout is a top-level navigation and needs no allowance.
- Access logs never contain request paths with their query strings (one-time tokens, tickets, OAuth codes): Traefik writes a JSON access log without `RequestPath`, and Garage runs at log level `warn` (presigned URLs carry signatures).
- All SQL goes through sqlc-generated parameterized queries.
- Secrets come only from env, never from the repo. `.env.example` documents every variable.
- Logs never contain tokens, passwords, cookies or full PII. A redaction helper in `go-kit/log` enforces this.
- Baselines: OWASP Top 10 (2025), OWASP ASVS 5.0 (level 2 for auth/session/access control), WCAG 2.2 AA, Indonesian PDP law (UU 27/2022).

---

## 6. Key flows

### 6.1 Apply to a job

```mermaid
sequenceDiagram
    participant SPA
    participant JOB as Job
    participant USER as User
    participant DB as PostgreSQL (job)
    participant NATS
    SPA->>JOB: POST /api/v1/jobs/{id}/apply (Bearer, Idempotency-Key)
    JOB->>JOB: verify JWT, per-user rate limit, validate
    JOB->>USER: gRPC GetApplicationResume(user_id, resume_id)
    USER-->>JOB: immutable resume snapshot metadata
    JOB->>DB: TX insert application (UNIQUE job_id,user_id) + outbox(application.submitted)
    JOB-->>SPA: 201 {application_id,status}
    JOB->>NATS: dispatcher publishes application.submitted
    NATS-->>NOTIF: notify employer + seeker
```

### 6.2 Publish a job (entitlement)

Campus organizations automatically hold the campus partnership plan (FR-517: unlimited campus-only postings, no payment), so they follow the same path and the reservation always succeeds. Job calls `ReserveJobPublishEntitlement(organization_id, job_id)` and receives a monotonic `generation`. Job then stores the job as active. If that succeeds it calls `CommitJobPublishEntitlement(generation)`; if it fails it calls `ReleaseJobPublishEntitlement(generation)`. Payment expires orphaned reservations. An append-only request ledger rejects stale generations, which prevents ABA problems. Subscription quota is used before purchased pay-per-post credits.

### 6.3 Payment (Xendit Payments API v3)

1. `POST /api/v1/payment/subscribe` with an `Idempotency-Key`. Payment records an idempotency row, then a pending subscription, an invoice and an attempt with a stable `reference_id`, **before** calling Xendit `POST /v3/payment_requests`.
2. An ambiguous timeout puts the attempt in `reconciling` and it is **never auto-retried**. It waits for a webhook or explicit reconciliation.
3. On success the response returns `checkout_url` and the SPA redirects to it.
4. Webhook `POST /webhooks/xendit`: Payment compares `x-callback-token` in constant time, then dedups on `webhook-id` + payload hash. The same ID with the same hash is a no-op `200`; the same ID with a different hash returns `409`. Payment validates the amount, currency and references, then **in one TX** writes the receipt, the state change, the transaction and the outbox `payment.completed`.
5. `paid` is terminal against later failure/expiry. A valid capture may promote an earlier failed or expired invoice (handles webhook reordering).
6. A daily scheduler emits `subscription.expiring` (once per subscription, `expiry_reminder_sent_at`) and `subscription.expired`. It runs at start and hourly, since every step is idempotent; it also moves provider attempts stuck `in_flight` for 5 minutes to `reconciling` and purges finished idempotency records after 30 days. Orphaned reservations (10 minutes) are expired every minute.
7. Providers: `PAYMENT_PROVIDER=stub` (default; the checkout URL is the result page and a test or developer posts the webhook) or `xendit` (`FINDME_PAYMENT_XENDIT_SECRET_KEY`, `_BASE_URL`, `_CHANNEL_CODE`, default `DANA`, a channel whose action redirects to a web checkout). `FINDME_PAYMENT_XENDIT_CALLBACK_TOKEN` is always required. A 4xx answer is a definite rejection except 409; a 409, a 5xx, a timeout or a created request without a web checkout action is ambiguous.

### 6.4 Resume upload and AI analysis

- User stores the validated file, then parses it. Success applies `parsed_data` atomically. Failure keeps the file with `parse_failed` and writes **no** partial profile data; the seeker can retry or edit manually.
- Parsing is **asynchronous and in-process** (owner decision 2026-11-09, S2; no NATS subject). Confirm stores the resume as `pending` and wakes a worker goroutine of the User service; the worker also polls every 30 s. It leases the oldest pending resume (`FOR UPDATE SKIP LOCKED`, `last_parse_attempt_at` as a 2-minute lease), reads and parses the file outside any transaction, then in one transaction locks the resume and the profile, applies the result (matched skills, new experiences and educations) and sets `parsed`, or sets only `parse_failed` with a safe code. A resume deleted or reset meanwhile is left alone. A file that cannot be read from storage fails with `STORAGE_UNAVAILABLE`, and a parse that runs longer than 30 s fails with `TIMEOUT` (the parser runs in its own goroutine; the PDF library does not watch the context), so no resume stays pending and one pathological file cannot stall the worker. Only a shutdown mid-parse leaves the resume leased for the next lease. Date ranges accept only real month names (ID/EN) before a year. Text extraction: DOCX with the Go standard library, PDF with `github.com/ledongthuc/pdf`; heuristics are documented in `services/user/internal/adapter/parser`.
- AI analysis: AI calls User `GetResumeForAnalysis` (owner-checked, presigned URL), extracts text, prompts the LLM through an OpenAI-compatible client with JSON-schema output, stores `ai.resume_analyses`, and emits `resume.analysis_completed`.
- LLM calls have timeouts and retries with backoff. Results are cached by input hash. The AI Service runs tests against a deterministic stub provider. S12 details (client on `net/http`, JSON Schema validation with one retry, Valkey cache `ai:llm:*` 24 h, `503` on timeout vs `502` on provider rejection, the deterministic ATS score) are in [ADR-0024](adr/0024-ai-resume-analyzer-and-career-guide.md). The S15 job description generator reuses the same client and cache, stores nothing, and is employer-only ([ADR-0027](adr/0027-ai-job-description-generator.md)).

### 6.5 Search and SEO

- Search uses PostgreSQL full-text search (a stored generated `tsvector` with weights title > skills > description, using the language-neutral `simple` config because postings mix Indonesian and English) plus `pg_trgm` for fuzzy title/company matching. Both use GIN indexes ([ADR-0014](adr/0014-postgres-search.md)). S7 rules are in [ADR-0019](adr/0019-public-job-search-and-seo.md) and API.md §6.4.1. Search pages are a Redis hot-data cache with a 10 s TTL (NFR-503, [ADR-0035](adr/0035-performance-and-accessibility-gate.md) decision 12).
- The job search page keeps every filter in the URL query (shareable, back button), reads it with a Zod schema mirroring the `GET /jobs` parameters and drops values the contract would refuse. Filters apply on "Apply"; the keyword, sort and paging apply at once. Paging uses crawlable links.
- SEO with a static frontend ([ADR-0004](adr/0004-sveltekit-adapter-static.md)):
  - Marketing pages (landing, about, pricing copy, FAQ/help, legal) are **prerendered** at build time.
  - Job detail, organization profile and blog pages are SPA routes. They set `<title>`, meta description, canonical URL, Open Graph and **JSON-LD** (`JobPosting`, `Organization`, `Article`) client-side through `<svelte:head>`.
  - `GET /sitemap.xml` is a sitemap index served by Job. It points to `/sitemaps/jobs.xml` and `/sitemaps/organizations.xml` (Job) and `/sitemaps/blog.xml` (Admin). `GET /robots.txt` is served by Job. Expired or closed jobs are removed from the sitemap and get `validThrough` in JSON-LD.

---

## 7. Frontend design

### 7.1 Rendering model

- SvelteKit 3: configure the kit in the `sveltekit()` plugin options in `vite.config.ts`, because `svelte.config.js` is no longer used. Use `@sveltejs/adapter-static` with `fallback: '200.html'` and `strict: true`. Use `#lib` imports, and use `$app/state` instead of the removed `$app/stores`.
- `src/routes/+layout.ts`: `export const ssr = false; export const prerender = false;`, so the app is a SPA by default.
- `src/routes/(marketing)/+layout.ts`: `export const ssr = true; export const prerender = true;`. These pages may not fetch authenticated data at build time. Its `load` sets the Paraglide render locale from the URL (`#lib/i18n`), because without `hooks.server.ts` Paraglide's server middleware is unavailable; this relies on SvelteKit prerendering one page at a time. The root layout `load` does not run on the server for prerendered pages, so the sync cannot live there.
- Absolute URLs in prerendered pages (canonical, `og:url`, `hreflang`) use `paths.origin`, taken from `FINDME_WEB_ORIGIN` (environment first, then the repository-root `.env`). A local build without it falls back to `http://localhost:8080` with a warning; the web image refuses to build without the `FINDME_WEB_ORIGIN` build arg, and without `FINDME_S3_PUBLIC_ENDPOINT`, the storage origin its page CSP allows (compose passes the dev values).
- **Locale routing (owner decision, F3):** Paraglide strategy `['url', 'baseLocale']` with `trailingSlash: 'never'`. `id` URLs have no prefix and `en` URLs live under `/en` (for example `/en/about`); `src/hooks.ts` `reroute` maps both to the same route. Every marketing page is prerendered in both locales. The language switcher stores the explicit choice in localStorage (`findme-locale`) and then calls `setLocale()`, which loads the localized URL; on the first page load of a visit, an unprefixed URL redirects to the remembered choice, while an explicit `/en` URL always wins. Merely visiting an `/en` link never changes the remembered choice. **Profile sync (FR-1202, S2):** when signed in (not admin), the switcher also saves the language to the profile; after sign-in, a browser with no remembered choice on an unprefixed URL adopts the profile's language (an explicit `/en` URL still wins, and a new profile's default `id` therefore never moves an English visitor). `app.html` is static, so prerendered `/en` HTML still says `lang="id"` until the app starts and sets `document.documentElement.lang`; `og:locale` and `hreflang` carry the locale in the raw HTML.
- The app has no `+page.server.ts`, `+layout.server.ts`, `hooks.server.ts` or form actions. The static build has no server at runtime.

### 7.2 Route groups

```
src/routes/
├── (marketing)/          # prerendered: /, /about, /pricing, /help, /legal/*
├── (public)/             # SPA: /jobs, /jobs/[slug], /organizations/[slug], /blog, /blog/[slug]
├── (auth)/               # /login, /register, /forgot-password, /reset-password, /verify-email, /oauth/callback
├── seeker/               # seeker dashboard area (guarded)
├── employer/             # company organization area (guarded)
├── campus/               # campus organization area (guarded)
└── admin/                # admin area (guarded)
```

Route guards live in each area's `+layout.ts` (`requireRole` in `#lib/guards`). They wait for session bootstrap, redirect anonymous visitors to `/login?next=…` (in the current locale) and throw `403` for any other role, which the root `+error.svelte` renders as the Forbidden state. SvelteKit runs child loads in parallel with the layout load, so a child `load` that fetches data must `await parent()` first; the API client also holds every request until the bootstrap has finished, except the anonymous-safe public reads of §7.4 on a browser without the session hint.

### 7.3 Libraries

| Concern | Choice |
|---|---|
| UI kit | Tailwind CSS v4 (`@tailwindcss/vite`, CSS-first config), shadcn-svelte (Bits UI primitives), `@lucide/svelte` icons (not the legacy `lucide-svelte`) |
| Styling helpers | `tailwind-variants` (`tv()` variants of the primitives) with the `cn` class merger, configured for the design tokens in `#lib/components/ui/merge.ts`; `tw-animate-css` (enter/exit keyframes of the shadcn primitives) |
| Fonts | `@fontsource-variable/plus-jakarta-sans` (primary) and `@fontsource-variable/inter` (fallback), self-hosted (UI-17) |
| Motion | `svelte/transition`, `svelte/animate`, `svelte/motion` (`Spring`, `Tween`, `prefersReducedMotion`) and same-document View Transitions; no animation library (§7.8) |
| State | Svelte 5 runes (`$state`, `$derived`) in `.svelte.ts` modules; no global store library |
| Server data | `@tanstack/svelte-query` over a typed client (`openapi-fetch` + types from `openapi-typescript`) |
| Forms | `sveltekit-superforms` in **SPA mode** (`SPA: true`, `defaults()`, client validators, `use:enhance`) + Zod 4 schemas that mirror the OpenAPI constraints; the API always validates again |
| i18n | Paraglide JS (`sv add paraglide`), locales `id` (default) and `en` |
| Theme | `mode-watcher` (light/dark/system) |
| Feedback | `svelte-sonner` toasts |
| Charts | LayerChart |
| Tests | Vitest (Node project for `*.test.ts`, browser project with `vitest-browser-svelte` for `*.svelte.test.ts`, as scaffolded by `sv create`), Playwright (e2e in `tests/e2e`) |

### 7.4 API client

- `pnpm gen` bundles `contracts/openapi` into `contracts/openapi/dist/findme.yaml` (Redocly CLI). It then runs `openapi-typescript` to produce `apps/web/src/lib/api/schema.d.ts`.
- Middleware waits for the session bootstrap (except the bootstrap's own `/auth/refresh` and `/auth/me`, and the guest reads below), attaches the in-memory access token, and maps the error envelope to typed errors (`ApiError`). Only a request that carried a token and got `401 TOKEN_EXPIRED` triggers a refresh, and it is retried once; other 401s (wrong credentials, revoked session, anonymous calls) are returned as they are. The session shares one in-flight `/auth/refresh` between the bootstrap and these refreshes, because rotating refresh tokens must never be used twice concurrently.
- **Guest reads** (NFR-107, ADR-0037 *Amendment U3*). The GETs the contract serves without a token and the public funnel reads on a cold load: `/jobs`, `/public/jobs/{slug}`, `/categories`, `/organizations/by-slug/{slug}`, `/organizations/{organization_id}/reviews`, `/content/blog` and `/content/blog/{slug}`. While the bootstrap runs on a browser without the session hint (§5.1), they go out at once without a token. Every other request, and every request on a hinted browser, keeps waiting, so a protected endpoint is never sent before the session is known. If the bootstrap or a sign-in then finds a session after all, the root layout cancels the queries still on their first fetch and then invalidates every query once (`refetchGuestReads`), so per-user fields (`is_saved`) are read again with the token, including from a guest read that was still in flight.
- Development: Vite's `server.proxy` forwards `/api`, `/ws`, `/.well-known`, `/webhooks`, `/sitemap.xml`, `/sitemaps` and `/robots.txt` to Traefik at `http://localhost:8080`.

### 7.5 Mandatory UI states

Every page or feature implements, when relevant: loading (skeleton), empty, error with retry, validation, permission-denied/disabled, success feedback, mobile layout (from 320 px), long content, partial data, and pagination/filter state persisted in the URL query.

The shared state components (`#lib/components/state`) and patterns (`#lib/components/patterns`) implement these states (§7.6).

### 7.6 Design system ([ADR-0036](adr/0036-findme-expressive-design-language.md))

The design language is "FINDME Expressive": Material Design 3 Expressive translated into static tokens for Tailwind v4 and shadcn-svelte (UI-16). The rationale and per-area layouts are in [`design/findme-expressive.md`](design/findme-expressive.md); the developer reference with every class name is `apps/web/src/lib/design/tokens.md`.

- **Tokens.** `src/routes/layout.css` holds the M3 colour roles as static OKLCH `--md-*` values for light and dark, plus `success`/`warning`/`info`, and maps the shadcn variables onto them (`--accent` is neutral; the orange lives in `tertiary` and the decorative `brand-orange`). The `@theme` blocks expose colours, `rounded-shape-*`, the `text-*` type scale, `shadow-e1..e5` and `ease-*`; `--dur-*` durations, `state-layer`, the global focus outline (2 px `--ring`, offset 2 px), `forced-colors` and reduced-motion rules live in the same file. No feature uses raw palette colours (`emerald-*`, `amber-*`, …) or hex values.
- **Status tones.** `#lib/design/status-tone.ts` maps every domain status to one tone (`neutral`, `primary`, `tertiary`, `info`, `success`, `warning`, `destructive`) and its container, solid and text classes; badges and alerts use it.
- **Primitives** (`#lib/components/ui`, shadcn CLI, variants adapted in place): buttons 40 px default, 56 px `lg`, hero `xl` (64 px, 96 px from `lg`); icon buttons 40 px with a 48 px target; filter chips (`Toggle size="chip"`, 32 px, 48 px target) with a 24 px remove button (`Button size="icon-chip"`, 44 px target); every control at least 44 px below `sm`; `cn`/`tv` from `#lib/components/ui/merge.ts`.
- **Patterns and states.** `#lib/components/patterns`: `Pager` (numbered, focus and scroll to the list), `ConfirmAction` (names the object, Cancel always present and focused first), `undoToast` (deferred commit; a closed tab drops the action), `SubmitError`, `NativeSelect`/`field.ts`. `#lib/components/state`: `Loading` (content-shaped skeletons, `aria-busy` only while loading), `Empty`, `ErrorState` (humane message per error kind, never the server message), `Forbidden` (`asPageHeading`), all with a configurable heading level.
- **Shapes and illustrations.** `apps/web/scripts/shapes/generate.ts` (build-time port of androidx `RoundedPolygon`, Apache-2.0, see `NOTICE`) writes the committed `src/lib/design/shapes/shapes.json`; the runtime only resamples and interpolates (`ShapeClip`, `ShapeIcon`, `ShapeMorph`, `LoadingIndicator`, `ProgressShape` in `#lib/components/shape`). The illustrations in `#lib/components/illustrations` are inline SVG built from library shapes, `aria-hidden`, token colours only, at most 3 KB each.
- **Areas.** Public, seeker and auth pages are expressive (display type, shapes, spatial springs); employer, campus and admin pages are work areas (standard motion, compact density). Both use the same tokens.
- **Tests.** TC-UX-101 (contrast of every role pair, light and dark), TC-UX-102 (shape paths and morph resampling), TC-UX-104 (touch targets at 375 px), TC-UX-105…TC-UX-111 (state components, error mapping, Pager, copy, ConfirmAction, undoToast, SubmitError).

### 7.7 App shell and navigation ([ADR-0037](adr/0037-adaptive-app-shell-and-navigation.md))

One adaptive shell serves every role (UI-26, UI-04/05/06 navigation, UI-13); the layouts per area are in [`design/findme-expressive.md`](design/findme-expressive.md) §B.1–§B.2, overridden by its §Z.

- **Frame.** `routes/+layout.svelte` renders `AppShell` (`#lib/components/shell`), which picks the frame from the session and `roleArea(pathname, role)`. The public frame is `TopAppBar` + the public navigation "Main" (visible at every width; one scrolling row on compact) + `<main>` + footer. The role frame is `TopAppBar` + `NavRail` (≥ 768 px) or `NavBar` (< 768 px) + `Fab` + `<main>`; it also covers the public pages the role's own navigation links to (`/jobs` for a seeker). While the session loads on a page whose frame depends on it (`claimedByRole()`), the shell holds the frame (top bar and an empty `<main>`) behind the splash. The area layouts render no navigation; the admin rail replaces `AdminNav` (UI-06).
- **Window classes.** Compact < 768 px: bottom bar (≤ 4 items + "More" sheet) and FAB. Medium 768–1023 px: collapsed rail (88 px, labelled icons). Expanded 1024–1279 px: rail collapsed by default. Large ≥ 1280 px: rail expanded (264 px) by default. The viewer's rail choice is kept in `localStorage` (try/catch). Rail or bar is chosen with `MediaQuery` (`svelte/reactivity`), never both in the DOM.
- **DOM order** (locked by `keyboard-q3`, `i18n-theme`, journeys): skip link → `TopAppBar` (logo, "Main" in the public frame, `LanguageSwitcher`, `ThemeToggle`, messages, notifications, `AccountMenu`) → rail or bar `<nav>` → one `<main id="main">` → footer (public only). The rail is placed by CSS grid areas, so "Menu akun" stays within 60 Tab stops. `ThemeToggle` stays one "Ganti tema" button (light↔dark; "System" is in settings); `LanguageSwitcher` stays a link whose accessible name contains its visible text and awaits `confirmLeave()`.
- **Top app bar.** One row at 320 px; solid `surface`, `surface-container` + `shadow-e2` after scroll; the account actions keep a fixed-width box with a skeleton until the session bootstrap ends. `AccountMenu` holds the role and masked email, dashboard, account and settings links (seeker settings, or the notification preferences for the other roles) and "Keluar". Every icon-only button of the shell has a tooltip through the `IconButton` pattern (`Tooltip.Provider` in the root layout); feature icon buttons adopt it in U4–U5 (ADR-0037 follow-ups).
- **Layout tokens.** `AppShell` writes `--header-h` and `--bottom-bar-h` on `documentElement` (ResizeObserver; defaults 64 px in `layout.css`). Sticky elements use `top-(--header-h)`; `scroll-padding-bottom` and the `<main>` padding include the bottom bar and, while it shows, the FAB (`--fab-clearance`), so focus is never covered; the FAB sits in its own `<aside>` landmark and hides while the virtual keyboard is open (not on pinch zoom).
- **Nav model.** `#lib/nav.ts` is the only list of destinations: `navFor(role)` (rail groups), `barItemsFor(role)` (≤ 4; the rest in "More"), `fabFor(role)`, `isCurrent(pathname, href)` (longest prefix wins → `aria-current="page"` with a bold label, outlined under `forced-colors`) and `roleArea(pathname, role)`. Items are `{ id, href, icon, label, badge?, bar? }`; badges (`messages`, `notifications`) reuse the existing queries. Landmarks: rail `m.shell_nav_role()`, bar `m.shell_nav_bottom()`, public "Main". The "More" sheet traps focus and closes on Esc.
- **PageHeader.** `{ title, description?, actions?, back? }`; renders the page's only `<h1>` (`text-headline-lg`), with `back.href` from `backHref()`.
- **Tests.** TC-UX-201 (menu per role and `aria-current`, desktop + mobile), TC-UX-202 (compact bottom bar: 4 items + "More", focus trap, Esc), TC-UX-203 (rail collapse persisted, CLS < 0.1 after bootstrap), TC-UX-204 (one-row header at 320 px, sticky elements not covered, via `elementFromPoint`), TC-NFR-308 (every role destination within 3 clicks of its dashboard).

### 7.8 Motion and view transitions

Rules from [ADR-0036](adr/0036-findme-expressive-design-language.md) decision 6 (UI-19); the transition patterns per use are in [`design/findme-expressive.md`](design/findme-expressive.md) §A.6.

- **Tokens.** Spatial changes (position, size, corners, morph) use springs: CSS `ease-spring-fast` (360 ms) and `ease-spring` (ζ 0.8, 435/600 ms); colour and opacity use `ease-effects` (150/231/326 ms) and never overshoot. In JS, `#lib/design/motion.ts` exports the calibrated `springs` for `Spring` (fitted to the M3 springs at 60 fps), `tweens` for `Tween`, and the reduced-motion-aware `springOptions`, `tweenOptions` and `motionParams`. Bounds that must bounce identically on every display use CSS transitions, because `Spring` steps per frame (TC-UX-103).
- **Reduced motion.** `prefers-reduced-motion: reduce` turns every spatial motion into a fade of at most 200 ms and disables stagger: CSS caps `--dur-*` and swaps the spring curves for `ease-effects`; JS uses `prefersReducedMotion.current` through the helpers; loaders pulse opacity instead of morphing.
- **Performance budget.** Animate only `transform` and `opacity`, plus `border-radius` for the corner morph of buttons, toggles and chips (small elements, paint only) and colours on the effects curve; meters use `scaleX` or `stroke-dashoffset`. Shape loaders pause off screen (IntersectionObserver). No decorative loop runs longer than 5 s without a control (WCAG 2.2.2). An animation must not move LCP, INP or CLS past the NFR-807 targets; the U-series bundle budget is CSS ≤ +15 KB gz and whole-app JS ≤ +130 KB gz against the pre-U baseline (ADR-0036 Amendment U7, `TC-UX-704`).
- **View transitions** (page transitions, U2): same-document `document.startViewTransition` from `onNavigate`, never on the first load, never awaiting data inside the callback, at most 250 ms, skipped (`skipTransition()`) on input, at most 3 named elements per page, and a `view-transition-name` set only on the element that was activated. The wiring is in §7.9 and [ADR-0037](adr/0037-adaptive-app-shell-and-navigation.md) decision 9.
- **Accessibility tests.** A page with entrance or transition animations is scanned by axe only after `document.getAnimations()` has settled (the a11y helper waits; it never relaxes a rule), because ADR-0035 counts *incomplete* as failed. No text is placed over shapes, SVG mosaics or translucent surfaces.

### 7.9 Interaction infrastructure ([ADR-0037](adr/0037-adaptive-app-shell-and-navigation.md))

Shared helpers that every area adopts (T2, T3, T13); the root layout wires the global ones once.

- **URL state** (`#lib/url-state.svelte.ts`). `urlState(spec)` reads typed query parameters from `page.url` and writes them with `goto(url, { replaceState, keepFocus, noScroll })`; invalid values fall back to their defaults and defaults are omitted from the URL. Filters, pagination, tabs and list-detail selection live there (§7.5). `backHref(fallback)` returns the previous in-app URL with its query when it is in the same area, else `fallback`; `PageHeader` back links use it.
- **Unsaved guard** (`#lib/unsaved.svelte.ts`). `unsavedGuard(isDirty, opts?)` registers `beforeNavigate` (cancel, then the shell's `UnsavedDialog`, built like `ConfirmAction` with "Batal" focused first; confirming repeats the navigation) and `beforeunload` (native prompt only) while `isDirty()` is true. `confirmLeave(): Promise<boolean>` asks the same question outside SvelteKit navigation; `LanguageSwitcher` awaits it before `setLocale()` reloads. `flushOnNavigate()` (called once by the root layout) runs `flushPendingUndo()` on `onNavigate`, so only a navigation to another page that goes ahead commits (not one the guard holds, not a query-only change); it is never tied to `visibilitychange`, so a closed tab drops a pending undo action.
- **View transitions** (`#lib/components/shell/view-transitions.ts`). `setupViewTransitions()` is called once from the root layout script and hooks `onNavigate`: a fade-through (fade out, then fade in with the incoming page scaling 0.92 → 1) of at most 250 ms, with the top app bar and the role navigation named `app-header`/`app-nav` and not animated so the chrome stays still, skipped on the first load, under reduced motion, without `document.startViewTransition`, and for query- or hash-only changes on the same route; the callback waits only for `navigation.complete`, and input calls `skipTransition()` (§7.8).
- **Navigation progress** (`NavProgress.svelte`). A 4 px linear indicator under the top bar, shown only once `navigating` has lasted 150 ms; `role="progressbar"` named by `m.shell_loading_page()`; an opacity pulse under reduced motion.
- **Splash** (`app.html`, `static/splash.css`, `static/splash.js`, `#lib/components/shell/splash.ts`). A decorative, `aria-hidden` splash for the SPA fallback cold load only; prerendered pages hide it, so their LCP is untouched. The files are external because the hash-mode CSP allows no hand-written inline script (ADR-0034). `AppShell` calls `hideSplash()` once its frame is decided.
- **Tests.** TC-UX-205 (`urlState` and `backHref`, unit), TC-UX-206 (`unsavedGuard`, unit and e2e, including the language switch), TC-UX-207 (no view transition on the first load or with `reducedMotion: 'reduce'`; the progress bar appears on a slow navigation).

---

## 8. Data

Full model in [ERD](ERD.md). Summary:

- One PostgreSQL 18 instance with schemas `auth`, `user_profile`, `job`, `chat`, `payment`, `ai`, `admin`, `notification`.
- Each service connects with **its own DB role**, which has `USAGE` and DML rights only on its own schema. Cross-schema access is therefore impossible at runtime. CI verifies this with a test that tries to read across schemas and must fail.
- Primary keys are `uuid DEFAULT uuidv7()`.
- Data access uses sqlc and pgx v5. Every query lives in `queries/*.sql` and there is no ORM.
- Migrations use goose: SQL files in `services/<name>/migrations`, embedded and run by `<service> migrate up` (one binary subcommand) and by `pnpm db:migrate`. Each migration has `-- +goose Up` and `-- +goose Down` sections, and the down migration must work.
- Seeds are deterministic SQL/Go fixtures per service, run by `pnpm db:seed`.
- Services never use cross-schema foreign keys. A reference to another service's entity is a logical UUID column. Data needed for queries (for example the applicant search projection in Job) is kept as a **local projection** fed by events.

---

## 9. Repository layout

Monorepo with Turborepo and pnpm workspaces ([ADR-0002](adr/0002-monorepo-turborepo-pnpm.md)).

```
findme/
├── AGENTS.md                    # rules for AI coding agents (CLAUDE.md imports it)
├── README.md
├── package.json                 # root scripts → turbo
├── pnpm-workspace.yaml          # apps/*, packages/*, services/*, tests/*
├── turbo.json
├── go.work                      # all Go modules
├── .env.example
├── compose.yaml                 # local dev (profiles)
├── compose.prod.yaml            # production (Coolify)
├── apps/
│   └── web/                     # SvelteKit (created with `sv create`)
├── services/
│   ├── auth/  user/  job/  chat/  payment/  ai/  admin/  notification/
├── packages/
│   ├── go-kit/                  # Go module: log, config, httpx, grpcx, authjwt, ratelimit, outbox, natsx, s3x, testkit
│   ├── contracts-go/            # Go module: buf-generated protobuf/gRPC code (generated)
│   └── tsconfig/                # shared TS config (if needed)
├── contracts/
│   ├── openapi/                 # <service>.yaml + shared/*.yaml → dist/findme.yaml (bundled)
│   ├── proto/findme/<service>/v1/*.proto
│   ├── events/<aggregate>/<action>.v1.schema.json
│   ├── websocket/v1/*.schema.json
│   ├── buf.yaml  buf.gen.yaml
│   └── package.json             # turbo tasks: lint, gen, breaking
├── infra/
│   ├── traefik/                 # static + dynamic config (dev)
│   ├── postgres/init/           # roles + schemas bootstrap SQL
│   ├── nats/                    # server config, accounts/users
│   └── garage/                  # garage.toml + bucket bootstrap script
├── tests/
│   └── e2e/                     # Playwright project (package.json)
├── docs/
└── .github/workflows/           # ci.yml, release.yml, deploy.yml
```

Each Go service and `contracts/` has a tiny `package.json` so that Turborepo can orchestrate it. Its scripts call `go`/`buf` directly. A service's `gen` runs oapi-codegen on `contracts/openapi/dist/<svc>.yaml` and then `sqlc generate` once `sqlc.yaml` exists; it depends on `@findme/contracts` so `turbo` runs the Redocly bundle and `buf generate` first (`gen` dependsOn `^gen`):

```json
{
  "name": "@findme/svc-auth",
  "private": true,
  "scripts": {
    "gen": "node ../../contracts/scripts/gen-go-service.mjs auth",
    "dev": "go tool air -c .air.toml",
    "build": "go build -trimpath -o bin/auth ./cmd/auth",
    "test": "go test -race ./...",
    "lint": "golangci-lint run ./...",
    "typecheck": "go vet ./..."
  }
}
```

---

## 10. Toolchain and versions

Version policy: **use the latest stable version at init time and pin it**. Go modules pin through `go.mod`/`go.sum`, and Go CLIs pin through the `tool` directive (`go get -tool …`, run with `go tool <name>`). JS dependencies pin through `pnpm-lock.yaml`, the root `packageManager` field and `engines`. Images pin a major.minor tag. There is no automated dependency-update bot. Dependencies come from the official CLIs at init time and are upgraded deliberately, in a slice, after checking migration notes.

The baseline below was verified against official release sources on **2026-11-06**. If a newer stable version exists at init time, use it, provided the major version matches. A new major version needs a check of its migration notes and a TDD update.

**Developer machine (verified):** Go 1.27.4 (1.27.3 has GO-2026-6859, ADR-0034) · Node 26.12.1 · pnpm 12.15.0 · Docker 29.8.1. `buf` and `sqlc` are not installed globally because they run through `go tool` / `buf` (pnpm or Go tool).

| Area | Component | Baseline | Notes |
|---|---|---|---|
| Runtime | Go | 1.27.x | go.work at the root; `tool` directive for CLIs |
| Runtime | Node.js | 26 LTS | SvelteKit 3 needs ≥ 22.17 |
| Monorepo | pnpm | 12.x | pinned in `packageManager` |
| Monorepo | Turborepo | 2.11.x | `tasks` key; `--affected` needs `fetch-depth: 0` in CI |
| Web | SvelteKit | 3.1.x | config inside `vite.config.ts`; `#lib`; `$app/state` |
| Web | Svelte | 5.57.x | runes |
| Web | Vite | 8.x | |
| Web | `sv` CLI | 1.3.x | `pnpm dlx sv create` / `sv add` |
| Web | @sveltejs/adapter-static | 4.0.x | `fallback: '200.html'` |
| Web | Tailwind CSS | 4.3.x | via `sv add tailwindcss` |
| Web | shadcn-svelte / Bits UI | 1.8.x / 2.20.x | `shadcn-svelte@latest init` |
| Web | @lucide/svelte · svelte-sonner · LayerChart | 1.x · 1.2.x · 2.9.x | |
| Web | sveltekit-superforms · Zod | 3.1.x · 4.x | SPA mode |
| Web | @tanstack/svelte-query | 6.x | |
| Web | openapi-typescript · openapi-fetch | 7.13.x · 0.17.x | pin openapi-fetch exactly (pre-1.0) |
| Web | Paraglide JS · mode-watcher | Paraglide via `sv add paraglide`; mode-watcher via `pnpm add` (no `sv` add-on) | |
| Test | Vitest · Playwright | latest via `sv add` · 1.65.x | |
| Go | go-chi/chi | v5.5.x | |
| Go | oapi-codegen | v2.8.x | OpenAPI 3.1 support (initial) since v2.8.0 |
| Go | kin-openapi | latest v0 | request/response validation |
| Go | buf CLI | v1.75.x | `buf.gen.yaml` v2; Protobuf Edition 2024 |
| Go | protobuf-go · grpc-go | v1.36.x · v1.85.x | |
| Go | nats.go | v1.55.x | `jetstream` package |
| Go | pgx · sqlc · goose | v5.12.x · v1.31.x · v3.29.x | goose is also a library dependency of `go-kit/service` (Provider API) |
| Go | coder/websocket | v1.8.x | |
| Go | go-redis | v9 | against Valkey |
| Go | aws-sdk-go-v2 (s3) | latest | Garage, path-style |
| Go | testcontainers-go · testify | v0.45.x · v1 | modules postgres, nats, valkey; Garage runs as a generic container |
| Go | golang-jwt/jwt | v5.3.x | RS256 verification in `go-kit/authjwt` (added in F2, justified in the PR) |
| Go | google/uuid | v1.6.x | UUIDv7 event IDs and object keys |
| Go | golangci-lint | v2.15.x | config `version: "2"` |
| Go | OpenTelemetry Go (optional) | v1.47.x | |
| Infra | PostgreSQL | 18.x (`postgres:18`) | `uuidv7()` |
| Infra | Valkey | 9.x (`valkey/valkey:9`) | Redis protocol, BSD-3 |
| Infra | NATS server | 2.15.x (`nats:2.15`) | `-js` |
| Infra | Garage | v2.x (`dxflrs/garage:v2.5.0`) | confirm the tag at init |
| Infra | Traefik | v3.7.x | matches Coolify's bundled 3.7 |
| Infra | Caddy | 2.x | static web image |
| Infra | Coolify | v4.x | production |
| Contracts | OpenAPI | 3.1.2 | 3.2 exists but tooling support is unproven |
| Contracts | CloudEvents | 1.0.2 | |
| Contracts | JSON Schema | 2020-12 | |
| Contracts | Redocly CLI | 2.x | lint + bundle + join |
| Contracts | santhosh-tekuri/jsonschema (Go) | v6.0.x | JSON Schema 2020-12 meta-validation (`validate:schemas`) and the event contract test helper `go-kit/eventschema` |
| CI | actions/checkout · setup-go · setup-node · cache | v7 · v7 · v7 · v6 | |
| CI | pnpm/action-setup | v6 | |
| CI | docker/login · setup-buildx · metadata · build-push | v4 · v4 · v6 · v7 | |
| CI | bufbuild/buf-action · golangci-lint-action | v1 · v9 | |
| External | Xendit Payments API | v3, `api-version: 2024-11-11` | |
| External | Brevo | API v3 (`POST /v3/smtp/email`) | |
| Standards | ISO/IEC 25010:2023 · OWASP Top 10:2025 · ASVS 5.0 · WCAG 2.2 · RFC 9700 | | |

---

## 11. Project initialization (official CLIs)

Every part is created with **its own official CLI** so the defaults follow upstream best practice ([ADR-0003](adr/0003-init-with-official-clis.md)). These are the exact commands (also slice F0 in [TODO](TODO.md)):

```bash
# 0. root
mkdir findme && cd findme && git init
pnpm init                                   # then set "private": true, "packageManager", "engines"
pnpm add -Dw turbo
# create pnpm-workspace.yaml + turbo.json (see §12)

# 1. web app (SvelteKit 3)
pnpm dlx sv create apps/web --template minimal --types ts --install pnpm \
  --add tailwindcss eslint prettier vitest playwright sveltekit-adapter="adapter:static"
cd apps/web
pnpm dlx sv add paraglide          # answer the prompts: languages id, en (default id)
pnpm dlx shadcn-svelte@latest init
cd ../..

# 2. Go services (repeat for auth user job chat payment ai admin notification)
mkdir -p services/auth && cd services/auth
go mod init github.com/<owner>/findme/services/auth
go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc
go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen
go get -tool github.com/pressly/goose/v3/cmd/goose
go get -tool github.com/air-verse/air
cd ../..

# 3. shared Go modules
(cd packages/go-kit && go mod init github.com/<owner>/findme/packages/go-kit)
(cd packages/contracts-go && go mod init github.com/<owner>/findme/packages/contracts-go)

# 4. Go workspace
go work init ./packages/go-kit ./packages/contracts-go \
  ./services/auth ./services/user ./services/job ./services/chat \
  ./services/payment ./services/ai ./services/admin ./services/notification

# 5. contracts
cd contracts && buf config init && cd ..

# 6. e2e
pnpm create playwright tests/e2e --lang=ts --quiet   # or move the project generated by sv add playwright
```

Commands and flags are checked against current CLI docs during F0. If a flag changed, follow the CLI's interactive prompt with the same choices.

---

## 12. Local development

### 12.1 Root scripts

| Command | Does |
|---|---|
| `pnpm dev` | `docker compose --profile infra up -d --wait` then `turbo run dev`. Infra runs in Docker; web (Vite) and all services run natively with hot reload (air) |
| `pnpm dev:docker` | `docker compose --profile all up --build --watch`: everything in containers |
| `pnpm dev --filter=@findme/svc-job...` | one service plus its dependencies (turbo filter) |
| `pnpm infra:up` / `infra:down` / `infra:logs` / `infra:ps` | manage infra containers |
| `pnpm db:migrate` / `db:seed` / `db:reset` | run migrations, seeds, or drop + migrate + seed for all services |
| `pnpm db:roundtrip` | every service: `migrate reset` (all Down sections), `migrate up`, `seed` (Q1, ADR-0033; destroys dev data like `db:reset`) |
| `pnpm gen` | bundle OpenAPI → generate TS types, oapi-codegen, sqlc, buf generate |
| `pnpm build` · `test` · `lint` · `typecheck` | turbo across all workspaces (cached) |
| `pnpm test:e2e` | Playwright: the UI projects against the static build, the `stack`, `journeys` and `journeys-mobile` projects against the running stack |

### 12.2 `turbo.json`

```json
{
  "$schema": "https://turborepo.com/schema.json",
  "tasks": {
    "gen":       { "dependsOn": ["^gen"], "cache": false },
    "build":     { "dependsOn": ["^build", "gen"], "outputs": ["bin/**", "build/**"] },
    "dev":       { "dependsOn": ["gen"], "cache": false, "persistent": true },
    "test":      { "dependsOn": ["gen"] },
    "lint":      { "dependsOn": ["gen"] },
    "typecheck": { "dependsOn": ["gen"] }
  }
}
```

`gen` is not cached: `buf generate` writes into `packages/contracts-go`, outside the `@findme/contracts` package, so Turborepo cannot restore its outputs reliably, and the CI drift check must always see freshly generated code. `^gen` orders it: `@findme/contracts` (Redocly bundle + join, `buf generate`) runs before every service and the web app.

### 12.3 Docker Compose (dev) — `compose.yaml`

| Profile | Containers |
|---|---|
| `infra` | `postgres` (18), `valkey` (Redis protocol), `nats` (JetStream enabled), `garage` + bucket init job, `traefik` (:8080 HTTP, :8081 dashboard), `mailpit` (dev email sink :8025) |
| `services` | the 8 service images built from their Dockerfiles, with `develop.watch` rebuild |
| `web` | static web image (Caddy) |
| `all` | all of the above |

In dev, Traefik uses its **file provider** (`infra/traefik/dynamic/*.yml`). Upstreams are templated by `FINDME_UPSTREAM` = `host` (services run natively → `host.docker.internal:800x`) or `docker` (service containers). The web upstream follows the same switch: Vite on the host (`:5173`) in `host` mode; in `docker` mode the `web` container, failing over (health check on `/healthz`) to host Vite when no web container runs. In dev, Notification sends email to Mailpit, Payment can use a Xendit test key or the stub adapter (`PAYMENT_PROVIDER=stub`), and AI can use Ollama or the stub (`AI_PROVIDER=stub`).

### 12.4 Gateway routes (dev and prod identical)

| Match | Upstream | Middlewares |
|---|---|---|
| `PathPrefix(/api/v1/auth)`, `Path(/.well-known/jwks.json)` | auth:8001 | ratelimit-ip, headers |
| `PathPrefix(/api/v1/users)`, `PathPrefix(/api/v1/campus)` | user:8002 | ratelimit-ip, headers, body-limit |
| `PathPrefix(/api/v1/organizations)`, `/api/v1/jobs`, `/api/v1/public/jobs`, `/api/v1/applications`, `/api/v1/saved-jobs`, `/api/v1/saved-searches`, `/api/v1/categories`, `/api/v1/talent-pool`, `/api/v1/analytics`; `Path(/sitemap.xml)`, `Path(/sitemaps/jobs.xml)`, `Path(/sitemaps/organizations.xml)`, `Path(/robots.txt)` | job:8003 | ratelimit-ip, headers |
| `PathPrefix(/api/v1/chat)`, `Path(/ws)` | chat:8004 | ratelimit-ip, headers |
| `PathPrefix(/api/v1/payment)`, `Path(/webhooks/xendit)` | payment:8005 | ratelimit-ip, headers |
| `PathPrefix(/api/v1/ai)` | ai:8006 | ratelimit-ip, headers |
| `PathPrefix(/api/v1/admin)`, `PathPrefix(/api/v1/content)`, `PathPrefix(/api/v1/reports)`, `Path(/sitemaps/blog.xml)` | admin:8007 | ratelimit-ip, headers |
| `PathPrefix(/api/v1/notifications)` | notification:8008 | ratelimit-ip, headers |
| any other `PathPrefix(/api/)` or `PathPrefix(/webhooks/)` (priority 2, S5) | auth:8001, which answers the JSON `404 NOT_FOUND` envelope like every go-kit service | ratelimit-ip, headers |
| everything else | web | headers, compress |

This table mirrors [API §1.1](API.md#11-base-url-and-gateway), which is authoritative. It is implemented in `infra/traefik/dynamic/routes.yml`, a Go template that targets `host.docker.internal` when `FINDME_UPSTREAM=host` (`pnpm dev`) and the service containers when `FINDME_UPSTREAM=docker` (`pnpm dev:docker`). Middleware values (assumption recorded in F2, no figure exists elsewhere): `ratelimit-ip` average 300 req/min per IP with burst 100 (env `FINDME_GATEWAY_RATELIMIT_AVERAGE`/`_BURST`, raised only for the full e2e run, ADR-0033 decision 9, and the Q3 load run, [ADR-0035](adr/0035-performance-and-accessibility-gate.md)); `body-limit` 1 MiB (JSON only, uploads use presigned URLs); `headers` sets `nosniff`, frame deny and `strict-origin-when-cross-origin` (HSTS comes with TLS in production); `compress` with defaults.

---

## 13. Testing strategy ([ADR-0018](adr/0018-test-first-strategy.md))

| Level | Tooling | Scope | Where |
|---|---|---|---|
| Unit (Go) | `testing` + testify | domain + app use cases with fake ports | `services/*/internal/**/*_test.go` |
| Integration (Go) | testcontainers-go via `go-kit/testkit` (Postgres 18, NATS, Valkey, Garage) | sqlc queries, outbox/inbox, consumers; every service's migrations up → seeds → reset (all Down sections, schema left empty) → up → seeds (`go-kit/service/servicetest.MigrationRoundTrip`, TC-Q1-MIGRATIONS) | `services/*/internal/**`, `services/*/migrations/roundtrip_integration_test.go` (`//go:build integration`) |
| API contract | the service's HTTP handler (`service.NewHTTPHandler` + strict handlers) wrapped by `testkit.ConformResponses`: every response is validated against the bundled spec with kin-openapi (declared status, schema; an undeclared 5xx must be the error envelope; ADR-0033) | every endpoint, auth matrix, error envelopes | `services/*/internal/transport/http/*_test.go` |
| gRPC contract | bufconn in-process server | allowlist outcomes, happy/error paths | `services/*/test/grpc` |
| Event contract | JSON Schema validation of produced/consumed CloudEvents | each event producer + consumer | `services/*/test/events` |
| Frontend unit | Vitest (+ `vitest-browser-svelte` for components) | components, stores, form schemas | `apps/web/src/**/*.test.ts`, `apps/web/src/**/*.svelte.test.ts` |
| E2E | Playwright (Chromium: Desktop Chrome, and Pixel 7 for the mobile viewport; Firefox and WebKit are a recorded gap, SRS C3 still applies, ADR-0033 decision 7) | UI states against the static build (`tests/e2e/ui`, projects `chromium`, `mobile`); user journeys per slice (`tests/e2e/stack`, project `stack`); the Q1 full role journeys on desktop and mobile (`tests/e2e/journeys`, projects `journeys`, `journeys-mobile`, ADR-0033). Register, login and forgot-password submits wait out the per-IP `429` (`tests/e2e/support/ratelimit.ts`); the full run uses a raised gateway per-IP limit (ADR-0033 decision 9) | `tests/e2e` |
| Security | targeted tests + `govulncheck`, `pnpm audit`, Trivy image scan, gitleaks, log search (`pnpm security:scan`) | authorization matrix (every operation × role), IDOR, token/ticket/webhook replay, upload abuse, rate limits, headers, log leakage ([security review](security-review.md), ADR-0034) | `tests/e2e/stack/security`, `tests/e2e/ui/security-csp.e2e.ts`, CI |
| Performance | k6 (`grafana/k6` image), Lighthouse (`pnpm dlx`), Playwright Core Web Vitals | p95 targets from SRS NFR on the perf dataset (10k jobs, 50k applications), concurrent apply, WebSocket, AI latency; LCP/INP/CLS ([ADR-0035](adr/0035-performance-and-accessibility-gate.md)) | `tests/perf` (run before release, exclusive stack), `tests/e2e/stack/web-vitals-q3.e2e.ts` (Playwright project `vitals`, after `stack`), NFR-109 query bound in `services/job` integration tests (build tags `integration,perf`, run outside CI) |
| Accessibility | `@axe-core/playwright` (WCAG 2.2 A/AA rules, light + dark), keyboard walkthrough, `id`/`en` catalog test | every page per role (NFR-302, NFR-310) | `tests/e2e/stack/{a11y,keyboard}-q3.e2e.ts`, `apps/web/src/lib/messages.test.ts` |

Test IDs follow `TC-<DOMAIN>-<FR number>` (for example `TC-AUTH-101`) and appear in the test name, so `go test -run TC-AUTH-101` and `playwright test -g TC-AUTH-101` work. The [Traceability](TRACEABILITY.md) matrix maps every FR to its tests.

---

## 14. CI/CD ([ADR-0017](adr/0017-github-actions-ci-cd.md))

### 14.1 `ci.yml` — on push to `main` (economy mode)

The repository is private, so CI minutes are budgeted. One runner does all the per-change checks, and the expensive suites run only when they are worth it. **CI does not run on pull requests** (owner decision 2026-11-07): a PR is merged after local verification, and CI runs on the resulting push to `main` and on manual runs. Documentation-only changes (`**/*.md`, `ai_docs/**`) do not run CI.

| Job | Steps | Runs when |
|---|---|---|
| `ci` | checkout (fetch-depth 0), then:<br>• contracts: `buf lint`, `buf breaking` against the commit before the push (`github.event.before`), Redocly lint of OpenAPI, JSON Schema meta-validation, `pnpm gen` and **fail if generated code differs**<br>• `turbo run lint typecheck test build --affected` (ESLint, svelte-check, golangci-lint, go vet, Go `-race`, Vitest)<br>• Go integration tests with testcontainers, once tests tagged `integration` exist<br>• docker build of the images (no push) and Trivy scan, once Dockerfiles exist<br>• `pnpm audit --prod`, secret scan (gitleaks) | every push to `main`, or manually |
| `e2e` | `docker compose --profile all up -d --wait`, `pnpm db:reset`, `pnpm db:roundtrip` (migrations down then up, ADR-0033), Playwright (all projects); upload report and traces on failure | after `ci`, only on a manual run (`workflow_dispatch`) |
| `security` | `govulncheck ./...` per module | weekly schedule or manually |

Caching: the pnpm store via `actions/setup-node` cache, the Go build/mod cache via `actions/setup-go`, the Turborepo cache in `.turbo` via `actions/cache`, and Playwright browsers via `actions/cache`.

There is no required CI check on pull requests. When a slice changes a user journey, run the workflow manually (which includes `e2e`) after the merge. A red run on `main` is fixed immediately in a follow-up PR.

### 14.2 `release.yml` — on tag `v*.*.*`

A matrix over `web` plus the 8 services runs `docker/metadata-action` (tags `vX.Y.Z`, `X.Y`, `sha`), then `docker/build-push-action` (linux/amd64, provenance + SBOM) to **GHCR** `ghcr.io/<owner>/findme-<component>`. It then creates a GitHub Release with a changelog.

### 14.3 `deploy.yml` — manual (`workflow_dispatch`)

Inputs are `version` (an image tag) and `components` (`all` or a list). The job sets `FINDME_VERSION` for the Coolify resource and calls the **Coolify deploy webhook** (`curl -H "Authorization: Bearer $COOLIFY_API_TOKEN" "$COOLIFY_WEBHOOK_URL"`), then polls `/readyz` through the public domain. Secrets are stored in the GitHub environment `production` with a required reviewer.

Deployment is the **last** work slice. CI and release exist from F0 onward.

---

## 15. Deployment ([ADR-0016](adr/0016-docker-and-coolify-deployment.md))

- **Target:** a single VPS running **Coolify**. Coolify's built-in **Traefik** proxy is the gateway (TLS via Let's Encrypt) ([ADR-0010](adr/0010-traefik-gateway.md)).
- **Resource:** one Coolify *Docker Compose* resource using `compose.prod.yaml`. Images are pulled from GHCR by tag `${FINDME_VERSION}`, and routing is expressed as **Traefik labels** that mirror §12.4.
- **Selectable components:** each service is its own image and compose service. Profiles (`core`, `ai`, `payments`, `chat`) make it possible to start a subset, for example without AI when no LLM key exists.
- **Stateful services** use named volumes: Postgres (with a daily `pg_dump` to Garage/off-site via a Coolify scheduled task), NATS JetStream file store, Garage data/meta, and Redis (AOF off; cache only).
- **Images:** Go services use a multi-stage build (`golang:<ver>` → `gcr.io/distroless/static-debian12:nonroot`), `CGO_ENABLED=0`, `-trimpath`, and a `HEALTHCHECK` via the `/<bin> healthcheck` subcommand. The web image is a multi-stage build (`node:<lts>` + pnpm build → `caddy:<ver>-alpine` serving `build/`, with `try_files {path} {path}.html {path}/index.html /200.html` for pages (the `index.html` step serves the prerendered `/`), a separate `handle` for `/_app/immutable/*` so a missing chunk is a real 404 instead of the SPA shell, a `/healthz` probe for the `HEALTHCHECK` and the Traefik failover check, a non-root user, required `FINDME_WEB_ORIGIN` and `FINDME_S3_PUBLIC_ENDPOINT` build args (the second feeds the page CSP, ADR-0034), immutable caching for `/_app/immutable/*`, and `no-cache` for HTML).
- **Docker build context** is the repo root, so `go.work`, `packages/*` and the service module are available. Each Dockerfile first copies every `go.mod`/`go.sum` for layer caching, then the sources it needs.
- **Migrations** run as a one-shot `migrate` command per service in compose (`depends_on: condition: service_completed_successfully`) before the service starts.
- **Rollback:** redeploy the previous tag through `deploy.yml`. Migrations must be backward compatible for one release (expand → migrate → contract).

---

## 16. Observability

- Logs are structured JSON via `log/slog` (`go-kit/log`) and always include `service`, `request_id`, `trace_id`, `user_id` (when known) and `event_id` (when in a consumer).
- W3C `traceparent` is propagated across HTTP, gRPC metadata and CloudEvents extensions, so logs can be correlated without a tracing backend. OpenTelemetry export is **optional** and off by default.
- Health: `/healthz` and `/readyz` per service, plus a Coolify health check.
- Errors: optional error tracker (Sentry-compatible DSN) enabled only in production.

---

## 17. Configuration

All configuration comes from env vars, parsed and validated at startup (the service fails fast on invalid config). The naming pattern is `FINDME_<SERVICE>_<KEY>` for service-specific values and `FINDME_<KEY>` for shared ones. The full list is in `.env.example`. Each service connects to Postgres as its own role through `FINDME_<SVC>_DATABASE_URL`; the superuser `FINDME_DATABASE_URL` is used only by dev tooling (`pnpm db:reset`). In a repository checkout the services also read the root `.env` without overriding variables already set; with no `.env` nothing is loaded and missing settings fail fast. Containers get their environment from compose. Examples: `FINDME_<SVC>_DATABASE_URL`, `FINDME_NATS_URL`, `FINDME_NATS_<SVC>_PASSWORD`, `FINDME_REDIS_URL`, `FINDME_S3_ENDPOINT`, `FINDME_AUTH_JWT_PRIVATE_KEY_PATH`, `FINDME_AUTH_JWT_PREVIOUS_KEY_PATH`, `FINDME_AUTH_TERMS_VERSION`, `FINDME_AUTH_{GOOGLE,LINKEDIN}_CLIENT_ID/_SECRET`, `VITE_FINDME_OAUTH_PROVIDERS` (web build: which OAuth buttons to show), `FINDME_NOTIFICATION_SMTP_HOST/_PORT`, `FINDME_NOTIFICATION_EMAIL_FROM`, `FINDME_JWKS_URL`, `FINDME_<SVC>_SERVICE_TOKEN`, `FINDME_<SVC>_GRPC_PORT`, `FINDME_<SVC>_GRPC_CALLER_TOKENS`, `FINDME_LOG_LEVEL`, `FINDME_WEB_ORIGIN` (origin for absolute URLs: prerendered pages, a required build arg of the web image, and links in Job and Notification emails), `FINDME_PAYMENT_XENDIT_SECRET_KEY`, `FINDME_PAYMENT_XENDIT_CALLBACK_TOKEN`, `FINDME_NOTIFICATION_BREVO_API_KEY` (set: Brevo, empty: SMTP), `FINDME_NOTIFICATION_BREVO_BASE_URL`, `FINDME_AI_BASE_URL`, `FINDME_AI_API_KEY`, `FINDME_AI_MODEL`, `FINDME_AI_ASSESSMENT_TIME_LIMIT_MINUTES`, `FINDME_AI_ASSESSMENT_PASS_SCORE` (S14, ADR-0026), `FINDME_ADMIN_STATS_INTERVAL` (S18, ADR-0030 §4).

---

## 18. ADR index

| # | Decision |
|---|---|
| [0001](adr/0001-microservices-architecture.md) | Eight microservices with schema ownership |
| [0002](adr/0002-monorepo-turborepo-pnpm.md) | Monorepo: Turborepo + pnpm workspaces + Go workspace |
| [0003](adr/0003-init-with-official-clis.md) | Initialize every part with its official CLI |
| [0004](adr/0004-sveltekit-adapter-static.md) | SvelteKit with adapter-static: prerendered marketing + SPA |
| [0005](adr/0005-chi-and-openapi-first.md) | chi router + oapi-codegen, OpenAPI first |
| [0006](adr/0006-grpc-with-buf.md) | gRPC + Protobuf managed by buf; service-token allowlist |
| [0007](adr/0007-nats-jetstream-events.md) | NATS JetStream + CloudEvents + transactional outbox |
| [0008](adr/0008-postgres-schema-per-service.md) | PostgreSQL 18, schema per service, uuidv7, sqlc, goose |
| [0009](adr/0009-auth-tokens.md) | RS256 access JWT + JWKS, rotating refresh cookie, WS tickets |
| [0010](adr/0010-traefik-gateway.md) | Traefik as the only gateway (Coolify-aligned) |
| [0011](adr/0011-redis-scope.md) | Redis limited to cache, rate limits, presence, tickets, chat fan-out |
| [0012](adr/0012-garage-object-storage.md) | Garage S3-compatible object storage with presigned URLs |
| [0013](adr/0013-websocket-library.md) | coder/websocket for the Chat gateway |
| [0014](adr/0014-postgres-search.md) | PostgreSQL FTS + pg_trgm for search |
| [0015](adr/0015-xendit-payments-v3.md) | Xendit Payments API v3 with idempotent webhooks |
| [0016](adr/0016-docker-and-coolify-deployment.md) | Docker images + Coolify on a VPS |
| [0017](adr/0017-github-actions-ci-cd.md) | GitHub Actions CI, GHCR release, manual deploy |
| [0018](adr/0018-test-first-strategy.md) | Test-first with stable test IDs |
| [0019](adr/0019-public-job-search-and-seo.md) | Public job search, detail and SEO rules (S7) |
| [0034](adr/0034-security-gate.md) | Security gate (Q2): default user rate limit, CSP and headers, log redaction, upload type match, scans |
| [0035](adr/0035-performance-and-accessibility-gate.md) | Performance and accessibility gate (Q3): NFR-1xx budgets, axe light/dark, keyboard, Web Vitals |
| [0036](adr/0036-findme-expressive-design-language.md) | FINDME Expressive design language: M3 Expressive tokens, shapes, motion and primitives (U1) |
| [0037](adr/0037-adaptive-app-shell-and-navigation.md) | Adaptive app shell and navigation: one shell for all roles, rail/bottom bar/FAB, nav model, URL state, unsaved guard, view transitions, CSP-safe splash (U2) |
| [0038](adr/0038-ethical-profile-gamification.md) | Ethical gamification of profile progress: server FR-203 breakdown, client tiers, missions, earned badges, session-only celebration, no streaks or leaderboards, dismissible cards (U4) |
