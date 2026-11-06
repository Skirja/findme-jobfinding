# ADR-0007: NATS JetStream + CloudEvents + transactional outbox

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The proposal allows "Redis Streams or NATS" for events. Notifications, projections and AI triggers must not be lost when a consumer is down, and must not be duplicated when a publisher retries.

## Decision
- **NATS JetStream** is the only async broker. Each producing domain has one stream, with subjects `findme.<domain>.<event>.v1`. Go code uses the `nats.go/jetstream` package.
- Events use **CloudEvents 1.0.2 structured JSON**, and payload schemas are JSON Schema 2020-12 files in `contracts/events/`.
- Producers write events to a **transactional outbox** in their own schema, and publish with `Nats-Msg-Id` set to the CloudEvent `id` so the dedup window applies.
- Consumers are durable pull consumers with explicit ack, plus an **inbox table** (`processed_events`) for idempotency. After the maximum number of deliveries, a message goes to a DLQ subject.
- Redis is not used for domain events ([ADR-0011](0011-redis-scope.md)).

## Consequences
- Positive: delivery is at-least-once with effectively-once effects, streams can be replayed, and ownership is clear.
- Negative: there is one more infrastructure component, plus outbox and inbox code, which is shared in `go-kit/outbox` and `go-kit/natsx`.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Redis Streams | Retention, replay and dedup need more custom code; mixes cache and durable messaging |
| Kafka | Operationally heavy for scope |
| Direct publish without outbox | Lost or phantom events on crashes between DB commit and publish |
