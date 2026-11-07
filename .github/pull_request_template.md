## Slice

<!-- e.g. S6 — Job posting and management (branch slice/S6-job-posting) -->

## FRs delivered

<!-- FR-xxx list, or "none" for F/Q/D slices -->

## Test IDs

<!-- TC-<DOMAIN>-<FR> list -->

## Doc changes

<!-- Which docs changed and why (precedence: ADRs → SRS → contracts → ERD → TDD → API.md → TODO.md) -->

## Deviations

<!-- Any deviation from the docs, with the reason -->

## Definition of Done (AGENTS.md §7)

- [ ] Every FR in the slice is implemented exactly as the SRS states.
- [ ] Contracts are updated, `pnpm gen` is clean, and no generated-code drift remains.
- [ ] Tests exist for each FR (happy path, invalid input, `401`, `403`, `404`, `409`/conflict, and boundaries where relevant), and they pass.
- [ ] Authorization is verified for every role, including access to other users' or organizations' resources (IDOR).
- [ ] The migration Up and Down sections work, sqlc is regenerated and seeds are added.
- [ ] The UI covers loading, empty, error, validation, permission, success, mobile and `id`/`en`.
- [ ] `pnpm lint`, `pnpm typecheck`, `pnpm test`, the integration tests and the slice's e2e tests are green locally (CI runs on `main` after the merge).
- [ ] There are no TODO/FIXME markers, placeholders, commented-out code or `console.log`/debug prints in shipped code.
- [ ] TRACEABILITY.md statuses and TODO.md checkboxes are updated, and the docs are in sync.
- [ ] steps-done has been run (`ai_docs/steps_done/`, `CURRENT_STATE.md`).
- [ ] The PR description lists the FRs delivered, the test IDs, any doc changes and any deviation.
