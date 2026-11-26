# Software Requirements Specification — FINDME

**FINDME — A Web-Based Job Portal System for Internship and Entry-Level Opportunities**

| Field | Value |
|---|---|
| Document | Software Requirements Specification (SRS) |
| Standard | ISO/IEC/IEEE 29148:2018 (SRS content) |
| Version | 1.0 |
| Date | 2026-11-06 |
| Status | Baseline |
| Owner | Muhammad Irza Arifin |
| Language | English |

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [Overall Description](#2-overall-description)
3. [Functional Requirements](#3-functional-requirements)
4. [Non-Functional Requirements](#4-non-functional-requirements)
5. [Use Cases](#5-use-cases)
6. [External Interface Requirements](#6-external-interface-requirements)
7. [Data Requirements](#7-data-requirements)
8. [Other Requirements](#8-other-requirements)
9. [Assumptions and Dependencies](#9-assumptions-and-dependencies)
10. [Verification and Traceability](#10-verification-and-traceability)
11. [Appendix](#11-appendix)

---

## 1. Introduction

### 1.1 Purpose

This Software Requirements Specification (SRS) defines the functional and non-functional requirements of **FINDME**, a web-based job portal focused on internship and entry-level opportunities in Indonesia. It is the primary reference for system design, development, testing, and evaluation.

### 1.2 Scope

FINDME is a two-sided marketplace connecting job seekers (students, fresh graduates, career switchers) with recruiting organizations (companies and campuses). The system is built as Go microservices behind a Traefik gateway, with a SvelteKit + Svelte 5 frontend delivered as static files (prerendered public pages plus a single-page application), and integrates AI for job matching, resume analysis, and career guidance.

**In scope:**

- Multi-role registration and authentication (seeker, employer, campus, admin)
- User profile management (profile, education, experience, skills, resume, portfolio, video CV)
- Job and internship posting and search with advanced filters
- Application system with status tracking
- Real-time chat between seeker and employer
- Subscription and payment (Xendit)
- AI job matching, resume analyzer (ATS), career guide, skill assessment
- Admin panel for moderation, verification, and analytics
- Campus integration for monitoring student internships
- Blog / career resources
- Company reviews
- Multi-language (ID + EN) and dark mode

**Out of scope:**

- Native mobile applications (iOS/Android) — responsive web only
- Progressive Web App (PWA)
- Voice-based AI mock interview
- Direct academic data integration with campus systems (SIAKAD)
- Referral program with real rewards
- Forum / community discussion
- Virtual job fair / events

### 1.3 Definitions, Acronyms and Abbreviations

| Term | Definition |
|---|---|
| **FINDME** | Name of the system/product — web-based job portal |
| **Job Seeker** | User searching for jobs or internships |
| **Employer** | User who posts job listings (HR, recruiter) on behalf of a company organization |
| **Admin** | Platform operator who moderates the system |
| **Campus** | Educational institution (organization type `campus`) that monitors student internships |
| **Organization** | Generic recruiting entity with `type = company \| campus`, owned by the Job Service |
| **ATS** | Applicant Tracking System |
| **ATS Score** | Resume compatibility score against ATS criteria (0–100) |
| **UVP** | Unique Value Proposition |
| **RBAC** | Role-Based Access Control |
| **JWT** | JSON Web Token |
| **JWKS** | JSON Web Key Set — public keys published by the Auth Service for local RS256 verification |
| **OAuth2** | Open Authorization 2.0 — third-party login protocol |
| **gRPC** | Remote procedure call protocol (Protobuf over HTTP/2) used for synchronous inter-service calls |
| **NATS JetStream** | Persistent messaging system used for asynchronous domain events |
| **CloudEvents** | Specification (v1.0, structured JSON) used as the event envelope |
| **Outbox** | Transactional outbox: events are written in the same DB transaction as state changes and relayed to NATS |
| **WebSocket** | Bidirectional real-time communication protocol |
| **Traefik** | Reverse proxy / API gateway used for routing, TLS, rate limiting and security headers |
| **chi** | Lightweight Go HTTP router (v5) |
| **oapi-codegen** | Generator of Go server code (strict server) from OpenAPI documents |
| **sqlc** | Generator of type-safe Go code from SQL queries |
| **goose** | Versioned database migration tool for Go |
| **Turborepo** | Monorepo task runner used with pnpm workspaces |
| **SPA** | Single-Page Application — client-rendered routes |
| **Prerendering** | Generating static HTML for a route at build time |
| **JSON-LD** | JSON-based linked data format used for schema.org structured data |
| **MVP** | Minimum Viable Product |
| **SRS** | Software Requirements Specification |
| **ERD** | Entity Relationship Diagram |
| **UUID v7** | Universally Unique Identifier version 7 (time-ordered, sortable) |
| **UAT** | User Acceptance Testing |
| **SUS** | System Usability Scale |
| **OWASP** | Open Worldwide Application Security Project |
| **WCAG** | Web Content Accessibility Guidelines |
| **SEO** | Search Engine Optimization |
| **PWA** | Progressive Web App |
| **Garage** | Self-hosted S3-compatible object storage |
| **Brevo** | Email service provider |
| **Xendit** | Indonesian payment gateway |

### 1.4 References

| # | Reference | Description |
|---|---|---|
| 1 | ISO/IEC/IEEE 29148:2018 | Requirements engineering — primary reference for this SRS |
| 2 | ISO/IEC 25010:2023 | Systems and software Quality Requirements and Evaluation (SQuaRE) — product quality model |
| 3 | OWASP Top 10 (2025) + OWASP ASVS 5.0 | Security awareness and verifiable application security requirements |
| 4 | WCAG 2.2 AA | Web Content Accessibility Guidelines 2.2 Level AA |
| 5 | RFC 7519 | JSON Web Token (JWT) |
| 6 | RFC 6749 | OAuth 2.0 Authorization Framework |
| 7 | RFC 9700 | Best Current Practice for OAuth 2.0 Security (refresh-token protection and rotation) |
| 8 | Google for Jobs | JobPosting structured data specification (schema.org) |
| 9 | UU No. 27 Tahun 2022 | Indonesian Personal Data Protection Law (UU PDP) |
| 10 | Cavuno (2026) | Job Board Features: The Complete Guide for Operators |
| 11 | Jobboardly (2026) | 14 Best Job Board Templates & Themes (2026) |
| 12 | Golhar et al. (2024) | Enhancing Internship Experiences: A Comprehensive Study of Internship Portals (IJIRTS) |
| 13 | OpenAPI Specification 3.1 | Machine-readable REST contract format |
| 14 | CloudEvents 1.0 | Event envelope specification |

### 1.5 Document Overview

| Section | Content |
|---|---|
| 1 Introduction | Purpose, scope, definitions, references |
| 2 Overall Description | Product perspective, functions, user characteristics, constraints |
| 3 Functional Requirements | Features per module (FR-101 … FR-1204) |
| 4 Non-Functional Requirements | Performance, security, usability, reliability, scalability, maintainability, portability, SEO |
| 5 Use Cases | Use case diagram and key use case descriptions |
| 6 External Interface Requirements | User, hardware, software, and communication interfaces |
| 7 Data Requirements | Schema ownership, data conventions, retention |
| 8 Other Requirements | Legal and compliance, localization, logging and monitoring |
| 9 Assumptions and Dependencies | Development assumptions, external and technical dependencies |
| 10 Verification and Traceability | Test ID scheme and links to the traceability matrix and work slices |
| 11 Appendix | Priority summary, module summary, related documents |

---

## 2. Overall Description

### 2.1 Product Perspective

FINDME is a new, standalone system built from scratch with a microservices architecture: eight Go services behind a Traefik gateway, a statically served SvelteKit frontend on the same origin, PostgreSQL with one schema per service, Redis for ephemeral state, NATS JetStream for domain events, and Garage for object storage.

```mermaid
graph TB
    FE["Web App<br/>(SvelteKit + Svelte 5, adapter-static:<br/>prerendered public pages + SPA)"]
    GW["Gateway<br/>(Traefik)"]

    subgraph Services["Backend Microservices (Go, chi v5 + oapi-codegen)"]
        S1["Auth Service"]
        S2["User Service"]
        S3["Job Service"]
        S4["Chat Service"]
        S5["Payment Service"]
        S6["AI Service"]
        S7["Admin Service"]
        S8["Notification Service"]
    end

    DB[("PostgreSQL 18<br/>(8 schemas, role per service)")]
    REDIS[("Redis<br/>(Cache, Presence, WS Tickets)")]
    NATS[["NATS JetStream<br/>(Domain Events)"]]
    STORAGE[("Garage<br/>(S3 Storage)")]

    LLM["AI Provider<br/>(OpenAI-compatible)"]
    XENDIT["Xendit<br/>(Payment Gateway)"]
    BREVO["Brevo<br/>(Email)"]
    OAUTH["Google / LinkedIn<br/>(OAuth2)"]

    FE -->|"/api/v1, /ws"| GW
    GW --> S1
    GW --> S2
    GW --> S3
    GW --> S4
    GW --> S5
    GW --> S6
    GW --> S7
    GW --> S8

    S1 --> DB
    S2 --> DB
    S3 --> DB
    S4 --> DB
    S5 --> DB
    S6 --> DB
    S7 --> DB
    S8 --> DB

    S1 --> REDIS
    S3 --> REDIS
    S4 --> REDIS
    S8 --> REDIS

    Services <-->|"outbox / consumers"| NATS

    S2 --> STORAGE
    S6 --> STORAGE

    S6 --> LLM
    S5 --> XENDIT
    S8 --> BREVO
    S1 --> OAUTH
```

### 2.2 Product Functions

| # | Function | Description |
|---|---|---|
| F1 | **Authentication & Authorization** | Registration, login, JWT, OAuth2 (Google, LinkedIn), RBAC for 4 roles |
| F2 | **Profile Management** | Seeker profile (education, experience, skills, resume, portfolio, video CV) and organization profile (company/campus) |
| F3 | **Job Search** | Search with advanced filters (keyword, location, salary, job type, remote, industry, duration) |
| F4 | **Application System** | Quick apply, custom apply (cover letter), status tracking, employer bulk actions |
| F5 | **Real-time Chat** | WebSocket chat between seeker and employer, with presence |
| F6 | **Subscription & Payment** | Plans, subscriptions, invoices, Xendit payment, free trial |
| F7 | **AI Job Matching** | Job recommendations based on profile (semantic matching) |
| F8 | **AI Resume Analyzer** | Resume analysis, ATS score, improvement suggestions |
| F9 | **AI Career Guide** | Career path suggestions, skill gap analysis |
| F10 | **Skill Assessment** | Quiz/assessment and skill verification badges |
| F11 | **Talent Pool** | Employer searches candidates by skill and invites them to apply |
| F12 | **Analytics** | Employer analytics (listing performance, hiring funnel) and admin platform analytics |
| F13 | **Admin Panel** | User management, organization verification, job moderation, CMS |
| F14 | **Campus Integration** | Campus dashboard, exclusive internship postings, student verification |
| F15 | **Notification** | In-app notifications and email (Brevo) |
| F16 | **Blog & Career Resources** | Career tips articles |
| F17 | **Company Review** | Company reviews by former employees/interns |
| F18 | **Multi-language** | ID + EN toggle |
| F19 | **Dark Mode** | Dark/light theme toggle |
| F20 | **SEO** | Prerendered public pages, client-side JSON-LD JobPosting, canonical URLs, sitemap.xml and robots.txt generated by the Job Service |

### 2.3 User Characteristics

#### 2.3.1 Job Seeker

| Characteristic | Description |
|---|---|
| **Demographics** | Undergraduate/diploma students (18–25), fresh graduates (21–28), career switchers (25–35) |
| **Education** | At least high school / vocational school; majority bachelor's / D4 |
| **Digital literacy** | High (Gen Z, digital natives) |
| **Goals** | Find an internship, a first job, or switch industries |
| **Pain points** | Internship information is hard to find, resume is not ATS-friendly, unclear which skills are missing |
| **Expectations** | Simple, mobile-friendly UI, relevant recommendations, feedback on application status |

#### 2.3.2 Employer

| Characteristic | Description |
|---|---|
| **Demographics** | HR professionals, recruiters, founders (25–50) |
| **Type** | Startup (10–50 employees), SME (50–250), corporate (250+), campus |
| **Digital literacy** | Medium–high |
| **Goals** | Hire entry-level talent and interns quickly, with quality and verification |
| **Pain points** | Many irrelevant applications, hard to filter candidates, cannot verify candidates' real skills |
| **Expectations** | Clear dashboard, analytics, talent pool, direct chat with candidates |

#### 2.3.3 Admin (Platform Operator)

| Characteristic | Description |
|---|---|
| **Demographics** | FINDME operations staff (25–40) |
| **Digital literacy** | High |
| **Goals** | Moderate the platform, verify organizations, manage users, view analytics |
| **Expectations** | Complete admin panel, bulk actions, audit trail |

#### 2.3.4 Campus (University)

| Characteristic | Description |
|---|---|
| **Demographics** | Career center staff / academic supervisors (30–55) |
| **Digital literacy** | Medium |
| **Goals** | Monitor students' internships, post exclusive internships, verify students |
| **Expectations** | Simple dashboard, student statistics, easy job posting |

### 2.4 Constraints

| # | Constraint | Description |
|---|---|---|
| C1 | **Language** | Bilingual UI (ID + EN), default ID |
| C2 | **Geography** | Indonesia |
| C3 | **Browser** | Modern browsers: Chrome 111+, Firefox 128+, Safari 16.4+, Edge 111+ |
| C4 | **Mobile** | Responsive web design (min width 320px); no native app |
| C5 | **Database** | Single PostgreSQL 18 instance with 8 schemas (one per service); each service uses its own DB role restricted to its schema; UUID v7 keys via `uuidv7()` |
| C6 | **Backend** | Go microservices (8 services); HTTP via chi v5 router + oapi-codegen strict server generated from OpenAPI; gRPC + Protobuf (buf) for synchronous inter-service calls; sqlc + pgx v5 for data access; layered architecture (transport → app → domain → adapters) |
| C7 | **Frontend** | SvelteKit, Svelte 5 (runes), TypeScript, built with `@sveltejs/adapter-static`: public pages prerendered, all other routes SPA (`ssr = false`, fallback `200.html`); no SvelteKit server load functions, form actions, or `hooks.server` |
| C8 | **File upload** | Avatar max 2MB, resume max 5MB, video CV max 50MB |
| C9 | **Payment** | Xendit only (IDR); supports QRIS, virtual account, card, e-wallet |
| C10 | **AI** | OpenAI-compatible endpoint (Gemini / Ollama / OpenAI) |
| C11 | **Storage** | Garage S3, self-hosted (Docker) |
| C12 | **Email** | Brevo API v3 (quota follows the provider plan) |
| C13 | **Compliance** | Indonesian Personal Data Protection Law (UU PDP) |
| C14 | **Gateway** | Traefik only (Traefik container in development; Coolify-managed Traefik in production); same origin: web at `/`, REST at resource-based paths under `/api/v1` (for example `/api/v1/jobs`), WebSocket at `/ws` |
| C15 | **Messaging** | NATS JetStream for asynchronous events (CloudEvents 1.0 structured JSON, transactional outbox, idempotent consumers); Redis is not used for events |
| C16 | **Repository & tooling** | Monorepo managed with pnpm workspaces and Turborepo; Go services as separate modules joined by `go.work` |
| C17 | **Deployment** | Docker images on GHCR, deployed to a VPS with Coolify |
| C18 | **Minimum age** | Users must be at least 17 years old (Indonesian SMA/SMK final year). Registration, including first sign-up through OAuth, requires a date of birth or an age confirmation; the confirmation time is stored with the account |

### 2.5 Assumptions and Dependencies

See [Section 9](#9-assumptions-and-dependencies).

---

## 3. Functional Requirements

### Numbering

- `FR-XYY` (or `FR-XXYY` for modules 10–12): X/XX = module number, YY = feature number.
- Each FR has a stable test ID `TC-<DOMAIN>-<FR number>` (see [Section 10](#10-verification-and-traceability)).
- Priority follows MoSCoW: **Must**, **Should**, **Could**.

### 3.1 Module 1: Authentication & Authorization (Auth Service)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-101 | The system must provide self-service account registration with email + password for the seeker, employer, and campus roles; the admin role may only be provisioned through protected internal bootstrap, never through the public registration endpoint | Must | TC-AUTH-101 |
| FR-102 | The system must validate email format and password strength (min 8 characters, 1 uppercase, 1 number, 1 symbol) during registration | Must | TC-AUTH-102 |
| FR-103 | The system must send a verification email after successful registration | Must | TC-AUTH-103 |
| FR-104 | The system must provide login with email + password | Must | TC-AUTH-104 |
| FR-105 | The system must issue an RS256-signed JWT access token (expires in 15 minutes) and an opaque refresh token (expires in 7 days) after successful login | Must | TC-AUTH-105 |
| FR-106 | The system must deliver the refresh token only via an HttpOnly + Secure cookie and store only a hash of the token on the server | Must | TC-AUTH-106 |
| FR-107 | The system must provide a refresh endpoint that issues a new access token while performing refresh-token rotation and replay detection | Must | TC-AUTH-107 |
| FR-108 | The system must provide logout that revokes the session and deletes the refresh token | Must | TC-AUTH-108 |
| FR-109 | The system must provide login via Google OAuth2 | Should | TC-AUTH-109 |
| FR-110 | The system must provide login via LinkedIn OAuth2 | Should | TC-AUTH-110 |
| FR-111 | The system must provide forgot password (send a reset link via email) | Must | TC-AUTH-111 |
| FR-112 | The system must provide password reset using the token from the email | Must | TC-AUTH-112 |
| FR-113 | The system must provide change password (with verification of the old password) | Must | TC-AUTH-113 |
| FR-114 | The system must enforce Role-Based Access Control (RBAC) for 4 roles: seeker, employer, admin, campus | Must | TC-AUTH-114 |
| FR-115 | The system must validate the JWT on every request that requires authentication | Must | TC-AUTH-115 |
| FR-116 | The system must provide a get-current-user endpoint (`/auth/me`) | Must | TC-AUTH-116 |
| FR-117 | The system must rate-limit the login and register endpoints (max 10 requests/minute per source IP) to prevent brute force and abuse | Must | TC-AUTH-117 |
| FR-118 | The system must hash passwords using bcrypt (cost factor 12) | Must | TC-AUTH-118 |
| FR-119 | The system must support multi-device sessions (one user can be logged in on multiple devices) | Should | TC-AUTH-119 |
| FR-120 | The system must provide revoke all sessions (logout from all devices) | Could | TC-AUTH-120 |
| FR-121 | The Auth Service must publish a JWKS so that every service can verify RS256 JWT signatures and claims locally | Must | TC-AUTH-121 |

### 3.2 Module 2: Seeker Profile Management (User Service)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-201 | The system must provide a seeker profile page with fields: full_name, phone, bio, location_city, location_province, avatar, headline, social_links, preferences | Must | TC-USER-201 |
| FR-202 | The system must provide avatar upload (jpg/png/webp, max 2MB) stored in Garage S3 | Must | TC-USER-202 |
| FR-203 | The system must compute profile completeness (0–100%) from the filled fields and display a progress bar. Weights (owner decision 2026-11-09): full name 10, headline 10, bio 10, phone 5, location (city and province) 5, avatar 10, at least one education 15, at least one experience 10, at least 3 skills 15, at least one resume 10 | Must | TC-USER-203 |
| FR-204 | The system must provide CRUD for education (institution, degree, field_of_study, gpa, start_date, end_date, is_current, description) | Must | TC-USER-204 |
| FR-205 | The system must provide CRUD for experience (company_name, position, employment_type, start_date, end_date, is_current, description, achievements) | Must | TC-USER-205 |
| FR-206 | The system must provide searchable skills master data (name, category, icon) | Must | TC-USER-206 |
| FR-207 | The system must provide add/remove skill on the profile with a level (beginner, intermediate, advanced, expert) | Must | TC-USER-207 |
| FR-208 | The system must provide resume upload (PDF/DOCX, max 5MB) with atomic auto-parse into the profile; if the file is valid but parsing fails, the file is kept with status `parse_failed`, no partial profile overwrite occurs, and the seeker can retry parsing or correct the profile manually | Must | TC-USER-208 |
| FR-209 | The system must provide set primary resume (the main resume used for applying) | Must | TC-USER-209 |
| FR-210 | The system must provide CRUD for portfolio links (title, url, type, description) | Must | TC-USER-210 |
| FR-211 | The system must provide video CV upload (MP4/WebM, max 50MB, max 60 seconds). Assumption (S2): the duration is read by the browser from the media element and sent on confirm; the server enforces 1–60 s but does not probe the file | Should | TC-USER-211 |
| FR-212 | The system must provide a public profile page viewable by employers (with permission) | Must | TC-USER-212 |
| FR-213 | The system must provide profile update (partial update via PATCH) | Must | TC-USER-213 |
| FR-214 | The system must store job seeker preferences (employment_type, experience_level, salary_range, remote, industries) for recommendations | Must | TC-USER-214 |

### 3.3 Module 3: Jobs (Job Service)

#### 3.3.0 Organization Profile (Company / Campus)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-221 | The system must provide create organization profile (type: company\|campus, name, slug, logo, description, website, location; company fields such as industry/employee_count are nullable) | Must | TC-ORG-221 |
| FR-222 | The system must provide organization logo upload (jpg/png/webp, max 2MB) | Must | TC-ORG-222 |
| FR-223 | The system must provide upload of multiple organization photos (max 10 photos, each max 5MB) | Should | TC-ORG-223 |
| FR-224 | The system must provide update of the organization profile extension by type (company: culture/benefits; campus: academic metadata — accreditation, faculties, study programs, student count) | Should | TC-ORG-224 |
| FR-225 | The system must provide a public organization profile page (logo, description, photos, culture, benefits, active jobs) | Must | TC-ORG-225 |
| FR-226 | The system must provide organization member management (invite member via email; company roles owner/hr/recruiter, campus roles campus_admin/staff; the creator is the owner; owner and hr (company) or owner and campus_admin (campus) manage members; the emailed link is single use and valid for 7 days, and is accepted by a signed-in account of the matching type that belongs to no organization) | Should | TC-ORG-226 |
| FR-227 | The system must provide remove organization member | Should | TC-ORG-227 |
| FR-228 | The system must display a verified organization badge by type once the organization is verified by an admin (the owner requests verification, which puts the organization in the admin queue) | Must | TC-ORG-228 |

#### 3.3.1 Posting & Management

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-301 | The system must provide create job listing with fields: title, description, requirements, employment_type, experience_level, location, is_remote, salary_min, salary_max, currency, duration_months, start_date, application_deadline, experience_years_min, required_skills, nice_to_have_skills, category_id | Must | TC-JOB-301 |
| FR-302 | The system must provide update job listing (PATCH, partial update) | Must | TC-JOB-302 |
| FR-303 | The system must provide delete job listing (soft delete) | Must | TC-JOB-303 |
| FR-304 | The system must provide publish job (status draft → active, set posted_at) | Must | TC-JOB-304 |
| FR-305 | The system must provide close job (status active → closed, set closed_at) | Must | TC-JOB-305 |
| FR-306 | The system must provide list my jobs (employer, filter by status, sort) | Must | TC-JOB-306 |
| FR-307 | The system must provide featured listings (shown at the top of search with a "Featured" badge) for employers whose plan supports it | Should | TC-JOB-307 |
| FR-308 | The system must provide sponsored listings (shown at the top of search with a "Sponsored" badge) | Could | TC-JOB-308 |
| FR-309 | The system must provide duplicate job (copy an existing job into a new draft) | Should | TC-JOB-309 |
| FR-310 | The system must validate job postings: title min 5 characters, description min 50 characters, deadline not in the past | Must | TC-JOB-310 |

#### 3.3.2 Search & Filter

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-311 | The system must provide job search by keyword (full-text search over title + description) | Must | TC-JOB-311 |
| FR-312 | The system must provide filters: employment_type (multi-select), experience_level (multi-select), location_city, location_province, is_remote, salary_min, salary_max, category_id, organization_id, experience_years_min | Must | TC-JOB-312 |
| FR-313 | The system must provide sorting: posted_at:desc (default), salary:desc, relevance | Must | TC-JOB-313 |
| FR-314 | The system must provide pagination (default 20 per page, max 100) | Must | TC-JOB-314 |
| FR-315 | The system must provide a job detail page with: description, requirements, organization info, apply button, similar jobs | Must | TC-JOB-315 |
| FR-316 | The system must display view_count and application_count on the job detail | Must | TC-JOB-316 |
| FR-317 | The system must provide a list of job categories (hierarchical, parent-child) | Must | TC-JOB-317 |
| FR-318 | The system must implement full-text search using PostgreSQL tsvector + pg_trgm (typo-tolerant) | Must | TC-JOB-318 |
| FR-319 | The system must produce SEO-friendly URLs `/jobs/{slug}` with JobPosting schema structured data | Must | TC-JOB-319 |
| FR-320 | The system must make job listing and job detail pages indexable without server-side rendering: public pages are prerendered (adapter-static), the job detail route emits JobPosting JSON-LD client-side with a canonical URL, and the Job Service generates sitemap.xml and robots.txt served through the gateway | Must | TC-JOB-320 |

#### 3.3.3 Application System

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-331 | The system must provide apply to job with a custom cover letter and resume selection | Must | TC-JOB-331 |
| FR-332 | The system must provide quick apply (1 click, primary resume, no cover letter) | Must | TC-JOB-332 |
| FR-333 | The system must prevent a user from applying to the same job more than once (unique constraint job_id + user_id) | Must | TC-JOB-333 |
| FR-334 | The system must provide list applications (seeker, filter by status, sort) | Must | TC-JOB-334 |
| FR-335 | The system must provide application detail (seeker, view status and application details) | Must | TC-JOB-335 |
| FR-336 | The system must provide list applicants (employer, filter by status, sort, filter by skill, min_ats_score) | Must | TC-JOB-336 |
| FR-337 | The system must provide update application status (employer): submitted → reviewed → shortlisted → interview → offered / rejected | Must | TC-JOB-337 |
| FR-338 | The system must send an email notification to the seeker when the application status changes | Must | TC-JOB-338 |
| FR-339 | The system must provide bulk update of application status (employer, multiple applications at once) | Should | TC-JOB-339 |
| FR-340 | The system must display the candidate's ATS score and skill badges in the applicant list (employer) | Should | TC-JOB-340 |
| FR-341 | The system must store a snapshot of resume_url at apply time (if the seeker later updates the resume, older applications keep the resume version used at apply time) | Must | TC-JOB-341 |

#### 3.3.4 Saved Jobs & Saved Searches

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-351 | The system must provide save/bookmark job (seeker) | Must | TC-JOB-351 |
| FR-352 | The system must provide unsave job | Must | TC-JOB-352 |
| FR-353 | The system must provide list saved jobs (seeker) | Must | TC-JOB-353 |
| FR-354 | The system must provide create saved search with filter_params and alert_frequency (instant, daily, weekly, off) | Should | TC-JOB-354 |
| FR-355 | The system must send job alerts via email when a new job matches a saved search (according to its frequency) | Should | TC-JOB-355 |
| FR-356 | The system must provide update/delete saved search | Should | TC-JOB-356 |

#### 3.3.5 Talent Pool

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-361 | The system must provide talent pool search (employer searches candidates by skill, location, min_ats_score, employment_type/experience_level preference) | Should | TC-JOB-361 |
| FR-362 | The system must provide invite candidate (employer sends an invitation to apply to a specific candidate) | Should | TC-JOB-362 |
| FR-363 | The system must restrict talent pool access to employers whose plan supports it (has_talent_pool) | Should | TC-JOB-363 |

Only seekers who opted in (profile preference `talent_pool`, off by default) appear in the talent pool; invited seekers see and answer their invitations on their dashboard (S16, ADR-0028, Proposed).

### 3.4 Module 4: Real-time Chat (Chat Service)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-401 | The system must provide a WebSocket connection for real-time chat between seeker and employer | Must | TC-CHAT-401 |
| FR-402 | The system must provide list conversations (with last_message, unread_count, presence status) | Must | TC-CHAT-402 |
| FR-403 | The system must provide create conversation (with optional job_id context) | Must | TC-CHAT-403 |
| FR-404 | The system must provide send message via WebSocket (type: text, file) | Must | TC-CHAT-404 |
| FR-405 | The system must provide send message via REST (fallback when WebSocket is unavailable) | Must | TC-CHAT-405 |
| FR-406 | The system must provide get conversation messages (cursor-based pagination) | Must | TC-CHAT-406 |
| FR-407 | The system must provide mark messages as read | Must | TC-CHAT-407 |
| FR-408 | The system must provide read receipts (notify the sender when a message is read) | Must | TC-CHAT-408 |
| FR-409 | The system must provide presence/online status (online, offline, away, last_seen) | Must | TC-CHAT-409 |
| FR-410 | The system must provide a typing indicator ("is typing" notification) | Should | TC-CHAT-410 |
| FR-411 | The system must provide archive conversation | Should | TC-CHAT-411 |
| FR-412 | The system must provide block conversation (in case of harassment/spam) | Should | TC-CHAT-412 |
| FR-413 | The system must send an email notification to the recipient if a message remains unread for 1 hour | Should | TC-CHAT-413 |
| FR-414 | The system must store presence in Redis (TTL 30 seconds) for real-time lookup | Must | TC-CHAT-414 |
| FR-415 | The system must issue a one-time WebSocket ticket with a 30-second TTL through an authenticated REST endpoint, bind it to user/session/origin, consume it atomically once during the handshake, reject invalid origin/reuse/expiry, close the connection on logout or session expiry, and authorize every frame; a long-lived JWT must never be placed in the URL | Must | TC-CHAT-415 |

### 3.5 Module 5: Subscription & Payment (Payment Service)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-501 | The system must provide list plans (public, for the pricing page) | Must | TC-PAY-501 |
| FR-502 | The system must provide subscribe (employer selects a plan; create subscription + invoice) | Must | TC-PAY-502 |
| FR-503 | The system must integrate Xendit Payments API v3 through Payment Requests and return a public `checkout_url`; `payment.invoices` remains FINDME's internal invoice model, while the provider boundary uses `provider_payment_request_id` and `provider_payment_id` | Must | TC-PAY-503 |
| FR-504 | The system must provide a webhook receiver for provider-native payloads `payment.capture` (`SUCCEEDED`), `payment.failure` (`FAILED`), and `payment_request.expiry` (`EXPIRED`) | Must | TC-PAY-504 |
| FR-505 | The system must authenticate Xendit webhooks with `x-callback-token` and require `webhook-id`; the token is compared in constant time before the payload is processed | Must | TC-PAY-505 |
| FR-506 | The system must set the subscription status to active after successful payment | Must | TC-PAY-506 |
| FR-507 | The system must set the invoice status to paid and record a transaction after successful payment | Must | TC-PAY-507 |
| FR-508 | The system must provide get current subscription (employer; active plan, posts_used, posts_remaining) | Must | TC-PAY-508 |
| FR-509 | The system must provide list invoices (employer) | Must | TC-PAY-509 |
| FR-510 | The system must provide get invoice detail (employer, with transaction history) | Must | TC-PAY-510 |
| FR-511 | The system must provide cancel subscription (employer) | Must | TC-PAY-511 |
| FR-512 | The system must provide start free trial (employer, specific plan, 14-day duration, post limit 3) | Should | TC-PAY-512 |
| FR-513 | The system must limit the free trial to once per organization | Should | TC-PAY-513 |
| FR-514 | The system must disable premium features (featured, sponsored, talent pool, analytics) when the subscription expires | Must | TC-PAY-514 |
| FR-515 | The system must send an email notification when a subscription is about to expire (7 days before) | Should | TC-PAY-515 |
| FR-516 | The system must send an email notification when payment succeeds | Must | TC-PAY-516 |
| FR-517 | The system must automatically give every campus organization the campus partnership plan on creation or verification (unlimited campus-only postings, no payment) | Must | TC-PAY-517 |
| FR-518 | The system must track posts_used and posts_limit per subscription | Must | TC-PAY-518 |
| FR-519 | The system must provide pay-per-post / posting credit pricing as an alternative to subscription | Should | TC-PAY-519 |
| FR-520 | The system must provide one-time purchase of post credits through Xendit and generate an invoice | Should | TC-PAY-520 |
| FR-521 | The system must activate purchased post credits only after payment is verified as successful | Should | TC-PAY-521 |
| FR-522 | When a job is published, the system must consume entitlement deterministically: active subscription quota first, then purchased post credits; no double consumption | Must | TC-PAY-522 |

### 3.6 Module 6: AI Service

#### 3.6.1 Job Matching / Recommendation

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-601 | The system must provide job recommendations based on the seeker profile (skills, education, experience, preferences) | Must | TC-AI-601 |
| FR-602 | The system must compute a match_score (0–100) for every recommendation | Must | TC-AI-602 |
| FR-603 | The system must provide match_reasons (why the job fits: skills match, location match, experience match) | Must | TC-AI-603 |
| FR-604 | The system must display matched_skills and gap_skills in recommendations | Must | TC-AI-604 |
| FR-605 | The system must provide dismiss recommendation (seeker hides a recommendation) | Should | TC-AI-605 |
| FR-606 | The system must cache recommendations in the database (regenerated every 24 hours or when the profile changes) | Must | TC-AI-606 |
| FR-607 | The system must use an OpenAI-compatible endpoint for semantic assistance/matching as needed, without requiring a vector database | Must | TC-AI-607 |

#### 3.6.2 Resume Analyzer (ATS)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-611 | The system must provide a resume analyzer that accepts a resume_id, downloads the file, and extracts text | Must | TC-AI-611 |
| FR-612 | The system must compute an ATS score (0–100) based on keyword relevance, format, length, and section completeness | Must | TC-AI-612 |
| FR-613 | The system must return suggestions (array: type, severity, message, suggestion) for improving the resume | Must | TC-AI-613 |
| FR-614 | The system must display keywords_found and keywords_missing | Must | TC-AI-614 |
| FR-615 | The system must display format_issues (resume formatting problems) | Should | TC-AI-615 |
| FR-616 | The system must store resume analysis history (seeker can view previous analyses) | Must | TC-AI-616 |
| FR-617 | The system must use AI (OpenAI-compatible) to analyze resume context | Must | TC-AI-617 |

#### 3.6.3 Career Guide

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-621 | The system must provide a career guide that accepts a target_role, analyzes current skills, and generates a gap analysis | Must | TC-AI-621 |
| FR-622 | The system must display current_skills and gap_skills (with priority and estimated_time) | Must | TC-AI-622 |
| FR-623 | The system must display a suggested_path (array of steps: step, title, description, resources, estimated_time) | Must | TC-AI-623 |
| FR-624 | The system must display resources (courses, books, docs) for learning missing skills | Should | TC-AI-624 |
| FR-625 | The system must store career path history (seeker can view previous suggestions) | Must | TC-AI-625 |

#### 3.6.4 Skill Assessment & Badge

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-631 | The system must provide list skill assessments (filter by skill) | Must | TC-AI-631 |
| FR-632 | The system must provide start assessment (generate questions, set time_limit) | Must | TC-AI-632 |
| FR-633 | The system must provide submit assessment (grade answers, calculate score) | Must | TC-AI-633 |
| FR-634 | The system must issue a skill badge when an assessment is passed (score >= threshold) | Must | TC-AI-634 |
| FR-635 | The system must mark user_skill.verified = true after the badge is issued | Must | TC-AI-635 |
| FR-636 | The system must limit max_attempts per assessment (default 3) | Must | TC-AI-636 |
| FR-637 | The system must provide list skill badges (seeker views earned badges) | Must | TC-AI-637 |
| FR-638 | The system must display skill badges on the public profile and in the applicant list (employer) | Must | TC-AI-638 |

#### 3.6.5 AI Job Description Generator

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-641 | The system must provide an AI job description generator (employer inputs title + keywords; generates description + requirements) | Could | TC-AI-641 |
| FR-642 | The system must use an OpenAI-compatible endpoint to generate descriptions | Could | TC-AI-642 |

### 3.7 Module 7: Admin Panel (Admin Service)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-701 | The system must provide an admin dashboard overview (total users, jobs, applications, organizations, revenue, growth) | Must | TC-ADMIN-701 |
| FR-702 | The system must provide list all users (admin; filter by role, status, search, sort) | Must | TC-ADMIN-702 |
| FR-703 | The system must provide get user detail (admin) | Must | TC-ADMIN-703 |
| FR-704 | The system must provide suspend user (admin, with reason + duration) | Must | TC-ADMIN-704 |
| FR-705 | The system must provide ban user (admin, with reason) | Must | TC-ADMIN-705 |
| FR-706 | The system must provide restore user (unban/unsuspend) | Must | TC-ADMIN-706 |
| FR-707 | The system must provide delete user (soft delete) | Must | TC-ADMIN-707 |
| FR-708 | The system must provide list pending organizations (admin, filter company/campus) | Must | TC-ADMIN-708 |
| FR-709 | The system must provide verify organization (admin, company/campus) | Must | TC-ADMIN-709 |
| FR-710 | The system must provide reject organization verification (admin, with reason) | Must | TC-ADMIN-710 |
| FR-711 | The system must provide list jobs for moderation (admin, filter by status) | Must | TC-ADMIN-711 |
| FR-712 | The system must provide approve job (admin) | Must | TC-ADMIN-712 |
| FR-713 | The system must provide remove/flag job (admin, with reason, notify employer) | Must | TC-ADMIN-713 |
| FR-714 | The system must provide list reports (admin, filter by status, target_type) | Must | TC-ADMIN-714 |
| FR-715 | The system must provide resolve report (admin, with action + note) | Must | TC-ADMIN-715 |
| FR-716 | The system must provide platform analytics (admin, chart data per date range, metric filter) | Must | TC-ADMIN-716 |
| FR-717 | The system must provide list all subscriptions (admin) | Must | TC-ADMIN-717 |
| FR-718 | The system must provide list all transactions (admin) | Must | TC-ADMIN-718 |
| FR-719 | The system must provide CRUD plans (admin creates/updates/deletes subscription plans) | Must | TC-ADMIN-719 |
| FR-720 | The system must provide a CMS (admin CRUD for content: page, blog, faq, terms, privacy) | Must | TC-ADMIN-720 |
| FR-721 | The system must provide list moderation logs (admin; audit trail of all admin actions) | Should | TC-ADMIN-721 |
| FR-722 | The system must provide daily platform stats (a scheduled job aggregates the daily statistics reported by Auth, Job, and Payment Services into platform_stats) | Should | TC-ADMIN-722 |

### 3.8 Module 8: Campus Integration

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-801 | The system must provide a campus dashboard for organizations of type=campus (monitor students: list, statistics, internship/application status) | Should | TC-CAMPUS-801 |
| FR-802 | The system must provide exclusive internship postings with visibility=campus_only and audience_organization_id | Should | TC-CAMPUS-802 |
| FR-803 | The system must provide verification of a student's affiliation with a campus organization (academic email, student ID number (NIM), upload of student card (KTM)/evidence) | Should | TC-CAMPUS-803 |
| FR-804 | The system must display a "Verified Student" badge on the profile of a seeker whose student affiliation is verified | Should | TC-CAMPUS-804 |
| FR-805 | The system must provide internship student statistics per campus (total, active, completed, dropped out) | Could | TC-CAMPUS-805 |

### 3.9 Module 9: Notification (Notification Service)

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-901 | The system must provide in-app notifications (type: application_status, job_alert, message, system, payment, organization_verified) | Must | TC-NOTIF-901 |
| FR-902 | The system must provide list notifications (user, filter by is_read, type) | Must | TC-NOTIF-902 |
| FR-903 | The system must provide mark notification as read | Must | TC-NOTIF-903 |
| FR-904 | The system must provide mark all as read | Must | TC-NOTIF-904 |
| FR-905 | The system must provide delete notification | Must | TC-NOTIF-905 |
| FR-906 | The system must send email notifications via Brevo for important events (application status change, payment success, job alert) | Must | TC-NOTIF-906 |
| FR-907 | The system must let users read and update their notification preferences (toggles per type: email_notifications, application_status, job_alerts, messages, system) | Should | TC-NOTIF-907 |
| FR-908 | The system must store email_logs (recipient, subject, template, status, provider_message_id) | Must | TC-NOTIF-908 |
| FR-909 | The system must consume relevant domain events from NATS JetStream to dispatch notifications | Must | TC-NOTIF-909 |

### 3.10 Module 10: Blog & Career Resources

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-1001 | The system must provide a blog page (public list of career tips articles) | Could | TC-BLOG-1001 |
| FR-1002 | The system must provide a blog detail page (public, SEO-friendly) | Could | TC-BLOG-1002 |
| FR-1003 | The system must provide CRUD for blog content (admin via CMS) | Could | TC-BLOG-1003 |

### 3.11 Module 11: Company Review

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-1101 | The system must provide write company review (seeker who has interned/worked at the company) | Could | TC-REVIEW-1101 |
| FR-1102 | The system must provide list company reviews (public, on the company profile page) | Could | TC-REVIEW-1102 |
| FR-1103 | The system must provide company rating (1–5 stars; categories: culture, salary, work-life balance) | Could | TC-REVIEW-1103 |
| FR-1104 | The system must provide review moderation (admin approve/reject) | Could | TC-REVIEW-1104 |

### 3.12 Module 12: Multi-language & Dark Mode

| ID | Requirement | Priority | Test ID |
|---|---|---|---|
| FR-1201 | The system must provide a multi-language toggle (ID + EN) | Should | TC-UI-1201 |
| FR-1202 | The system must store the language preference in the user profile | Should | TC-UI-1202 |
| FR-1203 | The system must provide a dark mode toggle | Should | TC-UI-1203 |
| FR-1204 | The system must store the theme preference in localStorage/cookie | Should | TC-UI-1204 |

---

## 4. Non-Functional Requirements

### 4.1 Performance

| ID | Requirement | Metric |
|---|---|---|
| NFR-101 | API response time for read endpoints (GET) must be < 200ms (p95) | p95 < 200ms |
| NFR-102 | API response time for write endpoints (POST/PUT/PATCH) must be < 500ms (p95) | p95 < 500ms |
| NFR-103 | AI service response time (job matching, resume analysis) must be < 5 seconds (p95) | p95 < 5s |
| NFR-104 | WebSocket message latency must be < 100ms | < 100ms |
| NFR-105 | The system must support at least 1000 concurrent users | 1000 CCU |
| NFR-106 | The system must support at least 100 requests/second per service | 100 RPS |
| NFR-107 | Page load time (LCP) must be < 2.5 seconds | LCP < 2.5s |
| NFR-108 | Interaction to Next Paint (INP) must be in the "good" category at p75 of page loads/interactions | INP ≤ 200ms (p75) |
| NFR-109 | Database queries for job search must be < 100ms (with indexes) | < 100ms |
| NFR-110 | The system must use pagination for list endpoints (max 100 items per page) | max 100/page |

### 4.2 Security

| ID | Requirement | Metric |
|---|---|---|
| NFR-201 | Passwords must be hashed using bcrypt (cost factor 12) | bcrypt |
| NFR-202 | JWT access token expires in 15 minutes; refresh token in 7 days | 15min / 7day |
| NFR-203 | The opaque refresh token is stored only in an HttpOnly, Secure, SameSite=Strict cookie, hashed in the database, and rotated on every refresh | HttpOnly + Secure + SameSite=Strict |
| NFR-204 | Authentication must be explicit per boundary: public REST without credentials; protected REST with a Bearer access JWT; refresh with the opaque HttpOnly cookie; Xendit webhook with `x-callback-token` + `webhook-id`; WebSocket with a one-time ticket; gRPC with an allowed-caller policy | scheme per boundary |
| NFR-204A | Each service verifies the RS256 access JWT signature and claims locally using the Auth Service JWKS; there is no per-request gRPC ValidateToken call | RS256 + local JWKS verify |
| NFR-205 | RBAC must be enforced: seeker, employer, admin, campus | 4 roles |
| NFR-206 | Input validation on all endpoints: Zod schemas in the frontend; OpenAPI request validation middleware plus domain validation in the service layer in the backend | all endpoints |
| NFR-207 | SQL injection prevention: all database access uses parameterized queries generated by sqlc (pgx v5); no string-built SQL | parameterized (sqlc) |
| NFR-208 | XSS prevention: output encoding, CSP header (pages: the script policy is a SvelteKit `<meta>` tag, the gateway header adds `frame-ancestors`; ADR-0034) | CSP |
| NFR-209 | CSRF protection: the refresh-token cookie is SameSite=Strict, and state-changing API requests are authorized by a Bearer access token rather than ambient cookie credentials | SameSite=Strict + Bearer |
| NFR-210 | Tiered rate limiting: default authenticated API 100 requests/minute per user; login, register, apply, and quick-apply 10 requests/minute; anonymous requests limited per source IP; exceeding a limit returns HTTP 429 with `Retry-After` | tiered rate limit |
| NFR-211 | File upload validation: type (MIME check), size, file renaming | validate |
| NFR-212 | Browser traffic is same-origin (web at `/`, API at `/api/v1`, WebSocket at `/ws`); no cross-origin access is granted to the API | same-origin, no CORS allowance |
| NFR-213 | HTTPS/TLS for all communication (production) | TLS 1.3 |
| NFR-214 | Sensitive data (passwords, tokens) must not be logged | no log |
| NFR-215 | Xendit webhooks must validate the provider-native `x-callback-token` and the required `webhook-id`, then validate reference, amount, currency, and status against the internal invoice before any mutation | token + webhook id + invariants |
| NFR-216 | Compliance with OWASP Top 10 (2025) and applicable OWASP ASVS 5.0 controls | OWASP |
| NFR-217 | Compliance with Indonesian UU PDP (personal data) | UU PDP |
| NFR-218 | API keys and secrets are stored in environment variables, never hardcoded | env var |
| NFR-219 | Soft delete for sensitive data (user, organization, job) | soft delete |
| NFR-220 | Audit trail for admin actions (moderation_logs) | audit |

### 4.3 Usability

| ID | Requirement | Metric |
|---|---|---|
| NFR-301 | The UI must be responsive (min width 320px; mobile, tablet, desktop) | responsive |
| NFR-302 | The UI must follow basic accessibility principles (pragmatic WCAG 2.2 AA): semantic HTML, alt text, 4.5:1 contrast, keyboard navigation | WCAG 2.2 AA |
| NFR-303 | The UI must be consistent (design system; shadcn-svelte and Bits UI components) | consistent |
| NFR-304 | The UI must provide feedback for every action (loading state, success/error toast) | feedback |
| NFR-305 | The UI must provide empty states (illustration + CTA) for empty lists | empty state |
| NFR-306 | The UI must provide informative error states (not just "Error") | error state |
| NFR-307 | Forms must provide inline validation (real-time feedback) | inline validate |
| NFR-308 | Navigation must be intuitive (max 3 clicks to main features) | 3 clicks |
| NFR-309 | The UI must support dark mode | dark mode |
| NFR-310 | The UI must support multiple languages (ID + EN) | ID + EN |
| NFR-311 | SUS (System Usability Scale) score target > 70 (above average) | SUS > 70 |
| NFR-312 | The application process must take < 5 minutes (quick apply < 1 minute) | < 5min / < 1min |

### 4.4 Reliability

| ID | Requirement | Metric |
|---|---|---|
| NFR-401 | The system must have uptime > 99% (production) | 99% uptime |
| NFR-402 | The system must handle errors gracefully (no crash; return an error response) | graceful |
| NFR-403 | The system must use a retry mechanism for external API calls (AI, Xendit, Brevo) | retry 3x |
| NFR-404 | The system must use a circuit breaker for external services (fallback when down) | circuit |
| NFR-405 | Payment webhooks must be idempotent and order-safe: same `webhook-id` + same payload hash is a successful no-op; same ID + different hash is rejected; paid must not be downgraded by a late failure/expiry, while a valid capture may promote an earlier failure/expiry state; receipt, invoice/subscription, transaction, and outbox are written atomically | idempotent + monotonic + atomic |
| NFR-406 | The system must perform automated daily database backups | daily backup |
| NFR-407 | The system must provide a health check endpoint per service (`/healthz` liveness, `/readyz` readiness) | health check |
| NFR-408 | The system must have structured error logging and can be integrated with an external error tracker for production readiness when needed | structured logs; tracker optional |
| NFR-409 | The system must use transactional (ACID) database operations for critical flows (payment, application) | ACID |
| NFR-410 | The system must handle concurrent applications (race condition: two applies to the same job at the same time) | concurrency |

### 4.5 Scalability

| ID | Requirement | Metric |
|---|---|---|
| NFR-501 | The microservices architecture must allow independent scaling per service | scale per service |
| NFR-502 | The database must support horizontal read scaling via connection pooling | pooling |
| NFR-503 | Redis is used for hot-data cache (job listings), rate-limit state, presence, and one-time WebSocket tickets; it is not used for events | cache |
| NFR-504 | Services must be stateless (no state kept in process memory; state lives in Redis/DB) | stateless |
| NFR-505 | The system must support routing and load balancing through Traefik (Traefik container in development; Coolify-managed Traefik with TLS in production) | load balance |
| NFR-506 | File storage (Garage S3) must be scalable (nodes can be added) | scale storage |

### 4.6 Maintainability

| ID | Requirement | Metric |
|---|---|---|
| NFR-601 | Code must follow a clean/layered architecture per service (transport: HTTP/gRPC/events → app: use cases → domain → adapters: PostgreSQL/Redis/NATS/S3/external) | clean arch |
| NFR-602 | Code must be type-safe (TypeScript frontend, Go type system backend) | type-safe |
| NFR-603 | Code must have unit tests (min 60% coverage for critical paths) | 60% coverage |
| NFR-604 | Code must have E2E tests for critical flows (login, apply job, post job, payment) | E2E |
| NFR-605 | Code must be linted (ESLint frontend, golangci-lint backend) | lint |
| NFR-606 | Code must be documented (OpenAPI contract as the source of truth for the REST API, godoc for Go, JSDoc for complex functions) | documented |
| NFR-607 | Database migrations must be versioned per service using goose | versioned migrations (goose) |
| NFR-608 | Environment configuration via .env (12-factor app) | 12-factor |
| NFR-609 | CI/CD pipeline (GitHub Actions: lint → typecheck → test → build and push images → deploy via Coolify) | CI/CD |
| NFR-610 | Code review before merge (mandatory PR) | code review |

### 4.7 Portability

| ID | Requirement | Metric |
|---|---|---|
| NFR-701 | Backend services and the web app must be containerized (Dockerfile per service and for the web app; Docker Compose) | Docker |
| NFR-702 | The system must run locally through development tooling and be deployable to a VPS using containers/Coolify in the deployment phase | local + VPS/Coolify |
| NFR-703 | The database must remain PostgreSQL-compatible without depending on unnecessary vendor-managed extensions | PostgreSQL portable |
| NFR-704 | File storage must be S3-compatible (Garage; replaceable by MinIO/AWS S3) | S3 API |
| NFR-705 | The AI provider must be OpenAI-compatible (replaceable: Gemini, Ollama, OpenAI) | OpenAI API |

### 4.8 SEO

| ID | Requirement | Metric |
|---|---|---|
| NFR-801 | Public pages (landing, about, pricing, blog/resources, static legal pages, company directory index) must be prerendered to static HTML (adapter-static); job listing and job detail SPA routes are made indexable through client-side JobPosting JSON-LD, canonical URLs, and the Job Service sitemap.xml | prerendered public pages + JSON-LD + canonical |
| NFR-802 | Job detail must include JobPosting structured data (schema.org), emitted client-side as JSON-LD | schema.org |
| NFR-803 | The Job Service must generate sitemap.xml automatically, served through the gateway | sitemap |
| NFR-804 | The Job Service must generate robots.txt, served through the gateway | robots.txt |
| NFR-805 | Every page must have meta tags (title, description, Open Graph, Twitter Card) | meta tags |
| NFR-806 | URLs must be SEO-friendly (kebab-case, slug) | SEO URL |
| NFR-807 | Page load must be fast (Core Web Vitals: LCP < 2.5s, INP < 200ms, CLS < 0.1) | Core Web Vitals |

---

## 5. Use Cases

### 5.1 Use Case Diagram

```mermaid
graph TB
    subgraph Actors
        SEEKER((Job Seeker))
        EMPLOYER((Employer))
        ADMIN((Admin))
        CAMPUS((Campus))
        GUEST((Guest))
    end

    subgraph System["FINDME System"]
        UC1[Register/Login]
        UC2[Manage Profile]
        UC3[Search Jobs]
        UC4[Apply Job]
        UC5[Track Application]
        UC6[Save Job/Search]
        UC7[Chat with Employer]
        UC8[Get AI Recommendation]
        UC9[Analyze Resume ATS]
        UC10[Get Career Guide]
        UC11[Take Skill Assessment]
        UC12[Post Job]
        UC13[Manage Listings]
        UC14[Review Applicants]
        UC15[Update App Status]
        UC16[Search Talent Pool]
        UC17[View Analytics]
        UC18[Subscribe/Pay]
        UC19[Manage Organization Profile]
        UC20[Manage Users]
        UC21[Verify Organization]
        UC22[Moderate Jobs]
        UC23[Manage CMS]
        UC24[View Platform Analytics]
        UC25[Monitor Students]
        UC26[Post Exclusive Internship]
        UC27[Verify Student]
        UC28[Write Company Review]
        UC29[Read Blog]
    end

    GUEST --> UC1
    GUEST --> UC3
    GUEST --> UC29

    SEEKER --> UC1
    SEEKER --> UC2
    SEEKER --> UC3
    SEEKER --> UC4
    SEEKER --> UC5
    SEEKER --> UC6
    SEEKER --> UC7
    SEEKER --> UC8
    SEEKER --> UC9
    SEEKER --> UC10
    SEEKER --> UC11
    SEEKER --> UC28

    EMPLOYER --> UC1
    EMPLOYER --> UC12
    EMPLOYER --> UC13
    EMPLOYER --> UC14
    EMPLOYER --> UC15
    EMPLOYER --> UC16
    EMPLOYER --> UC17
    EMPLOYER --> UC18
    EMPLOYER --> UC19
    EMPLOYER --> UC7

    ADMIN --> UC1
    ADMIN --> UC20
    ADMIN --> UC21
    ADMIN --> UC22
    ADMIN --> UC23
    ADMIN --> UC24

    CAMPUS --> UC1
    CAMPUS --> UC25
    CAMPUS --> UC26
    CAMPUS --> UC27
```

### 5.2 Key Use Case Descriptions

#### UC-04: Apply Job

| Aspect | Description |
|---|---|
| **Actor** | Job Seeker |
| **Precondition** | Seeker is logged in and has a resume. Profile completeness above 60% (tier "Siap Melamar", UI-27) is advice shown to the seeker, never a condition of applying (owner decision F.1, 2026-11-25; ADR-0038) |
| **Main flow** | 1. Seeker opens the job detail → 2. Clicks "Apply" → 3. Selects a resume (or quick apply) → 4. Writes a cover letter (optional) → 5. Submits → 6. System creates the application (status: submitted) and publishes the `findme.application.submitted.v1` event to NATS JetStream through the transactional outbox → 7. Notification Service notifies the employer → 8. System returns success |
| **Alternate flow** | A1: Seeker has no resume → redirect to resume upload. A2: Seeker already applied to this job → show "Already applied". A3: Job is closed → show "Job no longer accepting applications" |
| **Postcondition** | Application record created, employer notified |

#### UC-12: Post Job

| Aspect | Description |
|---|---|
| **Actor** | Employer |
| **Precondition** | Employer is logged in, has an organization of type=company, active subscription (posts_remaining > 0) |
| **Main flow** | 1. Employer opens the dashboard → 2. Clicks "Post Job" → 3. Fills the form (title, description, requirements, type, location, salary, deadline, skills) → 4. Submits → 5. System creates the job (status: draft) → 6. Employer clicks "Publish" → 7. System sets status active and posted_at → 8. System publishes the `findme.job.posted.v1` event to NATS JetStream through the transactional outbox → 9. AI Service refreshes recommendations for matching seekers, reading active jobs from Job Service |
| **Alternate flow** | A1: posts_remaining = 0 → show "Upgrade plan". A2: Validation fails → show inline errors |
| **Postcondition** | Job published, visible to seekers, AI recommendation triggered |

#### UC-15: Update Application Status

| Aspect | Description |
|---|---|
| **Actor** | Employer |
| **Precondition** | Employer is logged in and has a job with applicants |
| **Main flow** | 1. Employer opens the applicant list → 2. Selects an applicant → 3. Updates the status (shortlist/interview/offered/rejected) → 4. System updates application.status + status_updated_at → 5. System publishes the `findme.application.status_changed.v1` event to NATS JetStream through the transactional outbox → 6. Notification Service emails the seeker → 7. System returns success |
| **Alternate flow** | A1: Bulk action → select multiple → update status at once |
| **Postcondition** | Application status updated, seeker notified via email |

#### UC-18: Subscribe & Pay

| Aspect | Description |
|---|---|
| **Actor** | Employer |
| **Precondition** | Employer is logged in and has an organization of type=company |
| **Main flow** | 1. Employer opens the pricing page → 2. Selects a plan → 3. Clicks "Subscribe" → 4. System creates a subscription (pending) and an internal invoice (pending) → 5. System creates a Xendit Payment Request → 6. System returns `checkout_url` and redirects to Xendit checkout → 7. Employer pays (QRIS/VA/card) → 8. Xendit sends `payment.capture` with `x-callback-token` + `webhook-id` → 9. System validates token, replay, reference, amount, currency, and status → 10. In one transaction the system records receipt/transaction/outbox and sets the invoice to paid and the subscription to active → 11. Payment Service publishes `findme.payment.completed.v1` and Notification Service sends the "Payment confirmed" email |
| **Alternate flow** | A1: Free trial → start trial (14 days, 3 posts). A2: Payment failed → set invoice to failed, notify employer |
| **Postcondition** | Subscription active; employer can post jobs within the plan limit |

#### UC-09: Analyze Resume (ATS)

| Aspect | Description |
|---|---|
| **Actor** | Job Seeker |
| **Precondition** | Seeker is logged in and has an uploaded resume |
| **Main flow** | 1. Seeker opens "Resume Analyzer" → 2. Selects a resume → 3. System downloads the file from Garage S3 → 4. Extracts text from PDF/DOCX → 5. Sends it to the AI provider (OpenAI-compatible) → 6. AI returns ats_score, suggestions, keywords → 7. System saves resume_analyses → 8. Results are shown to the seeker |
| **Alternate flow** | A1: AI provider down → show "Analysis unavailable, try again later". A2: Corrupt file → show "Invalid resume file" |
| **Postcondition** | Resume analysis saved; seeker receives score and suggestions |

---

## 6. External Interface Requirements

### 6.1 User Interface

| ID | Requirement |
|---|---|
| UI-01 | Landing page: hero section with a job search form (a `GET` form to `/jobs?q=` that works without JavaScript), audience cards that open registration with their role preselected (`/register?role=`), how it works, featured jobs (the featured and sponsored jobs of the job search, read in the browser after hydration into a box of reserved height, so the prerendered page stays session-free and CLS stays 0), testimonials (shown only once real content exists, owner decision F.4), register CTA (design doc §B.3) |
| UI-02 | Job listing page: search bar, collapsible filter sidebar from 1024px (a bottom sheet below 1024px, that is in the compact and medium window classes), removable chips for the active filters, job cards, numbered pagination made of crawlable links (TDD §6.5); salary inputs accept grouped amounts ("5.000.000"); filters, page and selected job live in the URL. From 1280px (large window class, UI-13) it is a list-detail layout where `?selected=<slug>` opens a preview pane; below 1280px a card opens the job detail page and Back returns to the same list (design doc §B.4) |
| UI-03 | Job detail page: job info, organization info, apply button, similar jobs, JobPosting JSON-LD structured data, canonical URL. Below 1024px the apply and save actions sit in a sticky bar visible in the first viewport; a guest is offered "sign up to apply" (`/register?role=seeker&next=<job>`) and log in (`/login?next=<job>`), which bring them back to the job (design doc §B.5) |
| UI-04 | Seeker dashboard: overview, applications, saved jobs, recommendations, profile, settings |
| UI-05 | Employer dashboard: overview, listings, applicants, organization profile, analytics, settings |
| UI-06 | Admin panel: sidebar navigation, dashboard, users, organizations, jobs, reports, CMS, analytics |
| UI-07 | Chat page: conversation list (left), chat window (right), message input, presence indicator |
| UI-08 | Profile page: avatar, headline, bio, skills (with badges), education, experience, portfolio, video CV |
| UI-09 | Pricing page: plan cards (Free trial, Starter, Pro, Enterprise), feature comparison, CTA |
| UI-10 | Blog page: article list, category filter, article detail (SEO-friendly) |
| UI-11 | Campus dashboard: student list, statistics, post internship form |
| UI-12 | Auth pages: login, register (with age confirmation), forgot password, reset password, email verification, OAuth callback (`/oauth/callback`). Login and register keep a same-origin `?next=` (a path starting with one `/`; anything else is ignored) and register's `?role=seeker\|employer\|campus` across the links between them; registration ends on a "check your email" step with the address masked and a resend action; password fields have a visibility toggle and new passwords a live checklist of the FR-102 rules (design doc §B.15) |
| UI-13 | Responsive: mobile (320px+), tablet (768px+), desktop (1024px+). The Material 3 window classes map onto these breakpoints: compact < 768px (from 320px), medium 768–1023px, expanded 1024–1279px, large ≥ 1280px (ADR-0036 decision 7; navigation per class in UI-26) |
| UI-14 | Dark mode: toggle, persisted preference |
| UI-15 | Multi-language: ID + EN toggle, persisted preference |
| UI-16 | Design language "FINDME Expressive", based on Material Design 3 Expressive (shape, color roles, type scale, motion springs), teal primary, orange tertiary; translated into Tailwind tokens + shadcn-svelte (ADR-0036) |
| UI-17 | Typography: Plus Jakarta Sans (primary), Inter (fallback) |
| UI-18 | Component library: shadcn-svelte + Bits UI + Tailwind CSS v4; icons via `@lucide/svelte` |
| UI-19 | Animation: page transitions use same-document View Transitions, micro-interactions use `svelte/transition`, `svelte/animate` and `svelte/motion` with the shared motion tokens (ADR-0036); every animation respects `prefers-reduced-motion` (spatial motion becomes a fade of at most 200 ms); no View Transition runs on the first page load, and a page transition takes at most 250 ms |
| UI-20 | Toast notifications: svelte-sonner (success, error, info) |
| UI-21 | Local and shared UI state uses Svelte 5 runes; global stores only for cross-page state |
| UI-22 | Forms use sveltekit-superforms in SPA mode with Zod schemas and submit to the REST API through the generated typed client |
| UI-23 | Dashboard analytics use LayerChart |
| UI-24 | Server data is fetched through a typed client generated from OpenAPI (openapi-typescript + openapi-fetch) and cached with `@tanstack/svelte-query` |
| UI-25 | Rendering: the marketing pages (landing, about, pricing, help/FAQ, static legal pages) are prerendered in both locales; all other routes, including the job, organization and blog pages, are SPA routes (`ssr = false`, fallback `200.html`) that set their SEO tags client-side (ADR-0004) |
| UI-26 | Adaptive app shell: one shell for every role. The top app bar fits one row from 320px. In the seeker, employer, campus and admin areas, compact screens (< 768px) show a bottom navigation bar with at most 4 destinations plus a "More" sheet, and wider screens show a navigation rail (collapsed at 768–1023px; collapsible with the choice remembered per browser from 1024px) with grouped destinations and unread badges; a role may have one floating action button for its main creation task. The current destination is marked with `aria-current="page"`, the navigation sits outside the single `<main>`, and the public "Main" navigation stays visible at every width. A signed-in role keeps its navigation on the shared pages its navigation links to (messages, notifications, account, and job search for a seeker) (ADR-0037) |
| UI-27 | Gamified profile progress on the seeker dashboard: a shape progress ring with the `profile_completeness` percentage as text, a tier derived from it (Mulai < 30%, Berkembang 30–60%, Siap Melamar > 60% as advice only, Bintang 100%), "next missions" built from the server's FR-203 breakdown `profile_completeness_items` (open items, heaviest first, each linking to the profile section that completes it; no breakdown is shown when it does not add up to the percentage), a 7-day activity count from real applications, and only the badges the seeker has earned. A celebration (shape morph, short CSS particles, polite live announcement) appears only when a tier threshold is crossed during the session, never on page load, without particles or morph under reduced motion. No streaks, leaderboards, countdowns or fake urgency; every gamification card can be hidden, remembered per browser (ADR-0038, design doc §B.6) |

### 6.2 Hardware Interface

| ID | Requirement |
|---|---|
| HW-01 | Server: minimum 2 vCPU, 4GB RAM (per service for development) |
| HW-02 | Database server: minimum 2 vCPU, 4GB RAM, 20GB storage |
| HW-03 | Storage (Garage S3): minimum 50GB (scalable) |
| HW-04 | Client: device with a modern browser and internet connection |

### 6.3 Software Interface

| ID | Requirement |
|---|---|
| SW-01 | Backend: Go; chi v5 router + oapi-codegen (strict server generated from OpenAPI); sqlc + pgx v5; goose migrations; gRPC + Protobuf managed with buf; coder/websocket in the Chat Service |
| SW-02 | Frontend: SvelteKit with `@sveltejs/adapter-static`, Svelte 5, TypeScript; workspace managed with pnpm + Turborepo; static build served by an unprivileged web server image (Caddy or nginx) |
| SW-03 | Database: PostgreSQL 18 |
| SW-04 | Cache: Redis (cache, rate-limit state, presence, one-time WebSocket tickets) |
| SW-05 | Storage: Garage (S3-compatible, presigned URLs) |
| SW-06 | Gateway: Traefik (routing, TLS in production, rate-limit middleware, security headers) |
| SW-07 | Container: Docker, Docker Compose |
| SW-08 | CI/CD: GitHub Actions; images on GHCR; deployment via Coolify |
| SW-09 | External AI: OpenAI-compatible endpoint (Gemini/Ollama/OpenAI) |
| SW-10 | External payment: Xendit Payments API v3 |
| SW-11 | External email: Brevo API v3 |
| SW-12 | External OAuth: Google OAuth2, LinkedIn OAuth2 |
| SW-13 | Error tracking: structured logs; external tracker optional for production readiness |
| SW-14 | Messaging: NATS JetStream (CloudEvents 1.0 structured JSON, JSON Schema 2020-12 event contracts) |

### 6.4 Communication Interface

| ID | Requirement |
|---|---|
| COM-01 | REST API: JSON over HTTPS (browser → Traefik, same origin, resource-based paths under `/api/v1`, for example `/api/v1/jobs`, `/api/v1/applications`, `/api/v1/organizations`) |
| COM-02 | gRPC: Protobuf over HTTP/2 (synchronous inter-service calls, package `findme.<service>.v1`) |
| COM-03 | WebSocket: JSON over WS at `/ws` (real-time chat and presence only, one-time ticket authentication); notifications are not pushed over the WebSocket |
| COM-04 | NATS JetStream: durable asynchronous domain events between microservices (subjects `findme.<domain>.<event>.v1`) |
| COM-05 | HTTPS API: Brevo (email notifications) |
| COM-06 | HTTP webhook: Xendit (payment callbacks) |
| COM-07 | S3 API: Garage (file upload/download via presigned URLs) |
| COM-08 | OAuth2: Google, LinkedIn (social login) using a browser redirect flow. `GET /api/v1/auth/oauth/{provider}?role=seeker\|employer\|campus&next=/path` stores a single-use state in Redis (300 s), sets the `__Host-findme_oauth` binding cookie (HttpOnly, Secure, SameSite=Lax, 300 s) and redirects to the provider. The callback `GET /api/v1/auth/oauth/{provider}/callback` validates state and cookie, exchanges the code, finds or creates the user (first-time role from the stored state, default seeker), sets the refresh cookie, and redirects with 302 to the web route `/oauth/callback?next=…`; the SPA then calls `POST /api/v1/auth/refresh` to obtain an access token. The callback returns no JSON body; errors redirect to `/login?error=<code>` |
| COM-09 | In-app notifications: fetched by polling the REST API (TanStack Query refetch every 30 seconds and on window focus); notification preferences are read with `GET /api/v1/notifications/preferences` and changed with `PUT`/`PATCH` on the same path |

---

## 7. Data Requirements

### 7.1 Database Overview

The system uses a single PostgreSQL 18 instance with 8 schemas, one per service. Each service connects with its own database role restricted to its schema and never queries another service's schema at runtime. The full model is specified in `ERD.md`.

| Schema | Service | Main tables |
|---|---|---|
| `auth` | Auth Service | users, sessions, oauth_accounts, email_verification_tokens, password_reset_tokens |
| `user_profile` | User Service | profiles, educations, experiences, skills, user_skills, resumes, portfolios, video_cvs, student_affiliations |
| `job` | Job Service | organizations, organization_members, job_categories, jobs, applications, saved_jobs, saved_searches, job_alerts, company_reviews |
| `chat` | Chat Service | conversations, messages, presence |
| `notification` | Notification Service | notifications, email_logs |
| `payment` | Payment Service | plans, subscriptions, invoices, transactions, free_trials |
| `ai` | AI Service | resume_analyses, career_paths, skill_assessments, skill_badges, job_recommendations |
| `admin` | Admin Service | reports, moderation_logs, cms_content, platform_stats |

### 7.2 Data Conventions

| Aspect | Convention |
|---|---|
| Primary key | UUID v7 (time-ordered), generated with `uuidv7()` |
| Foreign key | UUID, named `{table_singular}_id` |
| Timestamps | TIMESTAMPTZ, `created_at` + `updated_at` |
| Soft delete | `deleted_at TIMESTAMPTZ NULL` |
| Encoding | UTF-8 |
| Naming | snake_case, plural table names |
| Enum | VARCHAR + CHECK constraint |
| JSON | JSONB for flexible data |
| Migrations | Versioned per service with goose |
| Search | PostgreSQL full-text search + `pg_trgm` |

### 7.3 Data Retention

| Data | Retention | Notes |
|---|---|---|
| User account | While the account is active; soft delete when removed | UU PDP: user may request data deletion |
| Applications | 2 years after the application is closed | For analytics |
| Chat messages | 1 year after the conversation is archived | Deletion may be requested |
| Email logs | 6 months | For debugging |
| Resume analyses | While the account is active | User may delete |
| Payment transactions | 7 years | Tax compliance |
| Platform stats | 5 years | Aggregated, no PII |
| Audit logs (moderation) | 2 years | Audit trail |

---

## 8. Other Requirements

### 8.1 Legal and Compliance

| ID | Requirement |
|---|---|
| LEG-01 | The system must comply with UU No. 27 Tahun 2022 (Indonesian UU PDP): consent at registration, right to access, right to delete, data portability |
| LEG-02 | The system must provide Terms of Service and Privacy Policy (CMS-managed) |
| LEG-03 | The system must provide a cookie consent banner (GDPR-style) |
| LEG-04 | The system must log user consent and age confirmation at registration (timestamp, IP, terms version) |
| LEG-05 | The system must provide user data export (data portability) |
| LEG-06 | The system must provide account deletion (right to erasure) |
| LEG-07 | The system must retain payment transaction data for 7 years (Indonesian tax compliance) |

### 8.2 Localization

| ID | Requirement |
|---|---|
| LOC-01 | The UI must support 2 languages: Indonesian (default) + English |
| LOC-02 | Date format: ID = DD/MM/YYYY, EN = MM/DD/YYYY |
| LOC-03 | Currency format: IDR (Rp 1.000.000); EN shows a USD equivalent (e.g. $75) |
| LOC-04 | Timezone: Asia/Jakarta (WIB, UTC+7) by default; display in local time |
| LOC-05 | Phone format: Indonesia (+62) |

### 8.3 Logging and Monitoring

| ID | Requirement |
|---|---|
| LOG-01 | The system must log requests (method, path, status, latency, user_id) as structured JSON logs |
| LOG-02 | The system must record errors in a structured way (safe stack/context); an external error tracker may be added for production readiness |
| LOG-03 | The system must NOT log sensitive data (passwords, tokens, PII) |
| LOG-04 | The system must provide a health check endpoint (`/health`) per service |
| LOG-05 | The system must provide a metrics endpoint (`/metrics`) for monitoring (Prometheus format) |

---

## 9. Assumptions and Dependencies

### 9.1 Assumptions

| # | Assumption |
|---|---|
| A1 | Users have stable internet access |
| A2 | Users use a modern browser (Chrome 111+, Firefox 128+, Safari 16.4+, Edge 111+) |
| A3 | User email addresses are valid and can receive email from Brevo |
| A4 | Employers have valid company data for verification |
| A5 | Campuses have an `.ac.id` email domain for verification |
| A6 | The AI provider (OpenAI-compatible) has uptime > 99% |
| A7 | The Xendit payment gateway is available in Indonesia |
| A8 | Garage S3 storage is available and reachable by all services that need it |

### 9.2 Dependencies

Exact versions are pinned in TDD §Tech Stack.

| # | Dependency | Version | Purpose |
|---|---|---|---|
| D1 | Go | pinned in TDD §Tech Stack | Backend runtime |
| D2 | chi v5 | pinned in TDD §Tech Stack | HTTP router |
| D3 | oapi-codegen | pinned in TDD §Tech Stack | Go strict-server and model generation from OpenAPI |
| D4 | OpenAPI request validation middleware | pinned in TDD §Tech Stack | Request validation against the OpenAPI contract |
| D5 | sqlc | pinned in TDD §Tech Stack | SQL code generator |
| D6 | pgx v5 | pinned in TDD §Tech Stack | PostgreSQL driver |
| D7 | goose | pinned in TDD §Tech Stack | Versioned database migrations |
| D8 | coder/websocket | pinned in TDD §Tech Stack | WebSocket library (Chat Service) |
| D9 | grpc-go + Protobuf | pinned in TDD §Tech Stack | gRPC framework |
| D10 | buf | pinned in TDD §Tech Stack | Protobuf lint, breaking-change check, code generation |
| D11 | NATS server (JetStream) + nats.go | pinned in TDD §Tech Stack | Asynchronous event streaming |
| D12 | golang-jwt | pinned in TDD §Tech Stack | JWT library |
| D13 | bcrypt (golang.org/x/crypto) | pinned in TDD §Tech Stack | Password hashing |
| D14 | Node.js | pinned in TDD §Tech Stack | Frontend toolchain runtime |
| D15 | pnpm | pinned in TDD §Tech Stack | Package manager and workspaces |
| D16 | Turborepo | pinned in TDD §Tech Stack | Monorepo task runner |
| D17 | SvelteKit | pinned in TDD §Tech Stack | Frontend framework, routing, prerendering |
| D18 | `@sveltejs/adapter-static` | pinned in TDD §Tech Stack | Static build adapter (prerendered pages + SPA fallback) |
| D19 | Svelte 5 | pinned in TDD §Tech Stack | UI framework and runes reactivity |
| D20 | TypeScript | pinned in TDD §Tech Stack | Type system |
| D21 | Tailwind CSS v4 | pinned in TDD §Tech Stack | Styling |
| D22 | shadcn-svelte | pinned in TDD §Tech Stack | Reusable UI components |
| D23 | Bits UI | pinned in TDD §Tech Stack | Headless accessible UI primitives |
| D24 | `@lucide/svelte` | pinned in TDD §Tech Stack | Icon library |
| D25 | svelte-sonner | pinned in TDD §Tech Stack | Toast notifications |
| D26 | Zod | pinned in TDD §Tech Stack | Schema validation |
| D27 | sveltekit-superforms | pinned in TDD §Tech Stack | Form handling (SPA mode) |
| D28 | openapi-typescript + openapi-fetch | pinned in TDD §Tech Stack | Typed API client generated from OpenAPI |
| D29 | `@tanstack/svelte-query` | pinned in TDD §Tech Stack | Server-state cache, polling, optimistic updates |
| D30 | LayerChart | pinned in TDD §Tech Stack | Dashboard data visualization |
| D31 | Vitest + Playwright | pinned in TDD §Tech Stack | Frontend unit and E2E testing |
| D32 | PostgreSQL 18 | pinned in TDD §Tech Stack | Database |
| D33 | Redis | pinned in TDD §Tech Stack | Cache, rate-limit state, presence, WebSocket tickets |
| D34 | Garage | pinned in TDD §Tech Stack | S3-compatible object storage |
| D35 | Traefik | pinned in TDD §Tech Stack | Gateway / reverse proxy |
| D36 | Docker + Docker Compose | pinned in TDD §Tech Stack | Containerization |
| D37 | Coolify | pinned in TDD §Tech Stack | Production deployment platform (VPS) |
| D38 | Xendit Payments API v3 | pinned in TDD §Tech Stack | Payment Request gateway integration |
| D39 | Brevo API v3 | pinned in TDD §Tech Stack | Email service |
| D40 | Google OAuth2 | pinned in TDD §Tech Stack | Social login |
| D41 | LinkedIn OAuth2 | pinned in TDD §Tech Stack | Social login |
| D42 | OpenAI-compatible API | pinned in TDD §Tech Stack | AI provider |

---

## 10. Verification and Traceability

Requirements are verified test-first: expected behaviour and tests are written before implementation.

- Every FR maps to exactly one stable test ID of the form **`TC-<DOMAIN>-<FR number>`** (e.g. FR-104 → `TC-AUTH-104`), shown in the Test ID column of Section 3.
- The full requirement-to-contract-to-entity-to-test matrix is maintained in **`TRACEABILITY.md`**.
- Implementation is organized into work slices in **`TODO.md`**; each slice lists the FR and test IDs it delivers.
- NFRs are verified by the metric stated in each row (load tests, security tests, Lighthouse/Core Web Vitals, lint/coverage gates in CI, or inspection).

| Domain code | FR range | Module |
|---|---|---|
| AUTH | FR-101 – FR-121 | Authentication & Authorization |
| USER | FR-201 – FR-214 | Seeker Profile |
| ORG | FR-221 – FR-228 | Organization Profile |
| JOB | FR-301 – FR-363 | Job posting, search, applications, saved jobs, talent pool |
| CHAT | FR-401 – FR-415 | Real-time Chat |
| PAY | FR-501 – FR-522 | Subscription & Payment |
| AI | FR-601 – FR-642 | AI Service |
| ADMIN | FR-701 – FR-722 | Admin Panel |
| CAMPUS | FR-801 – FR-805 | Campus Integration |
| NOTIF | FR-901 – FR-909 | Notification |
| BLOG | FR-1001 – FR-1003 | Blog & Career Resources |
| REVIEW | FR-1101 – FR-1104 | Company Review |
| UI | FR-1201 – FR-1204 | Multi-language & Dark Mode |

---

## 11. Appendix

### 11.1 MoSCoW Priority Summary

| Category | Description | FR count |
|---|---|---|
| **Must** | Core requirement; must satisfy its acceptance criteria | 142 |
| **Should** | Important requirement; part of the full design and scheduled in `TODO.md` | 42 |
| **Could** | Value-adding requirement; documented, with implementation order following `TODO.md` | 12 |
| **Won't** | Outside the current web scope (see Section 1.2) | — |

### 11.2 Module Summary

| Module | FR range | Count | Service |
|---|---|---|---|
| Auth | FR-101 – FR-121 | 21 | Auth Service |
| User Profile | FR-201 – FR-214 | 14 | User Service |
| Organization Profile | FR-221 – FR-228 | 8 | Job Service |
| Job Posting | FR-301 – FR-310 | 10 | Job Service |
| Job Search | FR-311 – FR-320 | 10 | Job Service |
| Application | FR-331 – FR-341 | 11 | Job Service |
| Saved Jobs | FR-351 – FR-356 | 6 | Job Service |
| Talent Pool | FR-361 – FR-363 | 3 | Job Service |
| Chat | FR-401 – FR-415 | 15 | Chat Service |
| Payment | FR-501 – FR-522 | 22 | Payment Service |
| AI Matching | FR-601 – FR-607 | 7 | AI Service |
| AI Resume | FR-611 – FR-617 | 7 | AI Service |
| AI Career | FR-621 – FR-625 | 5 | AI Service |
| AI Assessment | FR-631 – FR-638 | 8 | AI Service |
| AI Job Description Generator | FR-641 – FR-642 | 2 | AI Service |
| Admin | FR-701 – FR-722 | 22 | Admin Service |
| Campus | FR-801 – FR-805 | 5 | User + Job Service |
| Notification | FR-901 – FR-909 | 9 | Notification Service |
| Blog | FR-1001 – FR-1003 | 3 | Admin Service (CMS) |
| Company Review | FR-1101 – FR-1104 | 4 | Job Service |
| Multi-language + Dark Mode | FR-1201 – FR-1204 | 4 | Web app |
| **Total** | | **196** | 8 services + web app |

### 11.3 Non-Functional Requirements Summary

| Category | Range | Count |
|---|---|---|
| Performance | NFR-101 – NFR-110 | 10 |
| Security | NFR-201 – NFR-220 + NFR-204A | 21 |
| Usability | NFR-301 – NFR-312 | 12 |
| Reliability | NFR-401 – NFR-410 | 10 |
| Scalability | NFR-501 – NFR-506 | 6 |
| Maintainability | NFR-601 – NFR-610 | 10 |
| Portability | NFR-701 – NFR-705 | 5 |
| SEO | NFR-801 – NFR-807 | 7 |
| **Total** | | **81** |

### 11.4 Related Documents

| Document | File | Description |
|---|---|---|
| Documentation index | `README.md` | Entry point to the documentation set |
| Technical Design | `TDD.md` | Architecture, tech stack (pinned versions), service design |
| ERD | `ERD.md` | Full data model for the 8 schemas |
| API | `API.md` | REST, gRPC, event, and WebSocket contracts overview |
| Traceability | `TRACEABILITY.md` | FR → contract → entity → test ID matrix |
| Work plan | `TODO.md` | Implementation work slices |
| ADRs | `adr/NNNN-*.md` | Architecture decision records |
