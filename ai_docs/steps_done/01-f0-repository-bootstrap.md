# Sesi 01 — F0 Repository and toolchain bootstrap

**Tanggal:** 2026-11-06 16:00 WIB
**Status:** completed (semua task dan Done-when F0 tercentang; CI PR #1 hijau)

## Yang dikerjakan
- Monorepo kosong tapi bisa jalan, dibuat dengan CLI resmi (ADR-0003). Output tiap CLI di-commit apa adanya dulu, kustomisasinya di commit terpisah.
- Branch `slice/F0-bootstrap`, PR #1: https://github.com/Skirja/findme-jobfinding/pull/1

## Perubahan
- **Ditambah**
  - Root: `.gitignore`, `.editorconfig`, `.gitattributes` (LF), `LICENSE` (proprietary), `package.json` (scripts TDD §12.1), `pnpm-workspace.yaml`, `turbo.json`, `go.work`/`go.work.sum`, `.golangci.yml`, `.gitleaks.toml`, `.env.example`, `compose.yaml`, `README.md`, `.mcp.json`, `.claude/CLAUDE.md`, `.claude/skills/{svelte-code-writer,svelte-core-bestpractices}`
  - `apps/web` (`@findme/web`): `sv create`, `sv add paraglide` (id default, en), `shadcn-svelte init` (preset b0, alias `#lib`)
  - `tests/e2e` (`@findme/e2e`): Playwright yang dipindah dari hasil sv
  - `services/{auth,user,job,chat,payment,ai,admin,notification}`, berisi:
    - `go mod init` dan `go get -tool` (sqlc v1.31.1, oapi-codegen v2.8.2, goose v3.29.0, air v1.67.4);
    - `.air.toml`;
    - stub `cmd/<svc>/main.go` (stdlib, `GET /healthz`) dan `main_test.go`;
    - `package.json` wrapper.
  - `packages/{go-kit,contracts-go}`: `go.mod`, `doc.go`, `package.json`
  - `contracts/`: `buf.yaml` (module `proto`, STANDARD/FILE), `buf.gen.yaml` v2 (remote protocolbuffers/go v1.36.12 dan grpc/go v1.6.2 ke `packages/contracts-go`), `scripts/buf.mjs`, folder `proto|openapi|events|websocket`
  - `infra/`: `postgres/init/00-roles-schemas.sql`, `nats/nats.conf`, `garage/{garage.toml,init.sh}`, `traefik/{traefik.yml,dynamic/}`
  - `.github/`: `workflows/ci.yml`, `actions/setup/action.yml`, `dependabot.yml`, `pull_request_template.md`
- **Diubah**
  - `ai_docs/TODO.md`: semua checkbox F0 dicentang.
  - `ai_docs/TDD.md` §14.1: CI mode hemat.
  - `AGENTS.md`: balas dalam Bahasa Indonesia, Svelte MCP, aturan Git "PR sekali di akhir, tanya owner dulu, pantau CI".
- **Dihapus** (dari output CLI)
  - `apps/web/src/hooks.server.ts`, karena dilarang AGENTS;
  - `apps/web/pnpm-lock.yaml` dan `pnpm-workspace.yaml`, karena workspace dipegang root.

## Keputusan
- **Module path Go** `github.com/Skirja/findme-jobfinding/<path>`, mengikuti remote asli. TDD memakai placeholder `<owner>/findme`.
- **Lisensi proprietary**, pilihan owner.
- **Paraglide**:
  - `hooks.server.ts` dihapus dan `app.html` memakai `lang="id"`. Wiring i18n sisi klien dikerjakan di F3.
  - `typecheck`/`check` menjalankan `pnpm i18n:compile` lebih dulu, karena `src/lib/paraglide` adalah hasil generate yang di-gitignore.
- **adapter-static `{ fallback: '200.html', strict: true }` dipasang sekarang.** Konfigurasi ini memang target F3, tapi tanpanya `build` gagal.
- **`contracts/scripts/buf.mjs`** melewati buf selama belum ada `.proto`, karena buf error pada module kosong.
- **Script Playwright namanya `test:e2e`**, bukan `test`, supaya tidak ikut `turbo run test`.
- **pnpm**:
  - versi `packageManager` adalah `pnpm@12.18.0`, hasil `pnpm init`;
  - `allowBuilds` berisi `esbuild` dan `@bufbuild/buf`;
  - Playwright 1.64.1, karena release-age policy pnpm menolak 1.65.0.
- **golangci** memakai `run.allow-parallel-runners: true`, karena turbo me-lint 10 modul paralel.
- **Image compose**: postgres 18.6, valkey 9.0, nats 2.15-alpine, garage v2.5.0, traefik v3.7, mailpit v1.33.
  - Profile `all` sementara hanya berisi infra.
  - User NATS per service dikerjakan di F2.
- **Compose dan `.env.example` berisi default kredensial khusus dev**, dan gitleaks meng-allowlist kedua file itu.
  - `.gitleaks.toml` memakai tabel `[allowlist]`, karena gitleaks-action v3 menjalankan gitleaks 8.24.3 yang belum mengenal `[[allowlists]]`.
  - Workflow diberi `pull-requests: read`, karena gitleaks-action perlu membaca commit PR. Komentar PR dari gitleaks dimatikan.
- **`sv add ai-tools`**: ide claude-code, delivery tools, tools mcp + svelte-code-writer + svelte-core-bestpractices (tanpa svelte-file-editor), MCP **remote**.
- **CI mode hemat** (permintaan owner, repo private):
  - satu job `ci` untuk contracts, lint, typecheck, test dan build pada workspace yang terdampak, ditambah audit dan gitleaks;
  - `e2e` hanya untuk PR berlabel `e2e` atau dijalankan manual;
  - `security` (govulncheck) mingguan atau manual;
  - di-skip untuk perubahan `**/*.md`, `ai_docs/**` dan PR draft.

## Verifikasi
- Clean clone di scratchpad: `pnpm install && pnpm infra:up && pnpm build && pnpm test && pnpm lint && pnpm typecheck` semua exit 0 (12/13/13/12 task turbo).
- `pnpm dev`: Vite :5173 menjawab 200, dan `/healthz` pada 8001–8008 menjawab 200 `{"status":"ok"}`.
- `pnpm test:e2e`: 1 passed.
- Infra: semua container healthy. `garage-init` exit 0 dan idempoten saat dijalankan ulang, dan 4 bucket terbentuk.
- Isolasi schema:
  - `findme_job` membaca `auth.t` → `permission denied for schema auth`;
  - `CREATE` di `public` ditolak;
  - `pg_trgm` dan `unaccent` terpasang.
- Setelah fix paraglide (output generate dihapus dulu): `pnpm test/lint/typecheck/build` semua exit 0, dan `pnpm test:e2e` 1 passed.
- CI PR #1:
  - run 42187924067 **gagal** karena `@findme/web#typecheck` (modul paraglide belum di-generate) dan Playwright ikut jalan di `turbo test`. Keduanya diperbaiki di `4808186`.
  - run 42188635736 dan 42189645096 **gagal** di gitleaks: pertama soal izin API PR, lalu soal format allowlist yang tidak dikenal 8.24.3. Diperbaiki di `d465b7c` dan `07bd492`. Hasilnya diverifikasi lokal dengan `zricethezav/gitleaks:v8.24.3`: 27 commit, no leaks.
  - run 42190719266 untuk `07bd492`: **success**. Job `ci` lulus, sedangkan `e2e` dan `security` di-skip sesuai desain.
- Dites manual: sebagian, yaitu curl `/healthz`, query psql dan log garage-init.

## Review
Direview: tidak ada review formal di sesi ini → belum direview.
Setelah review: tidak berlaku.

## Batasan saat ini
- Service Go masih stub `/healthz` (stdlib). go-kit, `/readyz`, subcommand dan Dockerfile datang di F2.
- Belum ada route Traefik (F2), belum ada OpenAPI/proto/`pnpm gen` sungguhan (F1), dan profile compose `services`/`web` belum ada.
- `pnpm db:migrate|seed|reset` masih no-op sampai F2.
- Kalau `main` nanti memakai branch protection dengan required check `ci`, PR yang isinya dokumen saja akan menunggu check yang tidak pernah jalan, karena di-skip oleh `paths-ignore`.

## Next action
Owner me-review dan merge PR #1, lalu mulai F1 (contract skeleton dan codegen pipeline) di branch `slice/F1-...`.
