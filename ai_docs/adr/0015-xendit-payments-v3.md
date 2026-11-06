# ADR-0015: Xendit Payments API v3 with idempotent webhooks

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Employers pay in IDR for subscriptions and pay-per-post credits. Payment state must stay correct under retries, timeouts and out-of-order webhooks.

## Decision
- Use **Xendit Payments API v3 Payment Requests**: `POST /v3/payment_requests` with header `api-version: 2024-11-11` and HTTP Basic auth using the secret key.
- `payment.invoices` remains FINDME's own record. The public API exposes `checkout_url`. The persisted provider IDs are `provider_payment_request_id` and `provider_payment_id`.
- Before the provider call, the attempt is persisted with a stable `reference_id`. If the call times out with an unknown result, the attempt is quarantined as `reconciling` and **never auto-retried**.
- Webhooks:
  - `x-callback-token` is compared in constant time before the body is parsed.
  - `webhook-id` plus the payload hash decides replays: an exact replay is a no-op, and a conflicting replay returns `409`.
  - The receipt, state change, transaction and outbox entry are written in one transaction.
  - Handled events: `payment.capture`, `payment.failure`, `payment_request.expiry`.
- `paid` is terminal: a later failure or expiry does not change it. A valid capture can promote an earlier failed or expired invoice.
- Mutating endpoints require an `Idempotency-Key`.
- Local development and tests use a stub provider (`PAYMENT_PROVIDER=stub`) and Xendit test mode.

## Consequences
Payments stay correct in every retry and reordering scenario covered by the TC-PAY-* tests.
