# ADR-0010: Traefik as the only gateway (Coolify-aligned)

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The proposal allows "Kong or Traefik". Production runs on Coolify, and Coolify's built-in proxy is Traefik (v3). Putting Kong behind Traefik would add a second proxy with overlapping duties.

## Decision
- **Traefik v3** is the only gateway. In development it runs in compose with a file provider ([TDD §12](../TDD.md#12-local-development)). In production it is Coolify's built-in Traefik, configured through labels in `compose.prod.yaml`.
- Traefik owns routing (path to service), TLS in production, coarse per-IP rate limiting, security headers, compression and request body limits.
- Traefik does **not** authenticate or authorize. Every service verifies JWTs locally ([ADR-0009](0009-auth-tokens.md)) and enforces per-user rate limits ([TDD §5.3](../TDD.md#53-rate-limiting)).
- Route definitions are the same in development and production, and are kept in one table ([TDD §12.4](../TDD.md#124-gateway-routes-dev-and-prod-identical)).

## Consequences
- Positive: there is one proxy to learn and operate, local behaviour matches production, and it integrates natively with Coolify.
- Negative: Traefik has no plugin ecosystem comparable to Kong's. The features FINDME needs, rate limiting and headers, are built in.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Kong behind Traefik | Two proxies; Kong's auth plugins duplicate local JWT verification |
| Caddy as gateway | Not Coolify's default proxy |
