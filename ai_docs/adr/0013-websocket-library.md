# ADR-0013: coder/websocket for the Chat gateway

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Chat needs a WebSocket server that integrates with `net/http`/chi and `context` cancellation, with origin checks and ping/pong.

## Decision
The Chat service uses **`github.com/coder/websocket`**:
- `websocket.Accept` with an explicit `OriginPatterns` allowlist;
- read and write deadlines driven by `context`;
- `wsjson` for frames, validated against `contracts/websocket/v1`;
- one reader goroutine and one writer goroutine per connection, with a bounded send buffer (a slow consumer is disconnected).

## Consequences
The API is idiomatic and context-aware, and runs as a plain `http.Handler`.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| gorilla/websocket | Maintenance mode; lower-level API without context integration |
