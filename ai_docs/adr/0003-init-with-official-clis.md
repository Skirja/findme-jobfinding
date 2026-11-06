# ADR-0003: Initialize every part with its official CLI

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Hand-written scaffolding drifts from upstream defaults and goes stale quickly. Each ecosystem ships a CLI that produces current, compatible defaults.

## Decision
- **Web:** run `pnpm dlx sv create` with the add-ons Tailwind CSS, ESLint, Prettier, Vitest, Playwright and the static adapter. Add Paraglide with `sv add`, then run `shadcn-svelte init`.
- **Go:** run `go mod init` for each service and `go work init` at the root. Pin the Go CLIs (sqlc, oapi-codegen, goose, air) in each module's `go.mod` with `go get -tool`.
- **Contracts:** run `buf config init`.
- **Monorepo:** run `pnpm init` and then `pnpm add -Dw turbo`.
- The exact commands are in [TDD §11](../TDD.md#11-project-initialization-official-clis). Commit the generated files unchanged first and customise them in a separate commit, so each diff shows intent.

## Consequences
- Positive: versions are the latest stable at init time, configuration follows upstream best practice, and the ecosystems do not conflict with each other.
- Negative: CLI flags change over time. During F0 the developer checks the flags against current docs and, if they differ, answers the interactive prompts with the same choices.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Community starter templates | Unknown maintenance, opinionated extras |
| Copying a previous project | Inherits outdated versions |
