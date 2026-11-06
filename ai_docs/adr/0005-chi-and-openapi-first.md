# ADR-0005: chi router + oapi-codegen, OpenAPI first

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The REST contract must be machine-readable and drive both the Go servers and the TypeScript client. The services sit behind a gateway, so they only need routing, middleware and good `net/http` interoperability. The proposal names Gin. Gin works, but its `gin.Context` does not follow the standard `net/http` handler model that the rest of the Go ecosystem uses.

## Decision
- **OpenAPI 3.1 is the source of truth.** Each service has `contracts/openapi/<service>.yaml`, shared components live in `contracts/openapi/shared/`, and Redocly CLI lints and bundles them.
- Every service uses **go-chi/chi v5** as its HTTP router. All middleware is plain `func(http.Handler) http.Handler`.
- **oapi-codegen v2** (OpenAPI 3.1 support since v2.8) generates the strict server interface (chi target) and the models into `internal/transport/http/gen`. Handlers implement the generated interface, so an unimplemented contract change fails to compile.
- Specs avoid 3.1 constructs that oapi-codegen maps poorly. In particular, multi-type unions such as `type: [string, number]` generate `any`. Nullable fields use `type: [T, "null"]`. CI regenerates the code and fails on drift.
- Request validation happens first in an OpenAPI request-validation middleware (kin-openapi), then as domain validation in the app layer. Errors are `400` or `422` as defined in [API](../API.md).
- The TypeScript client is generated with `openapi-typescript` and `openapi-fetch`.
- Annotation-based generators such as swaggo are not used.

## Consequences
- Positive: the router, middleware and tests are standard `net/http` (`httptest`), and handlers cannot drift silently from the contract.
- Negative: the report must state the change from "Gin" in the proposal. It is an implementation-level choice and the architecture is unchanged.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Gin | Non-standard handler context; no advantage behind a gateway |
| stdlib `net/http` ServeMux only | Viable, but chi adds route groups/middleware ergonomics at negligible cost |
| ogen | Own runtime/router conventions; smaller ecosystem |
| swaggo (code-first) | Inverts contract-first; emits Swagger 2.0 |
