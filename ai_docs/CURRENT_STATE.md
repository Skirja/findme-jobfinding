# Current State

**Diperbarui:** 2026-11-07 09:54 WIB

## Sedang dikerjakan
- F1 — Contract skeleton and codegen pipeline: **completed**. PR #9 hijau di CI (job `ci`), di-squash merge ke `main` (`ce9685e`), dan branch kerjanya sudah dihapus.
- Berikutnya: F2 (shared Go kit, service template, infra bootstrap). Belum dimulai.

## Terakhir selesai
- F0 sudah di-merge (`a5429b2`). Penghapusan Dependabot sudah di-merge lewat PR #8 (`ff37553`).
- F1:
  - komponen OpenAPI shared dan 8 root spec, Redocly bundle + join;
  - oapi-codegen strict chi untuk 8 service, dengan `Server` yang terikat ke `gen.StrictServerInterface`;
  - openapi-typescript menghasilkan `schema.d.ts`;
  - proto `findme.common.v1`;
  - envelope CloudEvent dan schema frame WS;
  - `go-kit/eventschema` dan `schemacheck`.
- Kode tersentuh: `contracts/**`, `services/*/{oapi-codegen.yaml,internal/transport/http,go.mod,package.json}`, `packages/{go-kit,contracts-go}`, `apps/web/{package.json,src/lib/api,.prettierignore,eslint.config.js}`, `turbo.json`, `ai_docs/{API,TDD,TODO}.md`.

## Keputusan yang dikunci
- **Go dan tooling**:
  - module path `github.com/Skirja/findme-jobfinding/<path>`;
  - Go CLI per modul lewat `go tool`;
  - golangci memakai `allow-parallel-runners`.
- **Lisensi** proprietary, © 2026 Skirja.
- **Web**:
  - tanpa `hooks.server.ts`;
  - `typecheck` menjalankan `pnpm i18n:compile` dulu;
  - adapter-static `{ fallback: '200.html', strict: true }`;
  - alias `#lib/...`;
  - Playwright di `tests/e2e` (script `test:e2e`);
  - `src/lib/api/schema.d.ts` adalah file generated, dikecualikan dari prettier dan eslint.
- **Contracts dan codegen (F1)**:
  - Urutan `pnpm gen` diatur turbo: `gen` dependsOn `^gen` dengan `cache: false`. Service dan web punya devDep `@findme/contracts`.
  - `contracts` gen menjalankan `scripts/openapi.mjs` (bundle per api di `redocly.yaml` lalu `join` ke `openapi/dist/findme.yaml`, gitignored), kemudian `buf generate`.
  - Gen service lewat `contracts/scripts/gen-go-service.mjs <svc>`: oapi-codegen, lalu sqlc kalau `sqlc.yaml` ada.
  - Output oapi-codegen ada di `internal/transport/http/gen/api.gen.go` (package `gen`). Package transport bernama `httptransport`, dan `var _ gen.StrictServerInterface = (*Server)(nil)` menjamin kontrak yang belum diimplementasikan gagal compile.
  - Root spec hanya berisi `info`, `servers: /api/v1`, `security: bearerAuth`, `paths` dan `$ref` ke `shared/components.yaml`. Slice menambah satu baris `$ref` path per path.
  - `ValidationError` berbentuk `{field, code, message}` (TDD §4.5).
  - Schema WS ada di `contracts/websocket/v1/{client,server}-frame.schema.json`.
  - Plugin protoc dijalankan lokal lewat `go tool` di `packages/contracts-go` (tanpa plugin remote BSR, karena kena rate limit).
  - `buf breaking` di-skip selama `main` belum punya `.proto`.
  - Library JSON Schema adalah `santhosh-tekuri/jsonschema/v6` (TDD §10). Event contract test memakai `eventschema.RequireValidEvent`.
- **Infra compose** (`name: findme`):
  - profile `[infra, all]`;
  - default kredensial dev ada di `compose.yaml` dan `.env.example`, dan di-allowlist gitleaks lewat tabel `[allowlist]`;
  - password role DB berasal dari env `FINDME_DB_<SVC>_PASSWORD` dan dibaca lewat psql `\getenv`.
- **Bucket Garage**: `findme-resumes`, `findme-media`, `findme-chat`, `findme-video`. Key dev diimpor lewat admin API v2.
- **CI mode hemat**:
  - satu job `ci`, yang juga memuat langkah kontrak;
  - `e2e` hanya untuk label PR `e2e` atau manual;
  - `security` mingguan atau manual;
  - skip untuk `**/*.md`, `ai_docs/**` dan PR draft.
- **Alur Git** (AGENTS §9):
  - commit selama mengerjakan;
  - tanya owner sebelum push atau buka PR;
  - satu PR per slice;
  - pantau CI sampai hijau.
- **Tanpa bot update dependency.** Versi dinaikkan secara sengaja di sebuah slice.
- **Bahasa**: balas owner dalam Bahasa Indonesia.
- **Penutupan slice**: jalankan steps-done sebelum PR.

## Temuan / blocker terbuka
- Gaya pagination per endpoint masih bertentangan: TDD §4.5 bilang cursor untuk feed/search, API §1.6 bilang page sebagai default dan cursor hanya untuk chat. Harus diputuskan saat S7/S11.

## Batasan yang diketahui
- Service masih stub `/healthz`, dan `Server` di transport belum di-wire ke `main`. go-kit lainnya, `/readyz`, `sqlc.yaml`, Dockerfile, route Traefik dan user NATS dikerjakan di F2.
- Root spec belum punya path. Path absolut (`/ws`, `/webhooks/xendit`, sitemap) belum ditangani dan menjadi urusan slice pemiliknya.
- `db:*` masih no-op sampai F2.
- Required check di branch protection dan `paths-ignore` bisa membuat PR yang isinya dokumen saja tertahan.

## Next action
- Mulai F2 di branch `slice/F2-go-kit-service-template`: baca TODO F2, TDD §3.1/§4/§5/§12, lalu ADR terkait.

## Arsip terakhir
- ai_docs/steps_done/02-f1-contract-codegen-pipeline.md
