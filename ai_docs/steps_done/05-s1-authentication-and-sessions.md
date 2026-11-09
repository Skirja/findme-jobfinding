# Sesi 05 — S1 Authentication and sessions

**Tanggal:** 2026-11-09 (WIB)
**Status:** completed (lokal). Branch `slice/S1-auth-sessions` berisi 9 commit di atas `07c259a`; belum di-push dan PR belum dibuka.

## Yang dikerjakan
- **FR-101 s.d. FR-121 end-to-end**, mencakup:
  - kontrak;
  - service Auth;
  - RPC `SendTransactionalEmail` di Notification;
  - halaman web;
  - seed dan e2e.
- **Status dokumen:** TRACEABILITY FR-101..121 ditandai ✅ dan semua checkbox S1 di TODO dicentang.
- **Keputusan owner (2026-11-09):**
  - `sid` = `token_family_id`;
  - sessions API: list, revoke satu, dan revoke-all;
  - konfirmasi usia dan terms berupa boolean, ditambah kolom consent;
  - user yang belum verifikasi email tetap boleh login;
  - OAuth lewat adapter dengan fake provider untuk tes;
  - `MountAPI` di go-kit menerima `*Deps`.

## Perubahan

### Ditambah

**Kontrak**
- `contracts/openapi/auth/{schemas,account,email,password,oauth,sessions,jwks}.yaml`, beserta `$ref` di `auth.yaml`.
- `contracts/.redocly.lint-ignore.yaml`, khusus untuk OAuth yang hanya punya respons 302 dan JWKS yang tidak punya respons 4xx.
- Proto `findme/auth/v1/admin_user.proto` (7 RPC) dan `findme/notification/v1/email.proto`.
- Event `events/user/{registered,deleted}.v1` dan `events/auth/session_revoked.v1`. Event terakhir punya reason tambahan `refresh_reuse` dan `password_changed`.

**Service Auth**
- Migrasi `20261109025556_auth_core.sql` (5 tabel), plus query sqlc.
- `internal/domain`.
- `internal/app/auth`, dengan fake in-memory di `authtest`.
- Adapter: `keys` (RS256, kid RFC 7638, kunci previous), `password` (bcrypt 12), `postgres` Store, `redis` (state OAuth dan revoker), `notification` (mailer gRPC), `oauth` (OIDC Google/LinkedIn dengan PKCE).
- Handler di `transport/http`.
- `cmd/auth admin create --email` (password dibaca dari stdin).
- `README.md` yang memuat prosedur rotasi kunci.
- `seeds/S1.sql`: 5 user demo dengan password `DemoPass123!`.

**Notification**
- `internal/transport/grpc` (EmailService dan template id/en).
- `adapter/smtp` (Mailpit) dan `adapter/redis` (idempotensi SET NX).

**go-kit**
- `authjwt/revocation.go` (`RedisRevocations`).
- `authjwt/spec.go` (`SpecMiddleware`: endpoint publik dibaca dari `security: []` di spec).

**Web**
- Modul fitur `#lib/features/auth/*`: gateway, `safeNext`, Zod, error, query, `AccountMenu`, `SessionList`, `ChangePasswordForm`, dan lainnya.
- Route `(auth)/{login,register,forgot-password,reset-password,verify-email,oauth/callback,account}`.
- shadcn `alert`, `checkbox`, `radio-group`.
- Pesan `auth_*` id/en.

**E2E dan tooling**
- E2E `tests/e2e/stack/auth-journey.e2e.ts`, dengan project Playwright `stack` (default `:8080`).
- `scripts/gen-jwt-key.mjs` dan `pnpm keys:dev`.

### Diubah

**go-kit**
- `service`: `MountAPI(api, *Deps) error`, gRPC dibuat sebelum router, dan `App.Commands` untuk subcommand tambahan.
- `httpx`: format `email` dan `uuid` divalidasi (sebelumnya menghasilkan 400 dari decoder, sekarang 422).

**Service lain**
- Ketujuh service lain hanya disesuaikan signature `mountAPI`-nya.

**Web**
- `session.svelte.ts`: memakai gateway HTTP, menambah `signIn` dan `setUser`, dan mencegah race dengan bootstrap.
- `SiteHeader` memakai `AccountMenu`.
- `vite.config.ts`: `envDir: '../..'` dan `server.host: '127.0.0.1'`.

**Infra dan konfigurasi**
- `compose.yaml`: env auth (mount `./secrets`, OAuth, `WEB_ORIGIN`, addr Notification) dan SMTP Notification.
- `.env.example` diperbarui.
- `.gitignore` menambah `secrets/`.
- Script `dev` dan `dev:docker` membuat kunci kalau belum ada.
- CI e2e menambah langkah pembuatan kunci.

**Dokumen**
- API.md: cookie `__Host-findme_rt`, `jti`, field register, rate limit, §4.14 sessions, error code baru, reason event.
- TDD §5.1, §5.3, §17.
- ERD kolom consent.
- TRACEABILITY dan TODO.

### Dihapus
- `anonymousGateway` (stub dari F3).
- Pesan `auth_login_unavailable_*`.

## Keputusan

**Dari precedence dokumen**
- Cookie refresh `__Host-findme_rt; Path=/; HttpOnly; Secure; SameSite=Strict` (ADR-0009 di atas API).
- Klaim `jti` wajib ada.
- bcrypt cost tepat 12.
- Rate limit 10/menit: login, register, dan forgot per IP di Auth; resend dan change-password per user.

**TTL token**
- Verifikasi email 24 jam (default baru).
- Reset password 30 menit.

**Kode error baru (API §15)**
- `401 INVALID_CREDENTIALS`.
- `403 ACCOUNT_UNAVAILABLE`.
- `422 TOKEN_INVALID`.
- Password saat ini yang salah → `422 VALIDATION_FAILED` dengan field `current_password` / `incorrect`.

**Pencabutan sesi**
- Reuse refresh token mencabut seluruh family (termasuk saat refresh konkuren; yang kalah memicu pencabutan).
- Reset password mencabut semua sesi.
- Change password mencabut semua sesi lain.

**Kontrak OAuth**
- Provider di path adalah enum kontrak, jadi provider yang tidak dikenal menghasilkan 422.
- Tes awal sempat mengharapkan 302; asersi itu disesuaikan dengan kontrak.

**Proyeksi kontak Notification**
- `user_registered.go` dipindah ke S4, karena tabel `recipient_contacts` milik S4. Sudah dicatat di TODO.

**Tombol OAuth**
- Tampil hanya kalau `VITE_FINDME_OAUTH_PROVIDERS` diisi saat build.

## Verifikasi
- `pnpm gen`: tidak ada drift. `pnpm lint`: 22/22. `pnpm typecheck`: 21/21. `pnpm test`: 21/21.
- `contracts lint:openapi` dan `validate:schemas` (6 schema) lulus. `buf lint` lulus.
- Integrasi (`TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration ./...`) lulus untuk `services/auth`, `services/notification`, dan `packages/go-kit`, termasuk refresh konkuren (hanya satu yang sukses) dan validasi event outbox terhadap skema.
- Integrasi 6 service lain tidak dijalankan; hanya unit test mereka (lewat `pnpm test`).
- Migrasi auth up → down → up lulus terhadap infra lokal.
- `docker compose build auth notification` lulus.
- Playwright `--project=stack`: 4/4 lulus (run terakhir). Run berturut-turut dalam satu menit gagal karena 429 dari rate limit per IP; ini sesuai desain.
- Playwright `chromium` dan `mobile`: 52/52 lulus.
- Dites manual: ya.
  - curl register lewat gateway: cookie benar, email masuk Mailpit, event `findme.user.registered.v1` terpublikasi di stream `FINDME_AUTH`.
  - `seed` dua kali (idempoten), login user seed, `admin create`.
  - Halaman `/account` dicek di browser.
- `pnpm dev:docker` penuh dengan web tidak dijalankan.
- Login OAuth Google/LinkedIn dengan kredensial asli tidak dijalankan.

## Review
Direview: diff `main...02dcd6d` dengan `/code-review xhigh` → NEEDS CHANGES (15 temuan).
Setelah review: ke-15 temuan diperbaiki di `54a5f9c`:
- logout mencoba ulang dengan token baru setelah 401;
- refresh bersamaan (kurang dari 10 detik) dijawab `409 REFRESH_IN_PROGRESS`, tanpa revoke dan tanpa mengubah cookie, lalu SPA mencoba ulang;
- rate limit per operasi lewat `x-rate-limit` dan `ratelimit.SpecMiddleware`;
- password di atas 72 byte → 422 `too_long`;
- user agent disanitasi;
- `VITE_FINDME_OAUTH_PROVIDERS` diteruskan sebagai build arg Docker;
- ganti password membatalkan link reset;
- email forgot dikirim di background;
- sign-up OAuth dengan email belum terverifikasi menerima email verifikasi;
- SMTP mengabaikan kegagalan QUIT setelah DATA;
- CHECK `lower(email)` dihapus;
- redirect OAuth menjaga locale;
- provider OAuth di kontrak menjadi string biasa, dan asersi tes 302 dikembalikan;
- client refresh di web dibuat sekali.

Kode final belum direview ulang. Verifikasi setelah perbaikan: gen bersih, lint/typecheck/test 21/21 hijau, integrasi auth/notification/go-kit lulus, Playwright 56/56 (UI dan stack), dan race refresh di stack nyata menghasilkan 200 + 409.

## Demo browser (Opus low)
- 12/12 alur lulus.
- 12 temuan UX diperbaiki:
  - pilihan bahasa mempertahankan query (`?token=`);
  - email mengikuti locale UI (`Accept-Language` dikirim oleh halaman auth);
  - form ganti password dikosongkan setelah sukses;
  - `/forgot-password` me-redirect user yang sudah login;
  - radio role punya nama aksesibel;
  - layout checkbox register tidak lompat;
  - link "Lupa kata sandi?" dipindah ke bawah error field;
  - "Perangkat ini" tampil paling atas;
  - revoke-all memakai dialog konfirmasi;
  - copy Forbidden memakai "kamu" dan judul tab dilokalkan;
  - istilah EN diseragamkan menjadi "Log in/out";
  - `goto` memakai `{ replace: true }`.
- Dugaan retry loop 401 tidak terbukti: log Auth hanya mencatat 7 refresh dengan status 401.
- Verifikasi: lint, typecheck, unit 90/90, Playwright 62/62 (termasuk `ui/auth-pages.e2e.ts` yang baru), email verifikasi dan reset berbahasa Indonesia di Mailpit, form ganti password terkosongkan (dicek di browser).

## Re-review browser (Opus low)
- Bagian A (11 perbaikan) dan bagian B (journey) lulus semua.
- Dua temuan baru, sudah diperbaiki:
  1. **Email verifikasi sekali hilang.**
     - Penyebab (dari log): SMTP ke `localhost:1025` yang di-resolve ke `::1` timeout saat HELO, lalu Auth menyerah setelah batas waktu gRPC 2 detik.
     - Perbaikan: semua email Auth dikirim di background dengan 3 percobaan (timeout 15 detik per percobaan, jeda `MailRetryDelay`), dan host SMTP dev diganti ke `127.0.0.1`.
  2. **Link di email English membuka UI Indonesia.** Perbaikan: link sekarang memakai prefix `/en`.
- Asersi tes `TestTC_AUTH_111_ForgotPassword` ikut diubah karena perilaku link berubah. Perubahan perilaku ini dicatat di API.md.
- Verifikasi: auth 90 tes dan integrasi postgres lulus; notification lulus; Playwright 62/62; cek langsung email id/en (subjek dan link sesuai locale).

## Batasan saat ini

**Kunci dan konfigurasi**
- Kunci JWT dev disimpan di `secrets/jwt-private.pem` dengan mode 0644. Khusus dev; produksi diatur di D1.
- `.env` lokal disalin dari `.env.example` di sesi ini (gitignored).

**Pengujian**
- E2E stack memakai beberapa endpoint yang dibatasi 10/menit per IP, jadi suite tidak bisa dijalankan dua kali dalam satu menit.

**Verifikasi token di service lain**
- Service selain Auth belum memakai `authjwt.SpecMiddleware`; itu dikerjakan oleh slice masing-masing.
- Pemeriksaan revoked-sid oleh service lain bersifat opsional.

**Halaman dan tampilan**
- Halaman `/account` ada di grup `(auth)` dan bisa diakses semua role; area pengaturan per role milik S2.
- `messages/{id,en}.json` ditulis ulang tanpa baris kosong pengelompokan.

## Next action
Minta izin owner untuk push `slice/S1-auth-sessions` dan membuka PR S1. Opsional: jalankan `/code-review` dulu.
