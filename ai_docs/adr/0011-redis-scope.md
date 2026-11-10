# ADR-0011: Redis-protocol store (Valkey) and its scope

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The proposal names Redis for caching, presence and sessions. Redis 8 is licensed RSALv2/SSPLv1/AGPLv3. Valkey is the BSD-3, Linux Foundation fork and is a drop-in replacement for the standard Redis protocol. A key-value store is also convenient enough that it invites misuse as a database or a message bus.

## Decision
- Run **Valkey 9** as the Redis-protocol server. Code uses a standard Redis client (`redis/go-redis/v9`), and the docs say "Redis" for the protocol and role.
- Use it **only** for ephemeral data:
  - read caches with a TTL (for example public job lists and recommendation results);
  - rate-limit counters and short-lived dedup markers (the per-day job view marker `job:view:*`, 25 h, S7; the count itself is in Postgres);
  - one-time tokens: WebSocket tickets and OAuth `state`;
  - presence and typing state, and Chat fan-out between instances (Pub/Sub);
  - revoked-session markers (`auth:revoked_sid:<sid>`, with TTL equal to the access-token lifetime).
- Losing Redis data must never lose business data. Persistence is off or RDB-only. Domain events use NATS ([ADR-0007](0007-nats-jetstream-events.md)).

## Consequences
Redis can be flushed in any environment without corrupting state. Swapping Valkey for Redis 8 (or back) is only a change of image.
