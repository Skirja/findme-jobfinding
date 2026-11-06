# ADR-0016: Docker images + Coolify on a VPS

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The proposal specifies Docker Compose for development and a VPS or cloud for production. The owner wants a reproducible, selectable container setup even if production is never switched on, and wants deployment done last.

## Decision
- **Dockerfiles:** every service and the web app has one. Go images use a multi-stage build to distroless `nonroot` with `CGO_ENABLED=0`. The web image uses a Node build stage, then Caddy serves the static files with an SPA fallback. The build context is the repo root.
- **Development compose (`compose.yaml`):** has the profiles `infra`, `services`, `web` and `all`. Developers choose native hot reload (`pnpm dev`) or a fully containerised stack (`pnpm dev:docker`).
- **Production compose (`compose.prod.yaml`):** pulls `ghcr.io/<owner>/findme-<component>:${FINDME_VERSION}` and declares:
  - Traefik labels that mirror the dev routes;
  - named volumes;
  - one-shot migration jobs;
  - health checks;
  - profiles, so optional components (for example AI) can be left out.
- **Production:** one Coolify Docker Compose resource on one VPS. TLS comes from Coolify's Traefik. Backups are a scheduled `pg_dump` plus a snapshot of the Garage data.
- **Timing:** deployment is the **final** work slice ([TODO](../TODO.md)).

## Consequences
- The same images run in CI e2e tests, locally and in production.
- A single VPS means no high availability. This is accepted for the project's scope; the documented rollback is to redeploy the previous tag.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Kubernetes | Out of proportion |
| Bare `docker compose` over SSH | Works, but Coolify gives TLS, logs, env management and deploy webhooks |
