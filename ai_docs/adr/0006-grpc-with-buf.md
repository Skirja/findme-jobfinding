# ADR-0006: gRPC + Protobuf managed by buf; service-token allowlist

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Some interactions need an immediate answer, such as the resume snapshot taken during apply or the entitlement reservation before publish. These calls need typed contracts and caller authorization between services.

## Decision
- Synchronous service-to-service calls use **gRPC**. Contracts live in `contracts/proto/findme/<service>/v1/*.proto` with package `findme.<service>.v1`, and use Protobuf **Edition 2024**.
- **buf** runs lint (`STANDARD`), checks breaking changes against `main`, and generates code with `buf.gen.yaml` v2, protoc-gen-go and protoc-gen-go-grpc into the `packages/contracts-go` module.
- Only RPCs with a real provider and consumer are defined; see the allowlist in [TDD §4.2](../TDD.md#42-grpc-synchronous).
- **Caller identity:** each service has its own secret service token (`FINDME_<SVC>_SERVICE_TOKEN`; providers map tokens to callers through `FINDME_<SVC>_GRPC_CALLER_TOKENS`, see TDD §4.2), sent as `authorization: Bearer <token>` metadata. A provider maps the token to a service name with a constant-time comparison, then applies the per-RPC allowlist. gRPC ports are reachable only on the internal network.
- Every call must set a deadline (default 2 s). Only idempotent RPCs are retried.

## Consequences
- Positive: contracts are typed, generated and lint-checked, and CI blocks breaking changes.
- Negative: service tokens are shared secrets and must be rotated. If the threat model requires it, mTLS is the upgrade path, through a new ADR.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| REST between services | Untyped, duplicate validation |
| Connect RPC | Viable; gRPC is what the proposal specifies |
| mTLS workload identity | Stronger, but certificate management is disproportionate for this scope |
