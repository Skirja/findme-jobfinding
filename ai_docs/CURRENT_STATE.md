# Current State

**Diperbarui:** 2026-11-06 16:30 WIB

## Sedang dikerjakan
- F0 — Repository and toolchain bootstrap: **completed**. PR #1 di-squash merge ke `main` (`a5429b2`).
- Chore: hapus Dependabot (branch `chore/remove-dependabot`). Sudah di-commit lokal dan menunggu izin owner untuk PR.

## Terakhir selesai
- Monorepo F0: web (sv, paraglide, shadcn), 8 stub service Go dan 2 package Go, `go.work`, contracts (buf), infra compose, CI mode hemat, PR template, README, sv ai-tools.
- Dependabot dihapus. 6 PR-nya (#2–#7) ditutup dan branch-nya dihapus. `.github/dependabot.yml` dihapus, dan TDD §10, ADR-0017 serta TODO F0 disesuaikan.
- Kode tersentuh: root config, `apps/web`, `tests/e2e`, `services/*`, `packages/*`, `contracts/`, `infra/`, `.github/`, `.claude/`, `AGENTS.md`, `ai_docs/TODO.md`, `ai_docs/TDD.md` §14.1.

## Keputusan yang dikunci
- **Go dan tooling**:
  - module path `github.com/Skirja/findme-jobfinding/<path>`;
  - Go CLI per service lewat `go tool`;
  - golangci memakai `allow-parallel-runners`.
- **Lisensi** proprietary, © 2026 Skirja.
- **Web**:
  - tanpa `hooks.server.ts`;
  - `typecheck` menjalankan `pnpm i18n:compile` dulu;
  - adapter-static `{ fallback: '200.html', strict: true }`;
  - alias shadcn `#lib/...`;
  - Playwright tinggal di `tests/e2e`, dengan script `test:e2e` (bukan `test`).
- **Contracts**: buf lewat pnpm (`@bufbuild/buf`), dibungkus `contracts/scripts/buf.mjs` yang melewati buf selama belum ada `.proto`.
- **Infra compose** (`name: findme`):
  - service infra memakai profile `[infra, all]`;
  - default kredensial dev ada di `compose.yaml` dan `.env.example`, dan di-allowlist gitleaks lewat tabel `[allowlist]` (kompatibel dengan gitleaks 8.24 di gitleaks-action v3);
  - password role DB berasal dari env `FINDME_DB_<SVC>_PASSWORD` dan dibaca lewat psql `\getenv`.
- **Bucket Garage**: `findme-resumes`, `findme-media`, `findme-chat`, `findme-video`. Key dev diimpor lewat admin API v2.
- **CI mode hemat** (repo private):
  - satu job `ci`;
  - `e2e` hanya untuk label PR `e2e` atau manual;
  - `security` mingguan atau manual;
  - skip untuk `**/*.md`, `ai_docs/**` dan PR draft.
- **Alur Git** (AGENTS §9):
  - commit selama mengerjakan;
  - tanya owner sebelum push atau buka PR;
  - satu PR per slice, dibuka sekali di akhir;
  - setelah PR dibuka, pantau CI dan perbaiki sampai hijau.
- **Tanpa bot update dependency** (Dependabot dan sejenisnya). Versi berasal dari CLI resmi saat init dan hanya dinaikkan secara sengaja di sebuah slice. Ini keputusan owner.
- **Bahasa**: balas owner dalam Bahasa Indonesia.
- **Penutupan slice**: jalankan steps-done sebelum PR.

## Temuan / blocker terbuka
- tidak ada.

## Batasan yang diketahui
- Service masih stub `/healthz`. go-kit, `/readyz`, Dockerfile, route Traefik dan user NATS per service dikerjakan di F2.
- Belum ada pipeline `pnpm gen` sungguhan; itu F1. `db:*` masih no-op sampai F2.
- Required check di branch protection dan `paths-ignore` bisa membuat PR yang isinya dokumen saja tertahan.

## Next action
- Buka PR untuk `chore/remove-dependabot` setelah owner mengizinkan, lalu mulai F1 (contract skeleton dan codegen pipeline).

## Arsip terakhir
- ai_docs/steps_done/01-f0-repository-bootstrap.md
