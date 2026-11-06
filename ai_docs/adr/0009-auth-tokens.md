# ADR-0009: RS256 access JWT + JWKS, rotating refresh cookie, WebSocket tickets

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Eight services need to authenticate requests without calling Auth on every request. The SPA must not keep long-lived credentials anywhere XSS can read them.

## Decision
- **Access token:** an RS256 JWT with a 15-minute lifetime. Claims: `iss=findme-auth`, `aud=findme-api`, `sub`, `sid`, `role`, `iat`, `nbf`, `exp` and `jti`. The SPA keeps it in memory only.
- **JWKS:** published at `/.well-known/jwks.json`. Every service verifies tokens locally with `go-kit/authjwt`, which caches the JWKS and refetches it when it sees an unknown `kid`.
- **Refresh token:** opaque, and sent only in a `__Host-` cookie (`HttpOnly; Secure; SameSite=Strict`). The server stores it hashed and rotates it on every use inside one transaction. Reusing a token revokes the whole token family (RFC 9700). Logout revokes the session named by the JWT `sid`.
- **WebSocket:** the client gets a one-time 30 s ticket from `POST /api/v1/chat/ws-ticket`. The ticket is bound to the user, session and origin, and is consumed atomically. JWTs never appear in URLs.
- **OAuth:** Google and LinkedIn use the authorization code flow. `state` is bound to the browser, single-use and valid for 300 s.
- **Webhooks:** Xendit uses `x-callback-token` plus a `webhook-id` replay policy ([ADR-0015](0015-xendit-payments-v3.md)).

## Consequences
- Positive: no per-request dependency on Auth, XSS cannot exfiltrate refresh tokens, and replay is detectable.
- Negative: an access token stays valid for up to 15 minutes after revocation. For sensitive account-state changes (ban, suspend), services also check the `auth:revoked_sid:<sid>` key that Auth sets in Redis.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Session cookies + central session lookup | Every service would call Auth/Redis per request |
| HS256 shared secret | Every verifier could mint tokens |
| JWT in localStorage | XSS-exfiltratable |
