# FINDME Documentation

FINDME is a web job portal for internships and entry-level jobs in Indonesia. It serves seekers, employers, campuses and administrators.

## Documents

| Document | Purpose | Read when |
|---|---|---|
| [SRS.md](SRS.md) | **What** the system must do: 196 functional and 81 non-functional requirements, constraints and interfaces | Before any feature work |
| [TDD.md](TDD.md) | **How** it is built: architecture, services, communication, security, frontend, data, repository layout, toolchain and versions, init commands, local dev, testing, CI/CD, deployment | Before touching a service, the web app, infra or CI |
| [ERD.md](ERD.md) | Data model: schemas per service, tables, constraints, indexes, events-to-projection flow, retention | Before writing migrations or queries |
| [API.md](API.md) | Human-readable REST, WebSocket, gRPC and event reference (the machine contracts in `contracts/` are authoritative) | Before writing contracts, handlers or clients |
| [TODO.md](TODO.md) | The work plan: foundation (F), vertical feature slices (S), quality gates (Q), deployment (D) | To pick and execute work |
| [TRACEABILITY.md](TRACEABILITY.md) | FR → slice → test ID → status | To check coverage and progress |
| [adr/](adr/) | Architecture Decision Records: why each major choice was made | When questioning or changing a decision |
| [../AGENTS.md](../AGENTS.md) | Rules for AI coding agents (also used by humans as the contributor guide) | Always, before coding |

## Source-of-truth precedence

**ADRs → SRS → machine contracts (`contracts/`) → ERD → TDD → API.md → TODO.md**

If two documents disagree, the higher one wins. Fix the lower one in the same change.

## Stack at a glance

| Layer | Choice |
|---|---|
| Frontend | SvelteKit 3 + Svelte 5, adapter-static (prerendered marketing pages + SPA), Tailwind CSS 4, shadcn-svelte |
| Backend | 8 Go microservices, chi + oapi-codegen (OpenAPI 3.1), gRPC via buf, sqlc + pgx, goose |
| Messaging | NATS JetStream + CloudEvents, transactional outbox |
| Data | PostgreSQL 18 (schema per service, uuidv7), Valkey (Redis protocol), Garage S3 |
| Gateway | Traefik v3 (the same in dev and in Coolify production) |
| Tooling | Turborepo + pnpm workspaces + Go workspace; each part initialized with its official CLI |
| Delivery | Docker images, GitHub Actions CI → GHCR release → manual Coolify deploy |

## Conventions

- Language: English. Dates: ISO 8601. All documents start at version 1.0 (2026-11-06).
- Requirement IDs (`FR-xxx`, `NFR-xxx`) are stable and are never renumbered. Test IDs are `TC-<DOMAIN>-<FR number>`.
- New architecture decisions are added as `adr/NNNN-title.md` using [the template](adr/0000-template.md).
