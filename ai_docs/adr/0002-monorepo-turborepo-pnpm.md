# ADR-0002: Monorepo with Turborepo, pnpm workspaces and a Go workspace

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
One developer works across a SvelteKit app, eight Go services and the shared contracts. A change often spans a contract, a service and the UI. A single repository with cached, dependency-aware tasks keeps that work fast.

## Decision
- The project is one Git repository. The root uses **Turborepo** for task orchestration and **pnpm workspaces** (`apps/*`, `packages/*`, `services/*`, `contracts`, `tests/*`).
- Each Go service is its **own Go module**. A root `go.work` links all modules for local development.
- Each Go workspace has a minimal wrapper `package.json` whose scripts call Go tooling. This lets `turbo run build|test|lint|gen|dev` cover everything. Turborepo's native `go.work` discovery is experimental and is not used.
- Root `package.json` scripts are the single command surface (`pnpm dev`, `pnpm test`, …), described in [TDD §12](../TDD.md#12-local-development).
- `packageManager` pins the pnpm version and `engines` pins Node.
- CI checks out with full history (`fetch-depth: 0`) so that `--affected` works.

## Consequences
- Positive: CI runs only affected work (`--affected`), caching works locally and in CI, and contracts live in one place.
- Positive: because each service has its own `go.mod`, Go itself prevents services from importing each other's `internal/`.
- Negative: `go.work` is a local convenience. Docker builds use the repo root as context so the workspace resolves; see [ADR-0016](0016-docker-and-coolify-deployment.md).

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Bun workspaces | Not specified by the proposal; pnpm + Turborepo is the most widely supported combination for Vite/Svelte tooling |
| Nx | Heavier configuration than needed |
| Single Go module for all services | Boundaries only by convention; dependencies leak between services |
| Polyrepo | Contract changes would need coordinated multi-repo PRs |
