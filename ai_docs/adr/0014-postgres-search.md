# ADR-0014: PostgreSQL full-text search + pg_trgm

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
Job search needs keyword relevance, filters (location, type, level, salary, remote) and typo tolerance at portal scale, meaning thousands to tens of thousands of jobs.

## Decision
- `job.jobs` gets a generated `tsvector` column with weights: A for title, B for skills/keywords, C for description. It has a GIN index, and user input goes through `websearch_to_tsquery`.
- `pg_trgm` GIN indexes on the title and organization name provide fuzzy and prefix suggestions.
- Filters use the B-tree and composite indexes defined in [ERD](../ERD.md). Feeds use keyset (cursor) pagination.
- An external search engine can be added only through a new ADR, backed by measured evidence that this baseline misses the NFR latency targets.

## Consequences
No extra infrastructure, and search is transactionally consistent with the data.
