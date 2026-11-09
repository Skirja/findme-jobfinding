# Auth service

Accounts, sessions and access tokens of FINDME (SRS FR-101–FR-121, TDD §5.1,
ADR-0009). Every other service verifies access tokens locally with
`go-kit/authjwt` and the JWK Set at `GET /.well-known/jwks.json`; none of
them calls Auth per request.

## Commands

```bash
go run ./cmd/auth                 # serve (HTTP :8001, gRPC :9001)
go run ./cmd/auth migrate up      # also: down, status
go run ./cmd/auth seed
echo 'AdminPass123!' | go run ./cmd/auth admin create --email admin@findme.test
```

`admin create` is the only way to get an `admin` account (FR-101). It reads
the password from stdin so it never lands in the shell history.

## Signing keys

- `FINDME_AUTH_JWT_PRIVATE_KEY_PATH`: PEM (PKCS#8 or PKCS#1) of the current
  RSA key, at least 2048 bits. It signs every access token (RS256).
- `FINDME_AUTH_JWT_PREVIOUS_KEY_PATH`: optional PEM of the previous key. It
  signs nothing; its public key stays in the JWKS so tokens it signed still
  verify.
- The `kid` is the RFC 7638 thumbprint of the public key, so it never has to
  be configured.
- `pnpm keys:dev` writes a dev key to `secrets/jwt-private.pem` (gitignored).
  `pnpm dev` and `pnpm dev:docker` create it when it is missing.

### Rotating the key

Verifiers cache the JWKS for 10 minutes and refetch on an unknown `kid`
(at most every 30 s). Access tokens live 15 minutes.

1. Generate a new key and keep the old one:
   `mv secrets/jwt-private.pem secrets/jwt-previous.pem && pnpm keys:dev`
   (in production: create the new secret next to the old one).
2. Set `FINDME_AUTH_JWT_PREVIOUS_KEY_PATH` to the old key and
   `FINDME_AUTH_JWT_PRIVATE_KEY_PATH` to the new one, then restart Auth. The
   JWKS now lists both keys and new tokens use the new `kid`.
3. Wait at least 25 minutes (15 min token lifetime + 10 min JWKS cache), so
   no token signed by the old key is still valid.
4. Unset `FINDME_AUTH_JWT_PREVIOUS_KEY_PATH`, restart Auth and delete the old
   key.

If a key leaks, skip the wait: rotate and remove the old key at once.
Tokens it signed stop verifying everywhere; users sign in again through
their refresh cookie, which is not tied to the key.

## Sessions

One `auth.sessions` row per refresh token. The tokens of one sign-in share
`token_family_id`, which is the `sid` claim and the session ID of the
sessions API. A refresh marks the presented token rotated and inserts its
successor in one transaction with the row locked; presenting a rotated token
again revokes the whole session (reuse detection). Revocations set the
Redis marker `auth:revoked_sid:<sid>` for 15 minutes, which Auth and Chat
check on every request or frame.
