# Current State

**Diperbarui:** 2026-11-07 15:58 WIB

## Sedang dikerjakan
- **F3** (web application shell): **partial**. Seluruh pekerjaan sudah di-commit di `slice/F3-web-shell` (7 commit di atas `be40e55`) dan lulus verifikasi lokal. Sudah direview (`/code-review xhigh`, 15 temuan) dan semua temuan sudah diperbaiki; kode final belum direview ulang. Branch belum di-push dan PR belum dibuka.

## Terakhir selesai
- **F0, F1, F2:** sudah di-merge (`a5429b2`, `ce9685e`, `be40e55` lewat PR #10).
- **F3 lokal:**
  - shell SPA dengan route group dan guard untuk 4 area;
  - i18n id/en lewat prefix URL `/en` dan memori cookie;
  - tema (mode-watcher);
  - API client (Bearer di memori, refresh single-flight, `ApiError`);
  - session store (gateway anonim sampai S1);
  - komponen state, 6 halaman marketing yang di-prerender untuk kedua locale;
  - image Caddy, profile compose `web`, dan upstream Traefik.
- **Kode tersentuh:**
  - `apps/web/**`, `tests/e2e/**`;
  - `compose.yaml`, `infra/traefik/dynamic/routes.yml`, `turbo.json`, `.env.example`;
  - `ai_docs/{TDD,SRS,TRACEABILITY,TODO}.md`.

## Keputusan yang dikunci

### Go dan tooling
- Module path `github.com/Skirja/findme-jobfinding/<path>`.
- Go CLI per modul dijalankan lewat `go tool`.
- golangci memakai `allow-parallel-runners`.
- Service me-`replace` go-kit ke `../../packages/go-kit`.

### Lisensi
- Proprietary, © 2026 Skirja.

### Web
- Tanpa `hooks.server.ts`.
- `typecheck` menjalankan `pnpm i18n:compile` lebih dulu.
- adapter-static `{ fallback: '200.html', strict: true }`.
- Alias `#lib/...`.
- Playwright ada di `tests/e2e`.
- `src/lib/api/schema.d.ts` adalah file generated, dikecualikan dari prettier dan eslint.

### Kontrak dan codegen (F1)
- Urutan `gen` lewat turbo `^gen` dengan `cache: false`.
- `contracts` menjalankan `scripts/openapi.mjs` (Redocly bundle dan join), lalu `buf generate`.
- Gen service: `gen-go-service.mjs` (oapi-codegen, lalu sqlc kalau ada `sqlc.yaml`).
- Output oapi ada di `internal/transport/http/gen`. Assert `gen.StrictServerInterface` membuat kontrak yang belum diimplementasikan gagal compile.
- Root spec hanya berisi `$ref` path. Slice menambah 1 baris.
- `ValidationError` berbentuk `{field, code, message}`.
- Schema WS ada di `contracts/websocket/v1`.
- Plugin protoc dijalankan lokal (bukan remote BSR).
- `buf breaking` di-skip selama `main` belum punya `.proto`.
- `santhosh-tekuri/jsonschema/v6`. Event contract test memakai `eventschema.RequireValidEvent`; `ValidateEnvelope` hanya memeriksa envelope.

### Template service (F2)
- Entrypoint bersama adalah `go-kit/service.App.Main`, dengan subcommand `serve` (default), `migrate up|down|status`, `seed` dan `healthcheck`. Migrasi tidak pernah dijalankan saat startup.
- Tabel versi goose: `<schema>.goose_db_version`.
- Seed: `seeds/*.sql` di-embed, dijalankan dalam satu transaksi, dan harus idempoten.
- `/readyz` memeriksa Postgres, Redis, dan NATS (kecuali admin). Router chi base dari `httpx.NewRouter`. Validator OpenAPI dari `gen.GetSpec()` memberi 400 `INVALID_REQUEST` atau 422 `VALIDATION_FAILED` dengan `errors[]`.
- go-kit tidak berisi SQL. Interface `outbox.Store` dan `natsx.ProcessedStore` diimplementasikan oleh `internal/adapter/postgres/eventstore.go` (sqlc) di tiap service.
- `outbox_events` dan `processed_events` ada di semua 8 schema (ERD §13). PK `processed_events` adalah `(consumer, event_id)`.
- Config dibaca dari env dengan struct tag `env`, `default` dan `required`. Error dikumpulkan dan nilai tidak pernah dicetak. `LoadDatabaseURL` dan `LoadHTTPPort` adalah loader minimal untuk `migrate`, `seed` dan `healthcheck`.
- Service native membaca `.env` root (wajib disalin dari `.env.example`) tanpa menimpa env yang sudah di-set. Tidak ada fallback, jadi config yang kurang tetap gagal di awal.
- Wiring bersama ada di `go-kit/service.Run(ctx, Spec)`, dengan hook `Setup(ctx, *Deps)` untuk slice: daftarkan service gRPC dan consumer di sana.

### Env
- Setiap service konek DB lewat `FINDME_<SVC>_DATABASE_URL` sebagai role `findme_<svc>`. `FINDME_DATABASE_URL` (superuser) hanya untuk tooling dev.
- gRPC:
  - token keluar `FINDME_<SVC>_SERVICE_TOKEN` (penyimpangan dari nama `FINDME_SERVICE_TOKEN`, menunggu konfirmasi owner);
  - peta token masuk `FINDME_<SVC>_GRPC_CALLER_TOKENS="caller:token,..."`;
  - `FINDME_<SVC>_GRPC_PORT` dan `FINDME_<SVC>_GRPC_ADDR`.
- NATS: `FINDME_NATS_<SVC>_PASSWORD`, dan user NATS memakai nama service.

### NATS dan JetStream
- Producer membuat stream `FINDME_<SVC>` saat start (file storage, 1 replika, 7 hari, dedup 2 menit). Subject antar stream tidak boleh tumpang-tindih.
- Consumer:
  - durable bernama `<svc>-<purpose>`;
  - 5 pengiriman yang ditegakkan oleh natsx (server `MaxDeliver` -1), `NakWithDelay` 1s/5s/30s/2m, AckWait 30s;
  - kalau publish ke DLQ gagal, pesan di-Nak (tidak di-drop);
  - panic di handler di-recover;
  - DLQ ke `findme.dlq.<consumer>` di `FINDME_DLQ` (14 hari).
- Izin per user ada di `infra/nats/nats.conf`. Consumer hanya boleh beroperasi di stream yang ada di katalog consume-nya, dan tidak ada user yang boleh menghapus stream maupun consumer.

### gRPC
- `grpcx.NewServer` memakai interceptor recover, context, auth+allowlist, dan log.
- Health exempt dari auth.
- `Dial` memakai deadline default 2 detik.
- Allowlist dikelola per service di `cmd/<svc>` (`grpcAllowlist`).

### JWT
- `golang-jwt/jwt/v5`, hanya RS256.
- iss `findme-auth`, aud `findme-api`, leeway 30 detik.
- Klaim `sub`, `sid` dan `role` wajib ada.
- JWKS di-cache 10 menit, dengan refetch untuk kid yang tidak dikenal, paling cepat sekali per 30 detik.

### Gateway (Traefik)
- `infra/traefik/dynamic/routes.yml` adalah Go template dari `FINDME_UPSTREAM` (`host` lewat `host.docker.internal`, `docker` ke nama container).
- `pnpm dev:docker` lewat `scripts/dev-docker.mjs` memaksa `FINDME_UPSTREAM=docker`.
- Upstream web: `host` mengarah ke Vite `:5173`; `docker` ke `web:8080` (Caddy) dengan failover (health check `/healthz`) ke Vite di host kalau container web tidak jalan.
- Middleware: `ratelimit-ip` 300/menit dengan burst 100, `body-limit` 1 MiB (hanya user), `headers`, `compress`.

### Testkit
- Container: Postgres `18.6`, NATS `2.15-alpine` dengan `-js`, Valkey `9.0`, Garage `v2.5.0` (bukan MinIO; ADR-0012 sudah diamandemen).
- Tes integrasi memakai tag `//go:build integration`.

### Infra compose (`name: findme`)
- Container infra memakai profile `[infra, all]`; service memakai `[services, all]`.
- Job one-shot `<svc>-migrate` harus selesai sebelum service start.
- Service S3 (user, job, chat, ai) menunggu `garage-init` selesai.
- Default kredensial dev ada di `compose.yaml` dan `.env.example`, dan di-allowlist gitleaks.
- Password role DB dari `FINDME_DB_<SVC>_PASSWORD`, dibaca psql lewat `\getenv`.
- `db:reset`: `infra/postgres/reset-schemas.sql` dijalankan, lalu migrate+seed (mode docker lewat image migrate; mode native lewat turbo).

### Bucket Garage
- `findme-resumes`, `findme-media`, `findme-chat`, `findme-video`. Key dev diimpor lewat admin API v2.

### CI (keputusan owner 2026-11-07: tidak jalan di PR)
- CI **tidak** jalan di pull request. CI hanya jalan saat push ke `main` (setelah merge) dan saat run manual (`workflow_dispatch`).
- Satu job `ci`. Langkah integrasi aktif kalau ada file bertag `integration`, dan Trivy aktif kalau ada Dockerfile.
- `buf breaking` membandingkan dengan commit sebelum push (`github.event.before`).
- `e2e` hanya jalan lewat run manual. `security` jalan mingguan atau manual.
- Skip untuk `**/*.md` dan `ai_docs/**`. Timeout `ci` 45 menit.
- CI dibuat lebih cepat dengan dua langkah: tool codegen di-build sekali sebelum `pnpm gen`, dan cache build Go dipanaskan sekali sebelum task turbo.
- Gerbang sebelum merge adalah verifikasi lokal (termasuk tes integrasi). Kalau `main` merah, langsung perbaiki lewat PR lanjutan.

### Web (F3)
- **Locale (keputusan owner):**
  - strategi Paraglide `['url','baseLocale']` dengan `trailingSlash: 'never'` (tanpa strategi cookie);
  - `en` di bawah `/en`; switcher menyimpan pilihan eksplisit di localStorage `findme-locale`, lalu memanggil `setLocale()`;
  - redirect ke pilihan yang diingat hanya pada load pertama untuk URL tanpa prefix; membuka link `/en` tidak mengubah pilihan.
- **Sinkronisasi locale prerender** ada di `(marketing)/+layout.ts` lewat `#lib/i18n.ts` (`overwriteGetLocale`, concurrency 1). Load layout root tidak berjalan di server untuk halaman prerender.
- **URL absolut** memakai `paths.origin` dari `FINDME_WEB_ORIGIN` (env, lalu `.env` root; build lokal tanpa nilai memakai `http://localhost:8080` dengan peringatan). Image web wajib diberi build arg ini (compose dan CI Trivy mengirim nilai dev). Env turbo dideklarasikan di `apps/web/turbo.json`.
- **Import:** `#lib/...` selalu memakai ekstensi `.js`. Kit 3 memakai `$app/env`.
- **Session:** `#lib/session.svelte.js` memakai interface `AuthGateway`. S1 mengganti `anonymousGateway` dengan alur refresh lalu `/auth/me`. Token hanya disimpan di memori. Satu `/auth/refresh` in-flight dipakai bersama oleh bootstrap dan refresh client. `logout()` menunggu bootstrap dan, kalau token tidak ada di memori, refresh dulu supaya cookie tetap dicabut. Ada counter generasi supaya refresh yang telat tidak menghidupkan lagi session.
- **API client:** `#lib/api/index.js` (`api`). Request ditahan sampai bootstrap selesai (kecuali `/auth/refresh` dan `/auth/me`). Refresh dan retry hanya untuk request yang membawa token dan mendapat `401 TOKEN_EXPIRED`; 401 lain dikembalikan apa adanya. Setiap respons non-2xx dilempar sebagai `ApiError`. Query hanya aktif di browser, dan error 4xx tidak di-retry. Gateway S1 untuk `/auth/me` wajib memakai path itu (yang dikecualikan) supaya tidak deadlock.
- **Guard:** `requireRole(url, role)` di `+layout.ts` tiap area. Kalau anonim, redirect ke `/login?next=` sesuai locale; kalau role salah, `error(403)` yang dirender `+error.svelte` sebagai Forbidden. Load child yang mengambil data wajib `await parent()` dulu.
- **Pesan i18n:** satu file per locale (`messages/{id,en}.json`) dengan key berprefix fitur.
- **Tes:** unit memakai Vitest (project server untuk `*.test.ts`); e2e Playwright di `tests/e2e/ui` dengan project `chromium` dan `mobile`.
- **Image web:**
  - `node:26-alpine`, pnpm dipasang lewat npm (node 26 tidak berisi corepack);
  - `caddy:2-alpine` dengan uid 10001, `:8080`, `/healthz`;
  - `handle /healthz`, `handle /_app/immutable/*` (file yang hilang = 404; header `immutable` hanya untuk file yang ada), lalu `try_files {path} {path}.html {path}/index.html /200.html` untuk halaman;
  - build arg `FINDME_WEB_ORIGIN` wajib; install hanya `--filter @findme/web`.
- **ESLint:** `no-navigation-without-resolve` dimatikan hanya untuk `components/ui/**`. Link di luar itu memakai `resolve(localized(path))`.
- **Twitter card:** `summary`, karena belum ada gambar OG.

### Alur kerja
- **Git:** commit sambil jalan, tanya owner sebelum push atau buka PR, satu PR per slice. CI tidak dipantau di PR; CI dicek di `main` setelah merge.
- **Dependency:** tanpa bot update dependency; versi dinaikkan dengan sengaja.
- **Bahasa:** balas owner dalam Bahasa Indonesia.
- **Penutupan slice:** jalankan steps-done sebelum PR.

## Temuan / blocker terbuka
- **Pagination:** gaya pagination masih bertentangan. TDD §4.5 bilang cursor, API §1.6 bilang page sebagai default. Diputuskan saat S7/S11.
- **Nama token:** owner perlu mengonfirmasi `FINDME_<SVC>_SERVICE_TOKEN` (ADR-0006 sudah diubah).
- **Review F2:** kode final F2 belum direview ulang setelah 15 perbaikan.
- **Review F3:** 15 temuan `/code-review xhigh` sudah diperbaiki; kode final belum direview ulang.
- **Untuk S1:**
  - nama cookie refresh bertentangan: TDD bilang `__Host-findme_rt`, API §4 bilang `refresh_token` dan clear tanpa `Secure; Path=/`;
  - parameter `next` di login harus divalidasi terhadap open redirect.
- **SRS LEG-03:** banner persetujuan cookie belum punya slice di TODO.
- **Draf hukum:** teks terms dan privacy masih draf dan harus ditandai "perlu review hukum" di PR F3.

## Batasan yang diketahui
- **Ryuk lokal:** Ryuk testcontainers gagal di Docker Desktop lokal, jadi tes integrasi lokal butuh `TESTCONTAINERS_RYUK_DISABLED=true`. Di CI belum terbukti.
- **Belum di-wire:** `authjwt`, `ratelimit` dan `s3x` belum di-wire ke service. Server gRPC baru berisi health, dan belum ada consumer NATS.
- **Consumer start order:** consumer gagal kalau stream producer belum ada. Belum ada retry.
- **Path absolut:** `/ws`, `/webhooks/xendit` dan sitemap sudah di-route, tapi belum ada handler-nya.
- **Branch protection:** required check dan `paths-ignore` bisa membuat PR yang isinya dokumen saja tertahan.
- **Atribut `lang`:** HTML prerender `/en` masih `lang="id"` sampai app jalan (`app.html` statis, tanpa `hooks.server`).
- **CSP:** belum ada. Script inline mode-watcher dan SvelteKit nanti butuh hash (Traefik/Q2).
- **Watcher Traefik di Windows:** tidak menangkap perubahan `routes.yml` yang di-bind-mount, jadi harus `docker compose restart traefik`.
- **Belum diuji:** Firefox dan WebKit, serta `pnpm dev:docker` penuh dengan web.
- **Peer warning:** `openapi-typescript@7.13` mengharapkan TypeScript 5 (terpasang 6). Ini sudah ada sebelumnya.

## Next action
- Tanya owner izin untuk push `slice/F3-web-shell` dan membuka PR F3 (opsional: `/code-review` dulu). Setelah merge, cek CI `main`, lalu mulai S1.

## Arsip terakhir
- ai_docs/steps_done/04-f3-web-application-shell.md
