# ADR-0001: Eight microservices with schema ownership

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The project proposal (CPP400) commits FINDME to a service-oriented Go backend so that service boundaries, contracts and independent deployment can be practised and demonstrated. The literature (Soldani et al., 2018; Di Francesco et al., 2019) is clear that microservices add costs in testing, observability, communication and data consistency, and a single developer must carry all of them.

## Decision
The backend consists of exactly **eight services**: Auth, User, Job, Chat, Payment, AI, Admin and Notification. Their responsibilities are listed in [TDD §3](../TDD.md#3-services).
- Companies and campuses are one `organization` entity (`type = company | campus`), owned by **Job**. There is no campus service.
- Each service owns one PostgreSQL schema and is the only writer and reader of it.
- Sync calls use gRPC ([ADR-0006](0006-grpc-with-buf.md)) and async calls use NATS events ([ADR-0007](0007-nats-jetstream-events.md)).
- A new service may be added only when a demonstrated domain or operational need cannot be met inside these boundaries, and only through a new ADR.

## Consequences
- Positive: ownership is clear, builds and images are independent, and the boundaries required by the proposal are in place.
- Negative: there are more moving parts. This is mitigated by the shared `go-kit` utilities, generated contracts, one Postgres instance and one compose file.
- The architecture deliberately has no service mesh, Kubernetes, Kafka, CQRS, event sourcing or saga orchestrator.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Modular monolith | Simpler, but does not satisfy the proposal's service-boundary objective (O8) |
| Separate campus service | Campus behaviour is organization behaviour plus student affiliation; a separate service would duplicate Job/User data |
| Database per service (separate instances) | Operational cost too high for scope; schema + role isolation gives the needed guarantee |
