# ADR-0017: GitHub Actions CI, GHCR release, manual deploy

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Quality gates must run on every change. Releases must produce versioned images. Deployment must be a deliberate action.

## Decision
- **`ci.yml`** runs on pull requests and on pushes to `main`. The pipeline is:
  1. contracts: buf lint and breaking-change check, OpenAPI lint, and a generated-code drift check;
  2. lint and typecheck;
  3. unit tests;
  4. integration tests (testcontainers);
  5. build and image scan;
  6. e2e tests (Playwright on compose).

  A separate security job runs alongside (govulncheck, pnpm audit, gitleaks). Turborepo `--affected` limits the work, and caches speed it up.
- **`release.yml`** runs on tags `v*.*.*`. It builds all images in a matrix, pushes them to GHCR with semver and sha tags, attaches SBOM and provenance, and creates a GitHub Release.
- **`deploy.yml`** runs by `workflow_dispatch`, in environment `production` with a required reviewer. It calls the Coolify deploy webhook (Bearer API token with deploy permission) for the chosen version, then smoke-checks `/readyz`.
- Action versions are pinned to a major tag ([TDD §10](../TDD.md#10-toolchain-and-versions)). They are upgraded deliberately (no automated update bot).
- Branch protection on `main` requires every CI job to pass.

## Consequences
CI exists from the first slice (F0), so every slice merges green. CD stays manual until the owner chooses to deploy.
