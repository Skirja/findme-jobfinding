# Current State

**Diperbarui:** 2026-11-09 WIB

## Sedang dikerjakan
- **S1** (authentication and sessions): **completed lokal**.
  - Branch `slice/S1-auth-sessions` berisi 9 commit di atas `07c259a` (F3 sudah di-merge lewat PR #11).
  - Belum di-push dan belum ada PR.
  - `/code-review xhigh` menghasilkan 15 temuan. Semuanya sudah diperbaiki di `54a5f9c`, tapi kode final belum direview ulang.

## Terakhir selesai
- **S1:** FR-101..121 ✅ di TRACEABILITY.
  - Service Auth lengkap: register, login, refresh rotation dengan reuse detection, logout, sessions, verifikasi email, forgot/reset/change password, OAuth Google/LinkedIn, JWKS, dan `admin create`.
  - Notification `SendTransactionalEmail` lewat SMTP ke Mailpit.
  - Halaman web auth dan akun.
- **Kode tersentuh:**
  - `services/auth/**`, `services/notification/{cmd,internal/config,internal/transport/grpc,internal/adapter/{smtp,redis}}`;
  - `packages/go-kit/{service,authjwt,httpx}`, `packages/contracts-go`, `contracts/**`;
  - `apps/web/src/{lib/features/auth,routes/(auth),lib/session.svelte.ts}`, `tests/e2e/{stack,playwright.config.ts}`;
  - `compose.yaml`, `.env.example`, `scripts/gen-jwt-key.mjs`;
  - `ai_docs/{API,TDD,ERD,TRACEABILITY,TODO}.md`.

## Keputusan yang dikunci

### Go dan tooling
- Module path `github.com/Skirja/findme-jobfinding/<path>`.
- Go CLI dijalankan per modul lewat `go tool`.
- golangci memakai `allow-parallel-runners`.
- Service me-`replace` go-kit **dan contracts-go** ke `../../packages/...` (keduanya lewat `go mod edit`).
- **Tanpa `//nolint` dan tanpa `eslint-disable`.** Isu lint diperbaiki di kode.
- Generate file lewat Write tool. Heredoc Bash di lingkungan ini kadang merusak backslash atau tanda kutip.

### Lisensi
- Proprietary, © 2026 Skirja.

### Kontrak dan codegen (F1)
- Urutan `gen` lewat turbo `^gen` dengan `cache: false`.
- `contracts` menjalankan Redocly bundle dan join, lalu `buf generate` dengan plugin lokal.
- Output oapi ada di `internal/transport/http/gen`. Assert `gen.StrictServerInterface` membuat kontrak yang belum diimplementasikan gagal compile.
- **Path OpenAPI:**
  - root spec hanya berisi baris `$ref`;
  - file sub-domain berbentuk `paths: {<name>: <pathItem>}` dan direferensikan sebagai `./auth/x.yaml#/paths/<name>`;
  - schema bersama diletakkan di `<svc>/schemas.yaml`.
- `ValidationError` berbentuk `{field, code, message}`.
- Event contract test memakai `eventschema.RequireValidEvent`.
- Proto memakai edition 2024 (API opaque: pakai setter dan getter).
- Path absolut di luar `/api/v1` (contoh JWKS) memakai `servers: [{url: /}]` di level path, lalu di-mount lewat `gen.ServerInterfaceWrapper`.
- Peringatan Redocly yang disengaja dicatat di `contracts/.redocly.lint-ignore.yaml`.

### Template service (F2 dan S1)
- Entrypoint memakai `go-kit/service.App.Main`, dengan subcommand `serve|migrate|seed|healthcheck`, ditambah `App.Commands` untuk perintah khusus service (contoh `auth admin create`).
- Migrasi tidak pernah dijalankan saat startup.
- `Spec.MountAPI func(api chi.Router, d *Deps) error`. Deps (pool, Redis, NATS, GRPC, Group) sudah siap saat mount. `Setup` dipakai untuk mendaftarkan gRPC dan consumer.
- **Auth di HTTP:**
  - `authjwt.SpecMiddleware(spec, verifier)` membaca operasi publik dari `security: []` di kontrak;
  - otorisasi tetap di app layer;
  - Auth memakai `keys.Set` sebagai KeySource lokal dengan `WithRevocation`.
- Validator OpenAPI memeriksa format `email` dan `uuid` → 422.
- Tabel versi goose: `<schema>.goose_db_version`.
- Seed (`seeds/<slice>.sql`) di-embed dan idempoten.
- go-kit tidak berisi SQL. `outbox` dan `processed_events` ada di semua schema.
- Config dibaca dari env (`env`, `default`, `required`) dan `.env` root tanpa menimpa nilai yang sudah ada.

### Env
- DB: `FINDME_<SVC>_DATABASE_URL` sebagai role `findme_<svc>`.
- gRPC:
  - token keluar `FINDME_<SVC>_SERVICE_TOKEN` (menunggu konfirmasi owner);
  - `FINDME_<SVC>_GRPC_CALLER_TOKENS`, `_GRPC_PORT`, `_GRPC_ADDR`.
- NATS: `FINDME_NATS_<SVC>_PASSWORD`.
- Auth:
  - `FINDME_AUTH_JWT_PRIVATE_KEY_PATH` (native `../../secrets/jwt-private.pem`; compose `/run/secrets/findme/`);
  - `_JWT_PREVIOUS_KEY_PATH`, `_TERMS_VERSION`;
  - `_{GOOGLE,LINKEDIN}_CLIENT_ID/_SECRET` (kosong berarti provider mati).
- Notification: `FINDME_NOTIFICATION_SMTP_HOST/_PORT`, `_EMAIL_FROM`.
- Web: `VITE_FINDME_OAUTH_PROVIDERS` saat build (Vite `envDir` = root).

### NATS dan JetStream
- Producer membuat stream `FINDME_<SVC>` (file, 7 hari, dedup 2 menit). Subject antar stream tidak boleh tumpang-tindih.
- Consumer:
  - durable bernama `<svc>-<purpose>`;
  - 5 pengiriman dengan backoff 1s/5s/30s/2m;
  - DLQ ke `findme.dlq.<consumer>`;
  - idempoten lewat `processed_events`.
- Izin per user ada di `infra/nats/nats.conf`.

### gRPC
- `grpcx.NewServer` memakai interceptor recover, context, auth+allowlist, dan log.
- Health exempt dari auth. `Dial` memakai deadline default 2 detik.
- Allowlist per service. Notification memakai `grpctransport.Allowlist` (EmailService untuk auth dan job).
- Idempotency key email di-scope per caller (Redis `notification:email_idem:*`, 24 jam).

### JWT dan sesi (S1)
- RS256, iss `findme-auth`, aud `findme-api`, leeway 30 detik.
- Klaim `sub`, `sid`, `role`, `jti`, `iat`, `nbf`, `exp`. Token akses 15 menit, refresh 7 hari.
- kid = thumbprint RFC 7638. Rotasi memakai kunci previous; prosedurnya di `services/auth/README.md`.
- JWKS di-cache 10 menit, dengan refetch kid yang tidak dikenal paling cepat 30 detik. Respons memakai `Cache-Control: public, max-age=300`.
- **Cookie:**
  - refresh `__Host-findme_rt; Path=/; HttpOnly; Secure; SameSite=Strict`;
  - binding OAuth `__Host-findme_oauth` dengan `SameSite=Lax`, 300 detik.
- **Model sesi:**
  - satu baris `auth.sessions` per token, dengan `sid` = `token_family_id`;
  - rotasi memberi `rotated_at` pada token lama dan menyisipkan penerusnya dengan `FOR UPDATE`;
  - reuse mencabut family dan mengirim event `refresh_reuse`.
- **Revocation:** marker Redis `auth:revoked_sid:<sid>` dengan TTL 15 menit.
- **Refresh race:** replay dalam 10 detik setelah rotasi (`Config.RefreshReuseGrace`) → `409 REFRESH_IN_PROGRESS`; tidak ada revoke dan cookie tidak diubah. Gateway web mencoba ulang sampai 3× dengan jeda 300 ms. Logout mencoba ulang dengan token hasil refresh kalau token di memori ditolak.
- **Event `findme.auth.session_revoked.v1`:** satu event per sesi; reason `logout|revoke_all|refresh_reuse|password_changed|suspended|banned`.
- **Password:**
  - policy minimal 8 karakter, dengan huruf besar, angka, dan simbol;
  - bcrypt 12, maksimal 72 byte.
- **Token sekali pakai:** hash SHA-256; verifikasi berlaku 24 jam, reset 30 menit. Membuat token baru membatalkan token lama.
- **Pencabutan sesi oleh password:** reset mencabut semua sesi; change password mencabut semua sesi lain.
- **Login:**
  - user unverified boleh login;
  - error `401 INVALID_CREDENTIALS` dan `403 ACCOUNT_UNAVAILABLE`;
  - token tidak valid → `422 TOKEN_INVALID`.
- **Register:**
  - wajib `age_confirmed=true` dan `terms_accepted=true`;
  - kolom `terms_version`, `terms_accepted_at`, `consent_ip`.
- **OAuth:**
  - state di Redis disimpan sebagai hash, 300 detik, `GETDEL`, dengan PKCE S256;
  - akun baru wajib `age_confirmed=true`, kalau tidak 302 ke `/login?error=age_confirmation_required`;
  - email provider yang belum terverifikasi tidak pernah di-link ke akun yang sudah ada;
  - `next` divalidasi (`SafeNext` di server, `safeNext` di web).
- **Rate limit (Redis di Auth):**
  - login, register, dan forgot masing-masing 10/menit per IP;
  - resend dan change-password masing-masing 10/menit per user;
  - dideklarasikan di kontrak lewat `x-rate-limit: {per, limit, window}` dan ditegakkan oleh `go-kit/ratelimit.SpecMiddleware`, satu bucket per operationId.
- **Password:** batas 72 byte (bukan karakter) → 422 `too_long`.
- **Email forgot-password:** dikirim di background (`Deps.Background`).
- **Provider OAuth:** di kontrak berupa string (bukan enum), jadi provider tidak dikenal di-redirect.
- **Redirect OAuth:** prefix `/en` kalau `next` berada di bawah `/en`, atau kalau `next` kosong dan Accept-Language en.
- One-time link hanya lewat gRPC `SendTransactionalEmail`, tidak pernah lewat NATS.
- **Pengiriman email Auth:**
  - selalu di background dengan 3 percobaan (`Config.MailRetryDelay`; di tes diset 0);
  - bahasa email dan link mengikuti `Accept-Language` (`id` atau `en`), dengan link `/en/...` untuk en;
  - halaman web mengirim locale UI lewat `mailLocaleHeaders()`.
- Host SMTP dev adalah `127.0.0.1`, bukan `localhost`: `::1` lewat port proxy Docker kadang timeout.

### Gateway (Traefik)
- `routes.yml` adalah template dari `FINDME_UPSTREAM`.
- Upstream web `host` mengarah ke Vite `:5173`, yang listen di **127.0.0.1** (`::1` tidak terjangkau dari Docker). Upstream `docker` mengarah ke Caddy.
- Middleware: `ratelimit-ip` 300/menit, `body-limit` 1 MiB, `headers`, `compress`.

### Testkit dan infra
- Container: Postgres `18.6`, NATS `2.15-alpine`, Valkey `9.0`, Garage `v2.5.0`.
- Tes integrasi memakai tag `integration`.
- Compose `name: findme`, dengan profile infra, services, web, dan all. Job one-shot `<svc>-migrate`.
- Bucket Garage: `findme-{resumes,media,chat,video}`.

### CI (keputusan owner 2026-11-07)
- Tidak jalan di PR; hanya saat push ke `main` dan run manual.
- `e2e` hanya lewat run manual. Job ini membuat kunci JWT dev dulu, lalu menjalankan `docker compose --profile all up`.
- Gerbang sebelum merge adalah verifikasi lokal, termasuk integrasi.

### Web (F3 dan S1)
- Locale lewat URL (`en` di bawah `/en`). Pilihan disimpan di localStorage `findme-locale`.
- Import `#lib/...` dengan ekstensi `.js`. Kit 3 memakai `$app/env`.
- **Session:**
  - `session` memakai `createHttpGateway()` (`#lib/features/auth/gateway.ts`), dengan client terpisah per panggilan yang tokennya eksplisit;
  - `session.signIn(token, user)` setelah login atau register, dengan counter generasi yang mencegah race dengan bootstrap;
  - token hanya disimpan di memori.
- **API client:** request ditahan sampai bootstrap selesai. Refresh dan retry hanya untuk `401 TOKEN_EXPIRED`. Semua respons non-2xx menjadi `ApiError`.
- **Guard:** `requireRole(url, ...roles)`. `/account` menerima semua role.
- **Form:** Superforms SPA (`SPA: true`, `zod4`, `resetForm: false` lalu reset manual). Pesan Zod berbentuk fungsi `m.*`. Field consent memakai boolean+refine (bukan literal).
- **Navigasi luar:** tombol OAuth memakai `window.location.assign` (top-level navigation ke gateway).
- **Pesan:** satu file per locale dengan key berprefix (`auth_*`, `shell_*`).
- **Komponen:** shadcn ditambah lewat CLI (`alert`, `checkbox`, `radio-group` ditambahkan di S1).
- **Playwright:**
  - project `chromium` dan `mobile` (`tests/e2e/ui`) jalan terhadap build statis;
  - project `stack` (`tests/e2e/stack`) jalan terhadap gateway `:8080` (`E2E_STACK_URL`) dan Mailpit `:8025`.
- Format file `tests/e2e` dengan `--config apps/web/prettier.config.js`.

### Alur kerja
- Commit sambil jalan, tanya owner sebelum push atau buka PR, satu PR per slice.
- Tanpa bot update dependency.
- Balas owner dalam Bahasa Indonesia.
- Jalankan steps-done sebelum PR.

## Temuan / blocker terbuka
- **Review ulang:** kode final S1 (setelah 15 perbaikan), F2, dan F3 belum direview ulang.
- **Pagination:** konflik cursor (TDD §4.5) dan page (API §1.6). Diputuskan saat S7/S11.
- **Nama token:** owner perlu mengonfirmasi `FINDME_<SVC>_SERVICE_TOKEN`.
- **SRS LEG-03:** banner persetujuan cookie belum punya slice.
- **Draf hukum:** teks terms dan privacy masih draf; `FINDME_AUTH_TERMS_VERSION` default `2026-11-07`.
- **Untuk S4:**
  - consumer `user_registered.go` (proyeksi kontak) dipindah ke S4;
  - adapter Brevo dan `email_logs` juga di S4. Saat ini hanya SMTP.
- **Untuk S17:**
  - `AdminUserService` baru didefinisikan (allowlist Auth kosong);
  - suspend dan ban harus memakai `revokeAll` dengan reason `suspended`/`banned`.

## Batasan yang diketahui
- **Ryuk lokal:** tes integrasi lokal butuh `TESTCONTAINERS_RYUK_DISABLED=true`.
- **Service lain:** belum memakai `authjwt.SpecMiddleware`, `ratelimit`, dan `s3x`. Itu dikerjakan oleh slice masing-masing.
- **Rate limit di e2e:** suite stack tidak bisa diulang dalam satu menit karena 429 (10/menit per IP).
- **Kunci dev:** `secrets/jwt-private.pem` bermode 0644 (dev-only, gitignored).
- **Consumer start order:** consumer gagal kalau stream producer belum ada.
- **Path absolut:** `/ws` dan `/webhooks/xendit` sudah di-route, tapi belum ada handler-nya.
- **Atribut `lang`:** HTML prerender `/en` masih `lang="id"` sampai app jalan. CSP belum ada.
- **Watcher Traefik di Windows:** perubahan `routes.yml` butuh restart Traefik.
- **Belum diuji:**
  - Firefox dan WebKit;
  - `pnpm dev:docker` penuh dengan web;
  - OAuth dengan kredensial asli.
- **Peer warning:** `openapi-typescript@7.13` mengharapkan TypeScript 5.

## Next action
- Minta izin owner untuk push `slice/S1-auth-sessions` dan membuka PR S1 (opsional: `/code-review` dulu). Setelah merge, cek CI `main` dan jalankan e2e manual.

## Arsip terakhir
- ai_docs/steps_done/05-s1-authentication-and-sessions.md
