# ADR-0018: Test-first with stable test IDs

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
AI coding agents tend to "fix" failing tests by weakening them. Requirements must be provably covered.

## Decision
- Every slice follows this order: **requirement → contract → tests → implementation → run → fix the implementation**.
- Each FR has a stable test ID `TC-<DOMAIN>-<FR number>`, and that ID appears in the test name. See [Traceability](../TRACEABILITY.md).
- Each FR needs at least these tests where they apply: happy path, invalid input, unauthenticated, forbidden role, not found, and conflict/duplicate. Where relevant, it also needs boundary, concurrency and external-failure tests.
- A test may change only after the requirement or contract has changed. The SRS or contract edit goes in the same PR, and the PR description explains it. Changing a test so that a wrong implementation passes is forbidden.
- Coverage targets:
  - domain and app layers: at least 80% of lines per service;
  - every endpoint: at least one API contract test;
  - every Must FR: an e2e or API-level acceptance test.

## Consequences
The first commit of each feature takes longer. In return, completeness can be verified and refactors are safe.
