# ADR-0008: PostgreSQL 18, schema per service, uuidv7, sqlc and goose

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Each service must own its data. Running eight database instances is too costly for the project.

## Decision
- Use **one PostgreSQL 18 instance** with the schemas `auth`, `user_profile`, `job`, `chat`, `payment`, `ai`, `admin` and `notification`.
- Give each service **its own DB role** with rights only on its own schema. Cross-schema reads fail at runtime, and a CI test asserts this.
- Use no cross-schema foreign keys. A foreign entity is a logical UUID reference, and query needs are met by local projections fed by events.
- Primary keys are `uuid DEFAULT uuidv7()`. The function is native in PostgreSQL 18, and the keys are time-ordered, which keeps index locality good.
- Data access uses **sqlc** (`sql_package: pgx/v5`) and **pgx v5**. Every query is a SQL file; there is no ORM.
- Migrations use **goose**: SQL files with `Up` and `Down` sections in `services/<name>/migrations`, embedded with `go:embed` and run with `<service> migrate up`.

## Consequences
- Positive: real isolation at low operational cost, type-safe queries and reviewable SQL.
- Negative: all services share the instance's resources. The noisy-neighbour risk is accepted for this scope. Moving a schema to its own instance later only means changing its connection string.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| golang-migrate | Fine, but goose adds embedded + Go migrations and a library API |
| Atlas | Declarative diffs are powerful, but add a schema DSL and commercial-feature split |
| GORM | Hides SQL; weaker type safety |
| gen_random_uuid() (v4) | Random keys fragment B-tree indexes |
