# FINDME API Reference

| | |
|---|---|
| Product | FINDME, a web job portal for internships and entry-level jobs (Indonesia) |
| Document | Human-readable API reference |
| Version | 1.0 |
| Date | 2026-11-06 |
| Audience | Frontend, backend, and QA engineers |

## Sources of truth

The machine-readable contracts are authoritative. This document is the human reference and must match them; if the two disagree, the contract wins and this document is corrected.

| Boundary | Contract | Location | Tooling |
|---|---|---|---|
| REST (HTTP/JSON) | OpenAPI 3.1 | `contracts/openapi/` | Redocly/Spectral lint; `oapi-codegen` (Go strict server), `openapi-typescript` + `openapi-fetch` (web client) |
| Inter-service sync | Protobuf, package `findme.<service>.v1` | `contracts/proto/` | `buf` (lint, breaking, generate) |
| Async events | CloudEvents 1.0 structured JSON + JSON Schema 2020-12 | `contracts/events/` | Schema validation in contract tests |
| WebSocket frames | JSON Schema 2020-12 | `contracts/websocket/v1/` (`client-frame.schema.json`, `server-frame.schema.json`) | Schema validation in contract tests |

Contract tests are written before the implementation and gate every API change.

## Contents

1. [Conventions](#1-conventions)
2. [Authentication and authorization](#2-authentication-and-authorization)
3. [Endpoint index](#3-endpoint-index)
4. [Auth Service](#4-auth-service)
5. [User Service](#5-user-service)
6. [Job Service](#6-job-service)
7. [Chat Service](#7-chat-service)
8. [Payment Service](#8-payment-service)
9. [AI Service](#9-ai-service)
10. [Admin Service](#10-admin-service)
11. [Notification Service](#11-notification-service)
12. [WebSocket protocol](#12-websocket-protocol)
13. [gRPC services](#13-grpc-services)
14. [NATS event catalog](#14-nats-event-catalog)
15. [Error codes](#15-error-codes)

---

## 1. Conventions

### 1.1 Base URL and gateway

All public traffic is same-origin through Traefik (development: the Traefik container in `infra/` compose; production: Coolify's built-in Traefik with TLS). Because the web app and API share one origin, CORS is not used.

| Path on the origin | Target |
|---|---|
| `/` (everything not listed below) | Web app (static SvelteKit build) |
| `/api/v1/...` | Backend services, routed by path prefix (table below) |
| `/ws` | Chat Service WebSocket |
| `/.well-known/jwks.json` | Auth Service (public signing keys) |
| `/webhooks/xendit` | Payment Service (Xendit webhook) |
| `/sitemap.xml`, `/sitemaps/jobs.xml`, `/sitemaps/organizations.xml`, `/robots.txt` | Job Service |
| `/sitemaps/blog.xml` | Admin Service |

Unless a path is shown as absolute (`/ws`, `/.well-known/jwks.json`, `/webhooks/xendit`, `/sitemap.xml`, `/sitemaps/*.xml`, `/robots.txt`), every REST path in this document is relative to `/api/v1`. Example: `POST /auth/login` is `POST /api/v1/auth/login`.

Traefik routing table. This table is the authoritative prefix-to-service mapping; the gateway configuration in `ai_docs/TDD.md` mirrors it. Paths are resource-based under `/api/v1`, not per-service prefixes.

| Match | Service |
|---|---|
| `/api/v1/auth` | Auth |
| `/.well-known/jwks.json` (absolute) | Auth |
| `/api/v1/users`, `/api/v1/campus` | User |
| `/api/v1/organizations`, `/api/v1/jobs`, `/api/v1/public/jobs`, `/api/v1/applications`, `/api/v1/saved-jobs`, `/api/v1/saved-searches`, `/api/v1/categories`, `/api/v1/talent-pool`, `/api/v1/analytics` | Job |
| `/sitemap.xml`, `/sitemaps/jobs.xml`, `/sitemaps/organizations.xml`, `/robots.txt` (absolute) | Job |
| `/api/v1/chat` | Chat |
| `/ws` (absolute) | Chat |
| `/api/v1/payment` | Payment |
| `/webhooks/xendit` (absolute) | Payment |
| `/api/v1/ai` | AI |
| `/api/v1/admin`, `/api/v1/content`, `/api/v1/reports` | Admin |
| `/sitemaps/blog.xml` (absolute) | Admin |
| `/api/v1/notifications` | Notification |
| any other `/api/…` or `/webhooks/…` path | JSON `404 NOT_FOUND` envelope (served by Auth; owner decision 2026-11-10, S5) |
| everything else | Web app |

Traefik is responsible for routing, TLS (production), rate-limit middleware, and security headers. It does not verify JWTs; each service verifies access tokens locally (see 2.2).

### 1.2 Service ports

Clients only ever call the gateway. Service ports are internal to the container network and are listed for operators and service-to-service configuration.

| Service | HTTP port | gRPC port | Database schema |
|---|---|---|---|
| Auth | 8001 | 9001 | `auth` |
| User | 8002 | 9002 | `user_profile` |
| Job | 8003 | 9003 | `job` |
| Chat | 8004 | none (gRPC client only) | `chat` |
| Payment | 8005 | 9005 | `payment` |
| AI | 8006 | none (gRPC client only) | `ai` |
| Admin | 8007 | none (gRPC client only) | `admin` |
| Notification | 8008 | 9008 | `notification` |

Organizations (`type = company | campus`) are owned by the Job Service. There is no separate campus service; campus features are split between the User Service (student affiliations) and the Job Service (campus organizations and campus-only jobs).

### 1.3 Request format

- `Content-Type: application/json` (file bytes go straight to object storage, see §1.8)
- `Accept: application/json`
- Charset UTF-8
- URL segments use `kebab-case` (`/saved-jobs`); JSON fields use `snake_case` (`created_at`).
- Path parameters are written `{name}` (OpenAPI style).
- IDs are UUID v7 strings.
- `PATCH` is always a partial update: no individual field is required, but the body must contain at least one allowed field.

### 1.4 Response envelope

Success:

```json
{
  "success": true,
  "message": "Operation successful",
  "data": { },
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

Error:

```json
{
  "success": false,
  "message": "Validation failed",
  "error": {
    "code": "VALIDATION_FAILED"
  },
  "errors": [
    {
      "field": "email",
      "code": "required",
      "message": "Email is required"
    }
  ]
}
```

`errors` is optional and carries field-level details; each item has `field`, `code` and `message` (TDD §4.5, `ValidationError` in `contracts/openapi/shared/components.yaml`). `meta` appears on list responses; its shape depends on the pagination style of the endpoint.

Unless an endpoint states otherwise, successful reads and actions return `200` and successful creations return `201`, both with the envelope.

### 1.5 HTTP status codes

| Code | Meaning |
|---|---|
| 200 | OK |
| 201 | Created |
| 204 | No Content |
| 302 | Redirect (OAuth start and callback) |
| 400 | Bad Request: malformed JSON, invalid query encoding, or invalid request syntax |
| 401 | Unauthorized: missing or invalid credentials |
| 403 | Forbidden: authenticated but not allowed |
| 404 | Not Found (also used to avoid revealing restricted resources) |
| 409 | Conflict: duplicate resource, `Idempotency-Key` reuse with a different body (`IDEMPOTENCY_KEY_REUSED`), webhook replay with a different payload (`WEBHOOK_REPLAY_CONFLICT`) |
| 422 | Unprocessable Entity: well-formed request that fails semantic validation |
| 429 | Too Many Requests: the service-level limiter always sends `Retry-After`; the Traefik per-IP limit may omit it |
| 500 | Internal Server Error |
| 502 | Upstream provider error (AI provider, payment gateway) |
| 503 | Service Unavailable |

Validation is two-layered: OpenAPI request-validation middleware (schema) and domain validation in the service layer. A body or query string that cannot be parsed returns `400 INVALID_REQUEST`. A request that parses but violates the schema (missing required field, wrong type, enum violation) or a domain rule returns `422 VALIDATION_FAILED`. Each field error names the offending field as a dotted path, including the name of a missing required property.

Precedence (S3 review): the schema check runs in front of the service and before authentication, because the contract it enforces is public. A request that cannot be parsed or breaks the schema gets `400`/`422` even without a token; a well-formed request without a valid token gets `401`; authorization (`403`) and resource checks (`404`, `409`) follow in the service.

Declared statuses (Q1, [ADR-0033](adr/0033-e2e-journeys-and-contract-conformance.md)): every status an operation can answer is declared on it in the machine contract, including the `422` the schema check sends for a malformed path, query or cookie parameter (a non-UUID id, a slug that breaks its pattern). The only exception is an unexpected `5xx` (`500 INTERNAL_ERROR`, an unavailable dependency), which can happen on any operation and is declared only where the operation documents it; its body is still the error envelope of §1.4. The Go API tests check every response against the bundled spec (`testkit.ConformResponses`).

### 1.6 Pagination

Page-based (default for list endpoints):

| Param | Type | Default | Description |
|---|---|---|---|
| `page` | int | 1 | Current page |
| `per_page` | int | 20 | Items per page, max 100 |
| `sort` | string | `created_at:desc` | `field:direction` |
| `q` | string | none | Search keyword |

Response `meta`: `page`, `per_page`, `total`, `total_pages`.

Cursor-based (chat message history only):

| Param | Type | Default | Description |
|---|---|---|---|
| `cursor` | string | none | Opaque cursor from the previous `meta.next_cursor` |
| `limit` | int | 50 | Items per page, max 100 |

Response `meta`: `next_cursor`, `has_more`, `limit`.

### 1.7 Sorting, filtering, search

- Sorting: `sort=field:direction`, direction `asc` or `desc`. Default `created_at:desc`.
- Filtering: query parameters. Multiple values are comma-separated, for example `employment_type=internship&experience_level=internship,entry_level`.
- Search: `q` runs PostgreSQL full-text search (`tsvector`) with `pg_trgm` fuzzy matching.

### 1.8 File uploads

Uploads use presigned URLs (ADR-0012, owner decision 2026-11-09, S2): the client asks the owning service for an upload ticket (`POST …/uploads` with `content_type`, `content_length`, `file_name`), sends the file straight to Garage with the returned `method`, `url` and `headers`, then confirms with the ticket's `object_key`. A ticket is single-use, belongs to the caller and expires after 10 minutes (`422 UPLOAD_NOT_FOUND` otherwise). Uploads land under a staging prefix and are moved to their final key on confirm; unconfirmed uploads expire after a day. A transient storage error on confirm is `503`/`500` and keeps the upload and its ticket, so the client can confirm again. Files are stored in Garage (S3-compatible, private buckets); responses return presigned GET URLs valid for 5 minutes.

| Upload | Max size | Types |
|---|---|---|
| Avatar | 2 MB | jpg, png, webp |
| Organization logo | 2 MB | jpg, png, webp |
| Organization photos | 5 MB each, at most 10 | jpg, png, webp |
| Resume | 5 MB | pdf, docx |
| Video CV | 50 MB | mp4, webm |

The declared type and size are checked before a ticket is issued; on confirm the stored object is checked again by size and magic bytes, and the magic bytes must be of the declared type (ADR-0034). Invalid files return `422 INVALID_FILE`, the object is deleted and nothing is stored.

### 1.9 Versioning

The REST API is served under `/api/v1`. A breaking change requires a new version: REST `/api/v2`, Protobuf packages `.v2`, and event subjects or WebSocket schemas `.v2`. Additive, backward-compatible changes stay in v1.

---

## 2. Authentication and authorization

### 2.1 Scheme per boundary

| Boundary | Credential | Enforcement |
|---|---|---|
| Public REST | None; the OpenAPI operation declares `security: []` | Anonymous rate limit per source IP |
| Optional-auth REST | Bearer access JWT if present, otherwise anonymous | Response is filtered by the caller's audience (for example campus-only jobs) |
| Protected REST | `Authorization: Bearer <access JWT>` (RS256) | Owning service verifies signature and claims locally using Auth's JWKS |
| Token refresh | Opaque refresh token in the `__Host-findme_rt` cookie (`HttpOnly; Secure; SameSite=Strict; Path=/`, ADR-0009) | Auth verifies the stored hash, session, and reuse; the token is never accepted from a JSON body or local storage |
| Xendit webhook | Provider-native `x-callback-token` and `webhook-id` headers; no Bearer | Payment compares the token in constant time before parsing or mutating anything; replay policy by ID + payload hash |
| WebSocket | One-time ticket (30 s TTL) bound to user, session, and origin | Atomic consume at handshake; every frame is authorized against the live session and target resource |
| gRPC | Allowed calling service + actor/resource context carried in the request | Provider rejects callers and contexts outside its allowlist (see section 13) |

Required headers for protected REST calls:

```
Authorization: Bearer eyJhbGciOiJSUzI1NiIs...
Content-Type: application/json
```

### 2.2 Tokens

- Access token: RS256 JWT, 15-minute lifetime, `iss=findme-auth`, `aud=findme-api`, required claims `sub`, `sid`, `role`, `jti`, `iat`, `nbf`, `exp` (ADR-0009). `sid` is the session ID; it stays the same across refresh-token rotations. Sent as `Authorization: Bearer <token>`.
- Refresh token: opaque 256-bit random value, 7-day lifetime, delivered only as the `__Host-findme_rt` cookie (`HttpOnly; Secure; SameSite=Strict; Path=/`). The server stores only its hash and rotates it on every refresh. Reuse of a consumed token revokes the whole token family.
- Verification: every service verifies access tokens locally (shared `packages/go-kit` JWT verifier) with keys from `GET /.well-known/jwks.json` (absolute), selected by `kid`. Only RS256 is accepted; issuer, audience, expiry, and not-before are checked. There is no per-request call to the Auth Service.

### 2.3 Roles

| Role | Description |
|---|---|
| `seeker` | Job seeker (students, fresh graduates) |
| `employer` | Employer or recruiter, member of a `company` organization |
| `campus` | University staff, member of a `campus` organization |
| `admin` | Platform administrator (never self-registered) |

### 2.4 Rate limits

| Scope | Limit | Key |
|---|---|---|
| Authenticated default | 100 requests/minute per service, for operations without their own limit | User (`sub`) |
| Anonymous default | per source IP | Source IP |
| `POST /auth/login`, `POST /auth/register`, `POST /auth/forgot-password` | 10 requests/minute each | Source IP (enforced by Auth, Redis) |
| `POST /auth/resend-verification`, `POST /auth/change-password` | 10 requests/minute each | User (`sub`) |
| `POST /jobs/{job_id}/apply`, `POST /jobs/{job_id}/quick-apply` | 10 requests/minute | User (`sub`) |

Anonymous and per-IP limits are enforced by Traefik rate-limit middleware, except the Auth credential endpoints above, which Auth limits itself (TDD §5.3). Service-level limits are declared in the OpenAPI contract with the operation extension `x-rate-limit: {per: ip|user, limit, window, code?}`; every operation has its own counter, and `code` replaces `RATE_LIMITED` in its 429 (ADR-0020). An authenticated request to an operation without `x-rate-limit` counts against the default bucket of its user in that service (`RATE_LIMITED`, ADR-0034). Per-user limits are enforced in the owning service with Redis-backed counters keyed by the verified `sub`, because the gateway does not verify JWTs. Every rejection is HTTP `429`. A service-level rejection always carries `Retry-After` in seconds and the JSON envelope with `RATE_LIMITED`; a Traefik per-IP (coarse) rejection is not guaranteed to carry either `Retry-After` or the envelope. Clients must rely on the status code and back off when `Retry-After` is absent.

---

## 3. Endpoint index

Auth legend: **Public** = no credential; **Optional** = Bearer accepted but not required; **Bearer** = any authenticated role; **Bearer (x)** = listed roles only; **Cookie** = refresh cookie; **Webhook** = Xendit headers; **Ticket** = WebSocket one-time ticket.

FR IDs are listed where the requirement link is established; the full mapping lives in `ai_docs/TRACEABILITY.md`.

| Method | Path | Service | Auth | FR IDs |
|---|---|---|---|---|
| POST | `/auth/register` | Auth | Public | |
| POST | `/auth/login` | Auth | Public | |
| POST | `/auth/refresh` | Auth | Cookie | |
| POST | `/auth/logout` | Auth | Bearer | |
| POST | `/auth/verify-email` | Auth | Public | |
| POST | `/auth/resend-verification` | Auth | Bearer | |
| POST | `/auth/forgot-password` | Auth | Public | |
| POST | `/auth/reset-password` | Auth | Public | |
| GET | `/auth/oauth/google` | Auth | Public | |
| GET | `/auth/oauth/google/callback` | Auth | Public (state + binding cookie) | |
| GET | `/auth/oauth/linkedin` | Auth | Public | |
| GET | `/auth/oauth/linkedin/callback` | Auth | Public (state + binding cookie) | |
| POST | `/auth/change-password` | Auth | Bearer | |
| GET | `/auth/me` | Auth | Bearer | |
| GET | `/auth/sessions` | Auth | Bearer | FR-119 |
| DELETE | `/auth/sessions/{session_id}` | Auth | Bearer | FR-119 |
| POST | `/auth/sessions/revoke-all` | Auth | Bearer | FR-120 |
| GET | `/.well-known/jwks.json` (absolute) | Auth | Public | |
| GET | `/users/profile` | User | Bearer (seeker, employer, campus) | |
| PATCH | `/users/profile` | User | Bearer (seeker, employer, campus) | |
| POST | `/users/profile/avatar/uploads` | User | Bearer (seeker, employer, campus) | FR-202, presign |
| POST | `/users/profile/avatar` | User | Bearer (seeker, employer, campus) | FR-202, confirm |
| GET | `/users/{user_id}` | User | Bearer (employer, campus, admin) = `seeker_profile:read` | FR-212 |
| GET | `/users/profile/educations` | User | Bearer (seeker) | |
| POST | `/users/profile/educations` | User | Bearer (seeker) | |
| PATCH | `/users/profile/educations/{id}` | User | Bearer (seeker) | |
| DELETE | `/users/profile/educations/{id}` | User | Bearer (seeker) | |
| GET | `/users/profile/experiences` | User | Bearer (seeker) | |
| POST | `/users/profile/experiences` | User | Bearer (seeker) | |
| PATCH | `/users/profile/experiences/{id}` | User | Bearer (seeker) | |
| DELETE | `/users/profile/experiences/{id}` | User | Bearer (seeker) | |
| GET | `/users/skills` | User | Bearer | |
| GET | `/users/profile/skills` | User | Bearer (seeker) | |
| POST | `/users/profile/skills` | User | Bearer (seeker) | |
| PATCH | `/users/profile/skills/{id}` | User | Bearer (seeker) | |
| DELETE | `/users/profile/skills/{id}` | User | Bearer (seeker) | |
| POST | `/users/profile/resumes/uploads` | User | Bearer (seeker) | FR-208, presign |
| GET | `/users/profile/resumes` | User | Bearer (seeker) | |
| POST | `/users/profile/resumes` | User | Bearer (seeker) | FR-208, confirm |
| POST | `/users/profile/resumes/{id}/parse` | User | Bearer (seeker) | |
| DELETE | `/users/profile/resumes/{id}` | User | Bearer (seeker) | |
| PATCH | `/users/profile/resumes/{id}/primary` | User | Bearer (seeker) | FR-209 |
| GET | `/users/profile/portfolios` | User | Bearer (seeker) | |
| POST | `/users/profile/portfolios` | User | Bearer (seeker) | |
| PATCH | `/users/profile/portfolios/{id}` | User | Bearer (seeker) | |
| DELETE | `/users/profile/portfolios/{id}` | User | Bearer (seeker) | |
| POST | `/users/profile/video-cvs/uploads` | User | Bearer (seeker) | FR-211, presign |
| GET | `/users/profile/video-cvs` | User | Bearer (seeker) | |
| POST | `/users/profile/video-cvs` | User | Bearer (seeker) | FR-211, confirm |
| DELETE | `/users/profile/video-cvs/{id}` | User | Bearer (seeker) | |
| POST | `/users/student-affiliations` | User | Bearer (seeker) | |
| GET | `/campus/dashboard` | User | Bearer (campus) | |
| GET | `/campus/students` | User | Bearer (campus) | |
| POST | `/campus/student-affiliations/{affiliation_id}/verify` | User | Bearer (campus) | |
| POST | `/campus/student-affiliations/{affiliation_id}/reject` | User | Bearer (campus) | |
| GET | `/organizations/me` | Job | Bearer (employer, campus) | FR-221 |
| POST | `/organizations/me` | Job | Bearer (employer, campus) | FR-221 |
| PATCH | `/organizations/me` | Job | Bearer (employer, campus) | FR-221 |
| POST | `/organizations/me/logo/uploads` | Job | Bearer (employer, campus) | FR-222 |
| POST | `/organizations/me/logo` | Job | Bearer (employer, campus) | FR-222 |
| POST | `/organizations/me/photos/uploads` | Job | Bearer (employer, campus) | FR-223 |
| POST | `/organizations/me/photos` | Job | Bearer (employer, campus) | FR-223 |
| DELETE | `/organizations/me/photos/{photo_id}` | Job | Bearer (employer, campus) | FR-223 |
| PATCH | `/organizations/me/culture` | Job | Bearer (employer) | FR-224 |
| PATCH | `/organizations/me/academic` | Job | Bearer (campus) | FR-224 |
| POST | `/organizations/me/verification-request` | Job | Bearer (employer, campus) | FR-228 |
| GET | `/organizations/by-slug/{slug}` | Job | Public | FR-225, FR-228 |
| GET | `/organizations/me/members` | Job | Bearer (employer, campus) | FR-226 |
| POST | `/organizations/me/members` | Job | Bearer (employer, campus) | FR-226 |
| DELETE | `/organizations/me/members/{member_id}` | Job | Bearer (employer, campus) | FR-227 |
| GET | `/organizations/me/invitations` | Job | Bearer (employer, campus) | FR-226 |
| DELETE | `/organizations/me/invitations/{invitation_id}` | Job | Bearer (employer, campus) | FR-226 |
| POST | `/organizations/invitations/accept` | Job | Bearer (employer, campus) | FR-226 |
| GET | `/organizations/me/campus-stats` | Job | Bearer (campus) | FR-801, FR-805 |
| GET | `/organizations/{organization_id}/reviews` | Job | Public | |
| POST | `/organizations/{organization_id}/reviews` | Job | Bearer (seeker) | |
| GET | `/jobs` | Job | Optional | FR-802 |
| GET | `/public/jobs/{slug}` | Job | Optional | FR-802 |
| GET | `/jobs/{job_id}` | Job | Bearer (organization member, admin) | |
| POST | `/jobs` | Job | Bearer (employer, campus) | FR-802 |
| PATCH | `/jobs/{job_id}` | Job | Bearer (employer, campus; owner) | FR-802 |
| POST | `/jobs/{job_id}/publish` | Job | Bearer (employer, campus; owner) | FR-522 |
| POST | `/jobs/{job_id}/close` | Job | Bearer (employer, campus; owner) | |
| DELETE | `/jobs/{job_id}` | Job | Bearer (employer, campus; owner) | |
| POST | `/jobs/{job_id}/duplicate` | Job | Bearer (employer, campus; owner) | |
| GET | `/jobs/my` | Job | Bearer (employer, campus) | FR-306 |
| GET | `/jobs/entitlements` | Job | Bearer (employer, campus) | FR-304, FR-307, FR-308 |
| POST | `/jobs/{job_id}/apply` | Job | Bearer (seeker) | FR-331, FR-341 |
| POST | `/jobs/{job_id}/quick-apply` | Job | Bearer (seeker) | FR-332, FR-341, FR-209 |
| GET | `/applications` | Job | Bearer (seeker) | |
| GET | `/applications/{application_id}` | Job | Bearer (seeker; owner) | |
| GET | `/applications/{application_id}/resume` | Job | Bearer (seeker owner; member of the job's organization) | FR-341 |
| GET | `/jobs/{job_id}/applicants` | Job | Bearer (employer, campus; job owner) | FR-340, FR-638 |
| PATCH | `/applications/{application_id}/status` | Job | Bearer (employer, campus; job owner) | |
| PATCH | `/applications/bulk-status` | Job | Bearer (employer, campus; job owner) | |
| GET | `/saved-jobs` | Job | Bearer (seeker) | |
| POST | `/jobs/{job_id}/save` | Job | Bearer (seeker) | |
| DELETE | `/jobs/{job_id}/save` | Job | Bearer (seeker) | |
| GET | `/saved-searches` | Job | Bearer (seeker) | |
| POST | `/saved-searches` | Job | Bearer (seeker) | |
| PATCH | `/saved-searches/{id}` | Job | Bearer (seeker) | |
| DELETE | `/saved-searches/{id}` | Job | Bearer (seeker) | |
| GET | `/categories` | Job | Public | |
| GET | `/talent-pool` | Job | Bearer (employer; plan with talent pool) | |
| POST | `/talent-pool/{user_id}/invite` | Job | Bearer (employer; plan with talent pool) | |
| GET | `/talent-pool/invitations` | Job | Bearer (seeker) | FR-362 |
| PATCH | `/talent-pool/invitations/{invitation_id}` | Job | Bearer (seeker) | FR-362 |
| GET | `/analytics/listings` | Job | Bearer (employer) | |
| GET | `/analytics/funnel` | Job | Bearer (employer) | |
| GET | `/analytics/organization` | Job | Bearer (employer) | |
| GET | `/sitemap.xml` (absolute) | Job | Public | |
| GET | `/sitemaps/jobs.xml` (absolute) | Job | Public | |
| GET | `/sitemaps/organizations.xml` (absolute) | Job | Public | |
| GET | `/robots.txt` (absolute) | Job | Public | |
| POST | `/chat/ws-ticket` | Chat | Bearer (seeker, employer) + Origin | |
| WS | `/ws?ticket=...` (absolute) | Chat | Ticket | |
| GET | `/chat/conversations` | Chat | Bearer (seeker, employer) | |
| POST | `/chat/conversations` | Chat | Bearer (seeker, employer) | |
| GET | `/chat/conversations/{conversation_id}/messages` | Chat | Bearer (seeker, employer; participant) | |
| POST | `/chat/conversations/{conversation_id}/messages` | Chat | Bearer (seeker, employer; participant) | |
| POST | `/chat/conversations/{conversation_id}/read` | Chat | Bearer (seeker, employer; participant) | |
| POST | `/chat/conversations/{conversation_id}/archive` | Chat | Bearer (seeker, employer; participant) | |
| POST | `/chat/conversations/{conversation_id}/block` | Chat | Bearer (seeker, employer; participant) | |
| GET | `/chat/conversations/{conversation_id}` | Chat | Bearer (seeker, employer; participant) | S11, ADR-0023 |
| POST | `/chat/conversations/{conversation_id}/attachments` | Chat | Bearer (seeker, employer; participant) | S11, ADR-0023 |
| GET | `/chat/presence/{user_id}` | Chat | Bearer (seeker, employer) | |
| GET | `/payment/plans` | Payment | Public | |
| GET | `/payment/subscription` | Payment | Bearer (employer) | |
| POST | `/payment/subscribe` | Payment | Bearer (employer) + `Idempotency-Key` | |
| POST | `/payment/trial` | Payment | Bearer (employer) | |
| GET | `/payment/invoices` | Payment | Bearer (employer) | |
| GET | `/payment/invoices/{invoice_id}` | Payment | Bearer (employer) | |
| POST | `/payment/subscription/cancel` | Payment | Bearer (employer) | |
| POST | `/webhooks/xendit` (absolute) | Payment | Webhook | |
| GET | `/payment/post-credits/pricing` | Payment | Public | |
| POST | `/payment/post-purchases` | Payment | Bearer (employer; billing permission) + `Idempotency-Key` | FR-522 |
| GET | `/payment/post-purchases` | Payment | Bearer (employer; billing permission) | |
| GET | `/ai/recommendations` | AI | Bearer (seeker) | |
| POST | `/ai/recommendations/{recommendation_id}/dismiss` | AI | Bearer (seeker) | |
| POST | `/ai/resume-analyze` | AI | Bearer (seeker) | FR-611 |
| GET | `/ai/resume-analyses` | AI | Bearer (seeker) | |
| POST | `/ai/career-guide` | AI | Bearer (seeker) | |
| GET | `/ai/career-paths` | AI | Bearer (seeker) | |
| POST | `/ai/skill-gap` | AI | Bearer (seeker) | |
| GET | `/ai/assessments` | AI | Bearer (seeker) | |
| POST | `/ai/assessments/{assessment_id}/start` | AI | Bearer (seeker) | |
| POST | `/ai/assessments/{assessment_id}/submit` | AI | Bearer (seeker) | FR-635, FR-638 |
| GET | `/ai/badges` | AI | Bearer (seeker) | FR-638 |
| POST | `/ai/generate-job-description` | AI | Bearer (employer) | FR-641 |
| POST | `/reports` | Admin | Bearer (any role) | |
| GET | `/admin/dashboard` | Admin | Bearer (admin) | FR-701 |
| GET | `/admin/users` | Admin | Bearer (admin) | FR-702 |
| GET | `/admin/users/{user_id}` | Admin | Bearer (admin) | FR-703 |
| POST | `/admin/users/{user_id}/suspend` | Admin | Bearer (admin) | FR-704 |
| POST | `/admin/users/{user_id}/ban` | Admin | Bearer (admin) | FR-705 |
| POST | `/admin/users/{user_id}/restore` | Admin | Bearer (admin) | FR-706 |
| DELETE | `/admin/users/{user_id}` | Admin | Bearer (admin) | FR-707 |
| GET | `/admin/organizations/pending` | Admin | Bearer (admin) | FR-708 |
| POST | `/admin/organizations/{organization_id}/verify` | Admin | Bearer (admin) | FR-709 |
| POST | `/admin/organizations/{organization_id}/reject` | Admin | Bearer (admin) | FR-710 |
| GET | `/admin/jobs` | Admin | Bearer (admin) | FR-711 |
| POST | `/admin/jobs/{job_id}/approve` | Admin | Bearer (admin) | FR-712 |
| POST | `/admin/jobs/{job_id}/remove` | Admin | Bearer (admin) | FR-713 |
| GET | `/admin/reports` | Admin | Bearer (admin) | FR-714 |
| POST | `/admin/reports/{report_id}/resolve` | Admin | Bearer (admin) | FR-715 |
| GET | `/admin/analytics` | Admin | Bearer (admin) | FR-716 |
| GET | `/admin/subscriptions` | Admin | Bearer (admin) | FR-717 |
| GET | `/admin/transactions` | Admin | Bearer (admin) | FR-718 |
| GET | `/admin/plans` | Admin | Bearer (admin) | FR-719 |
| POST | `/admin/plans` | Admin | Bearer (admin) | FR-719 |
| PATCH | `/admin/plans/{plan_id}` | Admin | Bearer (admin) | FR-719 |
| DELETE | `/admin/plans/{plan_id}` | Admin | Bearer (admin) | FR-719 |
| GET | `/admin/content` | Admin | Bearer (admin) | FR-720 |
| POST | `/admin/content` | Admin | Bearer (admin) | FR-720 |
| GET | `/admin/content/{content_id}` | Admin | Bearer (admin) | FR-720 |
| PATCH | `/admin/content/{content_id}` | Admin | Bearer (admin) | FR-720 |
| DELETE | `/admin/content/{content_id}` | Admin | Bearer (admin) | FR-720 |
| POST | `/admin/content/{content_id}/publish` | Admin | Bearer (admin) | FR-720 |
| GET | `/admin/moderation-logs` | Admin | Bearer (admin) | FR-721 |
| GET | `/admin/company-reviews` | Admin | Bearer (admin) | FR-1104 |
| POST | `/admin/company-reviews/{review_id}/approve` | Admin | Bearer (admin) | FR-1104 |
| POST | `/admin/company-reviews/{review_id}/reject` | Admin | Bearer (admin) | FR-1104 |
| GET | `/content/blog` | Admin | Public | |
| GET | `/content/blog/{slug}` | Admin | Public | |
| GET | `/sitemaps/blog.xml` (absolute) | Admin | Public | |
| GET | `/notifications` | Notification | Bearer | |
| POST | `/notifications/{notification_id}/read` | Notification | Bearer | |
| POST | `/notifications/read-all` | Notification | Bearer | |
| DELETE | `/notifications/{notification_id}` | Notification | Bearer | |
| GET | `/notifications/preferences` | Notification | Bearer | |
| PATCH | `/notifications/preferences` | Notification | Bearer | |

Totals: Auth 18, User 37, Job 47, Chat 12, Payment 11, AI 12, Admin 33, Notification 6; 176 operations.

---

## 4. Auth Service

### 4.1 Register

`POST /auth/register` (Public, 10/min per IP)

Self-service roles are `seeker`, `employer`, and `campus`. `admin` is never accepted here; admin accounts are created only through protected internal provisioning. Publishes `findme.user.registered.v1`. The verification email is sent synchronously through Notification `SendTransactionalEmail` (gRPC); verification tokens never travel through NATS.

Request:

```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "role": "seeker",
  "full_name": "Budi Santoso",
  "age_confirmed": true,
  "terms_accepted": true
}
```

Response `201`:

```json
{
  "success": true,
  "message": "Account created successfully",
  "data": {
    "user": {
      "id": "0192a3b4-...",
      "email": "user@example.com",
      "role": "seeker",
      "email_verified": false
    },
    "access_token": "eyJhbGci..."
  }
}
```

`Set-Cookie: __Host-findme_rt=<opaque>; Path=/; Max-Age=604800; HttpOnly; Secure; SameSite=Strict`

`age_confirmed` (17 or older, SRS C18) and `terms_accepted` (LEG-01) must be `true`. Auth records the confirmation time, the client IP and the terms version (LEG-04). The verification link is valid for 24 hours and works once.

Errors: `409 EMAIL_ALREADY_EXISTS`, `422 PASSWORD_TOO_WEAK`, `422 VALIDATION_FAILED` (including `role: admin`, a missing age confirmation or refused terms), `429 RATE_LIMITED`.

### 4.2 Login

`POST /auth/login` (Public, 10/min per IP)

Request:

```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

Response `200` (plus a new refresh cookie):

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "0192a3b4-...",
      "email": "user@example.com",
      "role": "seeker",
      "email_verified": true,
      "last_login_at": "2026-07-24T10:00:00Z"
    },
    "access_token": "eyJhbGci..."
  }
}
```

Users whose email is not verified yet may log in (owner decision 2026-11-09).

Errors: `401 INVALID_CREDENTIALS` (wrong email or password, same answer for both), `403 ACCOUNT_UNAVAILABLE` (suspended, banned or deleted), `429 RATE_LIMITED`.

### 4.3 Refresh token

`POST /auth/refresh` (Cookie: `__Host-findme_rt=...`)

In one transaction Auth locks the active token row, marks it consumed (`rotated_at`), and inserts the successor in the same family; the family ID is the session ID (`sid`). A `200` response always carries the replacement cookie. Presenting an already-consumed ancestor returns `401`, clears the cookie, and atomically revokes the whole session family.

Response `200`:

```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGci..."
  }
}
```

Errors (the cookie is cleared): `401 UNAUTHORIZED` (missing, unknown, expired, revoked or replayed token), `403 ACCOUNT_UNAVAILABLE`.

Concurrent refresh (owner-approved fix, 2026-11-09): a token presented again less than 10 s after its rotation is a race between tabs of the same browser, not a replay. Auth answers `409 REFRESH_IN_PROGRESS`, revokes nothing and leaves the cookie as it is; the SPA retries shortly with the successor cookie the winning tab received. After 10 s a replay revokes the family as above.

### 4.4 Logout

`POST /auth/logout` (Bearer)

Revokes the current session (selected by the JWT `sid` claim) and invalidates unused WebSocket tickets for that session. Auth publishes `findme.auth.session_revoked.v1`; Chat consumes it and closes the open WebSocket connections of that `sid`.

Response `200`:

```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

`Set-Cookie: __Host-findme_rt=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Strict`

### 4.5 Verify email

`POST /auth/verify-email` (Public)

```json
{
  "token": "verification-token-from-email"
}
```

An unknown, expired (24 hours) or used token is `422 TOKEN_INVALID`.

Transactional emails are sent after the response and retried up to 3 times (the idempotency key makes a retry safe). Their language and their links follow the request's `Accept-Language` (`id` or `en`); English links point to `/en/verify-email` and `/en/reset-password`.

Response `200`:

```json
{
  "success": true,
  "message": "Email verified successfully"
}
```

### 4.6 Resend verification email

`POST /auth/resend-verification` (Bearer, 10/min per user)

Invalidates the earlier links. For an already verified account it sends nothing and still answers `200`.

Response `200`:

```json
{
  "success": true,
  "message": "Verification email sent"
}
```

### 4.7 Forgot password

`POST /auth/forgot-password` (Public)

```json
{
  "email": "user@example.com"
}
```

When the account exists, Auth sends the reset link through Notification `SendTransactionalEmail` (gRPC). Response `200` (identical whether or not the email exists):

```json
{
  "success": true,
  "message": "If the email exists, a reset link has been sent"
}
```

### 4.8 Reset password

`POST /auth/reset-password` (Public)

```json
{
  "token": "reset-token-from-email",
  "password": "NewSecurePass123!"
}
```

The reset link is valid for 30 minutes and works once. The email is sent after the response, so the answer time does not reveal whether the account exists. A password over 72 bytes in UTF-8 is `422 VALIDATION_FAILED` (`password` / `too_long`). A successful reset invalidates the user's other reset links and revokes every session of the user (`findme.auth.session_revoked.v1`, reason `password_changed`). Errors: `422 TOKEN_INVALID`, `422 PASSWORD_TOO_WEAK`. A weak password leaves the token unused.

Response `200`:

```json
{
  "success": true,
  "message": "Password reset successfully"
}
```

### 4.9 OAuth start (Google, LinkedIn)

`GET /auth/oauth/{provider}?role=seeker|employer|campus&next=/path&age_confirmed=true` (Public), `{provider}` = `google` or `linkedin`

The browser navigates to this URL (top-level navigation, not `fetch`).

| Param | Required | Description |
|---|---|---|
| `role` | no | Role for a first-time account: `seeker`, `employer`, or `campus` (default `seeker`). Ignored for an existing account. `admin` is never accepted |
| `next` | no | Same-origin relative path to return to after sign-in (must start with a single `/`); anything else is replaced by `/` |
| `age_confirmed` | no | `true` when the user confirmed being 17 or older and accepted the terms (SRS C18, LEG-01). Required only when the sign-in creates a new account |

Auth creates a cryptographically random, single-use `state` stored in Redis for 300 s together with `role`, `next`, and the hash of a browser-binding value, and sets the binding cookie:

`Set-Cookie: __Host-findme_oauth=<binding-value>; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=300`

`SameSite=Lax` is required because the provider returns to the callback through a cross-site top-level `GET` navigation.

Response `302`: `Location: https://accounts.google.com/o/oauth2/auth?...&state=<state>` (LinkedIn equivalent). An invalid `role`, an unknown provider or a provider that is not configured returns `302` to `/login?error=oauth_invalid_request` (`{provider}` is a plain string in the contract, so the service, not schema validation, answers). Redirects to the web keep the locale: when `next` is under `/en`, or no `next` is known and the browser prefers English, they go to `/en/login` and `/en/oauth/callback`. The state also stores the PKCE (S256) verifier.

### 4.10 OAuth callback (Google, LinkedIn)

`GET /auth/oauth/{provider}/callback?code=xxx&state=<state>` (Public, state + binding cookie)

1. Auth validates that `state` exists in Redis, is unexpired and unused, and matches the `__Host-findme_oauth` cookie; the state is consumed and the binding cookie is cleared in every outcome.
2. Auth exchanges the authorization code with the provider.
3. Auth finds the user by provider identity or verified email, or creates one. A first-time user gets the role stored with the state (default `seeker`) and `findme.user.registered.v1` is published.
4. Auth creates a session and sets the refresh cookie (`__Host-findme_rt`, as in 4.1). A provider email that is not verified never links to an existing account; a new account with such an email gets the verification email (4.5).
5. Response `302`: `Location: /oauth/callback?next=<next>` (web route).

The callback never returns a JSON body or an access token. The SPA route `/oauth/callback` calls `POST /auth/refresh` (4.3) to obtain the access token and then navigates to `next`.

Errors return `302` to `Location: /login?error=<code>`:

| `error` | Cause |
|---|---|
| `oauth_invalid_request` | Invalid `role` on start |
| `oauth_state_invalid` | Missing, expired, replayed, or mismatched state or binding cookie |
| `oauth_denied` | The user cancelled consent at the provider |
| `oauth_provider_error` | Code exchange or profile fetch failed |
| `account_unavailable` | Account is suspended, banned, or deleted |
| `age_confirmation_required` | The sign-in would create an account but `age_confirmed=true` was not sent on start |

### 4.11 Change password

`POST /auth/change-password` (Bearer)

```json
{
  "current_password": "OldPass123!",
  "new_password": "NewPass123!"
}
```

Response `200` `{ "success": true, "message": "Password changed successfully" }`. Every other session of the user is revoked (reason `password_changed`) and pending reset links are invalidated; the calling session stays signed in. A weak or too long new password is reported on the field `new_password`. A wrong current password (or an OAuth-only account) is `422 VALIDATION_FAILED` with the field error `current_password` / `incorrect`. Also `422 PASSWORD_TOO_WEAK`, `429 RATE_LIMITED` (10/min per user).

### 4.12 Get current user

`GET /auth/me` (Bearer)

Response `200`:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "email": "user@example.com",
    "role": "seeker",
    "email_verified": true,
    "last_login_at": "2026-07-24T10:00:00Z",
    "created_at": "2026-07-01T08:00:00Z"
  }
}
```

### 4.13 Public JWKS

`GET /.well-known/jwks.json` (Public; absolute path on the origin, routed to Auth)

RSA public key set used by every service to verify access tokens locally. Verifiers select the key by `kid`, accept only RS256, and validate issuer, audience, expiry, not-before, and any locally available session/account state. This endpoint does not validate tokens itself. Response is a standard JWK Set (`{ "keys": [ ... ] }`), not the envelope, with `Cache-Control: public, max-age=300`. The `kid` is the RFC 7638 thumbprint of the key. During a key rotation the previous key stays listed (services/auth/README.md).

### 4.14 Sessions (multi-device)

Owner decision 2026-11-09 (FR-119, FR-120). A session is one sign-in; its ID is the `sid` claim.

- `GET /auth/sessions` (Bearer): the caller's active sessions, newest sign-in first. Each item: `id`, `current` (the session of the calling token), `ip_address`, `user_agent`, `created_at` (sign-in), `last_used_at` (latest refresh), `expires_at`.
- `DELETE /auth/sessions/{session_id}` (Bearer): revokes one of the caller's sessions, sets its `auth:revoked_sid:<sid>` marker and publishes `findme.auth.session_revoked.v1` (reason `logout`). Another user's session, or one already revoked or expired, is `404`.
- `POST /auth/sessions/revoke-all` (Bearer): revokes every other session of the caller (the current one stays), sets the markers and publishes one event per session (reason `revoke_all`). Response `200` with `data.revoked` (count).

---

## 5. User Service

### 5.1 Get own profile

`GET /users/profile` (Bearer: seeker, employer, campus)

Every non-admin account has a profile, created from `findme.user.registered.v1`; admins get `403 ROLE_NOT_ALLOWED`. Until the event is processed (a moment after registration) the answer is `404 PROFILE_NOT_FOUND`; clients retry. `avatar_url` is a presigned URL (5 minutes). `profile_completeness` follows the weights in SRS FR-203. `profile_completeness_items` lists the ten FR-203 components behind it, in the SRS order (`full_name`, `headline`, `bio`, `phone`, `location` (city and province), `avatar`, `education`, `experience`, `skills` (at least 3), `resume`), each with its `weight` and whether it is `completed`; the user service computes both from one rule, so the weights sum to 100 and the completed weights sum to `profile_completeness` (U4 dashboard missions). Every profile owner role gets the list.

Response `200`:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "user_id": "0192a3b4-...",
    "full_name": "Budi Santoso",
    "phone": "+628123456789",
    "bio": "Computer Science student passionate about web development",
    "location_city": "Jakarta",
    "location_province": "DKI Jakarta",
    "avatar_url": "https://garage.findme.id/avatars/0192a3b4.jpg",
    "headline": "CS Student @ Universitas Indonesia",
    "language": "id",
    "profile_completeness": 85,
    "profile_completeness_items": [
      { "key": "full_name", "weight": 10, "completed": true },
      { "key": "headline", "weight": 10, "completed": true },
      { "key": "bio", "weight": 10, "completed": true },
      { "key": "phone", "weight": 5, "completed": true },
      { "key": "location", "weight": 5, "completed": true },
      { "key": "avatar", "weight": 10, "completed": true },
      { "key": "education", "weight": 15, "completed": true },
      { "key": "experience", "weight": 10, "completed": true },
      { "key": "skills", "weight": 15, "completed": false },
      { "key": "resume", "weight": 10, "completed": true }
    ],
    "social_links": {
      "github": "github.com/budi",
      "linkedin": "linkedin.com/in/budi"
    },
    "preferences": {
      "employment_type": ["internship"],
      "experience_level": ["internship", "entry_level"],
      "salary_min": 5000000,
      "salary_max": 10000000,
      "remote": true,
      "industries": ["technology", "finance"]
    },
    "created_at": "2026-07-01T08:00:00Z",
    "updated_at": "2026-07-24T10:00:00Z"
  }
}
```

### 5.2 Update own profile

`PATCH /users/profile` (Bearer: seeker, employer, campus). Partial update: absent fields are unchanged, `null` clears a nullable field, `social_links` and `preferences` replace the stored object. Response `200` with the profile, as in §5.1. `preferences.talent_pool` (boolean, absent = false) is a seeker's opt-in to the employer talent pool; an update that changes what the talent pool shows of a seeker (the opt-in, or while opted in the name, headline, city or job preferences) publishes `findme.user.talent_profile_updated.v1` (S16, ADR-0028).

```json
{
  "full_name": "Budi Santoso",
  "phone": "+628123456789",
  "bio": "Updated bio",
  "location_city": "Bandung",
  "location_province": "Jawa Barat",
  "headline": "CS Student @ ITB",
  "language": "en",
  "social_links": {
    "github": "github.com/budi",
    "linkedin": "linkedin.com/in/budi"
  },
  "preferences": {
    "employment_type": ["internship"],
    "experience_level": ["internship", "entry_level"],
    "remote": true
  }
}
```

### 5.3 Upload avatar

1. `POST /users/profile/avatar/uploads` (Bearer: seeker, employer, campus; 20/min per user), body `{"content_type": "image/png", "content_length": 48211, "file_name": "me.png"}` (max 2MB, jpg/png/webp). Response `201`: `{object_key, url, method: "PUT", headers, expires_at}`.
2. The browser `PUT`s the file to `url` with `headers`.
3. `POST /users/profile/avatar` with `{"object_key": "user/avatar/0192…"}`. The previous avatar object is deleted.

Response `200`:

```json
{
  "success": true,
  "data": {
    "avatar_url": "https://garage.findme.id/findme-media/user/avatar/0192a3b4…?X-Amz-Signature=…",
    "profile_completeness": 45
  }
}
```

### 5.4 Get authorized seeker profile

`GET /users/{user_id}` (Bearer: employer, campus, or admin, with permission `seeker_profile:read`)

`seeker_profile:read` means the role: employer, campus and admin may read (owner decision 2026-11-09, TDD §5.2). Anonymous callers get `401`; seekers `403 ROLE_NOT_ALLOWED`; a user without a seeker profile `404`. The response never contains private contact data (phone, social links) or resume files. `skill_badges` lists the profile skills verified by a passed AI assessment (`assessment_id`, `skill` id/name/category, `score`, `issued_at`; ADR-0026 §8).

Response `200`:

```json
{
  "success": true,
  "data": {
    "user_id": "0192a3b4-...",
    "full_name": "Budi Santoso",
    "headline": "CS Student @ ITB",
    "avatar_url": "https://...",
    "bio": "...",
    "location_city": "Bandung",
    "skills": [
      { "name": "JavaScript", "level": "intermediate", "verified": true }
    ],
    "educations": [ ],
    "experiences": [ ],
    "portfolios": [ ],
    "skill_badges": [
      { "assessment_id": "0192a3b4-...", "skill": { "id": "0192a3b4-...", "name": "JavaScript", "category": "technical" }, "score": 85, "issued_at": "2026-07-24T10:12:00Z" }
    ]
  }
}
```

### 5.5 Educations

| Method | Path |
|---|---|
| GET | `/users/profile/educations` |
| POST | `/users/profile/educations` |
| PATCH | `/users/profile/educations/{id}` |
| DELETE | `/users/profile/educations/{id}` |

List response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "institution": "Universitas Indonesia",
      "degree": "S1",
      "field_of_study": "Computer Science",
      "gpa": "3.75",
      "start_date": "2023-08-01",
      "end_date": null,
      "is_current": true,
      "description": "Active student"
    }
  ]
}
```

Create request:

```json
{
  "institution": "Universitas Indonesia",
  "degree": "S1",
  "field_of_study": "Computer Science",
  "gpa": "3.75",
  "start_date": "2023-08-01",
  "end_date": null,
  "is_current": true,
  "description": "Active student"
}
```

### 5.6 Experiences

| Method | Path |
|---|---|
| GET | `/users/profile/experiences` |
| POST | `/users/profile/experiences` |
| PATCH | `/users/profile/experiences/{id}` |
| DELETE | `/users/profile/experiences/{id}` |

Create request:

```json
{
  "company_name": "Tokopedia",
  "position": "Frontend Intern",
  "employment_type": "internship",
  "start_date": "2025-06-01",
  "end_date": "2025-08-31",
  "is_current": false,
  "description": "Built Svelte components for checkout flow",
  "achievements": ["Improved page load by 30%", "Shipped 5 features"]
}
```

### 5.7 Skills

| Method | Path | Description |
|---|---|---|
| GET | `/users/skills?q=javascript` | Search master skill list |
| GET | `/users/profile/skills` | List own skills |
| POST | `/users/profile/skills` | Add skill to profile |
| PATCH | `/users/profile/skills/{id}` | Update level |
| DELETE | `/users/profile/skills/{id}` | Remove skill |

Master list response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "name": "JavaScript",
      "category": "technical",
      "icon_url": "https://..."
    }
  ]
}
```

Add request:

```json
{
  "skill_id": "0192a3b4-...",
  "level": "intermediate"
}
```

Update request:

```json
{
  "level": "advanced"
}
```

`GET /users/skills` takes `q`, `category`, `page` and `per_page` and answers with `meta` (§1.6). Adding a skill already on the profile is `409 DUPLICATE_RESOURCE`; an unknown `skill_id` is `422`. Skill changes publish `findme.user.skill_profile_updated.v1`.

Lists on a profile are capped (`422 LIMIT_REACHED`): 50 educations, experiences, skills, resumes and portfolios each, and 5 video CVs. Lists are returned whole, not paginated.

### 5.8 Resumes

| Method | Path | Description |
|---|---|---|
| GET | `/users/profile/resumes` | List resumes |
| POST | `/users/profile/resumes/uploads` | Upload ticket (presign) |
| POST | `/users/profile/resumes` | Confirm an uploaded resume |
| POST | `/users/profile/resumes/{id}/parse` | Retry parsing of the stored file |
| DELETE | `/users/profile/resumes/{id}` | Delete resume |
| PATCH | `/users/profile/resumes/{id}/primary` | Set primary resume (used by quick apply) |

Upload: get a ticket from `POST /users/profile/resumes/uploads` (PDF/DOCX, max 5MB, 20/min per user), `PUT` the file to Garage, then confirm:

```json
{ "object_key": "user/resume/0192…", "is_primary": true }
```

The first resume is primary automatically; deleting the primary makes the newest remaining resume primary.

Parsing runs asynchronously in the User service (owner decision 2026-11-09, TDD §6.4): confirm answers `201` with `parse_status: "pending"`; the client polls the list until it is `parsed` or `parse_failed`. Example after parsing:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "file_url": "https://garage.findme.id/findme-resumes/user/resume/0192a3b4…?X-Amz-Signature=…",
    "file_name": "resume_budi.pdf",
    "file_type": "pdf",
    "file_size_kb": 450,
    "parse_status": "parsed",
    "parse_error": null,
    "parsed_data": {
      "name": "Budi Santoso",
      "email": "budi@example.com",
      "skills": ["JavaScript", "Svelte", "Node.js"],
      "experience": [ ],
      "education": [ ]
    },
    "is_primary": true,
    "uploaded_at": "2026-07-24T10:00:00Z"
  }
}
```

Parse failure: a file that passes MIME, magic-byte, and size checks is always stored. If parsing fails the resume shows `parse_status: "parse_failed"`, a safe `parse_error` code (`NO_TEXT`, `UNREADABLE`, `STORAGE_UNAVAILABLE` when the stored file cannot be read, `TIMEOUT` when parsing takes longer than 30 s) and `parsed_data: null`. No resume stays `pending` indefinitely. A successful parse adds matched master skills (level `beginner`), and experiences and educations with a start date that are not already on the profile, in one transaction; name and email are not applied. There is never a partial overwrite. The seeker can retry a failed parse with `POST /users/profile/resumes/{id}/parse` (`202`, back to `pending`; `409 PARSE_NOT_RETRYABLE` for any other status) or correct the profile manually. An invalid file returns `422 INVALID_FILE` and nothing is stored.

Applications keep an immutable snapshot of the resume taken at apply time, so deleting or replacing a resume does not affect submitted applications.

### 5.9 Portfolios

| Method | Path |
|---|---|
| GET | `/users/profile/portfolios` |
| POST | `/users/profile/portfolios` |
| PATCH | `/users/profile/portfolios/{id}` |
| DELETE | `/users/profile/portfolios/{id}` |

Create request:

```json
{
  "title": "Personal Website",
  "url": "https://budi.dev",
  "type": "website",
  "description": "My personal portfolio website built with SvelteKit"
}
```

### 5.10 Video CV

| Method | Path |
|---|---|
| GET | `/users/profile/video-cvs` |
| POST | `/users/profile/video-cvs/uploads` (ticket) |
| POST | `/users/profile/video-cvs` (confirm) |
| DELETE | `/users/profile/video-cvs/{id}` |

Upload: ticket (mp4/webm, max 50MB), `PUT` to Garage, then confirm with `{"object_key": "user/video/0192…", "duration_seconds": 45}`. The duration is read by the browser from the media element and must be 1–60 (SRS FR-211 note).

### 5.11 Campus integration

A campus is an `organization` with `type=campus` (owned by the Job Service). Student affiliations are owned by the User Service.

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/users/student-affiliations/evidence/uploads` | seeker | Presign the evidence upload (JPG, PNG, WebP or PDF, max 5 MB; S10) |
| GET | `/users/student-affiliations` | seeker | The caller's affiliation requests with status (S10) |
| POST | `/users/student-affiliations` | seeker | Submit an affiliation for verification. Body: `campus_organization_id`, `student_number`, academic email, evidence file reference |
| GET | `/campus/student-affiliations/{affiliation_id}/evidence` | campus | Presigned download of the evidence (5 minutes; S10) |
| GET | `/campus/dashboard` | campus | Campus dashboard: affiliated students and affiliation statistics (application and internship statistics come from `GET /organizations/me/campus-stats`, 6.1) |
| GET | `/campus/students` | campus | List affiliated students (page-based) |
| POST | `/campus/student-affiliations/{affiliation_id}/verify` | campus | Verify an affiliation |
| POST | `/campus/student-affiliations/{affiliation_id}/reject` | campus | Reject an affiliation |

Only an affiliation with `status=verified` grants access to `campus_only` jobs of that campus (see 6.3).

Decisions (S10, ADR-0022; machine contract `contracts/openapi/user/affiliations.yaml`): the evidence is required and confirmed on submit; one pending or verified affiliation per seeker and campus (`409 DUPLICATE_RESOURCE`), at most 10 per seeker (`422 LIMIT_REACHED`); a rejected request with the same student number is reopened. Any member of the campus organization decides a `pending` affiliation once (`409 INVALID_STATE`); a rejection carries a 5–500 character reason. Another campus's affiliation is `404 NOT_FOUND`; a campus user without an organization `404 ORGANIZATION_NOT_FOUND`; Job unreachable `503 SERVICE_UNAVAILABLE`. User checks the campus through Job `GetOrganizationSummaries` and the decider through `GetMemberOrganization`. `GET /users/profile` and `GET /users/{user_id}` carry `verified_campuses` (the "Verified Student" badge, FR-804). Evidence is deleted 30 days after the decision.

---

## 6. Job Service

### 6.1 Organization profile (company or campus)

The machine contract is `contracts/openapi/job/organizations.yaml` (S3). A user belongs to at most one organization: an employer owns or joins a `company`, a campus user a `campus` (`403 ROLE_NOT_ALLOWED` otherwise). Seekers and admins get `403 ROLE_NOT_ALLOWED`; a caller without an organization gets `404 ORGANIZATION_NOT_FOUND` (the web app starts the onboarding wizard).

Member roles (FR-226, owner decision 2026-11-09): company `owner | hr | recruiter`, campus `owner | campus_admin | staff`. The creator is the `owner`. **Managers** (owner and hr in a company, owner and campus_admin in a campus) edit the profile, upload images and manage members and invitations; other members read only (`403 FORBIDDEN`). Only the owner requests verification.

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/organizations/me` | member | Own organization, with `my_role` |
| POST | `/organizations/me` | employer, campus | Create organization; the slug is generated from the name (`-2`, `-3`… on collision) and never changes; `409 DUPLICATE_RESOURCE` when the caller already belongs to one |
| PATCH | `/organizations/me` | manager | Partial update (`null` clears a field) |
| POST | `/organizations/me/logo/uploads` | manager | Presigned logo upload (§1.8, 2 MB) |
| POST | `/organizations/me/logo` | manager | Confirm the logo `object_key`; replaces the previous logo |
| POST | `/organizations/me/photos/uploads` | manager | Presigned photo upload (§1.8, 5 MB); `422 LIMIT_REACHED` at 10 photos |
| POST | `/organizations/me/photos` | manager | Confirm a photo `object_key` (cap checked again) |
| DELETE | `/organizations/me/photos/{photo_id}` | manager | Delete a photo |
| PATCH | `/organizations/me/culture` | manager | Culture and benefits (company only, `422 invalid_value` on campus) |
| PATCH | `/organizations/me/academic` | manager | Academic metadata (campus only, `422 invalid_value` on company) |
| POST | `/organizations/me/verification-request` | owner | `unverified`/`rejected` → `pending` (admin queue, FR-708); else `409 INVALID_STATE` |
| GET | `/organizations/by-slug/{slug}` | Public | Public organization profile |
| GET | `/organizations/me/members` | member | List members (owner first) |
| POST | `/organizations/me/members` | manager | Invite a member by email; at most 50 open invitations per organization (`422 LIMIT_REACHED`) |
| DELETE | `/organizations/me/members/{member_id}` | manager | Remove a member; the owner cannot be removed (`409 INVALID_STATE`) |
| GET | `/organizations/me/invitations` | manager | Pending invitations |
| DELETE | `/organizations/me/invitations/{invitation_id}` | manager | Revoke a pending invitation |
| POST | `/organizations/invitations/accept` | employer, campus | Accept an invitation with the emailed token |
| GET | `/organizations/me/campus-stats` | campus | Application and internship statistics of the campus's verified students (S10) |
| GET | `/organizations/campuses` | Public | Directory of live campus organizations by name, page-based (S10, ADR-0022) |

Company-only fields (`industry`, `employee_count`, `culture`, `benefits`) are rejected on a campus with `422 invalid_value`; `academic_metadata` `{accreditation, faculties[], study_programs[], student_count}` is campus only. A campus organization receives the campus partnership plan (FR-517); Payment reads the organization through `GetOrganizationBillingInfo` (S5).

**Invitations (FR-226, owner decision 2026-11-09).** Inviting stores `job.organization_invitations` (ERD §6.2.1) with a SHA-256 hash of a random token valid for **7 days**, and emails `{WEB_ORIGIN}[/en]/invitations/accept?token=…` through Notification `SendTransactionalEmail` (`TEMPLATE_MEMBER_INVITE`, variables `link`, `organization_name`; the email language follows `Accept-Language`). Re-inviting an address revokes its open invitation. The invited role must belong to the organization type (`422 invalid_value`); `owner` cannot be invited. Holding the token is the proof of the address (the access token carries no email): accepting needs a signed-in employer (company) or campus (campus) account that belongs to no organization; an unknown, used, revoked or expired token is `422 INVITE_INVALID`.

Create request:

```json
{
  "type": "company",
  "name": "PT Tech Startup",
  "description": "We build awesome products",
  "industry": "Technology",
  "website": "https://techstartup.id",
  "location_city": "Jakarta",
  "location_province": "DKI Jakarta",
  "employee_count": 50
}
```

Culture request:

```json
{
  "culture": {
    "values": ["Innovation", "Collaboration"],
    "description": "We value..."
  },
  "benefits": ["Health insurance", "Flexible hours", "Remote work"]
}
```

Public profile response `200` (FR-225, FR-228). `verified` is true only when an admin verified the organization; the verification status, note and members are never public. `active_jobs` lists the active jobs visible to the caller (filled from S6):

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "type": "company",
    "name": "Tech Startup Indonesia",
    "slug": "tech-startup-indonesia",
    "logo_url": "https://…presigned…",
    "description": "We build awesome products",
    "industry": "Technology",
    "website": "https://techstartup.id",
    "location_city": "Jakarta",
    "location_province": "DKI Jakarta",
    "employee_count": 50,
    "photos": [{ "id": "0192a3b4-...", "url": "https://…presigned…" }],
    "culture": { "values": ["Innovation"], "description": null },
    "benefits": ["Health insurance"],
    "academic_metadata": null,
    "verified": true,
    "active_jobs": []
  }
}
```

Invite member request:

```json
{
  "email": "hr@techstartup.id",
  "role": "hr"
}
```

Campus statistics (`GET /organizations/me/campus-stats`, Bearer: campus member; FR-801, FR-805): Job resolves the campus's verified student IDs with User `ListCampusStudentIDs` and aggregates its own application data. Query `start_date`, `end_date` (optional). Response `200`:

```json
{
  "success": true,
  "data": {
    "verified_students": 120,
    "students_with_applications": 85,
    "applications_by_status": {
      "submitted": 140,
      "reviewed": 60,
      "shortlisted": 25,
      "interview": 12,
      "offered": 9,
      "rejected": 70
    },
    "campus_only_jobs_active": 6,
    "internship": { "total": 40, "active": 9, "completed": null, "dropped_out": null }
  }
}
```

`internship.total` counts students who applied to an `internship` job and `internship.active` students with an `offered` internship application; `completed` and `dropped_out` are `null` because FINDME does not track an internship after the offer (S10, ADR-0022). Dates are Asia/Jakarta days, inclusive; `end_date` before `start_date` is `422`. A seeker, employer or admin is `403 ROLE_NOT_ALLOWED`; User unreachable `503`.

### 6.2 Company reviews

Reviews apply only to organizations with `type=company`. Ratings `overall`, `culture`, `compensation`, `work_life_balance` are integers 1 to 5.

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/organizations/{organization_id}/reviews` | seeker | Submit a review; eligibility is verified from an `offered` application ([ADR-0032](adr/0032-company-reviews.md) §1) |
| GET | `/organizations/{organization_id}/reviews` | Public | Rating summary and approved reviews only (page-based) |

Moderation: `GET /admin/company-reviews` and `POST /admin/company-reviews/{review_id}/approve|reject` (section 10.10), backed by Job `ListCompanyReviewsForModeration` and `ModerateCompanyReview`.

S20 rules ([ADR-0032](adr/0032-company-reviews.md), Proposed):

- A campus, unknown or deleted organization is `404 NOT_FOUND` on both endpoints.
- **Write (FR-1101).** Seeker only (`403 ROLE_NOT_ALLOWED` otherwise). The seeker needs at least one application with `status = offered` to a job of the company (closed or expired jobs count, deleted ones do not); otherwise `403 FORBIDDEN` ("Only people who interned or worked at this company can review it"). Profile experience is not evidence. One review per seeker per company, whatever its status: a second one, also after a rejection, is `409 DUPLICATE_RESOURCE`. There is no edit or delete. Body: `rating_overall`, `rating_culture`, `rating_compensation`, `rating_work_life_balance` (required integers 1–5), `title` (optional, ≤ 120 after trim; blank becomes `null`), `body` (required, 20–5000 after trim); `422 VALIDATION_FAILED` otherwise. Response `201` with `{id, organization_id, title, body, rating_overall, rating_culture, rating_compensation, rating_work_life_balance, status, created_at}` (`status` `pending`). Limit 10 per hour per user (`429` with `Retry-After`). The seeker is not notified of the moderation decision.
- **Read (FR-1102, FR-1103).** No token. `page`, `per_page` (default 10, max 50). Approved reviews only, `created_at DESC, id DESC`. `data` is `{summary, reviews}`: `summary` = `{count, average_overall, average_culture, average_compensation, average_work_life_balance, distribution}` over every approved review (averages rounded to one decimal, `null` when `count = 0`; `distribution` maps `"1"`–`"5"` to the number of reviews with that `rating_overall`). A review is `{id, title, body, rating_overall, rating_culture, rating_compensation, rating_work_life_balance, created_at}`; the author is never exposed.

### 6.3 List jobs (audience-aware)

`GET /jobs` (Optional)

Anonymous callers see only `visibility=public`. An authenticated seeker also sees `campus_only` jobs when they have a `verified` student affiliation with the campus in `audience_organization_id` (checked through User `CheckCampusAudienceAccess`). Ineligible jobs are omitted from results. S7 delivered the public part; S10 adds `campus_only` jobs: one `CheckCampusAudienceAccess` call per seeker search returns `verified_organization_ids`. A User outage serves public jobs only (ADR-0022).

| Param | Type | Description |
|---|---|---|
| `q` | string | Keyword search (title, requirements, description; typo tolerant on title and organization name), max 200 |
| `employment_type` | string, repeatable | `internship`, `full_time`, `part_time`, `contract`, `freelance` (multi-select: any matches) |
| `experience_level` | string, repeatable | `internship`, `entry_level` (multi-select) |
| `location_city` | string | City, case-insensitive exact |
| `location_province` | string | Province, case-insensitive exact |
| `is_remote` | boolean | `true` remote only, `false` on-site only |
| `salary_min` | int | The salary range reaches at least this (`salary_max`, else `salary_min`); jobs without salary are excluded |
| `salary_max` | int | The salary range starts at most at this (`salary_min`, else `salary_max`); `salary_min > salary_max` is `422` |
| `category_id` | uuid | Category, or a top-level category with its subcategories |
| `organization_id` | uuid | Organization |
| `experience_years_min` | int | The seeker's years of experience: jobs asking for at most this many years |
| `sort` | string | `posted_at:desc`, `salary:desc`, `relevance` |
| `page` | int | Page number |
| `per_page` | int | Items per page (max 100) |

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "title": "Frontend Intern",
      "organization": {
        "id": "0192a3b4-...",
        "name": "Tokopedia",
        "logo_url": "https://...",
        "verification_status": "verified"
      },
      "employment_type": "internship",
      "experience_level": "internship",
      "location_city": "Jakarta",
      "is_remote": false,
      "salary_min": 3000000,
      "salary_max": 5000000,
      "currency": "IDR",
      "duration_months": 3,
      "application_deadline": "2026-08-15",
      "is_featured": true,
      "view_count": 150,
      "application_count": 23,
      "posted_at": "2026-07-20T08:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 150,
    "total_pages": 8
  }
}
```

### 6.4 Get public job detail by slug

`GET /public/jobs/{slug}` (Optional). Web route: `/jobs/{slug}`.

The web app uses this slug endpoint for the public job detail page and fetches it client-side. Public jobs are readable anonymously. A `campus_only` job is returned only to a seeker with a matching verified affiliation; every other caller receives `404`, so restricted listings are not revealed.

Response `200` (fields defined by the OpenAPI `JobDetail` schema):

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "slug": "frontend-intern-tokopedia",
    "title": "Frontend Intern",
    "organization": {
      "id": "0192a3b4-...",
      "type": "company",
      "name": "Tokopedia",
      "slug": "tokopedia",
      "logo_url": "https://...",
      "verification_status": "verified"
    },
    "description": "We are looking for a frontend intern...",
    "requirements": "Requirements:\n- Svelte\n- TypeScript",
    "employment_type": "internship",
    "experience_level": "internship",
    "location_city": "Jakarta",
    "location_province": "DKI Jakarta",
    "is_remote": false,
    "salary_min": 3000000,
    "salary_max": 5000000,
    "currency": "IDR",
    "duration_months": 3,
    "start_date": "2026-09-01",
    "application_deadline": "2026-08-15",
    "experience_years_min": 0,
    "visibility": "public",
    "audience_organization_id": null,
    "category": { "id": "0192a3b4-...", "name": "Frontend", "slug": "frontend" },
    "required_skills": [ { "id": "0192a3b4-...", "name": "Svelte" } ],
    "nice_to_have_skills": [ { "id": "0192a3b4-...", "name": "Tailwind" } ],
    "is_featured": false,
    "status": "active",
    "view_count": 150,
    "application_count": 23,
    "posted_at": "2026-07-20T08:00:00Z"
  }
}
```

SEO: the job detail page renders a `JobPosting` JSON-LD block client-side from this response and sets the canonical URL `/jobs/{slug}`. See 6.14 for sitemap and robots.

S7 additions to the example (OpenAPI `JobDetail` is authoritative): `is_sponsored`, `closed_at`, `updated_at` and `similar_jobs` (up to 4 `{id, slug, title, organization_name, employment_type, location_city, is_remote, posted_at}`); `moderation_status`, `organization_id` and `created_at` are not public. The list items of 6.3 also carry `slug`, `location_province`, `is_sponsored` and the organization's `type` and `slug`.

### 6.4.1 Search and SEO decisions (S7, owner delegated 2026-11-10; ADR-0019)

- **Searchable job:** `active`, `public`, not deleted, not `rejected`, of a live organization and not past its deadline (the hourly expiry sweep may lag). The same rule feeds `/sitemaps/jobs.xml`.
- **Detail:** `active`, `closed` and `expired` public jobs stay readable (a closed posting keeps its page, a "closed" banner, `noindex` and JSON-LD `validThrough`); drafts, deleted, rejected and `campus_only` jobs and jobs of deleted organizations are `404 NOT_FOUND`.
- **Auth:** both reads are "Optional" (`security: [{}, bearerAuth]`, `go-kit/authjwt` `Verifier.Optional`): a valid token adds the caller; an expired token is `401 TOKEN_EXPIRED` so the client refreshes and retries; a missing, invalid or revoked token is served as anonymous, so a stale session never breaks a public page. A `campus_only` detail is served only to a seeker its campus verified; anyone else gets `404`; a User outage is `503`. Similar jobs and the sitemap stay public-only (S10, ADR-0022).
- **Keyword:** `websearch_to_tsquery('simple', q)` over `search_vector` (ADR-0014) OR trigram word similarity (`<%`, threshold 0.5 set per transaction; the pg_trgm default 0.6 misses one dropped letter) on the title and the organization name. The three matches are a union of index scans.
- **Order:** sponsored, then featured first (FR-307, FR-308), then the chosen sort: `posted_at:desc`; `salary:desc` by the higher end of the range, jobs without salary or not in IDR last (salary filters also match IDR jobs only, the UI amounts are rupiah); `relevance` = `ts_rank_cd` + title word similarity (without `q` it falls back to `posted_at:desc`).
- **Pagination:** page-based (FR-314, §1.6): default 20, `per_page` above 100 is `422 VALIDATION_FAILED` like every schema violation. ADR-0014's keyset pagination applies to feeds (recommendations, alerts), not to this numbered result list. The total comes from the same query (`count(*) OVER ()`).
- **View count (FR-316):** a read of an active job counts once per viewer per day (Asia/Jakarta): the viewer is the token's user, else the client IP. The marker `job:view:<job_id>:<yyyymmdd>:<sha256(viewer) prefix>` lives in Redis for 25 hours (ADR-0011 ephemeral data; the IP is never stored in clear); the count itself is `job.jobs.view_count`. A Redis failure skips the count, never the read. Views do not touch `updated_at`.
- **Similar jobs:** up to 4 searchable jobs, same category first, then the same employment type, newest first. A failed similar-jobs read leaves the list empty instead of failing the detail.
- **Logos:** presigned (5 minutes) once per distinct organization of a page; a signing failure leaves `logo_url` null.
- **Cache (NFR-503, Q3, ADR-0035):** the page and the total of a search are cached in Redis for 10 seconds (`job:search:page:*` and `job:search:count:*`, keyed by a hash of the whole validated query including the caller's verified campuses), so a change to a job shows in search results after at most 10 seconds. `is_saved`, logo URLs, the detail and the view count are never cached; a Redis failure only skips the cache.
- **Performance (NFR-109):** p95 of `GET /jobs`, measured around the handler over 10,000 seeded jobs, stays under 100 ms (`TC-JOB-318` perf test).

### 6.5 Get job for management

`GET /jobs/{job_id}` (Bearer: member of the owning organization, or admin)

UUID-based lookup used by management screens. Returns the same shape as 6.4 plus management fields (`status`, moderation state). Other callers receive `404`.

### 6.6 Create job

`POST /jobs` (Bearer: employer or campus organization member with job-management permission)

`visibility` is `public` or `campus_only`. `campus_only` requires `audience_organization_id` (a campus organization); a `public` job must not have one. Jobs are created as `draft`. `is_featured: true` requires a plan with the featured feature; Job checks plan features with Payment `GetOrganizationEntitlements` when a flag is switched on (read fresh, owner delegation S6) and returns `403 FORBIDDEN` otherwise.

```json
{
  "title": "Frontend Intern",
  "description": "We are looking for a frontend intern...",
  "requirements": "Requirements:\n- Svelte\n- TypeScript",
  "employment_type": "internship",
  "experience_level": "internship",
  "location_city": "Jakarta",
  "location_province": "DKI Jakarta",
  "is_remote": false,
  "salary_min": 3000000,
  "salary_max": 5000000,
  "currency": "IDR",
  "duration_months": 3,
  "start_date": "2026-09-01",
  "application_deadline": "2026-08-15",
  "experience_years_min": 0,
  "visibility": "public",
  "audience_organization_id": null,
  "category_id": "0192a3b4-...",
  "required_skills": ["0192a3b4-...", "0192a3b4-..."],
  "nice_to_have_skills": ["0192a3b4-..."],
  "is_featured": false
}
```

Response `201`:

```json
{
  "success": true,
  "message": "Job created successfully",
  "data": {
    "id": "0192a3b4-...",
    "slug": "frontend-intern-tokopedia",
    "status": "draft",
    "posted_at": null
  }
}
```

### 6.7 Job lifecycle (owner)

| Method | Path | Description |
|---|---|---|
| PATCH | `/jobs/{job_id}` | Update job (same visibility rules as create) |
| POST | `/jobs/{job_id}/publish` | `draft` to `active`, sets `posted_at`; consumes a publish entitlement |
| POST | `/jobs/{job_id}/close` | Close job |
| DELETE | `/jobs/{job_id}` | Soft delete |
| POST | `/jobs/{job_id}/duplicate` | New `draft` copied from an existing job. Applications, counters, moderation state, `posted_at`, and `closed_at` are not copied |

Publish entitlement: Job calls Payment `ReserveJobPublishEntitlement`, persists the active state, then calls `CommitJobPublishEntitlement`; on failure it calls `ReleaseJobPublishEntitlement`. Active subscription quota is used first, then purchased post credits. The business key `(organization_id, job_id)` prevents double consumption even when retries use different request keys. Reserve returns a monotonic `generation` that commit and release must echo. Publishing emits `findme.job.posted.v1`.

Campus organizations hold the campus partnership plan (unlimited `campus_only` postings, no payment). Their publishes take the same Reserve/Commit path, which always succeeds for that plan.

Publish response `200`:

```json
{
  "success": true,
  "message": "Job published successfully",
  "data": {
    "id": "0192a3b4-...",
    "status": "active",
    "posted_at": "2026-07-24T10:00:00Z"
  }
}
```

### 6.8 List own organization's jobs

`GET /jobs/my` (Bearer: employer, campus)

| Param | Type | Description |
|---|---|---|
| `status` | string | `draft`, `active`, `closed`, `expired` |
| `sort` | string | `posted_at:desc` (default; drafts last), `application_count:desc` |
| `page`, `per_page` | int | Page-based (§1.6) |

`meta` is `PageMeta` plus `status_counts` (`draft`, `active`, `closed`, `expired`) of the whole organization, independent of the filter.

`GET /jobs/entitlements` (Bearer: employer, campus) returns what the organization can publish now, read from Payment `GetOrganizationEntitlements` without the cache: `plan_name`, `trial`, `valid_until`, `unlimited_posts`, `subscription_posts_remaining`, `post_credits_remaining`, `featured`, `sponsored`. The publish confirmation shows it (FR-304) and the editor offers the premium flags from it.

### 6.8.1 Job management decisions (S6, owner delegated 2026-11-10)

- **Who manages jobs:** every member of the owning organization (company owner, hr, recruiter; campus owner, campus_admin, staff). An admin may read a job (`GET /jobs/{id}`) but changes none (`403 ROLE_NOT_ALLOWED`); a seeker gets `403 ROLE_NOT_ALLOWED`; a caller without an organization `404 ORGANIZATION_NOT_FOUND`; another organization's job is `404 NOT_FOUND`.
- **Responses:** create, update, publish, close and duplicate return the whole management `Job` (6.5), a superset of the fields shown in 6.6/6.7.
- **Validation (FR-310):** title 5–255 and description 50–20 000 characters after trimming; the deadline is not before today in Asia/Jakarta, checked when the deadline is set and again at publish. Field codes `too_short`, `past_date`, `out_of_range`, `invalid_value`, `required`. Unknown skill ids or a skill both required and nice to have are `422`; at most 20 skills per list.
- **Skills:** stored as master-list ids; Job checks new ids and resolves names through User `GetSkills` (cached 10 minutes). User unavailable on write is `503`; on read the names are `null`.
- **Visibility:** a campus organization posts only `campus_only` jobs for itself (FR-517); a company may target any live campus organization. The company editor chooses public or one campus on creation; the campus editor is fixed to its own campus (S10). A verified student may apply to and save a campus-only job of their campus; anyone else gets `404` (ADR-0022); the audience cannot change once the job is published (`422`, field `visibility`).
- **Lifecycle:** drafts and active jobs can be edited; closed and expired ones only read (`409 INVALID_STATE`). Only an active job closes. Delete is a soft delete in any status. The slug (`<title>-<organization slug>[-n]`) is set on create and never changes. An active job whose deadline has passed is marked `expired` by an hourly sweep.
- **Publish:** the job row is locked for the whole publish, so concurrent publishes run one after another and only the first holds a post. No post left is `403 ENTITLEMENT_REQUIRED`; Payment unreachable is `503 SERVICE_UNAVAILABLE` (nothing changes); a featured or sponsored flag the plan no longer allows is `403 FORBIDDEN` (checked against fresh entitlements). A commit Payment does not answer is retried in the background (doubling delay, 6 attempts) before the 10-minute reservation expires; at shutdown a waiting retry makes one last attempt and the service waits for it. Payment and User calls use the 2 s default deadline (TDD §4.2).
- **Premium flags:** `is_featured` / `is_sponsored` need the plan feature when they are switched on (`403 FORBIDDEN`), read fresh from Payment so a plan that just expired never lets a new flag through. On `findme.subscription.expired.v1` Job re-reads the organization's entitlements and clears the flags the current plan no longer allows (FR-514). A duplicate never copies them.
- **Active-job reads:** `ListActiveJobs` (AI) and the public profile's `active_jobs` leave out jobs of soft-deleted organizations and jobs an admin rejected.
- **ADR check:**
  - ADR-0006: gRPC through allowlisted RPCs, per-service token, 2 s deadline.
  - ADR-0007: outbox `findme.job.posted.v1`; the idempotent consumer `job-plan-changes` records `processed_events`.
  - ADR-0008: `job` schema only; skills are logical ids, read through User `GetSkills`.
  - ADR-0011: no business data in Redis; the skill-name cache lives in process memory.
  - ADR-0014: `search_vector` A title, B requirements (skills/keywords), C description; ERD §14.3 corrected to match.
  - ADR-0015: the entitlement flow stays on the Payment side.
- **Description format:** plain text; blank lines split paragraphs and lines starting with `- ` are bullets. No HTML or rich-text markup is stored or rendered.

### 6.9 Apply and quick apply

`POST /jobs/{job_id}/apply` (Bearer: seeker, 10/min per user)

```json
{
  "cover_letter": "I am interested in this position because...",
  "resume_id": "0192a3b4-...",
  "answers": {
    "question_1": "Answer here",
    "question_2": "Answer here"
  }
}
```

Job calls User `GetApplicationResume(user_id, resume_id)` for the ownership check and an immutable snapshot of the resume object metadata. The application keeps pointing to that snapshot even if the source resume is later changed or deleted. Emits `findme.application.submitted.v1`.

Response `201`:

```json
{
  "success": true,
  "message": "Application submitted successfully",
  "data": {
    "id": "0192a3b4-...",
    "job_id": "0192a3b4-...",
    "status": "submitted",
    "resume_url": "https://snapshot.example/resume.pdf",
    "applied_at": "2026-07-24T10:00:00Z"
  }
}
```

`POST /jobs/{job_id}/quick-apply` (Bearer: seeker, 10/min per user): applies without a cover letter, using `GetApplicationResume(user_id, use_primary=true)` and the same immutable snapshot. Same response shape.

Errors: `409 ALREADY_APPLIED`, `429 APPLICATION_LIMIT_REACHED`.

S8 rules (ADR-0020):
- Only a `seeker` applies (`403 ROLE_NOT_ALLOWED` otherwise), and only to a job in the S7 public set (active, `public`, live, not rejected, deadline not passed); anything else is `404 NOT_FOUND`.
- `Idempotency-Key` is optional (1–255 chars). Repeating the first request's key and body replays its `201`. The same key with another body is `409 IDEMPOTENCY_KEY_REUSED`.
- Apply and quick apply each allow 10 requests per minute per user; the 429 code is `APPLICATION_LIMIT_REACHED`.
- `cover_letter` is at most 5,000 characters. `answers` holds at most 20 entries (key ≤ 64, value ≤ 2,000 characters); jobs have no custom questions yet.
- Another user's `resume_id` is `422 VALIDATION_FAILED` (`resume_id`, `not_found`). A quick apply without any resume is `422` (`resume_id`, `required`). A file that is not a PDF or DOCX is `422 INVALID_FILE`. A User or storage outage is `503 SERVICE_UNAVAILABLE`.
- The snapshot is a copy in `findme-resumes` under `job/applications/<application_id>`. `resume_url` is the API path `/api/v1/applications/{application_id}/resume`.

### 6.10 Applications (seeker)

`GET /applications` (Bearer: seeker)

| Param | Type | Description |
|---|---|---|
| `status` | string | `submitted`, `reviewed`, `shortlisted`, `interview`, `offered`, `rejected` |
| `sort` | string | `applied_at:desc`, `status_updated_at:desc` |

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "job": {
        "id": "0192a3b4-...",
        "title": "Frontend Intern",
        "organization": {
          "name": "Tokopedia",
          "logo_url": "https://..."
        }
      },
      "status": "shortlisted",
      "applied_at": "2026-07-20T10:00:00Z",
      "status_updated_at": "2026-07-22T14:00:00Z"
    }
  ]
}
```

Paged by `page` / `per_page` (API §1.6, default 20, max 100). `job_id` (uuid) narrows the list to the caller's application to that job, so the job page can show "already applied" (ADR-0020).

`GET /applications/{application_id}` (Bearer: seeker, owner): application detail. It adds `cover_letter`, `answers` and `resume` (`url`, `file_name`, `content_type`) to the list item. Another seeker's application is `404 NOT_FOUND`.

`GET /applications/{application_id}/resume` (Bearer: the applicant, or a member of the job's organization): `{url, expires_at}`, a 5-minute presigned download URL of the resume snapshot (FR-341). The response is JSON rather than a redirect, because a plain link cannot carry the bearer token. Anyone else gets `404 NOT_FOUND`.

### 6.11 Applicants (employer)

`GET /jobs/{job_id}/applicants` (Bearer: member of the job's organization)

| Param | Type | Description |
|---|---|---|
| `status` | string | Application status |
| `sort` | string | `applied_at:desc`, `ats_score:desc` |
| `skill_id` | uuid | Skill filter |
| `min_ats_score` | int | Minimum ATS score (0–100); applicants without a score are left out |
| `badge_skill_id` | uuid | Applicants holding an AI skill badge for this skill (FR-340, ADR-0026 §9) |
| `page`, `per_page` | int | Page-based; `per_page` default 20, max 50 |

Filtering and sorting happen before pagination on Job's own applicant search projection. Job keeps that projection current idempotently from `findme.user.skill_profile_updated.v1`, `findme.resume.analysis_completed.v1`, and `findme.skill.badge_issued.v1`; there are no cross-schema queries.

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "user": {
        "id": "0192a3b4-...",
        "full_name": "Budi Santoso",
        "avatar_url": "https://...",
        "headline": "CS Student @ UI",
        "location_city": "Jakarta",
        "profile_completeness": 85
      },
      "status": "submitted",
      "cover_letter": "I am interested...",
      "resume": { "url": "/api/v1/applications/0192a3b4-.../resume", "file_name": "cv.pdf", "content_type": "application/pdf" },
      "ats_score": 78,
      "skill_badges": [
        {
          "id": "0192a3b4-...",
          "skill": { "id": "0192a3b4-...", "name": "JavaScript", "category": "technical" },
          "score": 90,
          "issued_at": "2026-07-19T10:00:00Z"
        }
      ],
      "applied_at": "2026-07-20T10:00:00Z"
    }
  ]
}
```

Any member of the job's organization (`employer` or `campus`) may read and change applicants (ADR-0020). Another organization's job is `404 NOT_FOUND`. The profile fields come from User `GetUserProfile`; they are `null` for a deleted account. `ats_score` and `skill_badges` come from the projection (fed by AI events since S14); badge skill names come from User `GetSkills`.

`PATCH /applications/{application_id}/status` (Bearer: member of the job's organization). Emits `findme.application.status_changed.v1`.

```json
{
  "status": "shortlisted"
}
```

Transitions (ADR-0020):
- the order is `submitted → reviewed → shortlisted → interview → offered`; a change moves forward and may skip stages;
- `rejected` is reachable from any open status;
- `offered` and `rejected` are final;
- anything else is `409 INVALID_STATE`.

The `note` field was dropped (no column, no consumer).

Response `200`:

```json
{
  "success": true,
  "message": "Application status updated",
  "data": {
    "id": "0192a3b4-...",
    "status": "shortlisted",
    "status_updated_at": "2026-07-24T10:00:00Z"
  }
}
```

`PATCH /applications/bulk-status` (Bearer: member of the jobs' organization):

```json
{
  "application_ids": ["0192a3b4-...", "0192a3b4-..."],
  "status": "rejected"
}
```

Bulk update takes 1–100 distinct ids and is all or nothing (ADR-0020):
- an id outside the caller's organization makes the whole request `404 NOT_FOUND`;
- an invalid transition makes it `409 INVALID_STATE`, with `errors[].field` = `application_ids[<index>]`;
- each changed application emits its own event.

The response `data` lists `{id, status, status_updated_at}` in request order.

### 6.12 Saved jobs, saved searches, categories

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/saved-jobs` | seeker | List saved jobs |
| POST | `/jobs/{job_id}/save` | seeker | Save job |
| DELETE | `/jobs/{job_id}/save` | seeker | Unsave job |
| GET | `/saved-searches` | seeker | List saved searches |
| POST | `/saved-searches` | seeker | Create saved search with alert frequency |
| PATCH | `/saved-searches/{id}` | seeker | Update |
| DELETE | `/saved-searches/{id}` | seeker | Delete |
| GET | `/categories` | Public | Category tree |

Saved search request:

```json
{
  "name": "Frontend Intern in Jakarta",
  "filter_params": {
    "q": "frontend",
    "employment_type": ["internship"],
    "experience_level": ["internship"],
    "location_city": "Jakarta",
    "salary_min": 3000000
  },
  "alert_frequency": "daily"
}
```

`filter_params` holds the filters of `GET /jobs` (§6.3) with the same names, bounds and meaning (multi-selects are arrays); `alert_frequency` is `instant`, `daily`, `weekly` or `off` (default). A seeker keeps at most 20 saved searches (`422 LIMIT_REACHED`). `POST /jobs/{job_id}/save` is idempotent (`201` new, `200` already saved) and works for a job whose public page exists; `DELETE` is idempotent. Search results and the public job detail carry `is_saved` (ADR-0021).

The Job Service evaluates saved-search criteria and frequency and publishes `findme.job.alert_triggered.v1`; the Notification Service only delivers it. Instant alerts follow `findme.job.posted.v1`; daily and weekly digests are sent at most once per 24 hours / 7 days, with at most 20 jobs, and a job is never alerted twice to the same saved search (ADR-0021).

Categories response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "name": "Technology",
      "slug": "technology",
      "children": [
        { "id": "0192a3b4-...", "name": "Frontend", "slug": "frontend" }
      ]
    }
  ]
}
```

### 6.13 Talent pool and analytics (employer)

Talent pool and analytics access is gated by plan features from Payment `GetOrganizationEntitlements` (`talent_pool`, `analytics`; cached 60 s). A caller without the feature receives `403 FORBIDDEN`.

`GET /talent-pool` (Bearer: employer whose plan includes talent pool access)

| Param | Type | Description |
|---|---|---|
| `q` | string | Name, headline |
| `skill_id` | uuid | Skill |
| `min_ats_score` | int | Minimum ATS score |
| `location_city` | string | City |
| `employment_type` | string | Employment preference |
| `experience_level` | string | Experience-level preference |

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "user_id": "0192a3b4-...",
      "full_name": "Budi Santoso",
      "avatar_url": "https://...",
      "headline": "CS Student @ UI",
      "location_city": "Jakarta",
      "skills": [
        { "name": "Svelte", "level": "advanced", "verified": true }
      ],
      "ats_score": 85,
      "profile_completeness": 90
    }
  ]
}
```

`POST /talent-pool/{user_id}/invite` (Bearer: employer, talent pool access):

```json
{
  "job_id": "0192a3b4-...",
  "message": "We think you'd be a great fit for this role..."
}
```

| Method | Endpoint | Description |
|---|---|---|
| GET | `/talent-pool/invitations` | The seeker's invitations, newest first (page-based) |
| PATCH | `/talent-pool/invitations/{invitation_id}` | The seeker accepts or declines a sent invitation `{status: accepted\|declined}` |

Talent pool decisions (S16, ADR-0028; the contract is `contracts/openapi/job/talent.yaml`):
- only seekers who opted in (`preferences.talent_pool` on the User profile, off by default) are searchable; Job keeps their name, headline, city and job preferences in `applicant_search_projection` from `findme.user.talent_profile_updated.v1`;
- search and invite are for the `employer` role (`403 ROLE_NOT_ALLOWED` otherwise), a company member (`404 ORGANIZATION_NOT_FOUND`) whose plan has `talent_pool` (`403 FORBIDDEN`; Payment down `503`); a granted feature is cached 60 s, a refusal is not;
- `GET /talent-pool` also takes `badge_skill_id`, `page` and `per_page` (≤ 50); `q` is a case-insensitive substring of the name or headline, `location_city` a case-insensitive whole value; sort ATS score desc (nulls last), then the most recently updated profile; display data comes from User `GetUserProfile` (`503` when User is down); the item also carries `skill_id` per skill; there is no education filter (FR-361 lists none);
- an invitation needs a candidate in the pool (`404`) and a job of the caller's company (`422 job_id not_found`) that accepts applications today (`422 job_id not_open`); a campus-only job needs a candidate verified by its campus (`422 job_id not_eligible`); the message is at most 1000 characters as sent, then trimmed; a repeat for the same organization, candidate and job returns the stored invitation (sent, accepted or declined) with `200` before any other check, a new one `201`; an expired invitation is renewed (same id, `201`); invitations expire 30 days after sending (`expired` is reported at read time);
- the seeker answers a `sent`, unexpired invitation once (`409 INVALID_STATE` otherwise; another user's invitation is `404`); accepting does not apply; the list carries `applied`.

Analytics (S8, ADR-0020):
- only the `employer` role reads analytics (`403 ROLE_NOT_ALLOWED` otherwise), with the plan feature `analytics`;
- `start_date`/`end_date` (inclusive, UTC) filter applications by `applied_at`; an end before the start is `422`;
- `views` is the lifetime `jobs.view_count`;
- `conversion_rate` is applications ÷ views × 100, or `null` without views;
- time to hire is the mean days from apply to `offered`, or `null`;
- `clicks`, `source_breakdown`, `profile_views` and `followers` are always `null` (not tracked yet).

`GET /analytics/listings` (Bearer: employer)

| Param | Type | Description |
|---|---|---|
| `job_id` | uuid | Specific job |
| `start_date` | date | From |
| `end_date` | date | To |

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "job_id": "0192a3b4-...",
      "job_title": "Frontend Intern",
      "views": 150,
      "clicks": 80,
      "applications": 23,
      "conversion_rate": 15.3,
      "time_to_hire_days": 14
    }
  ]
}
```

`GET /analytics/funnel` (Bearer: employer), response `200`:

```json
{
  "success": true,
  "data": {
    "total_applications": 500,
    "by_status": {
      "submitted": 300,
      "reviewed": 150,
      "shortlisted": 30,
      "interview": 15,
      "offered": 5,
      "rejected": 200
    },
    "avg_time_to_hire_days": 21,
    "source_breakdown": {
      "search": 200,
      "recommendation": 100,
      "direct_link": 200
    }
  }
}
```

`GET /analytics/organization` (Bearer: employer), response `200`:

```json
{
  "success": true,
  "data": {
    "profile_views": 1200,
    "followers": 150,
    "total_jobs": 10,
    "active_jobs": 5,
    "total_applications": 500
  }
}
```

### 6.14 SEO endpoints

Served by the Job Service at the origin root through the gateway (not under `/api/v1`). Public, no envelope.

| Method | Path | Content-Type | Description |
|---|---|---|---|
| GET | `/sitemap.xml` | `application/xml` | Sitemap index listing `/sitemaps/jobs.xml`, `/sitemaps/organizations.xml` (Job), and `/sitemaps/blog.xml` (Admin, 10.9) |
| GET | `/sitemaps/jobs.xml` | `application/xml` | Canonical URLs of active `public` job detail pages (`/jobs/{slug}`). `campus_only`, draft, closed, expired, and removed jobs are excluded |
| GET | `/sitemaps/organizations.xml` | `application/xml` | Canonical URLs of public organization profiles |
| GET | `/robots.txt` | `text/plain` | Crawl rules; references `/sitemap.xml`; disallows `/api/` and authenticated app routes |

URLs are absolute on `FINDME_WEB_ORIGIN`; `lastmod` is the job's or organization's `updated_at` (RFC 3339). Each file holds at most 50,000 URLs, newest first, and is sent with `Cache-Control: public, max-age=3600`. The organization sitemap lists every live organization (all have a public profile, FR-225). robots.txt disallows `/api/`, `/seeker/`, `/employer/`, `/campus/`, `/admin/`, `/account/`, `/notifications/`, `/invitations/` and the auth pages, also under `/en`.

Job detail pages render `JobPosting` JSON-LD client-side (see 6.4).

---

## 7. Chat Service

Agent decisions 2026-11-11 (S11, [ADR-0023](adr/0023-chat-realtime.md), Proposed):

- **Participants.** A conversation has one seeker and one employer; other roles are `403 ROLE_NOT_ALLOWED`. The recipient must have the other role (`422`, field `recipient_id`, code `invalid_recipient`, also for oneself or an unknown user). The employer must belong to a company (`404 ORGANIZATION_NOT_FOUND` for an employer caller; `422 invalid_recipient` for an employer recipient). The optional `job_id` must belong to that company (`422`, field `job_id`, code `not_found`). Creating an existing pair and job context answers `200` with it; a new one `201`. User or Job unreachable while creating is `503 SERVICE_UNAVAILABLE`; reads show `null` names instead.
- **Participation.** Another user's conversation is `404 NOT_FOUND` on every endpoint. `GET /chat/presence/{user_id}` answers only for oneself or a conversation partner (`404` otherwise).
- **Lists.** `GET /chat/conversations` is cursor-based (`cursor`, `limit` default 20, max 100, `meta` = CursorMeta), newest activity first, `status` = `active` (default), `archived` or `blocked`. `GET /chat/conversations/{id}` serves one conversation (same shape). Participants carry `presence`; the employer carries `organization` (`id`, `name`, `logo_url`); `job` carries `id`, `title`, `slug`.
- **Status.** `archived` and `blocked` are shared by both participants. A new message reactivates an archived conversation. A block is final; sending, typing and uploads then answer `409 INVALID_STATE`.
- **Messages.** `content` is 1–2000 characters after trimming, without control characters other than line breaks (LF, CR) and tab. `type` is `text` or `file`; a file message needs `attachment_key` from `POST /chat/conversations/{id}/attachments` (presigned PUT, JPG/PNG/WebP/PDF/DOCX ≤ 5 MB, `422 INVALID_FILE`; unknown or foreign key `422 UPLOAD_NOT_FOUND`) and may carry `content` as a caption. Messages carry `attachment` (`file_name`, `file_size`, `content_type`, 5-minute `url`) or `null`.
- **Mark read.** `POST …/read` with optional `{message_id}` marks the other participant's messages up to it (all when left out) and answers `{updated, read_at}`.
- **Ticket.** The `Origin` header must be an allowed origin (`FINDME_WEB_ORIGIN` plus `FINDME_CHAT_ALLOWED_ORIGINS`), else `403 FORBIDDEN`. Rate limits per user: ticket 30/min, create 20/min, send 60/min (shared with WebSocket `message` frames), attachments 20/min.

Chat provides no gRPC API; it is a gRPC client of User (`GetUserSummaries`) and Job (`GetOrganizationSummaries`, `GetJobSummaries`, `GetMemberOrganization`) for participant display data and the conversation checks. It exposes REST and the WebSocket, publishes `findme.message.unread.v1`, and consumes `findme.auth.session_revoked.v1` (closes the WebSocket connections of that session) and `findme.user.deleted.v1`.

### 7.1 Create WebSocket ticket

`POST /chat/ws-ticket` (Bearer + allowed `Origin`)

Returns a one-time ticket with a 30-second TTL bound to `user_id`, the active `session_id`, and the normalized origin.

Response `200`:

```json
{
  "success": true,
  "data": { "ticket": "one-time-random-ticket", "expires_in": 30 }
}
```

### 7.2 WebSocket connection

`WS /ws?ticket=<one-time-ticket>` (absolute path on the origin; `wss://` in production)

See section 12 for handshake rules and frames.

### 7.3 List conversations

`GET /chat/conversations` (Bearer)

Participant names and avatars come from User `GetUserSummaries` (batch, cached in Redis for 10 minutes); employer participants also carry organization name and logo from Job `GetOrganizationSummaries` (batch).

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "seeker": {
        "id": "0192a3b4-...",
        "full_name": "Budi Santoso",
        "avatar_url": "https://...",
        "presence": "online"
      },
      "employer": {
        "id": "0192a3b4-...",
        "full_name": "HR Tokopedia",
        "avatar_url": "https://...",
        "presence": "offline"
      },
      "job": {
        "id": "0192a3b4-...",
        "title": "Frontend Intern"
      },
      "last_message": {
        "content": "Hello, are you interested?",
        "sender_id": "0192a3b4-...",
        "sent_at": "2026-07-24T10:00:00Z"
      },
      "unread_count": 3,
      "status": "active",
      "last_message_at": "2026-07-24T10:00:00Z"
    }
  ]
}
```

### 7.4 Create conversation

`POST /chat/conversations` (Bearer)

```json
{
  "recipient_id": "0192a3b4-...",
  "job_id": "0192a3b4-...",
  "initial_message": "Hi, I'm interested in this position"
}
```

### 7.5 Get conversation messages

`GET /chat/conversations/{conversation_id}/messages` (Bearer, participant; cursor pagination)

| Param | Type | Default | Description |
|---|---|---|---|
| `cursor` | string | none | Opaque cursor from previous `meta.next_cursor` |
| `limit` | int | 50 | Max 100 |

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "conversation_id": "0192a3b4-...",
      "sender_id": "0192a3b4-...",
      "content": "Hello, are you interested?",
      "type": "text",
      "read_at": "2026-07-24T10:01:00Z",
      "sent_at": "2026-07-24T10:00:00Z"
    }
  ],
  "meta": {
    "next_cursor": "opaque-message-cursor",
    "has_more": true,
    "limit": 50
  }
}
```

### 7.6 Send message (REST fallback)

`POST /chat/conversations/{conversation_id}/messages` (Bearer, participant). Used when the WebSocket is unavailable.

```json
{
  "content": "Hello!",
  "type": "text"
}
```

### 7.7 Conversation actions

| Method | Path | Description |
|---|---|---|
| POST | `/chat/conversations/{conversation_id}/read` | Mark messages as read |
| POST | `/chat/conversations/{conversation_id}/archive` | Archive conversation |
| POST | `/chat/conversations/{conversation_id}/block` | Block conversation |

### 7.8 Get presence

`GET /chat/presence/{user_id}` (Bearer)

Response `200`:

```json
{
  "success": true,
  "data": {
    "user_id": "0192a3b4-...",
    "status": "online",
    "last_seen": "2026-07-24T10:00:00Z"
  }
}
```

---

## 8. Payment Service

Owner decisions 2026-11-10 (S5):

- **Organization scope.** Payment reads the caller's organization and role from Job `GetMemberOrganization` (13.2). Employer endpoints need the `employer` role (`403 ROLE_NOT_ALLOWED` otherwise) and a company organization (`404 ORGANIZATION_NOT_FOUND` without one). Reading the current subscription needs any company member; every other employer endpoint needs **billing permission**, the managers of the organization (owner or hr; `403 FORBIDDEN` otherwise). Campus organizations have no billing pages: they hold the campus partnership plan, given the first time Payment sees the organization (Reserve or `GetOrganizationEntitlements`).
- **One live subscription.** A captured subscription starts today (UTC) and runs exactly `duration_days`: `end_date` is exclusive, access ends at its first instant (a 30-day plan from 1 July has `end_date` 31 July; a trial from 10 November ends on 24 November). It replaces the organization's live subscription or trial, which ends at once (`cancelled`) and emits `findme.subscription.expired.v1`. A pending subscription, or one cancelled before it was ever activated (a rejected checkout), is never the current one. Every entitlement and subscription change of one organization is serialized (one advisory lock per organization).
- **Idempotency-Key** (ADR-0015 "mutating endpoints"): required where a provider payment can be created, `subscribe` and `post-purchases`. `trial` and `subscription/cancel` create no payment and are naturally idempotent: a repeat changes nothing and answers `409 DUPLICATE_RESOURCE` or `409 INVALID_STATE`.
- **Vanished organization.** A capture for an organization Job no longer knows is still recorded (invoice paid, transaction stored) without `payment.completed`; the scheduler settles such subscriptions without events.
- **Trial.** The trial is an active subscription of the chosen paid plan with 14 days and 3 posts, linked to the `free_trials` row; its API status is `trial`. It is refused while a paid subscription is live (`409 INVALID_STATE`) and after the one trial of the organization (`409 DUPLICATE_RESOURCE`).
- **Cancel** ends the live subscription or trial at once (no refund) and emits `findme.subscription.expired.v1`, so premium features stop everywhere.
- **Checkout.** The reference sent to the provider is the invoice number. The provider return URL is `{WEB_ORIGIN}/employer/billing/result?invoice_id=<id>`, which polls the invoice. A definite provider rejection fails the invoice and cancels its subscription or purchase; replays answer `502 PAYMENT_GATEWAY_ERROR`. A concurrent request with the same key is `409 INVALID_STATE`. Subscribe, trial, cancel and credit purchases are limited to 10 requests per minute per user.
- **Credits.** The price is `FINDME_PAYMENT_POST_CREDIT_PRICE_IDR` (default 99 000); a purchase holds 1 to 50 credits and never expires.

The Payment Service integrates the Xendit Payments API v3 through Payment Requests (`/v3/payment_requests`, `api-version: 2024-11-11`). `payment.invoices` is FINDME's own invoice aggregate, not a Xendit Invoice API object. Provider identifiers are stored under neutral names `provider_payment_request_id` and `provider_payment_id`; public checkout fields do not expose provider-specific names.

### 8.1 List plans

`GET /payment/plans` (Public)

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "name": "Starter",
      "slug": "starter",
      "price_idr": 299000,
      "duration_days": 30,
      "post_limit": 5,
      "is_featured_allowed": false,
      "is_sponsored_allowed": false,
      "has_analytics": true,
      "has_talent_pool": false,
      "features": ["5 job posts", "Basic analytics", "Email support"]
    },
    {
      "id": "0192a3b4-...",
      "name": "Pro",
      "slug": "pro",
      "price_idr": 999000,
      "duration_days": 30,
      "post_limit": 20,
      "is_featured_allowed": true,
      "is_sponsored_allowed": true,
      "has_analytics": true,
      "has_talent_pool": true,
      "features": ["20 job posts", "Featured listings", "Sponsored listings", "Advanced analytics", "Talent pool access", "Priority support"]
    }
  ]
}
```

### 8.2 Get current subscription

`GET /payment/subscription` (Bearer: employer)

Response `200`:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "plan": {
      "id": "0192a3b4-...",
      "name": "Pro"
    },
    "status": "active",
    "start_date": "2026-07-01",
    "end_date": "2026-07-31",
    "posts_used": 12,
    "posts_limit": 20,
    "posts_remaining": 8
  }
}
```

Subscription states: `trial`, `pending`, `active`, `suspended`, `expired`, `cancelled`. `meta.trial_available` tells whether the organization can still start its one free trial (S5). `data` is `null` when the organization never had a subscription; otherwise it is the live subscription or trial, else the most recently ended one. An active subscription past its end date already reads `expired`. The `plan` object also carries the feature flags `is_featured_allowed`, `is_sponsored_allowed`, `has_analytics`, `has_talent_pool`.

### 8.3 Subscribe

`POST /payment/subscribe` (Bearer: employer)

Required header: `Idempotency-Key: <client-generated-key>`.

- Retrying with the same key and same body replays the original response (same status and checkout).
- Reusing a key with a different body returns `409 IDEMPOTENCY_KEY_REUSED`.
- A stable provider `reference_id` and attempt are persisted before the provider call. If creating the Payment Request times out ambiguously, the attempt is quarantined as `reconciling` and is never auto-retried; no second Payment Request is created until a provider callback or explicit reconciliation/expiry proof resolves it.

Request:

```json
{
  "plan_id": "0192a3b4-..."
}
```

Response `201`:

```json
{
  "success": true,
  "data": {
    "subscription_id": "0192a3b4-...",
    "invoice_id": "0192a3b4-...",
    "invoice_number": "INV-2026-001",
    "amount_idr": 999000,
    "checkout_url": "https://checkout.xendit.co/...",
    "status": "pending"
  }
}
```

The client redirects the browser to `checkout_url`. Payment confirmation arrives asynchronously via the webhook (8.8).

### 8.4 Start free trial

`POST /payment/trial` (Bearer: employer)

```json
{
  "plan_id": "0192a3b4-..."
}
```

Response `201`:

```json
{
  "success": true,
  "message": "Free trial started",
  "data": {
    "trial_id": "0192a3b4-...",
    "start_date": "2026-07-24",
    "end_date": "2026-08-07",
    "posts_limit": 3,
    "posts_used": 0
  }
}
```

### 8.5 Invoices

`GET /payment/invoices` (Bearer: employer): page-based list.

`GET /payment/invoices/{invoice_id}` (Bearer: employer), response `200`:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "invoice_number": "INV-2026-001",
    "subscription": {
      "id": "0192a3b4-...",
      "plan_name": "Pro"
    },
    "amount_idr": 999000,
    "status": "paid",
    "checkout_url": "https://...",
    "due_date": "2026-07-25",
    "paid_at": "2026-07-24T10:00:00Z",
    "transactions": [
      {
        "id": "0192a3b4-...",
        "payment_method": "qris",
        "status": "success",
        "processed_at": "2026-07-24T10:00:00Z"
      }
    ]
  }
}
```

### 8.6 Cancel subscription

`POST /payment/subscription/cancel` (Bearer: employer)

Response `200`: the cancelled subscription (8.2 shape). Without a live subscription: `409 INVALID_STATE`.

### 8.7 Pay-per-post credits

`GET /payment/post-credits/pricing` (Public): current one-time post-credit price.

`POST /payment/post-purchases` (Bearer: member of a `company` organization with billing permission)

Required header `Idempotency-Key`, with the same replay and conflict rules as 8.3.

```json
{
  "quantity": 3
}
```

Response `201` creates a `post_purchase`, an internal invoice, and a Xendit Payment Request, and returns a `checkout` object (`invoice_id`, `invoice_number`, `amount_idr`, `checkout_url`, `status=pending`). Credits are usable only after a validated `payment.capture` webhook.

`GET /payment/post-purchases` (Bearer: billing permission): purchased credits, `posts_used`, remaining credits, and status.

Entitlement order on job publish: active subscription quota first, then active purchased credits (see 6.7 and section 13).

### 8.8 Xendit webhook

`POST /webhooks/xendit` (absolute path on the origin, routed to Payment; Webhook headers; Bearer is not accepted)

Required headers: `x-callback-token: <provider-token>` and `webhook-id: <provider-delivery-id>`. The token is compared in constant time before the payload is parsed or anything is mutated; a missing or wrong token returns `401 UNAUTHORIZED` with no side effects.

Supported provider events:

| `event` | Required `data.status` | Extra required fields |
|---|---|---|
| `payment.capture` | `SUCCEEDED` | `payment_id` |
| `payment.failure` | `FAILED` | `payment_id`, `failure_code` |
| `payment_request.expiry` | `EXPIRED` | none (a request may expire before any payment exists) |

Every payload must contain `event`, `created`, and `data` with `payment_request_id`, `reference_id`, `request_amount`, `currency`, and the exact `status`. Additional provider fields are allowed and ignored. Native IDs are mapped to `provider_payment_request_id` / `provider_payment_id`.

Example `payment.capture`:

```json
{
  "event": "payment.capture",
  "business_id": "xendit-business-id",
  "created": "2026-07-24T10:00:00Z",
  "data": {
    "payment_id": "py-example",
    "payment_request_id": "pr-example",
    "reference_id": "INV-2026-001",
    "request_amount": 999000,
    "currency": "IDR",
    "status": "SUCCEEDED",
    "channel_code": "QRIS"
  }
}
```

Processing rules:

1. Reference, amount, currency, status, and provider IDs are matched against the internal invoice before any mutation; a mismatch is rejected without changing state.
2. Replay: same `webhook-id` and same payload hash returns `200` as a successful no-op. Same `webhook-id` with a different hash returns `409 WEBHOOK_REPLAY_CONFLICT` and the receipt is rejected.
3. For the first valid delivery, the webhook receipt, invoice/subscription state, transaction (if any), and outbox CloudEvent are written in one database transaction. The outbox dispatcher retries publishing to JetStream until acknowledged.
4. `paid` is terminal against later failure or expiry (recorded as out-of-order no-ops). A valid capture may still promote an invoice that was marked failed or expired earlier because of delivery ordering.
5. A successful capture emits `findme.payment.completed.v1`.
6. An unknown reference is `404 NOT_FOUND`; a mismatch is `422 VALIDATION_FAILED`. Both are stored as `rejected` receipts, and a replay of the same delivery answers the same. A failure or expiry of a paid invoice is a no-op (only its receipt is kept); a failure of an unpaid invoice records a failed transaction and fails it, and an expiry voids it.
7. The webhook validates its request only after the token check (operation extension `x-defer-validation`, `go-kit/httpx.DeferredValidator`).

Response `200`:

```json
{
  "success": true,
  "message": "Webhook processed"
}
```

---

## 9. AI Service

The AI Service calls an OpenAI-compatible provider (Gemini or Ollama). Endpoints return complete JSON responses; a streaming (SSE) variant is used only where the OpenAPI contract declares one. A provider that rejects the request (`4xx`) or keeps answering invalid JSON after one retry returns `502 AI_SERVICE_ERROR`; a provider timeout, or a provider that stays overloaded/unreachable after 3 attempts, returns `503 SERVICE_UNAVAILABLE` with `Retry-After: 30` (S12, [ADR-0024](adr/0024-ai-resume-analyzer-and-career-guide.md)). All S12 endpoints are seeker-only (`403 ROLE_NOT_ALLOWED`); another seeker's resource is `404`. The job description generator (§9.6) is employer-only. Free text is written in the `Accept-Language` language (`en`, else Indonesian).

### 9.1 Job recommendations

Decisions (S13, [ADR-0025](adr/0025-ai-job-recommendations.md); machine contract `contracts/openapi/ai/recommendations.yaml`). Seeker only (`403 ROLE_NOT_ALLOWED`).

`GET /ai/recommendations` (Bearer: seeker)

| Param | Type | Default | Description |
|---|---|---|---|
| `limit` | int | 10 | Max recommendations per page (1–50) |
| `min_score` | decimal | 50 | Minimum match score (0–100) |
| `cursor` | string | | Opaque cursor from `meta.next_cursor` (keyset on score, then id; ADR-0014) |

Header `Accept-Language` (`en`, else Indonesian) sets the language of `match_reasons`.

AI keeps no job projection. At (re)generation time it calls Job `ListActiveJobs` (the 2 000 newest active public jobs) for candidates and Job `GetApplications` to exclude jobs the seeker already applied to, scores them (rule score of ADR-0025 §2, blended 80/20 with an LLM relevance for the 20 best, §3), then caches the 50 best in `ai.job_recommendations`. The list is regenerated on read when it is older than 24 hours, the matching profile changed, or `findme.job.posted.v1` arrived for a public job since (FR-606). Without a regeneration each read checks the cached jobs with Job `GetJobSummaries` and `GetApplications` and leaves out jobs that are no longer active or were applied to. User or Job unreachable: the stored list is served when there is one, otherwise `503 SERVICE_UNAVAILABLE` with `Retry-After: 30`. An unavailable LLM falls back to the rule score. Rate limit 30/min per user.

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "job": {
        "id": "0192a3b4-...",
        "slug": "frontend-intern-tokopedia",
        "title": "Frontend Intern",
        "organization": {
          "id": "0192a3b4-...",
          "type": "company",
          "name": "Tokopedia",
          "logo_url": "https://...",
          "verified": true
        },
        "employment_type": "internship",
        "experience_level": "internship",
        "location_city": "Jakarta",
        "location_province": "DKI Jakarta",
        "is_remote": false,
        "salary_min": 3000000,
        "salary_max": 5000000,
        "status": "active",
        "visibility": "public"
      },
      "match_score": 87.5,
      "match_reasons": [
        "Skills match: Svelte, TypeScript, Tailwind",
        "Location match: Jakarta",
        "Experience level match: entry-level"
      ],
      "matched_skills": ["Svelte", "TypeScript", "Tailwind"],
      "gap_skills": ["SvelteKit"],
      "generated_at": "2026-11-12T08:00:00Z"
    }
  ],
  "meta": { "next_cursor": null, "has_more": false, "limit": 10 }
}
```

`visibility` is `campus_only` for a campus-only job: such jobs are candidates only for students verified by the job's campus (User `CheckCampusAudienceAccess`, Job `ListActiveJobs` with `campus_organization_ids`; ADR-0025 §12). The organization carries `logo_url` (presigned for one hour, null without a logo) and `verified`; the `verification_status` string of the original draft is not available from `GetOrganizationSummaries`, and the organization slug (served by that RPC since U6) is not part of this response (ADR-0025 §7).

`POST /ai/recommendations/{recommendation_id}/dismiss` (Bearer: seeker): hide a recommendation; its job is never recommended to the seeker again. Idempotent. Response `200` `{success: true, data: {id, is_dismissed: true}}`; another seeker's or an unknown id is `404 NOT_FOUND`. Rate limit 60/min per user.

### 9.2 Analyze resume (ATS score)

`POST /ai/resume-analyze` (Bearer: seeker)

AI calls User `GetResumeForAnalysis(user_id, resume_id)` to get owner-checked metadata and a short-lived download URL, extracts text, and scores the resume. Emits `findme.resume.analysis_completed.v1`.

```json
{
  "resume_id": "0192a3b4-..."
}
```

Response `200`:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "ats_score": 78,
    "suggestions": [
      {
        "type": "keyword",
        "severity": "high",
        "message": "Add more industry-specific keywords",
        "suggestion": "Include only deployment/operations skills required by the target role"
      },
      {
        "type": "format",
        "severity": "medium",
        "message": "Use standard section headings",
        "suggestion": "Use: Experience, Education, Skills"
      },
      {
        "type": "length",
        "severity": "low",
        "message": "Resume is slightly long",
        "suggestion": "Keep to 1 page for entry-level"
      }
    ],
    "keywords_found": ["Svelte", "JavaScript", "CSS"],
    "keywords_missing": ["TypeScript", "Git", "Testing"],
    "format_issues": [
      "Inconsistent date format",
      "Missing contact information section"
    ],
    "analyzed_at": "2026-07-24T10:00:00Z"
  }
}
```

The response also carries `resume_id`, `resume_file_name`, `score_breakdown` (`keywords` 0–40, `sections` 0–25, `format` 0–20, `length` 0–15, adding up to `ats_score`) and `language`. `keywords_found`/`keywords_missing` are checked deterministically in the text against the LLM's expected keywords for the targeted role plus the profile skills (ADR-0024 §5). A file without extractable text is `422` (field `resume_id`, code `unreadable`). Limit 10/min per user.

`GET /ai/resume-analyses` (Bearer: seeker): analysis history, newest first, page-based (`page`, `per_page` ≤ 50, default 10, optional `resume_id`), full items.

`GET /ai/resume-analyses/{analysis_id}` (Bearer: seeker): one analysis (S12).

### 9.3 Career guide

`POST /ai/career-guide` (Bearer: seeker)

```json
{
  "target_role": "Senior Frontend Developer"
}
```

Response `200`:

```json
{
  "success": true,
  "data": {
    "id": "0192a3b4-...",
    "target_role": "Senior Frontend Developer",
    "current_skills": [
      { "name": "Svelte", "level": "intermediate" },
      { "name": "JavaScript", "level": "advanced" },
      { "name": "CSS", "level": "intermediate" }
    ],
    "gap_skills": [
      { "name": "TypeScript", "priority": "high", "estimated_time": "2 weeks" },
      { "name": "System Design", "priority": "high", "estimated_time": "1 month" },
      { "name": "Testing (Jest, RTL)", "priority": "medium", "estimated_time": "2 weeks" },
      { "name": "CI/CD", "priority": "medium", "estimated_time": "1 week" }
    ],
    "suggested_path": [
      {
        "step": 1,
        "title": "Master TypeScript",
        "description": "Learn TypeScript fundamentals and advanced types",
        "resources": [
          { "type": "course", "title": "TypeScript Fundamentals", "url": "..." },
          { "type": "doc", "title": "TypeScript Handbook", "url": "..." }
        ],
        "estimated_time": "2 weeks"
      },
      {
        "step": 2,
        "title": "Learn System Design",
        "description": "Understand frontend architecture patterns",
        "resources": [ ],
        "estimated_time": "1 month"
      }
    ],
    "resources": [
      { "type": "course", "title": "Advanced Svelte Patterns", "url": "..." },
      { "type": "book", "title": "Designing Data-Intensive Applications", "url": "..." }
    ],
    "generated_at": "2026-07-24T10:00:00Z"
  }
}
```

`target_role` is 2–100 characters after trimming. `current_skills` are the profile skills; `gap_skills` are the role's required skills (from the LLM) missing from the profile. Resource `type` is `course`, `book`, `doc`, `article` or `video`, and `url` is always http(s). The response also carries `language`. Limit 10/min per user.

`GET /ai/career-paths` (Bearer: seeker): career path history, newest first, page-based (`page`, `per_page` ≤ 50, default 10), full items.

`GET /ai/career-paths/{career_path_id}` (Bearer: seeker): one career path (S12).

### 9.4 Skill gap analysis

`POST /ai/skill-gap` (Bearer: seeker)

```json
{
  "target_role": "Backend Developer"
}
```

Response `200`:

```json
{
  "success": true,
  "data": {
    "target_role": "Backend Developer",
    "current_skills": ["JavaScript", "Svelte"],
    "required_skills": ["Go", "PostgreSQL", "Docker", "REST API"],
    "gap_skills": [
      { "skill": "Go", "priority": "high", "estimated_time": "6 weeks" },
      { "skill": "PostgreSQL", "priority": "high", "estimated_time": "3 weeks" },
      { "skill": "Docker", "priority": "medium", "estimated_time": "2 weeks" },
      { "skill": "REST API", "priority": "medium", "estimated_time": "1 week" }
    ],
    "matched_percentage": 33.3
  }
}
```

Nothing is stored; limit 20/min per user. Instead of `target_role` the body may carry `target_job_id` (exactly one of the two; both or neither is `422 VALIDATION_FAILED`): AI reads the job through Job `GetJobSummaries` (skills, status, visibility), names the skills through User `GetSkills`, and compares them with the profile skills by name; required skills are `high` priority with an estimate of 4 weeks, nice-to-have ones `medium` with 2 weeks, `target_role` is the job title, and no LLM is called. An unknown, inactive, or campus-only job of a campus that did not verify the caller is `404 NOT_FOUND` (S13, ADR-0025 §13).

### 9.5 Skill assessments

Machine contract: `contracts/openapi/ai/assessments.yaml`. Decisions: ADR-0026. All four endpoints are seeker-only (`403 ROLE_NOT_ALLOWED`); another seeker's assessment is `404`.

`GET /ai/assessments` (Bearer: seeker), query `skill_id` (uuid, optional). One assessment per skill on the caller's profile (created on first listing, stable id), ordered by skill name. `duration_seconds` (the session length, `FINDME_AI_ASSESSMENT_TIME_LIMIT_MINUTES` × 60), `question_count` (10) and `pass_score` (`FINDME_AI_ASSESSMENT_PASS_SCORE`, default 70) let the seeker see the rules before a start (U4). Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "skill": { "id": "0192a3b4-...", "name": "JavaScript", "category": "technical" },
      "title": "JavaScript",
      "duration_seconds": 900,
      "question_count": 10,
      "pass_score": 70,
      "max_attempts": 3,
      "attempts_used": 1,
      "passed": false,
      "best_score": 65,
      "active_session_expires_at": null,
      "active_session_remaining_seconds": null
    }
  ]
}
```

`POST /ai/assessments/{assessment_id}/start` (Bearer: seeker, `Accept-Language`). Generates 10 multiple-choice questions (FR-632) and opens a session of `FINDME_AI_ASSESSMENT_TIME_LIMIT_MINUTES` (default 15). While a session is open the same session is returned and no attempt is used. `409 ASSESSMENT_ALREADY_PASSED`, `409 MAX_ATTEMPTS_REACHED` (FR-636); `502`/`503` on LLM failure (no attempt used). Correct answers are never returned. Response `200`:

```json
{
  "success": true,
  "data": {
    "session_id": "0192a3b4-...",
    "assessment_id": "0192a3b4-...",
    "questions": [
      {
        "id": "q1",
        "type": "multiple_choice",
        "question": "What is the output of: console.log(typeof null)?",
        "options": ["null", "undefined", "object", "string"]
      }
    ],
    "time_limit_minutes": 15,
    "started_at": "2026-07-24T10:00:00Z",
    "expires_at": "2026-07-24T10:15:00Z",
    "remaining_seconds": 900,
    "attempts_used": 1,
    "max_attempts": 3
  }
}
```

`POST /ai/assessments/{assessment_id}/submit` (Bearer: seeker)

Grades the answers (`score = round(100 × correct / total)`, FR-633). On `score >= FINDME_AI_ASSESSMENT_PASS_SCORE` (default 70) AI issues one badge (FR-634), calls User `MarkUserSkillVerified(user_id, skill_id, assessment_id, score, idempotency_key)` (replay-safe, FR-635; retried in the background when User is unreachable) and emits `findme.skill.badge_issued.v1`. `409 SESSION_NOT_ACTIVE` for a session that is not the open one; `409 ASSESSMENT_TIME_EXPIRED` after the time limit plus 30 s grace (the session is closed without a score); `422` for an unknown question id or option index out of range.

```json
{
  "session_id": "0192a3b4-...",
  "answers": { "q1": 2, "q2": 0 }
}
```

Response `200`:

```json
{
  "success": true,
  "data": {
    "assessment_id": "0192a3b4-...",
    "score": 80,
    "passed": true,
    "pass_score": 70,
    "correct_count": 8,
    "question_count": 10,
    "badge_issued": true,
    "badge": {
      "id": "0192a3b4-...",
      "assessment_id": "0192a3b4-...",
      "skill": { "id": "0192a3b4-...", "name": "JavaScript", "category": "technical" },
      "score": 80,
      "issued_at": "2026-07-24T10:12:00Z",
      "skill_verified": true
    },
    "skill_verified": true,
    "attempts_used": 1,
    "max_attempts": 3
  }
}
```

`GET /ai/badges` (Bearer: seeker), newest first (FR-637). Response `200`: `data` is an array of the `badge` object above. There is no badge image: `ai.skill_badges.badge_url` stays null and the web draws the badge (ADR-0026 §5).

### 9.6 Generate job description

`POST /ai/generate-job-description` (Bearer: employer)

```json
{
  "title": "Frontend Intern",
  "keywords": ["Svelte", "TypeScript", "Tailwind"],
  "employment_type": "internship",
  "experience_level": "internship",
  "company_name": "Tokopedia"
}
```

Response `200`:

```json
{
  "success": true,
  "data": {
    "description": "We are looking for a motivated Frontend Intern to join our team at Tokopedia...",
    "requirements": "- Familiar with Svelte\n- Basic understanding of TypeScript\n- Knowledge of Tailwind CSS\n- Eagerness to learn",
    "language": "en"
  }
}
```

Machine contract: `contracts/openapi/ai/jobdesc.yaml`. Decisions: [ADR-0027](adr/0027-ai-job-description-generator.md) (S15). Employer only (`403 ROLE_NOT_ALLOWED`); no organization membership is checked and nothing is stored. Only `title` is required: 5–255 characters after trimming and collapsing spaces; `keywords` at most 20, each 1–50 characters (duplicates ignoring case dropped); `employment_type` and `experience_level` use the job enums; `company_name` at most 255 characters, empty means none; control characters are `422` (`invalid`); these limits apply after normalizing (the schema only bounds raw sizes). Both texts are plain text in the job format (paragraphs split by a blank line, list lines starting with `- `), in the `Accept-Language` language (`language` in the response); control characters other than line breaks and tabs are dropped, and the description is always at least 50 characters and at most 20000 UTF-16 units, the requirements 1 character to 10000 units, so the draft saves as a job (FR-310). The same input answers the same draft for 24 h (LLM cache). `502`/`503` as in §9. Limit 10/min per user.

---

## 10. Admin Service

All `/admin/*` endpoints require Bearer with role `admin` (any other role is `403 ROLE_NOT_ALLOWED`); `POST /reports` (10.5) is open to every authenticated role. Reads and mutations on resources owned by other services go through their gRPC APIs (section 13); Admin never reads other schemas.

### 10.1 Dashboard overview

`GET /admin/dashboard`

Live totals come from the Auth and Job `GetDailyStats` RPCs for today (UTC): live accounts per role, organizations, jobs (not drafts, not deleted), active jobs (not rejected by moderation), applications and pending verifications (S17, ADR-0029 §8). S18 fills the other figures (ADR-0030 §6): `pending_reports` counts Admin's own reports with status `pending` or `reviewed`; `revenue_this_month` is the sum of `revenue_idr` of this month's `admin.platform_stats` rows before today, plus Payment `GetDailyStats` for today and for every day of this month before today without a row, and `null` when Payment cannot answer one of them (Auth and Job stay required); `growth` compares the daily average of the last 30 complete days with the daily average of the 30 days before them, each over the days that have a `platform_stats` row, so a partly covered window does not inflate the figure (`platform_stats.extra_stats` `new_users`, `jobs_posted`, `applications_submitted`) as a percentage rounded to one decimal, each figure `null` when either window has no rows or the earlier one sums to 0. The web shows "—" for a `null` figure. `total_users` counts the platform users only (seekers, employers and campus users, not admin accounts), so `total_seekers + total_employers + total_campus_users = total_users`. `503 SERVICE_UNAVAILABLE` when Auth or Job cannot answer. Response `200` (after S18):

```json
{
  "success": true,
  "data": {
    "total_users": 5000,
    "total_seekers": 4200,
    "total_employers": 790,
    "total_campus_users": 10,
    "total_organizations": 500,
    "total_jobs": 1200,
    "total_active_jobs": 800,
    "total_applications": 15000,
    "pending_verifications": 15,
    "pending_reports": 8,
    "revenue_this_month": 15000000,
    "growth": {
      "users_growth": 12.5,
      "jobs_growth": 8.3,
      "applications_growth": 15.2
    }
  }
}
```

### 10.2 User management (via Auth gRPC)

| Method | Path | Body | Auth RPC |
|---|---|---|---|
| GET | `/admin/users` | query: `role`, `status` (`active`, `suspended`, `banned`, `deleted`), `q` (email substring, 1–100), `sort` (`created_at:desc` default, `created_at:asc`, `last_login_at:desc`, `email:asc`), `page`, `per_page` (≤ 100) | `GetAllUsers` |
| GET | `/admin/users/{user_id}` | none | `GetUser` |
| POST | `/admin/users/{user_id}/suspend` | `{"reason": "Spam behavior", "duration_days": 7}` | `SuspendUser` |
| POST | `/admin/users/{user_id}/ban` | `{"reason": "Fraudulent activity"}` | `BanUser` |
| POST | `/admin/users/{user_id}/restore` | none (unban or unsuspend) | `RestoreUser` |
| DELETE | `/admin/users/{user_id}` | none (soft delete) | `DeleteUser` |

Suspend and ban revoke the user's sessions; Auth publishes `findme.auth.session_revoked.v1` so Chat closes their WebSocket connections. Delete publishes `findme.user.deleted.v1`, which the other services consume to anonymize or erase data per retention policy.

S17 rules (ADR-0029 §1–§3): `q` searches the email only (names belong to User). Deleted accounts are listed only with `status=deleted`. A user row is `{id, email, role, status (active|suspended|banned), email_verified, last_login_at, created_at, deleted_at, suspended_until, status_reason}`. `reason` is 1–500 characters and `duration_days` 1–365. Suspend sets `suspended_until = now + duration_days`; a suspension past `suspended_until` is lifted at the next login (password or OAuth), refresh or forgot-password request (lazy expiry). Restore applies only to a suspended or banned account. An admin account or the caller itself is `409 INVALID_STATE`; an unknown or deleted account is `404 NOT_FOUND` for suspend, ban, restore and delete. Mutations return the account after the change and are limited to 60/min per admin.

### 10.3 Organization verification (via Job gRPC)

| Method | Path | Body | Job RPC |
|---|---|---|---|
| GET | `/admin/organizations/pending` | query: organization `type` (company, campus), `page`, `per_page` | `ListOrganizationsForAdmin` |
| POST | `/admin/organizations/{organization_id}/verify` | `{"note": "Documents verified"}` | `ReviewOrganization` |
| POST | `/admin/organizations/{organization_id}/reject` | `{"reason": "Invalid business registration"}` | `ReviewOrganization` |

Verification decisions emit `findme.organization.verification_updated.v1` (`status` `verified` or `rejected`, `reason`) from the Job Service.

S17 rules (ADR-0029 §4): the queue lists `pending` organizations, oldest first by `updated_at` (an edit of a pending profile moves it back). Each row carries the profile material for review: `description`, `industry`, `website`, `location_city`, `location_province`, `employee_count`, `academic_metadata`, `logo_url`, `photo_urls`, plus `verification_status`, `verification_note`, `created_at`, `updated_at`, `verified_at`. `note` is optional (≤ 500), `reason` required (1–500). Only a `pending` organization can be verified or rejected (`409 INVALID_STATE`); unknown or deleted is `404`.

### 10.4 Job moderation (via Job gRPC)

| Method | Path | Body | Job RPC |
|---|---|---|---|
| GET | `/admin/jobs` | query: `status` (`pending`, `approved`, `flagged`, `rejected`), `organization_id`, `page`, `per_page` | `GetAllJobs` |
| POST | `/admin/jobs/{job_id}/approve` | none | `ModerateJob` |
| POST | `/admin/jobs/{job_id}/remove` | see below | `ModerateJob` |

Remove request:

```json
{
  "action": "remove",
  "reason": "Spam content",
  "notify_employer": true
}
```

S17 rules (ADR-0029 §5–§6): the list is newest first and leaves out drafts and deleted jobs. A row is `{id, organization_id, organization_name, organization_slug, title, slug, description, requirements, status, moderation_status, moderation_reason, employment_type, location_city, posted_at, created_at, moderated_at}`; `description` (full text) and `requirements` (null when the job has none) feed the moderation preview and `organization_slug` the link to `/organizations/{slug}` (U6, H-12, campus-admin-16). The approve and remove answers carry the same row. Approve sets `approved` from `pending` or `flagged` (`409` otherwise). Remove takes `action` `flag` or `remove` (default `remove`), `reason` (1–500) and `notify_employer` (default `true`): `flag` sets `flagged` from `pending` or `approved` (the job stays listed), `remove` sets `rejected` from `pending`, `approved` or `flagged` (hidden from every public listing); a `flagged` job flagged again or a `rejected` job is `409 INVALID_STATE`. With `notify_employer`, Job publishes `findme.job.moderated.v1`. Approvals send nothing.

### 10.5 Reports

`POST /reports` (Bearer, any role; ADR-0030 §1) creates a report:

```json
{
  "target_type": "job",
  "target_id": "0193a0f0-0000-7000-8000-000000000001",
  "reason": "spam",
  "description": "Asks applicants for a registration fee"
}
```

`target_type` is `user`, `organization`, `job`, `message` or `company_review`; `reason` is `spam`, `inappropriate`, `fraud` or `other`; `description` is optional (≤ 1000). Response `201` with `{id, target_type, target_id, reason, description, status, created_at}` (`status` `pending`). A `user` report on the caller itself is `422` (`target_id` code `invalid`); a second `pending` or `reviewed` report by the same reporter on the same target is `409 ALREADY_REPORTED`. Admin does not check that the target exists (polymorphic logical reference). Limit 10 per hour per user (`429` with `Retry-After`).

`GET /admin/reports` (FR-714)

| Param | Type | Description |
|---|---|---|
| `status` | string | `pending`, `reviewed`, `resolved`, `dismissed` |
| `target_type` | string | `user`, `organization`, `job`, `message`, `company_review` |
| `page`, `per_page` | int | Page-based (`per_page` ≤ 100), newest first |

A row is `{id, reporter_id, target_type, target_id, reason, description, status, resolved_by, resolution_note, resolved_at, created_at, updated_at, target_label, target_ref, target_resolution}`. The target fields are resolved server-side for the whole page, never taken from the reporter (U6, H-11), with one batch call per target type: Job `GetJobSummaries` (job), Job `GetOrganizationSummaries` (organization) and User `GetUserSummaries` (user).

| `target_type` | `target_label` | `target_ref` |
|---|---|---|
| `job` | job title | `/jobs/{slug}` when the job is publicly listed (listed and `visibility` `public`; a `campus_only` job's page answers 404 to the admin), otherwise null |
| `organization` | organization name | `/organizations/{slug}` |
| `user` | full name (null when the profile has no name yet) | `/admin/users/{user_id}`, always |
| `message`, `company_review` | null | null |

`target_resolution` is `resolved` (the owning service returned the target), `missing` (deleted, or a user without a profile), `generic` (`message` and `company_review` are not looked up; the client shows a generic label for the type) or `unavailable` (the owning service did not answer; the list is still `200`). The resolve answer carries the same fields.

`POST /admin/reports/{report_id}/resolve` (FR-715):

```json
{
  "action": "warn",
  "note": "User warned about behavior"
}
```

`action` is one of (ADR-0030 §3):

| Action | Target types | Effect |
|---|---|---|
| `review` | any | `pending` → `reviewed` |
| `dismiss` | any | `pending`/`reviewed` → `dismissed` |
| `warn` | any | → `resolved`; the warning is recorded in the report and the log only (no notification) |
| `suspend_user` | `user` | Auth `SuspendUser` (`duration_days` 1–365 and `note` required, the note is the reason), then → `resolved` |
| `ban_user` | `user` | Auth `BanUser` (`note` required, the note is the reason), then → `resolved` |
| `remove_job` | `job` | Job `ModerateJob` action `remove`, `notify_employer = true`, then → `resolved` |
| `flag_job` | `job` | Job `ModerateJob` action `flag`, then → `resolved` |

`note` is ≤ 500 and optional except for `suspend_user` and `ban_user`. An action not allowed for the target type is `422` (`action` code `invalid`). Only `pending` or `reviewed` reports can be resolved or dismissed, and only `pending` ones reviewed (`409 INVALID_STATE` otherwise). The side action runs first (S17 detached 15 s timeout); its errors map like S17 (`404`, `409`, `503`) and the report is not changed when it fails. The report update and its log rows are written in one transaction: one `report` row (action `resolve`, `dismiss` or `review`; `old_value` `{status}`, `new_value` `{status, action}`) plus, for a side action, the row S17 writes for it (`suspend`/`ban` on `user`, `reject`/`flag` on `job`). When that transaction fails after a successful side action (for example a concurrent decision makes it `409 INVALID_STATE`), the side action's own log row is still written on its own, like an S17 action, and the decision's error is returned. Response `200` with the report row.

### 10.6 Platform analytics

`GET /admin/analytics`

| Param | Type | Description |
|---|---|---|
| `start_date` | date | From |
| `end_date` | date | To |
| `metric` | string | `users`, `jobs`, `applications`, `revenue` |

Series are read from `admin.platform_stats` (daily aggregates from the `GetDailyStats` RPCs; see 10.1). Rules (FR-716, ADR-0030 §5): defaults `metric=users`, `end_date` = today (UTC), `start_date` = `end_date − 29 days`; `start_date > end_date`, a range over 366 days or a date after today is `422`. `series` has one point per date of the range, in order; `value` is the day's new count (`users`: `extra_stats.new_users`, `jobs`: `jobs_posted`, `applications`: `applications_submitted`, `revenue`: `revenue_idr`) and `null` for a date without a `platform_stats` row; `total` is the sum of the non-null values.

Daily aggregator (FR-722, ADR-0030 §4): Admin runs a scheduler every `FINDME_ADMIN_STATS_INTERVAL` (default `1h`, first run at start). For today and yesterday (UTC) it calls Auth, Job and Payment `GetDailyStats` with `admin_user_id` / `actor.user_id` set to the nil UUID (the scheduled run, see §13.2) and upserts one `platform_stats` row per `stat_date` (`ON CONFLICT (stat_date) DO UPDATE`). Today's row takes every figure. The RPCs report live totals, so an existing row of yesterday keeps its `total_*` columns and `extra_stats.active_subscriptions` and takes only `revenue_idr` and the day's counts of `extra_stats`; a missing yesterday row is written in full. When one RPC fails, that date is skipped and logged; nothing partial is written. Days the service was down are not backfilled.

Response `200` (fields defined by the OpenAPI `PlatformAnalytics` schema; chart data per date in range):

```json
{
  "success": true,
  "data": {
    "metric": "users",
    "start_date": "2026-07-01",
    "end_date": "2026-07-31",
    "total": 620,
    "series": [
      { "date": "2026-07-01", "value": 18 },
      { "date": "2026-07-02", "value": 25 }
    ]
  }
}
```

### 10.7 Subscriptions, transactions, plans (via Payment gRPC)

| Method | Path | Payment RPC |
|---|---|---|
| GET | `/admin/subscriptions` | `GetAllSubscriptions` |
| GET | `/admin/transactions` | `GetAllTransactions` |
| GET | `/admin/plans` | `GetAllPlans` |
| POST | `/admin/plans` | `CreatePlan` |
| PATCH | `/admin/plans/{plan_id}` | `UpdatePlan` |
| DELETE | `/admin/plans/{plan_id}` | `DeletePlan` |

Create plan request:

```json
{
  "name": "Enterprise",
  "slug": "enterprise",
  "price_idr": 2999000,
  "duration_days": 365,
  "post_limit": 100,
  "is_featured_allowed": true,
  "is_sponsored_allowed": true,
  "has_analytics": true,
  "has_talent_pool": true,
  "features": ["100 job posts", "All features", "Dedicated support"]
}
```

S18 rules (ADR-0030 §7); every endpoint is `503 SERVICE_UNAVAILABLE` when Payment cannot answer:

- `GET /admin/subscriptions` (FR-717): filters `status` (`pending`, `active`, `suspended`, `expired`, `cancelled`), `plan_id`, `organization_id`; newest first; page-based. A row is `{id, organization_id, organization_name, plan_id, plan_name, plan_slug, status, start_date, end_date, posts_used, posts_limit, activated_at, cancelled_at, created_at}`; `organization_name` comes from Job `GetOrganizationBillingInfo` (once per distinct organization of the page, at most 8 lookups at a time after a first lone one; best effort, `null` when Job fails).
- `GET /admin/transactions` (FR-718): filters `status` (`pending`, `success`, `failed`), `payment_method` (`qris`, `va`, `card`, `ewallet`), `organization_id`, `from`, `to` (inclusive UTC days on `created_at`; `from` after `to` is `422`); newest first; page-based. A row is `{id, invoice_id, invoice_number, organization_id, organization_name, purpose (subscription|post_purchase), plan_name (subscription only, else null), amount_idr, payment_method, status, processed_at, created_at}`. Provider responses are never returned.
- `GET /admin/plans` (FR-719): every plan, active or not, by `price_idr` then `name`; a plan is `{id, name, slug, price_idr, duration_days, post_limit, is_featured_allowed, is_sponsored_allowed, has_analytics, has_talent_pool, features, is_active, active_subscriptions}`. Not paginated.
- `POST /admin/plans`: `name` 1–50, `slug` `^[a-z0-9]+(-[a-z0-9]+)*$` ≤ 50 and unique (`409 SLUG_TAKEN`), `price_idr` 0–1 000 000 000, `duration_days` 1–3650, `post_limit` 1–100 000, `features` ≤ 20 items of 1–100 characters; the feature flags default to `false` and `is_active` to `true`. `201` with the plan.
- `PATCH /admin/plans/{plan_id}`: any of the create fields plus `is_active`, same rules; only the fields sent change. A price or limit change applies to new checkouts only (running subscriptions keep their `posts_limit`). The campus partnership plan (`campus-partnership`) cannot be changed or deleted (`409 INVALID_STATE`).
- `DELETE /admin/plans/{plan_id}`: `409 PLAN_IN_USE` while any subscription of the plan is `pending`, `active` or `suspended`. Otherwise the plan is deleted when no subscription references it, else deactivated (`is_active = false`, hidden from pricing and checkout). Response `200` `{id, deleted, is_active}`.
- Unknown plan is `404`. Plan mutations write no `moderation_logs` row (billing changes keep `updated_at` only). Mutations are limited to 60/min per admin.

### 10.8 Content management (CMS)

Pages, blog articles, and career resources.

| Method | Path | Description |
|---|---|---|
| GET | `/admin/content` | List content (all statuses) |
| POST | `/admin/content` | Create content |
| GET | `/admin/content/{content_id}` | Get one item (editor) |
| PATCH | `/admin/content/{content_id}` | Update content |
| DELETE | `/admin/content/{content_id}` | Delete content |
| POST | `/admin/content/{content_id}/publish` | Publish content |

Create request:

```json
{
  "slug": "about-us",
  "title": "About FINDME",
  "body": "FINDME is a job portal for...",
  "type": "page",
  "status": "published",
  "metadata": {
    "seo_title": "About FINDME - Job Portal for Internship",
    "seo_description": "Learn about FINDME...",
    "og_image": "https://..."
  }
}
```

S18 rules (FR-720, ADR-0030 §8):

- `GET /admin/content`: filters `type`, `status`, `q` (title substring, 1–100); live content only, newest `updated_at` first; page-based. List rows leave out `body`; `GET /admin/content/{content_id}` returns the full item.
- Fields: `slug` (`^[a-z0-9]+(-[a-z0-9]+)*$`, ≤ 255, unique among live content: `409 SLUG_TAKEN`), `title` 1–255, `body` markdown 1–100 000 characters, `type` `page|blog|faq|terms|privacy`, `status` `draft|published|archived` (default `draft`), `parent_id` (optional, a live content item, not itself and not one of its own descendants: a parent whose live ancestor chain contains the item is a cycle, checked up to 100 levels; otherwise `422` `parent_id` code `invalid`), `metadata` `{seo_title ≤ 255, seo_description ≤ 500, og_image (https URL ≤ 500), category?}` (`category` added in S19: `career_tips|cv_resume|interview|internship|workplace`, ADR-0031 §2). An item is `{id, slug, title, body, type, status, parent_id, metadata, author_id, published_at, created_at, updated_at}`; `author_id` is the creating admin.
- `PATCH` changes only the fields sent; `parent_id: null` removes the parent and `metadata` replaces the whole object.
- `published_at` is set the first time the item becomes `published` (create, update or publish) and kept afterwards. Publishing a published item is `409 INVALID_STATE`.
- `DELETE` is a soft delete (`204`); the slug becomes free again. An item that still has live children (`parent_id` pointing at it) is `409 INVALID_STATE`, checked in the delete's transaction. Deleted or unknown items are `404`.
- Mutations are limited to 60/min per admin. The editor previews a markdown subset with an in-house renderer that escapes all HTML first (ADR-0030 §9).

### 10.9 Public blog and career resources

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/content/blog` | Public | Published articles (page-based) |
| GET | `/content/blog/{slug}` | Public | Article detail |
| GET | `/sitemaps/blog.xml` (absolute) | Public | Sitemap of published blog articles and career resources (`application/xml`, no envelope); listed by the Job Service sitemap index `/sitemap.xml` (6.14) |

S19 rules ([ADR-0031](adr/0031-public-blog-and-career-resources.md), Proposed):

- A public article is a CMS item with `type = blog`, `status = published`, not deleted. Career resources are blog articles grouped by `metadata.category`. Anything else is `404 NOT_FOUND` on the detail and absent from the list and the sitemap.
- `GET /content/blog`: `category` (`career_tips`, `cv_resume`, `interview`, `internship`, `workplace`; another value is `422`), `page`, `per_page` (§1.6). Newest `published_at` first, then `id`. A row is `{slug, title, excerpt, category, og_image, published_at, updated_at}`; `excerpt` is `metadata.seo_description` when set, else the first 200 characters of the body as plain text, heading lines left out (a cut ends with `…`). The author is not exposed.
- `GET /content/blog/{slug}`: `{slug, title, body, excerpt, category, seo_title, seo_description, og_image, published_at, updated_at}`.
- `GET /sitemaps/blog.xml`: absolute `FINDME_WEB_ORIGIN/blog/{slug}` URLs, `lastmod` = `updated_at` (RFC 3339), newest first, at most 50,000, `Cache-Control: public, max-age=3600`.
- The web pages `/blog` and `/blog/{slug}` (also under `/en`) set the title, meta description, canonical URL of the locale (with `hreflang`), Open Graph tags and `Article` JSON-LD client-side.

### 10.10 Company review moderation (via Job gRPC)

| Method | Path | Body | Job RPC |
|---|---|---|---|
| GET | `/admin/company-reviews` | query: `status` (`pending`, `approved`, `rejected`; default `pending`), `organization_id`, `page`, `per_page` | `ListCompanyReviewsForModeration` |
| POST | `/admin/company-reviews/{review_id}/approve` | none | `ModerateCompanyReview` |
| POST | `/admin/company-reviews/{review_id}/reject` | `{"reason": "Contains personal data"}` | `ModerateCompanyReview` |

S20 rules ([ADR-0032](adr/0032-company-reviews.md) §5, Proposed): the list is oldest first (`created_at ASC, id ASC`) with `total` in `meta`. A row is `{id, organization_id, organization_name, organization_slug, user_id, application_id, rating_overall, rating_culture, rating_compensation, rating_work_life_balance, title, body, status, moderated_by, moderated_at, created_at}`. Approve sets `approved` from `pending` or `rejected`; reject sets `rejected` from `pending` or `approved` with a required `reason` (1–500); any other move is `409 INVALID_STATE`, an unknown review `404 NOT_FOUND`. Job stores `status`, `moderated_by`, `moderated_at` and returns the previous status; the reason is not stored in Job: Admin writes it as the `note` of the `approve`/`reject` log row (`entity_type = company_review`, `old_value {status}`, `new_value {status}`). Mutations are limited to 60/min per admin; Job unreachable is `503 SERVICE_UNAVAILABLE`. Nothing is sent to the seeker.

### 10.11 Moderation logs

`GET /admin/moderation-logs`: all admin actions.

| Param | Type | Description |
|---|---|---|
| `admin_id` | uuid | Admin |
| `admin_email` | email | The acting admin's full email, compared ignoring case (U6, campus-admin-08) |
| `action` | string | `approve`, `reject`, `suspend`, `ban`, `verify`, `delete`, `restore`, `flag`, `review`, `dismiss`, `resolve` (the last three on `report`, S18) |
| `entity_type` | string | `user`, `organization`, `job`, `report`, `company_review` (S20) |
| `entity_id` | uuid | Entity |
| `page`, `per_page` | int | Page-based, newest first |

Each entry is `{id, admin_id, actor_email, action, entity_type, entity_id, old_value, new_value, note, created_at}`; `old_value`/`new_value` hold statuses only (ADR-0029 §7). `actor_email` is the acting admin's email masked to the first character and the domain (`b***@example.com`), read from Auth `GetUser` once per admin of the page; it is null when Auth does not know the account or does not answer (U6, campus-admin-08). `admin_email` is resolved through Auth `GetAllUsers` (role `admin`) to the admin whose email equals it, ignoring case. Live accounts are asked first and soft-deleted ones (status `deleted`) only when none matches, so a removed admin's entries can still be found by email. An email longer than Auth's 100-character query (`q`, §10.2) is searched by its first 100 characters and still matched in full. No such admin is an empty page, a different `admin_id` given with it is an empty page, and Auth not answering is `503 SERVICE_UNAVAILABLE`.

---

## 11. Notification Service

Notification consumes events (section 14), sends email via Brevo, and stores in-app notifications. It resolves recipient emails from its own delivery-contact projection built from `findme.user.registered.v1` and erased on `findme.user.deleted.v1`. It also provides the gRPC method `SendTransactionalEmail` (section 13) for emails that carry one-time links (verification, password reset, member invitation).

In-app notifications are delivered to the browser by polling: the web app refetches `GET /notifications` every 30 seconds and on window focus. There is no WebSocket notification frame.

### 11.1 List notifications

`GET /notifications` (Bearer, every role)

| Param | Type | Description |
|---|---|---|
| `is_read` | boolean | Read/unread |
| `type` | string | Notification type (`application_status`, `job_alert`, `message`, `system`, `payment`, `organization_verified`) |
| `page` | int | Page, default 1 (§1.6) |
| `per_page` | int | 1–100, default 20 |

Newest first. `data.kind` names the message (`welcome`, `organization_verified`, `organization_rejected`, …) so the web app renders it in the UI language; `title`/`body` are stored in Indonesian as the fallback. `meta` is the page meta of §1.6 plus `unread_count`, which counts every unread notification of the caller regardless of the filters.

Response `200`:

```json
{
  "success": true,
  "data": [
    {
      "id": "0192a3b4-...",
      "type": "application_status",
      "title": "Application Update",
      "body": "Your application for Frontend Intern at Tokopedia has been shortlisted",
      "data": {
        "application_id": "0192a3b4-...",
        "job_id": "0192a3b4-...",
        "status": "shortlisted"
      },
      "is_read": false,
      "created_at": "2026-07-24T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 12,
    "total_pages": 1,
    "unread_count": 5
  }
}
```

### 11.2 Actions

| Method | Path | Description |
|---|---|---|
| POST | `/notifications/{notification_id}/read` | Mark one as read |
| POST | `/notifications/read-all` | Mark all as read |
| DELETE | `/notifications/{notification_id}` | Delete one |
| GET | `/notifications/preferences` | Get preferences |
| PATCH | `/notifications/preferences` | Update preferences (partial) |

`POST …/read` is idempotent and returns the notification (`200`); `POST /notifications/read-all` returns `{"updated": n}`; `DELETE` is a hard delete (`200`, message envelope). A notification of another user is `404 NOT_FOUND`. The preferences `PATCH` needs at least one field (`422` otherwise) and is limited to 30 per minute per user.

Preference rules (FR-907): `email_notifications` is the master switch of event emails. A type toggle that is off drops both the in-app notification and the email of that type (`application_status`, `job_alerts`, `messages`, `system`); `payment` and `organization_verified` have no toggle and are always delivered in-app. A user with no stored row has every toggle `true`. Transactional emails of §13 (verification, reset, invitation) ignore the preferences.

Email delivery (FR-906, FR-908): a consumer stores the in-app row and an `email_logs` row with status `queued` in the event's transaction; an email worker sends it through Brevo (`POST /v3/smtp/email`, when `FINDME_NOTIFICATION_BREVO_API_KEY` is set) or SMTP (Mailpit in dev). A transient failure is kept `queued` with its `error_message` and retried after 30 s, 2 min and 10 min; a permanent failure (provider 4xx other than 429) or the fourth failed attempt marks it `failed`. Event emails are bilingual (Indonesian, then English). `SendTransactionalEmail` writes an `email_logs` row too, without the link. An email whose send was in flight when its recipient's account was erased is still logged `sent`. Events about an erased account (a redelivered registration, a later verification decision) create neither notifications nor emails.

`GET /notifications/preferences` response `200`:

```json
{
  "success": true,
  "data": {
    "email_notifications": true,
    "application_status": true,
    "job_alerts": true,
    "messages": true,
    "system": false
  }
}
```

Preferences `PATCH` request:

```json
{
  "email_notifications": true,
  "application_status": true,
  "job_alerts": true,
  "messages": true,
  "system": false
}
```

---

## 12. WebSocket protocol

Canonical frame schemas: `contracts/websocket/v1/client-frame.schema.json` (client to server) and `contracts/websocket/v1/server-frame.schema.json` (server to client).

### 12.1 Handshake

1. Client obtains a ticket: `POST /api/v1/chat/ws-ticket` (7.1).
2. Client opens `/ws?ticket=<ticket>` on the same origin (`wss://` in production). The browser sends `Origin`, which must equal the origin bound to the ticket.
3. Chat atomically consumes the ticket once. Missing or invalid ticket, origin mismatch, reuse, and expiry are rejected.
4. JWT access or refresh tokens are never placed in the URL.
5. Logout, revoke-all, suspension, ban, or session expiry invalidates unused tickets. Auth publishes `findme.auth.session_revoked.v1`, and Chat closes the open connections of that session (`sid`).
6. A successful handshake is not standing authorization: every frame is authorized against the live user/session and the target resource (for example conversation membership for `message`, `read`, `typing`).
7. Rejected handshakes answer before the upgrade: missing, unknown, reused or expired ticket or revoked session `401 UNAUTHORIZED`, wrong origin `403 FORBIDDEN`. A socket lives at most 15 minutes; a revoked session or the end of that lifetime closes it with code `4001`, and the client reconnects with a new ticket (ADR-0023 §11). Frame errors are `error` frames with an API §15 code and the frame's `request_id`.

### 12.2 Frame format

Every frame is `{ "type": string, "request_id"?: string, "data": object }`.

```json
{
  "type": "message",
  "request_id": "0192a3b4-c5d6-7e8f-9123-456789abcdef",
  "data": {
    "conversation_id": "0192a3b4-...",
    "content": "Hello!",
    "type": "text"
  }
}
```

### 12.3 Client to server

| `type` | `data` | Description |
|---|---|---|
| `message` | `{conversation_id, content?, type, attachment_key?}` | Send a message (`file` needs `attachment_key`); the echo to the sender carries its `request_id` |
| `read` | `{conversation_id, message_id}` | Mark message as read |
| `typing` | `{conversation_id, is_typing}` | Typing indicator |
| `ping` | `{status?}` | Heartbeat every 15 s (refreshes the 30 s presence TTL); `status` is `online` (default) or `away` (tab hidden), ADR-0023 |

### 12.4 Server to client

| `type` | `data` | Description |
|---|---|---|
| `connection` | `{status, user_id}` | Sent once after a successful handshake |
| `message` | `{id, conversation_id, sender_id, content, type, sent_at}` | New message |
| `read_receipt` | `{conversation_id, message_id, read_at, read_by}` | Message was read |
| `presence` | `{user_id, status, last_seen}` | Presence change |
| `typing` | `{conversation_id, user_id, is_typing}` | Other participant typing |
| `error` | `{code, message}` | Frame-level error |
| `pong` | `{}` | Heartbeat reply |

Connection frame:

```json
{
  "type": "connection",
  "data": {
    "status": "connected",
    "user_id": "0192a3b4-..."
  }
}
```

---

## 13. gRPC services

Contracts: `contracts/proto/`, managed with `buf`; packages `findme.<service>.v1`. gRPC runs on the internal network only and is never exposed through Traefik.

| Provider | gRPC port | Package | Allowed callers |
|---|---|---|---|
| Auth | 9001 | `findme.auth.v1` | Admin |
| User | 9002 | `findme.user.v1` | Job, AI, Chat |
| Job | 9003 | `findme.job.v1` | AI, Chat, Payment, Admin |
| Payment | 9005 | `findme.payment.v1` | Job, Admin |
| Notification | 9008 | `findme.notification.v1` | Auth, Job |

Chat, AI, and Admin provide no gRPC API; they are clients only. The caller-to-RPC pairs in 13.2 are the complete allowlist; any pair not listed is rejected.

Shared messages live in `contracts/proto/findme/common/v1/context.proto` (package `findme.common.v1`): `ActorContext` (`user_id`, `role`) for the acting end user, and `PageRequest` (`page_size`, `page_token`) / `PageResponse` (`next_page_token`) for token-paginated RPCs such as `ListCampusStudentIDs`. An RPC may still declare its own actor fields (for example `admin_user_id`) as listed in 13.2.

### 13.1 Caller authorization

The allowed-caller column is an allowlist enforced by the provider. Each request carries the actor/resource context defined in its `.proto` message (for example `user_id`, `admin_user_id`, `organization_id`, `job_id`), and the provider still performs its own ownership, role/permission, and scope checks.

| Situation | gRPC status |
|---|---|
| Caller has no validated transport identity | `Unauthenticated` |
| Valid service identity not on the method allowlist | `PermissionDenied` |
| Actor context missing or not permitted, or resource out of scope | `PermissionDenied` (does not reveal whether the resource exists) |
| Malformed context | `InvalidArgument` |
| Resource the caller may know about does not exist | `NotFound` |

The transport identity is a per-service bearer token: the caller sends `FINDME_<SVC>_SERVICE_TOKEN` as `authorization: Bearer <token>` metadata and the provider maps it to a caller through `FINDME_<SVC>_GRPC_CALLER_TOKENS` before applying the allowlist (TDD §4.2, ADR-0006).

### 13.2 RPC catalog

| Provider (package) | RPC | Allowed callers | Request / response | FR IDs |
|---|---|---|---|---|
| Auth (`findme.auth.v1`) | `GetAllUsers` | Admin | `admin_user_id`, filters, `sort`, page (token = decimal offset); admin user listing with `total` (ADR-0029 §9) | FR-702 |
| Auth | `GetUser` | Admin | `admin_user_id`, `user_id`; user detail | FR-703 |
| Auth | `SuspendUser` | Admin | `admin_user_id`, `user_id`, `reason`, `duration_days`; revokes sessions | FR-704 |
| Auth | `BanUser` | Admin | `admin_user_id`, `user_id`, `reason`; revokes sessions | FR-705 |
| Auth | `RestoreUser` | Admin | `admin_user_id`, `user_id` | FR-706 |
| Auth | `DeleteUser` | Admin | `admin_user_id`, `user_id`; soft delete, publishes `findme.user.deleted.v1` | FR-707 |
| Auth | `GetDailyStats` | Admin | Request: `admin_user_id`, `date`. `admin_user_id` is a live admin account, or the nil UUID for Admin's own scheduled run (the stats aggregator, ADR-0030 §4; only Admin can call the RPC); any other account is `PERMISSION_DENIED`. Response: total users, live users by role (`users_by_role`, S17 dashboard), new users by role, suspended/banned counts for that day | FR-701, FR-722 |
| User (`findme.user.v1`) | `GetUserProfile` | Job, AI | `user_id`; profile, skills, education, experience, preferences for apply and recommendations | |
| User | `GetApplicationResume` | Job | `user_id`, `resume_id` or `use_primary`; owner-checked immutable resume snapshot metadata (name, type, size, SHA-256, download URL signed for the services' storage endpoint) for apply/quick apply. Another user's or an unknown resume is `PermissionDenied`; `use_primary` for a user with no resume is `FailedPrecondition` | FR-209, FR-331, FR-332, FR-341 |
| User | `GetSkills` | Job, AI | Request: `skill_ids` (at most 100). Response: per known skill `skill_id`, `name`, `category`; unknown ids are omitted (S6; AI names the gap skills of recommendations, S13, ADR-0025 §9) | FR-301, FR-604 |
| User | `CheckCampusAudienceAccess` | Job, AI | `user_id`, `audience_organization_id` (may be empty); response `allowed` and `verified_organization_ids` (every campus that verified the user, S10; AI reads it for campus-only recommendations, S13, ADR-0025 §12) | FR-802, FR-601 |
| User | `ListCampusStudentIDs` | Job | Request: `campus_organization_id`, page token. Response: page of `user_id`s with a `verified` affiliation to that campus, next page token | FR-801, FR-805 |
| User | `GetUserSummaries` | Chat, Admin | Request: `user_ids` (batch, at most 100). Response: per live profile `user_id`, `full_name`, `avatar_object_key`, `role`; unknown users are omitted; Chat caches results in Redis for 10 minutes (S11); Admin labels a report's user target (U6, H-11) | FR-402, FR-403, FR-714 |
| User | `GetResumeForAnalysis` | AI | `user_id`, `resume_id`; owner-checked metadata + short-lived download URL | FR-611 |
| User | `MarkUserSkillVerified` | AI | `user_id`, `skill_id`, `assessment_id`, `score`, `idempotency_key`; idempotent skill verification | FR-635 |
| Job (`findme.job.v1`) | `ListActiveJobs` | AI | `posted_since`, `page`, `campus_organization_ids` (at most 50); active public jobs, plus the campus-only jobs of the named campuses, with `visibility` and `audience_organization_id`, for matching at recommendation (re)generation time (S13, ADR-0025 §12) | FR-601 |
| Job | `GetApplications` | AI | `user_id`; the seeker's applications, used to exclude already-applied jobs from recommendations | FR-601 |
| Job | `GetJobSummaries` | Chat, AI, Admin | Request: `job_ids` (batch, at most 100). Response: per live job `job_id`, `organization_id`, `title`, `slug`, `status`, `required_skill_ids`, `nice_to_have_skill_ids`, `visibility`, `audience_organization_id`, `listed` (active, not rejected by moderation, organization live); unknown or deleted jobs are omitted (S11, ADR-0023; AI also reads a job's skills for a skill gap, S13; AI drops recommended jobs that are no longer active, S13, ADR-0025 §6; Admin labels and links a report's job target, U6, H-11) | FR-402, FR-403, FR-601, FR-714 |
| Job | `GetOrganizationSummaries` | Chat, User, AI, Admin | Request: `organization_ids` (batch, at most 100). Response: per live organization `organization_id`, `name`, `type`, `logo_object_key`, `verified`, `slug` (U6); unknown ids are omitted; Admin labels and links a report's organization target (U6, H-11) | FR-402, FR-714 |
| Job | `GetOrganizationBillingInfo` | Payment | `organization_id`; returns `organization_name`, `billing_contact_user_id` (the owner), `type`, `verification_status` | FR-517 |
| Job | `GetMemberOrganization` | Payment, User, Chat | Request: `user_id`. Response: the user's live organization `organization_id`, `organization_name`, `type`, `member_role`, `can_manage` (billing permission: owner or hr, owner or campus_admin), `verification_status`; no organization is `NotFound` (owner decision 2026-11-10, S5) | FR-502, FR-508 |
| Job | `GetAllJobs` | Admin | `actor` (admin), `moderation_status`, `organization_id`, page (token = decimal offset); moderation queue with `total` (`JobModerationService`, S17); each `AdminJob` (also in the `ModerateJob` answer) carries `organization_slug`, `description` and `requirements` for the moderation preview (U6, H-12). A full page (`per_page` 100 at the rune limits of title, description and requirements) can reach about 12 MB, so Admin's Job client accepts answers up to 16 MB instead of gRPC's default 4 MB | FR-711 |
| Job | `ListOrganizationsForAdmin` | Admin | `actor` (admin), filters, page (token = decimal offset); verification queue with review material and `total` | FR-708 |
| Job | `ModerateJob` | Admin | Request: `actor` (admin), `job_id`, action (`approve`, `flag`, `remove`), `reason`, `notify_employer`. Response: the job after the decision and `previous_moderation_status` (read in the same transaction, logged as `old_value`); publishes `findme.job.moderated.v1` when notifying (`JobModerationService`, S17) | FR-712, FR-713 |
| Job | `ReviewOrganization` | Admin | `admin_user_id`, `organization_id`, decision, note/reason; publishes `findme.organization.verification_updated.v1` | FR-709, FR-710 |
| Job | `ListCompanyReviewsForModeration` | Admin | Request: `actor` (admin), `status` (empty = `pending`), `organization_id`, page (token = decimal offset). Response: page of reviews (organization id, name and slug, author `user_id`, `application_id`, ratings, title, body, `status`, `moderated_by`, `moderated_at`, `created_at`) oldest first, with `total` (`CompanyReviewModerationService`, S20, ADR-0032 §5) | FR-1104 |
| Job | `ModerateCompanyReview` | Admin | Request: `actor` (admin), `review_id`, decision (`approve` or `reject`), `reason` (required for reject, not stored in Job). Response: the review after the decision and `previous_status` (read in the same transaction, logged as `old_value`) (`CompanyReviewModerationService`, S20) | FR-1104 |
| Job | `GetDailyStats` | Admin | Request: `actor` (role `admin`; `user_id` the acting admin, or the nil UUID for Admin's scheduled run, ADR-0030 §4), `date`. Response: live totals `total_jobs`, `active_jobs`, `total_applications`, `total_organizations`, `pending_verifications`, and the day's `jobs_posted`, `applications_submitted`, `organizations_created` (`JobModerationService`, S17) | FR-701, FR-722 |
| Payment (`findme.payment.v1`) | `ReserveJobPublishEntitlement` | Job | `organization_id`, `job_id`, request key; holds subscription quota, else purchased credit; returns `generation` | FR-522 |
| Payment | `CommitJobPublishEntitlement` | Job | `organization_id`, `job_id`, `generation`; commit after Job persists the publish | FR-522 |
| Payment | `ReleaseJobPublishEntitlement` | Job | `organization_id`, `job_id`, `generation`; release on publish failure | FR-522 |
| Payment | `GetOrganizationEntitlements` | Job | Request: `organization_id`. Response: active plan and feature flags `featured`, `sponsored`, `talent_pool`, `analytics`, valid-until time; Job may cache results for at most 60 s (the job-posting checks of S6 read it fresh) | FR-307, FR-308, FR-363, FR-514 |
| Payment | `GetAllSubscriptions` | Admin | `admin_user_id`, filters (`status`, `plan_id`, `organization_id`), page (token = decimal offset); subscription rows with `organization_name` (Job `GetOrganizationBillingInfo`, best effort) and `total` (`PaymentAdminService`, S18) | FR-717 |
| Payment | `GetAllTransactions` | Admin | `admin_user_id`, filters (`status`, `payment_method`, `organization_id`, `from_date`, `to_date`), page (token = decimal offset); transaction rows without provider responses, with `total` | FR-718 |
| Payment | `GetAllPlans` | Admin | `admin_user_id`; every plan (active or not) by `price_idr` then `name`, each with `active_subscriptions` (S18, ADR-0030 §7) | FR-719 |
| Payment | `CreatePlan` | Admin | `admin_user_id`, plan fields; a slug taken is `AlreadyExists` | FR-719 |
| Payment | `UpdatePlan` | Admin | `admin_user_id`, `plan_id`, the fields to change (explicit presence; `features` wrapped in `PlanFeatures`) | FR-719 |
| Payment | `DeletePlan` | Admin | `admin_user_id`, `plan_id`; response `plan_id`, `deleted`, `is_active`. In use is `FailedPrecondition` with a `google.rpc.ErrorInfo` reason `PLAN_IN_USE`; the campus partnership plan is `FailedPrecondition` with reason `PLAN_PROTECTED` (also for `UpdatePlan`) | FR-719 |
| Payment | `GetDailyStats` | Admin | Request: `admin_user_id` (any UUID; the nil UUID for Admin's scheduled run, ADR-0030 §4), `date`. Response: `revenue_idr` (invoices paid that UTC day), `completed_payments` (successful transactions processed that day), `new_subscriptions` (activated that day), live `active_subscriptions` and `active_subscriptions_by_plan` (per plan slug), `post_credits_sold` (quantity of post purchases activated that day) | FR-701, FR-722 |
| Notification (`findme.notification.v1`) | `SendTransactionalEmail` | Auth, Job | Request: `template`, recipient `user_id` or email, template variables (including the one-time link), `idempotency_key`. Response: accepted message ID. Auth sends verification and password reset links; Job sends organization member invitations (`TEMPLATE_MEMBER_INVITE`, variables `link`, `organization_name`). One-time tokens never travel through NATS | FR-103, FR-111, FR-226 |

Allowlist summary: Auth accepts only Admin; User accepts only Job, AI, and Chat (per method); Job accepts only AI, Chat, Payment, and Admin (per method); Payment accepts only Job and Admin (per method); Notification accepts only Auth and Job.

Admin builds the dashboard, platform analytics, and `admin.platform_stats` from the three `GetDailyStats` RPCs (Auth, Job, Payment) through its daily aggregator; it never reads other schemas.

Entitlement statuses (S5): no post left is `ResourceExhausted`; a request key reused for another request is `AlreadyExists`; a stale generation, a commit of a released or expired reservation, or a release of a committed one is `FailedPrecondition`. A reservation holds its post for 10 minutes before Payment expires it. A retry of the same job, even with another key, returns the held reservation.

Entitlement details: every reserve returns a monotonic `generation` that commit and release must echo. Payment keeps an append-only request ledger so a delayed replay of an old key cannot reactivate a released reservation. Orphaned reservations are expired by Payment.

---

## 14. NATS event catalog

Transport: NATS JetStream with one stream per producing service: `FINDME_AUTH`, `FINDME_USER`, `FINDME_JOB`, `FINDME_PAYMENT`, `FINDME_AI`, `FINDME_CHAT`. Format: CloudEvents 1.0 structured JSON (`application/cloudevents+json`) whose `data` is validated by a JSON Schema 2020-12 in `contracts/events/`. Subject pattern `findme.<aggregate>.<action>.v1`; the CloudEvent `type` equals the subject and `source` is `findme/<service>`.

- Producers write events to a transactional outbox in the same database transaction as the state change; a dispatcher publishes with the CloudEvent `id` (UUID v7) as the JetStream message ID and retries until acknowledged.
- Consumers are idempotent: each records processed event IDs in an inbox/dedup table and ignores duplicates and stale versions.

Envelope example:

```json
{
  "specversion": "1.0",
  "id": "0192a3b4-c5d6-7e8f-9123-456789abcdef",
  "source": "findme/job",
  "type": "findme.application.submitted.v1",
  "time": "2026-07-24T10:00:00Z",
  "datacontenttype": "application/json",
  "data": {
    "application_id": "0192a3b4-...",
    "job_id": "0192a3b4-...",
    "organization_id": "0192a3b4-...",
    "user_id": "0192a3b4-...",
    "applied_at": "2026-07-24T10:00:00Z",
    "job_title": "Frontend Intern",
    "organization_name": "Tokopedia",
    "organization_owner_user_id": "0192a3b4-..."
  }
}
```

Payload columns summarize the `data` fields; the JSON Schema is authoritative.

| Subject | Producer | Consumers | Trigger | Payload summary | FR IDs |
|---|---|---|---|---|---|
| `findme.user.registered.v1` | Auth | User (create profile), Notification (delivery-contact projection, welcome email) | New account (email or OAuth) | `user_id`, `email`, `full_name`, `role` | |
| `findme.user.deleted.v1` | Auth | User, Job, Chat, AI, Notification, Payment (anonymize or erase per retention policy) | Account deleted (`DeleteUser`) | `user_id`, `role`, `deleted_by` (`admin` or `self`), `deleted_at` | FR-707 |
| `findme.auth.session_revoked.v1` | Auth | Chat (close WebSocket connections of that `sid`) | Logout, revoke-all, suspension, or ban | `user_id`, `sid` (one event per revoked session), `reason` (`logout`, `revoke_all`, `refresh_reuse`, `password_changed`, `suspended`, `banned`), `revoked_at` | |
| `findme.user.skill_profile_updated.v1` | User | Job (applicant projection) | User skills or verification changed (add, level change, remove, resume parse) | `user_id`, `profile_version`, `skill_ids`, `verified_skill_ids` (full current set) | |
| `findme.user.talent_profile_updated.v1` | User | Job (talent pool projection) | Profile update that changes what the talent pool shows of a seeker (`preferences.talent_pool`, and while opted in the published fields) | `user_id`, `profile_version`, `discoverable`, `full_name`, `headline`, `location_city`, `employment_types`, `experience_levels` (empty when not discoverable) | FR-361, ADR-0028 |
| `findme.job.posted.v1` | Job | AI (recommendation refresh), Job alert matcher (internal) | Job published | `job_id`, `organization_id`, `visibility`, `audience_organization_id`, `posted_at` | FR-304 |
| `findme.job.alert_triggered.v1` | Job | Notification | Saved search matched per its frequency | `saved_search_id`, `user_id`, matching `job_ids`, `alert_frequency`, `saved_search_name`, `jobs` (`id`, `slug`, `title`, `organization_name`) | FR-355, ADR-0021 |
| `findme.application.submitted.v1` | Job | Notification (in-app to the seeker and the organization owner) | Seeker applied | `application_id`, `job_id`, `organization_id`, `user_id`, `applied_at`, `job_title`, `organization_name`, `organization_owner_user_id` (ADR-0020) | FR-331, FR-332 |
| `findme.application.status_changed.v1` | Job | Notification (in-app and email to the seeker) | Organization updated application status | `application_id`, `job_id`, `user_id`, `status`, `status_updated_at`, `job_title`, `organization_name` (ADR-0020) | FR-337, FR-338 |
| `findme.organization.verification_updated.v1` | Job | Notification | Admin verification decision on an organization | `organization_id`, `type` (`company` or `campus`), `owner_user_id`, `status` (`verified` or `rejected`), `reason`, `reviewed_at` | FR-709, FR-710 |
| `findme.job.moderated.v1` | Job | Notification (in-app and email to the organization owner) | Admin flagged or removed a job with `notify_employer` (ADR-0029 §6) | `job_id`, `organization_id`, `owner_user_id`, `job_title`, `moderation_status` (`flagged` or `rejected`), `reason`, `moderated_at` | FR-713 |
| `findme.resume.analysis_completed.v1` | AI | Job (applicant projection) | ATS analysis finished | `user_id`, `resume_id`, `analysis_id`, `ats_score`, `analyzed_at` | |
| `findme.skill.badge_issued.v1` | AI | Job (applicant projection) | Assessment passed, badge issued | `user_id`, `skill_id`, `badge_id`, `score`, `issued_at` | FR-340, FR-638 |
| `findme.payment.completed.v1` | Payment | Notification | Validated `payment.capture` | `invoice_id`, `invoice_number`, `organization_id`, `billing_contact_user_id`, `amount_idr`, `purpose` (subscription or post purchase), `plan_name`, `quantity`, `paid_at` | FR-516 |
| `findme.subscription.expiring.v1` | Payment | Notification | Subscription enters reminder window (7 days before end) | `subscription_id`, `organization_id`, `billing_contact_user_id`, `plan_name`, `trial`, `end_date`; emitted once per subscription (`subscriptions.expiry_reminder_sent_at`) | FR-515 |
| `findme.subscription.expired.v1` | Payment | Notification, Job (unfeature listings) | Subscription expired, was cancelled, or was replaced by a newly paid plan | `subscription_id`, `organization_id`, `billing_contact_user_id`, `plan_name`, `trial`, `reason` (`expired`, `cancelled`, `replaced`; Notification sends nothing for `replaced`), `expired_at` | FR-514 |
| `findme.message.unread.v1` | Chat | Notification | Messages unread for one hour (sent within 24 h), one event per conversation and recipient per burst (ADR-0023 §14) | `conversation_id`, `message_id` (newest of the burst), `sender_id`, `recipient_id`, `sender_name` (nullable), `sent_at` | FR-413 |

These 16 subjects are the complete catalog; no other events are published.

---

## 15. Error codes

| HTTP | Code | Meaning |
|---|---|---|
| 400 | `INVALID_REQUEST` | Malformed JSON, query encoding, or request syntax |
| 401 | `UNAUTHORIZED` | Missing or invalid credentials |
| 401 | `TOKEN_EXPIRED` | Access token expired |
| 401 | `INVALID_CREDENTIALS` | Wrong email or password at login |
| 403 | `FORBIDDEN` | No access to the resource |
| 403 | `ROLE_NOT_ALLOWED` | Role not allowed for this operation |
| 403 | `ACCOUNT_UNAVAILABLE` | Account is suspended, banned or deleted |
| 403 | `ENTITLEMENT_REQUIRED` | No job post left to publish: no subscription quota and no purchased post credit (S6) |
| 404 | `NOT_FOUND` | Resource not found or not visible to the caller |
| 404 | `PROFILE_NOT_FOUND` | The caller's profile does not exist yet (created from `findme.user.registered.v1`) |
| 404 | `ORGANIZATION_NOT_FOUND` | The caller does not belong to an organization yet |
| 409 | `EMAIL_ALREADY_EXISTS` | Email already registered |
| 409 | `REFRESH_IN_PROGRESS` | Refresh token rotated by a concurrent refresh less than 10 s ago; retry |
| 409 | `ALREADY_APPLIED` | Already applied to this job |
| 409 | `DUPLICATE_RESOURCE` | Resource already exists |
| 409 | `INVALID_STATE` | The resource is not in a state that allows the action (for example the owner cannot be removed, verification already requested) |
| 409 | `PARSE_NOT_RETRYABLE` | Only a resume whose parse failed can be parsed again |
| 409 | `IDEMPOTENCY_KEY_REUSED` | Same `Idempotency-Key` sent with a different request body (same key and same body replays the original response) |
| 409 | `WEBHOOK_REPLAY_CONFLICT` | Same `webhook-id` delivered with a different payload hash |
| 409 | `ALREADY_REPORTED` | The caller already has an open (`pending` or `reviewed`) report on this target (S18) |
| 409 | `PLAN_IN_USE` | The plan still has a `pending`, `active` or `suspended` subscription (S18) |
| 409 | `SLUG_TAKEN` | The slug is used by another plan or by other live content (S18) |
| 422 | `VALIDATION_FAILED` | Well-formed request failed semantic validation |
| 422 | `INVALID_FILE` | Invalid file type, content, or size |
| 422 | `UPLOAD_NOT_FOUND` | Upload ticket unknown, expired, used or issued to another user |
| 422 | `LIMIT_REACHED` | A capped list is full (profile lists, organization photos, open organization invitations) |
| 422 | `INVITE_INVALID` | Organization invitation token is unknown, used, revoked or expired |
| 422 | `PASSWORD_TOO_WEAK` | Password does not meet policy |
| 422 | `TOKEN_INVALID` | Email verification or password reset token is unknown, expired or already used |
| 429 | `RATE_LIMITED` | Too many requests (service-level limiter, always with `Retry-After`; a Traefik per-IP 429 may carry neither the envelope nor `Retry-After`) |
| 429 | `APPLICATION_LIMIT_REACHED` | Apply limit reached |
| 500 | `INTERNAL_ERROR` | Internal server error |
| 502 | `AI_SERVICE_ERROR` | AI provider rejected the request or answered invalid JSON twice (a timeout or overload is `503 SERVICE_UNAVAILABLE`, ADR-0024) |
| 502 | `PAYMENT_GATEWAY_ERROR` | Xendit error |
| 503 | `SERVICE_UNAVAILABLE` | Service temporarily unavailable |

Example:

```json
{
  "success": false,
  "message": "Email format is invalid",
  "error": {
    "code": "VALIDATION_FAILED"
  },
  "errors": [
    {
      "field": "email",
      "code": "invalid_format",
      "message": "Email format is invalid"
    }
  ]
}
```
