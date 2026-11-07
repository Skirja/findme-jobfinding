# FINDME

A web job portal for internships and entry-level jobs in Indonesia, for seekers, employers, campuses and administrators.

The monorepo holds:

- a SvelteKit static SPA (`apps/web`);
- eight Go microservices (`services/*`);
- shared Go modules (`packages/*`);
- machine contracts (`contracts/`);
- local infrastructure (`infra/`, `compose.yaml`).

The services sit behind a Traefik gateway and use PostgreSQL 18, NATS JetStream, Valkey and Garage S3.

## Prerequisites

| Tool | Version |
|---|---|
| Go | 1.27.x (`go.work` at the root; Go CLIs run through `go tool`) |
| Node.js | 26 LTS (≥ 22.17) |
| pnpm | 12.x (pinned in `package.json` → `packageManager`) |
| Docker | Docker Engine / Desktop with Compose v2 |

## Quick start

```bash
pnpm install
pnpm --filter @findme/web exec playwright install chromium   # browsers for Vitest browser mode + e2e
cp .env.example .env                                         # required for natively run services
pnpm infra:up                                                # postgres, valkey, nats, garage, traefik, mailpit
pnpm db:migrate                                              # goose migrations of every service
pnpm dev                                                     # infra + Vite + every Go service with hot reload
```

`pnpm dev` starts the web app on http://localhost:5173. Each service answers `GET /healthz` and `GET /readyz` on its own port (auth 8001, user 8002, job 8003, chat 8004, payment 8005, ai 8006, admin 8007, notification 8008), and the gateway on http://localhost:8080 routes `/api/v1/...` to them. Natively run services read the root `.env` (copy it from `.env.example`); without it they stop at startup and name the missing variables.

`pnpm dev:docker` runs the whole stack in containers instead (each service has a one-shot `<svc>-migrate` job, and Traefik switches to the containers through `FINDME_UPSTREAM=docker`). `pnpm db:reset` drops and recreates the 8 schemas, then migrates and seeds (dev only).

Every service binary has the subcommands `serve`, `migrate up|down|status`, `seed` and `healthcheck`, for example `go run ./services/job/cmd/job migrate status`.

## Commands

| Task | Command |
|---|---|
| Install | `pnpm install` |
| Full dev (infra in Docker, apps native with hot reload) | `pnpm dev` |
| Everything in containers | `pnpm dev:docker` |
| One service and its deps | `pnpm dev --filter=@findme/svc-<name>...` |
| Infra only | `pnpm infra:up` / `infra:down` / `infra:logs` / `infra:ps` |
| Codegen (OpenAPI → Go/TS, proto, sqlc) | `pnpm gen` |
| Migrate / seed / reset DB | `pnpm db:migrate` / `db:seed` / `db:reset` |
| Build / lint / typecheck / unit tests | `pnpm build` / `lint` / `typecheck` / `test` |
| E2E (Playwright, `tests/e2e`) | `pnpm test:e2e` |

## Local URLs

| What | URL |
|---|---|
| Web (Vite) | http://localhost:5173 |
| Gateway (Traefik) | http://localhost:8080 |
| Traefik dashboard | http://localhost:8081 |
| Mailpit | http://localhost:8025 |
| NATS monitoring | http://localhost:8222 |
| Garage S3 API | http://localhost:3900 |
| PostgreSQL | `localhost:5432` (one role and schema per service) |

## Repository layout

```
apps/web          SvelteKit SPA (adapter-static)
services/*        auth, user, job, chat, payment, ai, admin, notification
packages/go-kit   shared non-business Go utilities
packages/contracts-go  buf-generated Go code
contracts/        OpenAPI, protobuf, event and WebSocket schemas
infra/            postgres init, nats, garage, traefik config
tests/e2e         Playwright project
ai_docs/          specification (SRS, TDD, ERD, API, ADRs, TODO, traceability)
```

## Documentation

- [ai_docs/README.md](ai_docs/README.md): index of the specification.
- [ai_docs/TODO.md](ai_docs/TODO.md): the work slices.
- [AGENTS.md](AGENTS.md): contributor and AI-agent rules (workflow, architecture, Definition of Done).

## License

Proprietary. All rights reserved. See [LICENSE](LICENSE).
