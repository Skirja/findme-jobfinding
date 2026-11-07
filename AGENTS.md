# AGENTS.md — Rules for AI coding agents working on FINDME

**When you talk to me, use Bahasa Indonesia**

You are implementing **FINDME**, a web job portal for internships and entry-level jobs. It is built as a monorepo with a SvelteKit static SPA, eight Go microservices, PostgreSQL, NATS JetStream, Valkey (Redis protocol) and Garage S3, behind a Traefik gateway.

The documents in `ai_docs/` are the specification. **Do not invent behaviour, endpoints, fields, tables or dependencies.** If something is missing or contradictory, stop and follow [§8 When the docs are unclear](#8-when-the-docs-are-unclear).

---

## 1. Read before you touch code

Read these in order on every new task. They are short enough; do not skip them.

1. `ai_docs/TODO.md`: find **the one slice** you are working on. Read its *FRs*, *Depends on*, *Owns*, *Data*, *Events* and *Tasks*.
2. `ai_docs/SRS.md`: the exact text of every FR and NFR the slice lists.
3. `ai_docs/API.md`: the endpoints, RPCs, events and WebSocket frames of that domain.
4. `ai_docs/ERD.md`: the tables of that schema.
5. `ai_docs/TDD.md`: the sections the slice links to, plus §3.1 (service layout), §4 (communication) and §5 (security) whenever you touch a service.
6. `ai_docs/adr/`: any ADR the slice or the TDD section links to.

Source-of-truth precedence when two documents disagree:
**ADRs → SRS → machine contracts (`contracts/`) → ERD → TDD → API.md → TODO.md**.
Never resolve a conflict silently. Fix the lower-precedence document in the same PR and say so in the PR description.

---

## 2. Scope discipline

- Work on **exactly one slice** per branch or PR. The branch name is `slice/<id>-<short-name>`, for example `slice/S6-job-posting`.
- Only edit paths listed in the slice's **Owns** line. If you must touch something outside it, keep the change minimal: wiring one route, adding one `$ref` line to a service root spec, or adding a seed. Explain it in the PR.
- Never start a slice whose **Depends on** slices are not done. Check TRACEABILITY statuses.
- Do not implement FRs from other slices "while you are there".
- Deployment work (D1, D2) happens **only** when the TODO says so, after Q4.

---

## 3. Per-slice workflow (mandatory order)

```
1. Contract   → edit contracts/openapi | proto | events | websocket for this slice only
              → pnpm gen   (generated code must compile; handlers may be unimplemented)
2. Tests      → write tests named with TC-<DOMAIN>-<FR> IDs (see TRACEABILITY.md)
              → run them: they MUST fail (red) before you implement
3. Migration  → services/<svc>/migrations via `go tool goose -dir migrations create <name> sql`
                (timestamp version, Up + Down), then sqlc queries
4. Backend    → domain → app (use cases, ports) → adapters → transport
5. Frontend   → routes, feature components, Zod schemas mirroring the contract,
                query hooks, ALL mandatory UI states, id + en messages
6. Seeds      → services/<svc>/seeds/<slice>.sql
7. Verify     → pnpm gen && pnpm lint && pnpm typecheck && pnpm test
              → integration tests of touched services
              → pnpm test:e2e --grep "<slice test IDs>"
8. Docs       → mark delivered FRs ✅ in docs/TRACEABILITY.md
              → tick the slice checkboxes in docs/TODO.md
```

### Test integrity (non-negotiable)
- Tests come from the SRS and the contracts, **never** from your implementation.
- If a test fails, **fix the code**. Never weaken, skip, delete or rewrite an assertion to make it pass.
- A test may change only when the requirement or contract changed first. Put that SRS/contract change in the same PR and explain why.
- Never use `t.Skip`, `test.skip`, `.only`, `//nolint` or `@ts-ignore` to get green. If one seems truly necessary, ask.

---

## 4. Architecture rules (violations are bugs)

**Service boundaries**
- There are 8 services: auth, user, job, chat, payment, ai, admin, notification. **Do not add a service.**
- A service reads and writes **only its own schema**. There are no cross-schema SQL queries and no cross-schema foreign keys.
- A service never imports another service's packages. It may share only `packages/go-kit` (non-business utilities) and `packages/contracts-go` (generated code).
- No business logic goes in `go-kit`.

**Communication**
- Synchronous calls between services use **gRPC only**, and only the RPCs in the allowlist (TDD §4.2 and API.md). Adding an RPC means: proto first, allowlist updated in TDD and API, then code.
- Asynchronous calls use **NATS JetStream only**, through the **transactional outbox**. Consumers must be idempotent (`processed_events`). Subjects are `findme.<aggregate>.<action>.v1`, and only those in the catalog are allowed.
- Redis/Valkey holds **ephemeral data only** (cache, rate limits, presence, tickets, chat fan-out, revoked-sid markers). Never store business data or domain events there.
- One-time tokens (email verification, password reset, invites) never travel through NATS. Use Notification `SendTransactionalEmail`.

**HTTP**
- OpenAPI is the source of truth. Handlers implement the oapi-codegen strict interface. Do not hand-write routes that are missing from the spec.
- The router is chi v5. Middleware is plain `net/http`. **Do not use Gin, Echo, Fiber or swaggo.**
- Errors use the envelope `{success:false, message, error:{code}, errors?}`. `400` means malformed, `422` means semantic validation failed, `429` comes with `Retry-After`.
- Every protected endpoint verifies the JWT locally (`go-kit/authjwt`) and authorizes in the **app layer** (role + ownership + organization membership). Traefik never authorizes.

**Data**
- Primary keys are `uuid DEFAULT uuidv7()`. Times are `timestamptz` in UTC. Money is a `bigint` of IDR.
- All SQL lives in sqlc query files. **No ORM** and no string-built SQL.
- Every migration has a working Down section. Migrations are backward compatible for one release (expand → migrate → contract).

**Frontend**
- SvelteKit 3 + adapter-static. There must be **no** `+page.server.ts`, `+layout.server.ts`, `hooks.server.ts` or form actions.
- Only the `(marketing)` group is prerendered. Everything else is SPA.
- Data comes from the generated typed client (`src/lib/api`) through TanStack Query. **Never call `fetch` with hand-typed URLs.**
- Forms use Superforms in SPA mode with Zod. The Zod schemas mirror the OpenAPI constraints.
- The access token lives in memory only. **Never write tokens to `localStorage`, `sessionStorage` or a non-HttpOnly cookie.**
- Use Svelte 5 runes, `$app/state` and `#lib` imports. Do not use the legacy `$app/stores` or `export let` props.
- Every page implements the mandatory UI states in TDD §7.5, plus `id` and `en` messages.

**Security**
- Never log tokens, passwords, cookies, full emails/phones, or file contents. Use the redaction helper.
- Validate uploads by size, MIME type and magic bytes. Upload through presigned URLs, then confirm server-side.
- Secrets come only from env. Never commit `.env`, keys or real credentials. Add every new variable to `.env.example`.

**Anti-overengineering.** Do not add any of these without a new ADR approved by the owner: Kubernetes, service mesh, Kafka, a second broker, CQRS, event sourcing, a saga orchestrator, a vector DB, an external search engine, GraphQL, an ORM, a state-management library, or a CSS framework other than Tailwind.

---

## 5. Dependencies and versions

- Use only the libraries named in TDD §7.3 and §10. To add a dependency, write a one-paragraph justification in the PR. If it is a new category (not a minor helper), add an ADR.
- Create things with their **official CLI** (`sv`, `shadcn-svelte`, `go mod`, `go get -tool`, `goose create`, `buf`). Do not hand-write generated scaffolding.
- Go CLIs run through `go tool <name>`. Do not install them globally.
- Never edit generated code (`**/gen/**`, `**/sqlc/**`, `schema.d.ts`, `packages/contracts-go`). Change the source and run `pnpm gen`.

---

## 6. Commands

| Task | Command |
|---|---|
| Install | `pnpm install` |
| Full dev (infra in Docker, apps native with hot reload) | `pnpm dev` |
| Everything in containers | `pnpm dev:docker` |
| One service + deps | `pnpm dev --filter=@findme/svc-<name>...` |
| Infra only | `pnpm infra:up` / `pnpm infra:down` / `pnpm infra:logs` |
| Codegen (OpenAPI → Go/TS, proto, sqlc) | `pnpm gen` |
| Migrate / seed / reset DB | `pnpm db:migrate` / `pnpm db:seed` / `pnpm db:reset` |
| Lint / typecheck / unit tests | `pnpm lint` / `pnpm typecheck` / `pnpm test` |
| Go tests for one service | `cd services/<svc> && go test -race ./...` |
| Go integration tests | `cd services/<svc> && go test -race -tags=integration ./...` |
| Single requirement | `go test ./... -run TC-JOB-331` · `pnpm test:e2e -g TC-JOB-331` |
| E2E | `pnpm test:e2e` (stack must be running) |
| New migration | `cd services/<svc> && go tool goose -dir migrations create <name> sql` |
| shadcn component | `cd apps/web && pnpm dlx shadcn-svelte@latest add <component>` |

Local URLs: web http://localhost:5173 (Vite, proxies `/api` and `/ws`), gateway http://localhost:8080, Traefik dashboard :8081, Mailpit http://localhost:8025, NATS monitoring :8222.

---

## 7. Definition of Done (check every box before saying "done")

- [ ] Every FR in the slice is implemented exactly as the SRS states.
- [ ] Contracts are updated, `pnpm gen` is clean, and no generated-code drift remains.
- [ ] Tests exist for each FR (happy path, invalid input, `401`, `403`, `404`, `409`/conflict, and boundaries where relevant), and they pass.
- [ ] Authorization is verified for every role, including access to other users' or organizations' resources (IDOR).
- [ ] The migration Up and Down sections work, sqlc is regenerated and seeds are added.
- [ ] The UI covers loading, empty, error, validation, permission, success, mobile and `id`/`en`.
- [ ] `pnpm lint`, `pnpm typecheck`, `pnpm test`, the integration tests and the slice's e2e tests are green locally (CI runs on `main` after the merge).
- [ ] There are no TODO/FIXME markers, placeholders, commented-out code or `console.log`/debug prints in shipped code.
- [ ] TRACEABILITY.md statuses and TODO.md checkboxes are updated, and the docs are in sync.
- [ ] Run steps-done skills
- [ ] The PR description lists the FRs delivered, the test IDs, any doc changes and any deviation refer to steps-done/.

Report honestly. If something is not done or not verified, say exactly what and why. Never claim a test passed without running it.

---

## 8. When the docs are unclear

1. Search all of `ai_docs/` and `contracts/` for the term first.
2. If the answer is still missing or contradictory, **do not guess**. Stop and ask the owner one precise question that offers 2–3 concrete options and a recommendation.
3. If you are told to proceed with an assumption, record it in the affected doc (SRS/API/ERD/TDD) in the same PR.

---

## 9. Git conventions

- Use Conventional Commits with the slice and FR in the scope: `feat(job): S6 publish job with entitlement reservation [FR-304, FR-522]`.
- Make small commits in workflow order: contract → tests → migration → backend → frontend.
- Never commit to `main` directly. Never force-push shared branches. Never skip hooks.
- **One PR per slice, opened once, at the end.** Finish the whole slice first: commit as you go on the slice branch, and do not push or open a PR halfway. Open the PR only when the slice's Definition of Done (§7) is met locally.
- **Ask the owner before opening the PR.** Report what is done and verified, then wait for an explicit go-ahead before pushing the branch and creating the PR.
- **CI does not run on pull requests; it runs on push to `main` (after the merge) and on manual runs.** Local verification (§3 step 7, including integration tests) is therefore the gate before merging. If CI on `main` fails, find the root cause and fix it right away in a follow-up PR. Report the result honestly.
- `e2e` runs only on a manual run of the CI workflow. Trigger it after merging a slice that changes a user journey.

---

You are able to use the Svelte MCP server, where you have access to comprehensive Svelte 5 and SvelteKit documentation. Here's how to use the available tools effectively:

## Available Svelte MCP Tools:

### 1. list-sections

Use this FIRST to discover all available documentation sections. Returns a structured list with titles, use_cases, and paths.
When asked about Svelte or SvelteKit topics, ALWAYS use this tool at the start of the chat to find relevant sections.

### 2. get-documentation

Retrieves full documentation content for specific sections. Accepts single or multiple sections.
After calling the list-sections tool, you MUST analyze the returned documentation sections (especially the use_cases field) and then use the get-documentation tool to fetch ALL documentation sections that are relevant for the user's task.

### 3. svelte-autofixer

Analyzes Svelte code and returns issues and suggestions.
You MUST use this tool whenever writing Svelte code before sending it to the user. Keep calling it until no issues or suggestions are returned.

### 4. playground-link

Generates a Svelte Playground link with the provided code.
After completing the code, ask the user if they want a playground link. Only call this tool after user confirmation and NEVER if code was written to files in their project.
