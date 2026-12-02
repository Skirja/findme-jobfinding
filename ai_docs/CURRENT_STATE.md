# Current State

**Diperbarui:** 2026-12-02 WIB (sesi 39, merge sweep U7, pemangkasan bundle, CI hijau)

## Sedang dikerjakan
- Seri U (FINDME Expressive, U1–U7) selesai dan di-merge (#35, #38–#44).
- 31 perbaikan visual dari pemindaian screenshot **sudah di-merge** ke `main` (sesi 39) setelah dipangkas: TC-UX-704 hijau, JS 903,42 / 903,7 KB.
- `main` sudah di-push dan **CI `46849111302` sukses**; dev native dan container dimatikan di akhir sesi.
- Berikutnya: Q3 yang tersisa (3 checkbox) dan Q4. TODO tidak diubah di sesi 39.

## Terakhir selesai
- **Sesi 39:**
  - `slice/U7-role-header-align` di-rebase ke `main` lalu fast-forward: 12 commit sweep (test merah, fix per area, seed, PageHeader, trim);
  - commit `perf(web): U7 compress the visual sweep back under the TC-UX-704 budget` (18 file: blok kondisional jadi ternary, helper URL admin/pencarian dipakai bersama);
  - TC-UX-704: JS 903,42 KB (batas 903,7), CSS 33,78 KB (batas 38,2);
  - perbaikan CI: `TC-ADMIN-711` tidak lagi terikat deadline 2 detik untuk halaman 12 MB, image web menjalankan `apk upgrade` (Trivy 0 finding), test help mem-mock `$app/state` agar `Meta.svelte` punya origin valid;
  - verifikasi: svelte-check 0 error, Vitest 1636/1636 (server 878 + browser 758), eslint + prettier bersih, Playwright `TC-UX-702` 6/6 di 320 px (publik, seeker, employer, talent, campus, admin), `go test -race ./...` admin dan golangci-lint bersih;
  - browser: landing, `/jobs`, detail lowongan, login, dasbor/profil/lamaran/tersimpan/pesan/notifikasi seeker, dasbor+analitik+reports+jobs+users admin, dasbor+billing+applicants+organisasi employer, percakapan chat — tanpa error konsol kecuali 401 refresh tamu yang diketahui;
  - rincian di `ai_docs/steps_done/39-u7-merge-bundle-trim.md`.
- **Sesi 38:**
  - fix logo top bar frame peran, TC-UX-204 (PR #44, `4ab4b46`);
  - galeri screenshot semua halaman;
  - 31 perbaikan visual di branch (belum di-merge).
  - Rincian di `ai_docs/steps_done/38-u7-logo-rail-visual-sweep.md`.
- **Kode tersentuh (sesi 38):** `apps/web/src/lib/components/shell/{TopAppBar.svelte,AppShell.svelte.test.ts}`.
- **U7 (sesi 37):** anggaran bundle owner (JS ≤ 903,7 KB, CSS ≤ 38,2 KB) di ADR-0036, proyek `mobile-320`, TC-UX-701..704, pemangkasan JS ke 903,6 KB, sweep audit, tabel penutupan 141 temuan (`ai_docs/ui-ux-audit-followup.md`: 139 fixed, 1 deferred, 1 owner), harness TC-SEC-206 `node:http`. E2E journeys 8/8, mobile-320 10/10, UI 372/372, vitals+security 34/34, stack 95/95. Rincian di `ai_docs/steps_done/37-u7-polish-audit.md`.
- **Kode tersentuh (U7):** `apps/web/src/lib/features/**`, `components/{shell,state,shape}`, `messages`, `static/favicon.svg`, `scripts/bundle-budget.test.mjs`, `tests/e2e/{playwright.config.ts,support/overflow.ts,stack/u7-*,ui/u7-*,journeys/*}`, `ai_docs/{adr/0036,design/*,ui-ux-audit-followup.md}`.
- **U6 (sesi 36):** target laporan admin di-resolve server (`target_label/ref/resolution`, H-11), pratinjau moderasi dengan isi lowongan (H-12), `actor_email` tersamar dan filter `admin_email`, campus tablist dan list-detail bukti, tabel admin padat dengan sheet, CMS dengan guard dan split button. E2E stack 95/95, journeys 8/8, UI 370/370. Rincian di `ai_docs/steps_done/36-u6-campus-admin.md`.
- **Kode tersentuh (U6):** `contracts/{openapi/admin,proto/findme/job/v1,proto/findme/user/v1}`, `services/{admin,job,user}`, `apps/web/src/lib/features/{campus,admin,cms}`, `compose.yaml`, `.env.example`, e2e `stack/u6-campus-admin`, `ui/u6-*`.
- **U5 (sesi 35):** dasbor employer, ATS list-detail/papan dengan konfirmasi status (H-02, H-08), editor lowongan bertahap dengan split button dan guard (H-09), FAB menu di bottom bar dan NavRail, talent, billing, organisasi; klien API mengirim body sebagai bytes. E2E stack 88/88, journeys 8/8, UI 300/300, vitals+security 34/34. Rincian di `ai_docs/steps_done/35-u5-employer-area.md`.
- **Kode tersentuh (U5):** `apps/web/src/lib/features/{jobs-manage,applications,talent,billing,organization}`, `components/shell/{Fab,FabMenu,NavRail}`, `lib/{nav.ts,api/client.ts}`, e2e `stack/u5-employer` dan journeys employer/seeker.
- **U4 (sesi 34):** dasbor seeker gamifikasi etis (ADR-0038, tier "Siap Melamar" hanya saran), `profile_completeness_items` dan metadata asesmen dari server, profil scrollspy, lamaran list-detail dan timeline, momen "Lamaran terkirim" on-demand, konfirmasi dan undo, timer asesmen, chat list-detail, notifikasi berbasis URL. E2E stack 80/80, journeys 8/8, UI 300/300; Lighthouse `/jobs` median 1 337 ms (satu run lewat 3 %). Rincian di `ai_docs/steps_done/34-u4-seeker-area.md`.
- **Kode tersentuh (U4):** `contracts/openapi/{user,ai}`, `services/{user,ai}`, `apps/web/src/lib/features/{profile,applications,assessments,ai,chat,notifications,saved,recommendations,auth}`, `components/{patterns,ui/dialog,ui/sheet}`, `routes/(app)/seeker/**`, e2e `stack/u4-seeker`.
- **U3 (sesi 33):** landing, `/jobs` list-detail `?selected`, detail lowongan (sticky CTA, `next` untuk tamu), auth split dan PasswordInput, "Cek email kamu", 404/500, pricing, blog, help. Gate LCP lulus: `/` 1,2 s, `/jobs` 1,2–1,3 s, detail 4,78 s. Rincian di `ai_docs/steps_done/33-u3-public-funnel.md`.
- **Kode tersentuh (U3):** `apps/web/src/routes/{(marketing),(public),(auth)}/**`, `lib/features/{auth,job-search,report,applications,saved,landing,blog,reviews}`, `lib/{session.svelte.ts,api/*,lazy.svelte.ts}`, `components/shell/{AppShell,splash}`, `static/splash.*`, `ui/{tooltip,skeleton,sonner}`, dan 19 spec e2e.
- **U2 (sesi 32):** AppShell, nav, url-state, unsaved guard, dan view transition. Rincian di `ai_docs/steps_done/32-u2-app-shell.md`.
- **Perbaikan e2e gate Q3 (sesi 31):** full `pnpm test:e2e` 200/200 di stack segar (`--workers=2`, Traefik 3000/1000).
  - Grafik analytics admin: sumbu di layer HTML LayerChart, label tick dengan background sendiri. Axe tidak bisa memutuskan kontras teks di atas `<svg>`.
  - Tes e2e: retry sampai cache pencarian 10 s kedaluwarsa (TC-Q1-ADMIN, TC-JOB-354); budget waktu sign-in keyboard-q3 600 s.
  - Kegagalan campus a11y dan TC-SEC-210/205/211 berasal dari image service basi (dibangun 2026-11-16 05:43, sebelum Q1–Q3 di-merge). Tidak perlu perubahan kode.
  - Rincian: `ai_docs/steps_done/31-q3-e2e-gate-fixes.md`.
- **Kode tersentuh (sesi 31):** `apps/web/src/lib/features/admin/AnalyticsChart.svelte`, `tests/e2e/{journeys/admin.journey,stack/saved-journey,stack/keyboard-q3}.e2e.ts`.
- **U1 (design system, ADR-0036):** token M3 Expressive di `layout.css`, primitive shadcn + tooltip/sheet/toggle-group/breadcrumb/select, MaterialShapes (build-time, `NOTICE`), `components/{shape,illustrations,state,patterns}`, glosarium "kamu", TC-UX-101..111 hijau. Rincian dan hasil verifikasi: `ai_docs/steps_done/30-u1-design-system.md`.
- **Kode tersentuh:** `apps/web/src/{routes/layout.css,lib/design,lib/components/**,lib/utils.ts,routes/+error.svelte}`, `apps/web/messages`, `apps/web/scripts/shapes`, 10 file fitur (warna token) + 4 halaman (Forbidden h1), literal e2e copy, `ai_docs/{SRS,TDD,TODO,TRACEABILITY,ui-ux-audit,glossary-id,adr/0036,design/*}`.
- **Q3 (gate performa dan aksesibilitas, ADR-0035 Proposed):**
  - k6 di `tests/perf/k6` (read/search/write/apply/ws/ai) lewat image `grafana/k6:2.3.0`, dataset perf (10k jobs, 50k applications), mint token, Lighthouse runner. Hasil di ADR-0035 *Results*.
  - Playwright `a11y-q3`, `keyboard-q3` (TC-NFR-302), project `vitals` `web-vitals-q3` (TC-NFR-807), Vitest `messages.test.ts` (TC-NFR-310), Go `TC-NFR-109` (tag `integration,perf`), `TC-NFR-410`, `TC-NFR-503`.
  - Fix produk: kontras token/komponen web, label-in-name language switcher, CLS, chat scroller fokus; Job: cache Valkey pencarian 10 s, lock baris job terakhir saat apply, singleflight apply.
- **Kode tersentuh:** `tests/perf/**`, `tests/e2e/stack/{a11y,a11y-q3,keyboard-q3,web-vitals-q3}*`, `tests/e2e/playwright.config.ts`, `apps/web/src/**` (kontras, layout, chat), `services/job/**` (search cache, apply), `infra/traefik/dynamic/routes.yml`, `compose.yaml`, `.env.example`.
- **Q2:** NFR-203/204/205/206/208/210/211/212/214/215 ✅ di tabel TC-SEC TRACEABILITY (ADR-0034, Proposed). Defect diperbaiki: Go 1.27.4 (GO-2026-6859), default 100 req/menit per user, CSP + header keamanan, access log Traefik tanpa path, Garage `RUST_LOG=warn`, magic bytes `s3x.Confirm`, build arg storage web wajib.
- **Kode tersentuh:** `packages/go-kit/{ratelimit,s3x}`, semua `go.mod`/Dockerfile (toolchain), `apps/web/{vite.config.ts,Dockerfile,src/app.html,src/hooks.client.ts,static/theme-init.js}`, Traefik, `compose.yaml`, `.github/workflows/ci.yml`, `.trivyignore`, `scripts/security-scan.mjs`, `tests/e2e/{stack/security,ui/security-csp.e2e.ts,playwright.config.ts}`, `ai_docs/{security-review.md,adr/0034-security-gate.md}`.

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

### User dan profil (S2)
- **Izin baca:** `seeker_profile:read` berarti role employer, campus, atau admin. Anonim 401, seeker 403, profil non-seeker 404.
- **Profil per role:**
  - dibuat oleh consumer `user-profile-bootstrap` (stream `FINDME_AUTH`) untuk semua role kecuali admin;
  - `profiles.role` disimpan;
  - sebelum event tiba: `404 PROFILE_NOT_FOUND`, dan web retry 5×.
- **Upload (ADR-0012):**
  - alur presign (`…/uploads`) → PUT ke Garage → confirm `object_key`;
  - tiket Redis `user:upload:<user_id>:<key>` berlaku 10 menit dan sekali pakai;
  - URL di-sign untuk `FINDME_S3_PUBLIC_ENDPOINT`;
  - CORS bucket media/resumes/video di-set oleh `garage-init` (`FINDME_S3_CORS_ORIGINS`);
  - `s3x.Config.PublicEndpoint` dan `s3x.Client.Get`;
  - respons memakai presigned GET 5 menit; DB hanya menyimpan object key.
- **Upload staging:**
  - presign ke `user/upload/<kind>/…`;
  - confirm memindahkan file ke `user/<kind>/…` (Copy) lalu `Take` tiket;
  - lifecycle Garage menghapus isi `user/upload/` setelah 1 hari;
  - URL untuk service lain di-sign dengan `PresignGetInternal`;
  - error storage sementara saat confirm tidak menghapus apa pun.
- **Parse gagal:** file yang tidak terbaca → `STORAGE_UNAVAILABLE`; parse lebih dari 30 detik (`Config.ParseTimeout`) → `TIMEOUT`.
- **gRPC resume primary:** `use_primary` tanpa resume → `FailedPrecondition`.
- **Sinkronisasi bahasa:** profil hanya diterapkan di URL tanpa prefix; `/en` eksplisit selalu menang.
- **Parse resume:** async in-process.
  - Worker `profile.RunParser`: kick + polling 30 detik, lease 2 menit, `SKIP LOCKED`, diterapkan atomik.
  - Kode gagal yang aman: `NO_TEXT`, `UNREADABLE`.
  - Hasil diterapkan: skill master yang cocok (level beginner), serta pengalaman dan pendidikan yang punya tanggal mulai dan belum ada. Nama dan email tidak.
  - PDF lewat `ledongthuc/pdf` (`Page.Content`, glyph dikelompokkan per baris); DOCX lewat stdlib.
- **Completeness (SRS FR-203):** nama 10, headline 10, bio 10, telepon 5, lokasi (kota + provinsi) 5, avatar 10, pendidikan 15, pengalaman 10, skill ≥3 15, resume 10. Dihitung ulang di setiap transaksi mutasi.
- **Event `findme.user.skill_profile_updated.v1`:** `{user_id, profile_version, skill_ids, verified_skill_ids}` berisi set lengkap. `profiles.profile_version` naik setiap kali skill berubah.
- **Batas:** list maksimal 50 per jenis dan video maksimal 5 (`422 LIMIT_REACHED`). List tidak dipaginasi; `/users/skills` dipaginasi per halaman.
- **Kode error:** `PROFILE_NOT_FOUND` 404, `UPLOAD_NOT_FOUND` 422, `LIMIT_REACHED` 422, `PARSE_NOT_RETRYABLE` 409, `INVALID_FILE` 422.
- **Kontrak dan codegen:**
  - user `oapi-codegen.yaml` memakai `nullable-type: true` (`oapi-codegen/nullable`). Field nullable di respons harus selalu di-set eksplisit;
  - schema enum `UiLanguage` sengaja tidak dinamai `Language`, karena bentrok dengan konstanta `SkillCategory`.
- **ERD:** `experiences.company_name`, `resumes.checksum_sha256`, `resumes.updated_at`.
- **Primary resume:** resume pertama otomatis menjadi primary. Kalau primary dihapus, resume terbaru menjadi primary. Profile row lock menserialisasi semua mutasi.
- **gRPC User:**
  - allowlist `GetUserProfile`: job, ai · `GetApplicationResume`: job · `GetResumeForAnalysis`: ai;
  - resume milik orang lain atau yang tidak ada → `PermissionDenied`.
- **Web:**
  - fitur di `#lib/features/profile`; `EntryList` adalah section list generik dengan dialog;
  - select memakai `<select>` native dengan `selectClass`;
  - link eksternal diberi `rel="external …"` (aturan eslint no-navigation-without-resolve);
  - sinkronisasi bahasa (FR-1202): `saveLanguagePreference` di switcher, `applyProfileLanguage` di root layout (sekali per user kalau localStorage belum punya pilihan);
  - list resume dipolling 2 detik selama ada yang pending; setelah parse selesai, query profil lain di-invalidate.

### Organisasi (S3)
- **Tipe dan keanggotaan:**
  - employer hanya untuk company, campus hanya untuk campus;
  - seeker/admin → 403 `ROLE_NOT_ALLOWED`;
  - satu organisasi per user (UNIQUE `organization_members.user_id`);
  - tanpa organisasi → 404 `ORGANIZATION_NOT_FOUND` (web menampilkan wizard).
- **Role (SRS FR-226):**
  - company `owner/hr/recruiter`, campus `owner/campus_admin/staff`;
  - pengelola: owner + hr (company), owner + campus_admin (campus). Bukan pengelola → 403 `FORBIDDEN`;
  - owner tidak bisa dihapus → 409 `INVALID_STATE`;
  - hanya owner yang mengajukan verifikasi (`unverified`/`rejected` → `pending`).
- **Undangan:**
  - tabel `job.organization_invitations`; token base64url 32 byte, disimpan sebagai hash SHA-256, 7 hari, sekali pakai;
  - undang ulang mencabut undangan lama yang masih terbuka;
  - link `{WEB_ORIGIN}[/en]/invitations/accept?token=`;
  - token = bukti alamat (JWT tidak membawa email);
  - accept butuh role sesuai tipe dan akun belum tergabung → 409 `DUPLICATE_RESOURCE`;
  - token buruk → 422 `INVITE_INVALID`.
- **Email undangan:**
  - Notification `TEMPLATE_MEMBER_INVITE`, variabel wajib `link` dan `organization_name`;
  - dikirim di background 3× dengan idempotency `org-invite:<hash>`;
  - bahasa mengikuti `Accept-Language` (web memakai `mailLocaleHeaders`).
- **Slug:** dibuat dari nama (`domain.Slugify`), ditambah `-n` kalau bentrok, lalu tidak berubah. Rute publik `GET /organizations/by-slug/{slug}` (`security: []`).
- **Upload:**
  - staging `job/upload/<kind>/`, final `job/<kind>/` di `findme-media`;
  - tiket Redis `job:upload:<user>:<key>`;
  - logo 2 MB, foto 5 MB, maksimal 10 foto (422 `LIMIT_REACHED`), dicek ulang saat confirm;
  - garage-init men-expire `job/upload/`.
- **Data:**
  - `photos` berupa JSONB `[{id,key}]`, `benefits` JSONB `[]`, `culture`/`academic_metadata` JSONB nullable;
  - CHECK `organizations_campus_fields` / `organizations_company_fields`.
- **Profil publik:**
  - hanya `verified: bool` (status, note, dan anggota tidak publik);
  - `active_jobs` diisi mulai S6/S7;
  - JSON-LD lewat `$effect` + `textContent` (tanpa `{@html}`).
- **gRPC Job:** allowlist `GetOrganizationSummaries`: chat · `GetOrganizationBillingInfo`: payment (billing contact = owner). RPC admin didefinisikan dan diimplementasikan di S17.
- **Kode error baru (API §15):** `ORGANIZATION_NOT_FOUND` 404, `INVALID_STATE` 409, `INVITE_INVALID` 422.
- **Hasil perbaikan review S3:**
  - accept mengunci organisasi lalu undangan;
  - membership di org soft-deleted dibuang sebelum create/accept;
  - field satu baris menolak karakter kontrol;
  - `domain.Normalize` (teks kosong → null);
  - request verifikasi menghapus `verification_note`;
  - maksimal 50 undangan terbuka per organisasi (`LIMIT_REACHED`);
  - error mail permanen tidak dicoba ulang (`organization.ErrPermanent`).
- **go-kit/uploadticket:** store tiket upload generik (`Redis[T]`, `Memory[T]`, `T` mengimplementasikan `TicketOwner`/`TicketKey`), dipakai User (`user:upload:`) dan Job (`job:upload:`).
- **Validator go-kit:** field wajib yang hilang dilaporkan dengan nama properti.
- **Urutan status (API §1.5):** validasi skema dijalankan sebelum auth, jadi request anonim yang tidak valid → 400/422; yang valid → 401.
- **Web:**
  - `#lib/forms/submit.ts` (`submitError` dengan mapper per fitur);
  - `accountCacheGuard` di root layout membersihkan cache query saat akun berganti atau logout.

### Notification (S4)
- **Preferensi (FR-907):**
  - `email_notifications` adalah saklar master email event;
  - toggle tipe yang mati menahan in-app **dan** email;
  - `payment` dan `organization_verified` tanpa toggle;
  - tanpa baris berarti semua toggle `true`.
- **API:**
  - list berbasis page (`page`, `per_page` ≤ 100); `meta` = PageMeta + `unread_count` (global);
  - `POST …/read` mengembalikan notifikasi; `read-all` mengembalikan `{updated}`;
  - `DELETE` adalah hard delete; notifikasi milik user lain → 404;
  - PATCH preferensi dibatasi 30/menit per user.
- **Dispatch:**
  - consumer → preferensi → baris in-app + `email_logs` `queued`, dalam transaksi consumer (idempoten lewat `processed_events`);
  - `notify.Service.Dispatch(ctx, tx, Request)` adalah titik masuk untuk consumer slice berikutnya;
  - satu file consumer per event di `transport/events/`.
- **Consumer:**
  - `notification-contacts` di `FINDME_AUTH` (registered + deleted dalam satu durable supaya berurutan);
  - `notification-organization-verification` di `FINDME_JOB`;
  - start di-retry (1 s menggandakan sampai 30 s) hanya untuk stream yang belum ada, timeout, dan no-responders.
- **Email worker:**
  - poll 5 detik, lease 2 menit, `SKIP LOCKED`, send timeout 30 detik;
  - backoff 30 detik / 2 menit / 10 menit, maksimal 4 attempt; error 4xx (bukan 429) permanen;
  - penulisan status memakai context terlepas (5 detik); shutdown saat send mengembalikan email tanpa memakai attempt;
  - error disimpan sebagai UTF-8 valid, maksimal 1000 byte; di log, alamat email dimask (`mail.MaskAddresses`).
- **Adapter:**
  - Brevo (`POST /v3/smtp/email`, header `api-key`) kalau `FINDME_NOTIFICATION_BREVO_API_KEY` diisi, selain itu SMTP;
  - `SendTransactionalEmail` memakai adapter yang sama dan menulis `email_logs` tanpa link.
- **Template:**
  - semua di `internal/app/mail` (event: `templates.go`, bilingual; transaksional: `transactional.go`, id/en);
  - baris yang placeholder-nya kosong dihilangkan.
- **In-app:** title/body disimpan dalam bahasa Indonesia, plus `data.kind` (`welcome`, `organization_verified`, `organization_rejected`) yang dirender web sesuai bahasa UI.
- **Erasure (`user.deleted`):** hapus notifikasi, kontak, dan preferensi, gagalkan email yang masih queued ke kontak itu, lalu catat tombstone `erased_users` (30 hari). `OnUserRegistered` dan `Dispatch` mengabaikan user yang ada di tombstone. `MarkEmailSent` juga menerima baris `failed`.
- **Retensi:** purge per jam (notifikasi 180 hari, email log 90 hari).
- **ERD:**
  - tambahan `email_logs.attempt_count`, `next_attempt_at`;
  - tabel `erased_users` (ERD §11.5);
  - index `idx_email_logs_due`, `idx_notifications_created_at`.
- **Env:**
  - `FINDME_NOTIFICATION_BREVO_API_KEY/_BASE_URL`;
  - notification kini wajib `FINDME_WEB_ORIGIN` dan `FINDME_JWKS_URL`.
- **Web:**
  - route bersama `/notifications` dan `/notifications/preferences` di grup `(auth)`;
  - bell di `SiteHeader` dengan query key per user;
  - polling 30 detik + saat fokus; lonceng polling 3 detik selama 30 detik pertama setelah sign-in/registrasi (tidak saat bootstrap halaman); jumlah unread diumumkan lewat `role=status`;
  - halaman di-clamp ke `total_pages` lewat `$effect`;
  - placeholder hanya dipakai untuk pindah halaman di filter yang sama.
- **`#lib/nav.ts`:**
  - `localized()` mengembalikan `LocalizedPath` (`'/(marketing)'`), karena union `Path` di atas ~24 route membuat `resolve()` gagal typecheck;
  - path runtime pakai `as LocalizedPath`, bukan `as Path`.
- **`account-cache`:**
  - guard memanggil `forgetAccount(client, signedIn)`;
  - saat sign-out: `clear()`;
  - saat ganti akun: hapus query inaktif, reset dan refetch query aktif (observer yang tetap ter-mount tidak terlepas).

### Payment (S5) — owner decisions 2026-11-10 (API §8)

**Scope dan otorisasi**
- **Organisasi pemanggil** dari Job `GetMemberOrganization`:
  - `can_manage` = billing permission (owner/hr);
  - role selain employer → 403 `ROLE_NOT_ALLOWED`;
  - tanpa org → 404 `ORGANIZATION_NOT_FOUND`;
  - bukan manager → 403 `FORBIDDEN`. Pengecualian: `GET /payment/subscription` boleh semua anggota.
- **Campus partnership** (slug `campus-partnership`, dari migrasi): di-provision lazy saat Reserve atau Entitlements tidak menemukan langganan live, lewat `GetOrganizationBillingInfo`. Unlimited, `end_date` NULL.

**Langganan dan periode**
- **Satu langganan live per org:** partial unique index `idx_subscriptions_org_active`.
- **Penggantian plan:** capture mengganti plan live → emit `subscription.expired` dengan `reason=replaced` (Notification tidak mengirim apa pun).
- **Cancel** langsung berakhir, tanpa refund, `reason=cancelled`.
- **Expiry scheduler:** `reason=expired`.
- **`end_date` eksklusif:** `end = start + duration_days`. UI dan email menampilkan "berlaku sampai" `end − 1` hari (`lastValidDay`).
- **Trial:**
  - wujudnya subscription aktif dari plan pilihan, 14 hari, 3 post;
  - `free_trials.subscription_id`; status API `trial`; `meta.trial_available`;
  - ditolak saat ada plan berbayar live (409 `INVALID_STATE`) atau sudah pernah dipakai (409 `DUPLICATE_RESOURCE`).
- **Current subscription:** yang live, kalau tidak ada yang terakhir berakhir. Pending dan yang tidak pernah aktif (`activated_at` NULL) tidak dihitung.

**Checkout dan idempotency**
- **Reference** = nomor invoice `INV-<tahun>-<6 digit>` (`invoice_number_seq`).
- **Return URL:** `{WEB_ORIGIN}/employer/billing/result?invoice_id=`.
- **Idempotency** (`idempotency_records`, key ≤255):
  - plan dicek setelah klaim, jadi replay tetap jalan;
  - penolakan pasti → invoice failed, sub/purchase cancelled, replay 502;
  - ambigu → `reconciling`, tidak pernah di-retry, diselesaikan webhook;
  - key yang sedang dipakai → 409 `INVALID_STATE`;
  - `in_flight` lebih dari 5 menit → `reconciling`;
  - purge 30 hari.
- **Idempotency-Key** hanya untuk `subscribe` dan `post-purchases` (tafsir ADR-0015, tercatat di API).

**Webhook** (`/webhooks/xendit`, `x-defer-validation`)
- **Urutan:** cek token constant-time (401 tanpa jejak) → hash raw body → validasi.
- **Hasil per kasus:**
  - reference tidak dikenal → 404;
  - mismatch → 422 (receipt `rejected`, replay menjawab sama);
  - `webhook-id` sama dengan hash beda → 409 `WEBHOOK_REPLAY_CONFLICT`.
- **Status invoice:**
  - `paid` terminal; failure/expiry untuk invoice paid = no-op;
  - failure → `failed`, expiry → `void`; capture mempromosikan invoice failed atau void.
- **Kasus khusus:**
  - capture untuk org yang hilang tetap dicatat tanpa event;
  - pembayaran kedua dicatat dan diberi log warn.
- **Rute kembar** `/api/v1/webhooks/xendit` di-override menjadi 404.

**Entitlement**
- **Lock:** advisory lock per org (`LockOrganization`) untuk reserve, settle, activate, trial, dan cancel.
- **Hold:** memotong `posts_used` (subscription dulu, lalu kredit tertua); release dan expiry mengembalikannya. TTL 10 menit, sweeper tiap menit.
- **Ledger** `entitlement_reservation_requests`:
  - generation basi atau state salah → `FailedPrecondition`;
  - key dipakai ulang → `AlreadyExists`;
  - kuota habis → `ResourceExhausted`.

**Scheduler dan Notification**
- **Scheduler** jalan saat start lalu tiap jam:
  - reminder sekali per subscription (`expiry_reminder_sent_at`, window H-1..H-7);
  - expiry; org yang hilang diselesaikan tanpa event.
- **Event:**
  - `payment.completed`: `{…, purpose, plan_name, quantity, paid_at}`;
  - `subscription.expiring`: `{…, plan_name, trial, end_date}`;
  - `subscription.expired`: `{…, plan_name, trial, reason, expired_at}`.
- **Notification:** durable `notification-payment` (FINDME_PAYMENT); `data.kind` `payment_completed`, `subscription_expiring`, `subscription_expired`; email dari `app/mail/templates.go`.

**Config dan seed**
- **Env:**
  - `PAYMENT_PROVIDER=stub|xendit` (nama dari ADR);
  - `FINDME_PAYMENT_XENDIT_{SECRET_KEY,CALLBACK_TOKEN,BASE_URL,CHANNEL_CODE=DANA}`;
  - `FINDME_PAYMENT_POST_CREDIT_PRICE_IDR=99000`;
  - Payment kini wajib `FINDME_JWKS_URL`, `FINDME_JOB_GRPC_ADDR`, `FINDME_WEB_ORIGIN`, `FINDME_PAYMENT_SERVICE_TOKEN`.
- **Stub:** checkout URL = halaman hasil; webhook disimulasikan dengan token dev `dev-xendit-callback-token`. `payment_request_id` = `pr-stub-<INV>`.
- **Xendit:** 4xx = ditolak, kecuali 409; 409, 5xx, timeout, atau tanpa action web = ambigu.
- **Plan publik** Starter/Pro/Enterprise hanya di `seeds/S5.sql` (dev); di produksi lewat admin (S18).
- **Web:**
  - fitur plan dibangun dari flag (i18n);
  - satu Idempotency-Key per niat (dipakai ulang saat retry plan atau jumlah yang sama);
  - `safeCheckoutUrl` hanya http(s);
  - halaman hasil polling 2 detik selama maksimal 2 menit;
  - tombol Berlangganan disembunyikan untuk plan yang sedang aktif;
  - trial perlu dialog konfirmasi.
- **go-kit:** `httpx.DeferredValidator` dan extension `x-defer-validation`.

### Job posting (S6) — owner delegated 2026-11-10 (API §6.8.1)
- **Siapa yang boleh:**
  - semua anggota organisasi mengelola lowongan;
  - admin hanya boleh `GET /jobs/{id}`;
  - lowongan org lain → 404.
- **Error:**
  - `403 ENTITLEMENT_REQUIRED` (kode baru, kuota habis);
  - Payment/User tak terjangkau → `503 SERVICE_UNAVAILABLE` (tidak ada yang berubah);
  - flag premium tanpa fitur plan → `403 FORBIDDEN`.
- **Publish:**
  - kunci baris job selama Reserve;
  - commit di-retry di background 6× dengan delay berlipat;
  - `Service.Run` men-drain retry saat shutdown; commit setelah drain dijalankan inline.
- **Entitlement:** dibaca fresh saat flag premium dinyalakan/di-publish dan untuk `/jobs/entitlements`; tidak ada cache 60 detik.
- **Skill:**
  - ID dicek fresh lewat User `GetSkills` (≤100 ID, caller Job);
  - nama di-cache 10 menit untuk tampilan;
  - yang tak ter-resolve tampil `name: null`, ID tetap disimpan.
- **FR-310:** trim lalu judul ≥5 dan deskripsi ≥50; deadline tidak boleh sebelum hari ini (Asia/Jakarta), dicek saat diisi dan saat publish. Kode field `too_short`, `past_date`.
- **Lifecycle:**
  - draft/active bisa diedit; closed/expired read-only (409);
  - soft delete di status apa pun;
  - slug `<judul>-<slug org>[-n]` tidak berubah setelah dibuat;
  - sweep per jam: active yang lewat deadline → expired.
- **Visibility:** org campus hanya `campus_only` untuk dirinya sendiri; company boleh ke kampus mana pun yang hidup. Editor employer hanya publik; UI campus menyusul di S10.
- **Pencarian (ADR-0014):** `search_vector` A judul, B requirements, C deskripsi; ERD §14.3 sudah dikoreksi.
- **Data:**
  - kategori = master data di migrasi (nama Inggris);
  - skill disimpan sebagai JSONB ID;
  - `posted.v1` + `audience_organization_id`;
  - timestamp dipotong ke µs.
- **Bacaan active:** `ListActiveJobs` dan `active_jobs` publik mengecualikan org yang sudah dihapus dan job yang `rejected`.
- **Consumer:** durable `job-plan-changes` (FINDME_PAYMENT, `subscription.expired`) → `ApplyPlanChange` membaca ulang entitlement.
- **Env:** Job sekarang wajib `FINDME_PAYMENT_GRPC_ADDR` dan `FINDME_USER_GRPC_ADDR`; timeout RPC 2 detik.
- **Web:**
  - deskripsi berupa plain text (paragraf + bullet `- `), dirender sebagai teks;
  - `listErrors()` dipakai untuk error array superforms (server menaruh `string[]`, klien menaruh `_errors`);
  - query entitlements hanya jalan saat dialog terbuka.

### Job search dan SEO (S7) — owner delegated 2026-11-10 (ADR-0019, API §6.4.1)
- **Searchable** = active, public, tidak deleted/rejected, org hidup, deadline belum lewat. Aturan yang sama dipakai sitemap jobs.
- **Detail:** closed/expired tetap 200 (banner, noindex, `validThrough`). Lainnya 404.
- **campus_only:** dilisting dan dibuka mulai S10.
- **Auth opsional** (`security: [{}, bearerAuth]`): token tidak valid/dicabut → anonim; kedaluwarsa → `401 TOKEN_EXPIRED`.
- **Keyword:** union FTS + trigram (judul, nama org), threshold 0.5 via `SetSearchThreshold` per transaksi.
- **Urutan:** sponsored, featured, lalu sort (relevance tanpa `q` → posted).
- **Paginasi:** page-based, maksimal 100; skema dilanggar → 422. Total dari `count(*) OVER ()`.
- **Gaji:** filter dan sort hanya untuk IDR.
- **View:** dedup Valkey `job:view:*` (25 jam, viewer di-hash); kalau AddView gagal → `Forget`.
- **Web:** filter di URL (zod mirror, nilai invalid dibuang). Canonical `/jobs` untuk pencarian terfilter; `/jobs?page=n` untuk listing polos.

### Applications (S8) — agent decided 2026-11-10 (ADR-0020, Proposed)
- **Snapshot:** salinan milik Job di `findme-resumes/job/applications/<application_id>` (unduh `download_url` User, cek SHA-256 + magic byte, `s3x.Put`). `resume_url` = `/api/v1/applications/{id}/resume` → JSON `{url, expires_at}`.
- **Apply:** hanya seeker, ke lowongan di public set S7; `campus_only` menyusul S10. Cek lamaran lama dulu (replay/409), baru status lowongan. Baris job dikunci `FOR NO KEY UPDATE` (bukan FOR SHARE: deadlock saat increment `application_count`).
- **Idempotency-Key** opsional: kolom `idempotency_key` + `idempotency_request_hash`; key + body sama → replay 201, body beda → 409 `IDEMPOTENCY_KEY_REUSED`.
- **Rate limit:** apply dan quick apply 10/menit masing-masing; `x-rate-limit.code` → 429 `APPLICATION_LIMIT_REACHED`.
- **Status:** maju (boleh lompat), `rejected` dari status terbuka, `offered`/`rejected` final, lainnya 409 `INVALID_STATE`; tanpa `note`. Bulk all-or-nothing 1–100 (`application_ids[i]` di errors).
- **Siapa:** semua anggota organisasi (employer/campus) melihat dan mengubah pelamar; analytics hanya role employer + fitur plan `analytics` (izin di-cache 60 s, penolakan tidak).
- **Pelamar:** data tampilan dari `GetUserProfile` per baris (maks 50/halaman, 10 paralel); filter/sort di SQL pada `applicant_search_projection` (LEFT JOIN).
- **Sweeper:** `applications.Service.Run` tiap jam menghapus salinan `job/applications/` > 1 jam yang tidak dirujuk lamaran.
- **Proyeksi:** durable `job-applicant-projection` di `FINDME_USER`, ditulis di transaksi consumer (`ApplicationStore.Bind`).
- **Event:** submitted/status_changed membawa `job_title`, `organization_name` (+ `organization_owner_user_id`); Notification durable `notification-applications`; email hanya untuk perubahan status.
- **Web:** `GET /applications?job_id=` untuk state "sudah melamar"; key idempotensi via `newIdempotencyKey()` (fallback non-secure context); panjang cover letter dihitung per code point; timeline tidak mengklaim tahap di antara submitted dan status sekarang.

### Saved jobs dan alerts (S9) — agent decided 2026-11-11 (ADR-0021, Proposed)
- `filter_params` = filter `GET /jobs` (array untuk multi-select); sort/page tidak disimpan.
- Matching SQL mencerminkan WHERE clause S7 (`queries/alerts.sql`, dua salinan: instant dan digest) — ubah keduanya bersama search.sql.
- Dedup lewat `job_alerts.jobs_snapshot @>` + GIN; satu lowongan tidak pernah di-alert dua kali ke pencarian yang sama. Matcher instant mengunci baris pencarian (`FOR UPDATE OF s`), digest `FOR UPDATE SKIP LOCKED`.
- Subjek email `job_alert` menyebut lowongan pertama (`headline_id`/`headline_en`); `mail.Subject(name, data)` mengisi placeholder subjek.
- Event alert membawa `saved_search_name` dan `jobs` (`id`, `slug` berpola slug, `title`, `organization_name`).
- `is_saved` di `JobListItem`/`JobDetail`; lookup gagal → `false`, bukan 500.
- Save hanya untuk lowongan berhalaman publik (active/closed/expired); `201` baru, `200` sudah ada; unsave selalu `200`. Maks 20 pencarian (`422 LIMIT_REACHED`). `alert_frequency` default `off`.
- Digest: kandidat diposting setelah pencarian dibuat dan dalam 90 hari, maks 20 per alert; pencarian tanpa match tetap due; kegagalan satu pencarian di-log dan dilewati. `campus_only` belum di-alert (S10).

### Campus (S10) — agent decided 2026-11-11 (ADR-0022, Proposed)
- User → Job gRPC: `GetOrganizationSummaries` (kampus ada, tipe campus, nama, `verified`) dan `GetMemberOrganization` (kampus si staf). Env user: `FINDME_JOB_GRPC_ADDR`, `FINDME_USER_SERVICE_TOKEN`; caller token `user` di `FINDME_JOB_GRPC_CALLER_TOKENS`.
- Bukti wajib (JPG/PNG/WebP/PDF ≤5MB); email akademik opsional. Satu request pending/verified per kampus (partial unique index), maks 10 per seeker; request ditolak dengan NIM sama dibuka ulang dan diberi tanggal baru.
- Setiap anggota kampus (owner/campus_admin/staff) memutuskan request `pending` sekali; alasan tolak 5–500 karakter; verifikasi final (tanpa revoke).
- `CheckCampusAudienceAccess` mengembalikan `verified_organization_ids` (satu panggilan per search seeker). RPC kedua bernama `ListCampusStudentIDs` (keyset user id, page ≤1000).
- Search/detail/apply/save: `campus_only` hanya untuk seeker yang diverifikasi kampus audiens; lainnya `404`. User down: search → publik saja, detail/apply/save → `503`. Similar jobs, sitemap, alert, AI tetap publik.
- Audiens lowongan (visibility/kampus) hanya bisa diubah saat draft (`422` field `visibility`).
- Stats: `internship.total` = mahasiswa yang melamar magang, `active` = punya lamaran magang `offered`; `completed`/`dropped_out` `null`.
- Badge membawa `campus_verified`; kampus yang belum diverifikasi admin → badge muted "Mahasiswa · X (kampus belum terverifikasi)". Nama kampus di-cache 10 menit di User.
- Seed dijalankan berurutan per nomor slice (`compareSeedNames` di go-kit).

### Chat (S11) — agent decided 2026-11-11 (ADR-0023, Proposed)
- Percakapan selalu seeker ↔ employer; employer wajib anggota company (`404 ORGANIZATION_NOT_FOUND` / `422 invalid_recipient`); `organization_id` disimpan saat dibuat; `job_id` harus milik company itu (`422 job_id not_found`). Pasangan + job yang sama → `200` (ada) / `201` (baru).
- Peserta lain → `404` di semua endpoint; presence hanya diri sendiri/partner.
- List cursor (`limit` 20, maks 100) + `status` (default `active`); riwayat pesan cursor (50), terbaru dulu; cursor = base64url `{t,i}`.
- Status bersama: arsip dibuka lagi oleh pesan baru; blokir final (`409 INVALID_STATE`, frame `error`).
- Konten 1–2000 karakter setelah trim, tanpa kontrol selain LF/CR/tab. Lampiran `findme-chat` `chat/upload/<user>/<id>` → `chat/attachments/<conv>/<id>`, tiket `chat:upload:`, JPG/PNG/WebP/PDF/DOCX ≤5 MB, content type hasil sniff.
- Tiket WS `chat:ws_ticket:<sha256>` SET NX EX 30 → GETDEL; origin allowlist `FINDME_WEB_ORIGIN` + `FINDME_CHAT_ALLOWED_ORIGINS` (dev: `http://localhost:5173`). Handshake: tiket salah/dipakai/kedaluwarsa/sesi dicabut → 401, origin → 403.
- Socket: maks 15 menit lalu close 4001; revoke → `chat:control` → 4001; diam 3 menit → putus; tiap frame cek `auth:revoked_sid`. Fan-out `chat:user:<id>`. Gateway mengagregasi presence per user (online kalau ada tab terlihat).
- Presence Valkey `chat:presence:<id>` TTL 30 s; ping klien 15 s dengan `status`; tabel `chat.presence` ditulis saat disconnect dan tiap menit.
- Email unread: sweep tiap menit, pesan unread ≥1 jam dan <24 jam, satu event per percakapan+penerima per burst sampai dibaca (`messages.unread_notified_at`, NOT EXISTS sibling notified). Event membawa `sender_name` (nullable) dan `sent_at`.
- Rate limit per user: ticket 30, create 20, kirim 60 (frame WS berbagi bucket `chat:sendMessage:u:<id>`), attachments 20 per menit.
- Display data User/Org/Job di-cache Valkey 10 menit (`chat:cache:*`); create butuh User/Job (`503` kalau down), read menampilkan nama `null`.
- gRPC Chat dibuka eager (`Connect()`) saat start agar RPC pertama tidak habis waktu di dial.
- Web: satu route bersama `/messages`; `ChatProvider` di layout membuat `ChatLive` (socket + penerapan frame ke cache TanStack); fallback REST + polling 5 s saat socket tidak `open`; tiket 401/403 → socket berhenti.

### AI (S12) — agent decided 2026-11-12 (ADR-0024, Proposed)
- Klien LLM `adapter/llm`: OpenAI-compatible di `net/http` (`/chat/completions`, `response_format: json_schema` strict), timeout per percobaan `FINDME_AI_TIMEOUT` (30s, tidak di-retry), 429/5xx/jaringan retry 3× (500ms/1s), body ≤1 MiB, `FINDME_AI_MAX_OUTPUT_TOKENS` 2000. `Generator`: validasi JSON Schema (santhosh-tekuri), 1× retry dengan catatan error, cache Valkey `ai:llm:<sha256>` 24 jam.
- `AI_PROVIDER` **wajib** (`stub|openai`); compose dev dan `.env.example` memakai `stub`. Stub deterministik: katalog peran (frontend, backend, data, mobile, design, marketing, devops, fullstack, umum).
- Error: timeout/overload/User/storage → `503 SERVICE_UNAVAILABLE` + `Retry-After: 30`; provider 4xx atau JSON invalid 2× → `502 AI_SERVICE_ERROR`; bukan seeker → `403 ROLE_NOT_ALLOWED`; resume/riwayat orang lain → `404`; file tanpa teks → `422` field `resume_id` code `unreadable`.
- Analyzer: `GetResumeForAnalysis` → unduh presigned (≤5MB, 15s) → cek SHA-256 (beda → 503) + magic byte → ekstraksi (PDF ledongthuc, DOCX stdlib; disalin dari parser User) → teks ≤12.000 karakter ke LLM.
- Skor ATS (`app/resume/score.go`): keyword 40 (keyword LLM ≤20 ∪ skill profil, ≤30, dicek di teks dengan batas kata; `+`/`#` setelahnya bukan batas), section 25 (kontak + 4 heading ID/EN, sendiri atau "Heading: isi"), format 20 (−4 per isu: tanpa email, tanpa telepon `+`/`0`/`62` 9–15 digit satu baris, tanpa bullet, huruf kapital ≥30%, tanggal nama bulan bercampur angka), panjang 15 (250–900 kata). Saran: deterministik + ≤8 LLM, urut severity, ≤12.
- Teks bebas mengikuti `Accept-Language` (`en` atau Indonesia); kolom `language` di kedua tabel. Profil skill gagal dibaca → analyzer tetap jalan; career guide → 503.
- Career guide: role 2–100 karakter (spasi diringkas, tanpa kontrol); gap = skill wajib LLM yang tidak ada di profil; langkah 1–8, resource http(s) unik per daftar. Skill gap tidak disimpan; `target_job_id` ditunda.
- Riwayat page-based (`per_page` ≤50, default 10), endpoint detail. `resume_analyses` menyimpan `resume_file_name` + `resume_checksum_sha256` + `score_breakdown` (bukan object key).
- Rate limit per user: analyze 10, career guide 10, skill gap 20 per menit.
- Web: `?analysis=` / `?path=` di URL (replaceState); tanpa param tampil hasil terbaru (query halaman 1 terpisah dari halaman riwayat).

### AI recommendations (S13) — agent decided 2026-11-12 (ADR-0025, Proposed)
- Skor rule (`app/recommend/score.go`): skill 45 (wajib ×2, nice ×1, per id; skill di dua daftar dihitung sekali; job tanpa skill 22.5), pengalaman 20 (level 10/5/0 + tahun 10, overlap dihitung sekali), lokasi 15 (remote 15 kalau preferensi remote, else 10; kota 15, provinsi 10, profil tanpa lokasi 5), tipe 10/5/0, gaji 5/2.5/0, pendidikan 5/2/0 (kata ≥4 huruf, kata generik diabaikan).
- Semantic assist: prompt `job_match` tanpa bahasa untuk 20 teratas, 0.8×rule + 0.2×relevance, deadline 10 dtk, gagal → rule. Stub deterministik (30 + 15/term, maks 95).
- Cache: ≤50 baris (skor >0), `recommendation_runs` (profile hash, `invalidated_at`). Regenerasi lazy hanya di halaman pertama (tanpa cursor). Upsert run mempertahankan `invalidated_at` yang lebih baru dari awal regenerasi. Id baris stabil per (user, job); dismissed tidak pernah ditimpa; dismissal dihapus hanya kalau scan tidak terpotong (<2000) tidak memuat job-nya.
- Liveness saat baca: `GetJobSummaries` + `GetApplications`, baris mati dihapus. User/Job down: list tersimpan disajikan, tanpa list → 503 + Retry-After 30.
- Respons: org `{id,type,name,logo_url,verified}` (tanpa slug), logo presign 1 jam dari `findme-media` (AI kini punya env `FINDME_S3_*` dan `FINDME_JOB_GRPC_ADDR`). Reason disimpan terstruktur, dirender sesuai `Accept-Language`.
- Rate limit per user: list 30/menit, dismiss 60/menit. Web: filter `?min_score=` hanya 0/50/70 (nilai lain → 50); badge skor dibulatkan ke bawah.
- Sesi 18: list kedaluwarsa/ter-invalidasi disajikan dulu lalu diregenerasi di latar (`Deps.Async` di `d.Group`, recover, 1 menit, satu per seeker); profil berubah → sinkron. Purge dismissal >90 hari harian bila Job tidak lagi me-list job-nya. `campus_only`: `ListActiveJobs.campus_organization_ids`, AI → User `CheckCampusAudienceAccess`, `recommendation_runs.campus_org_ids`, badge "Khusus kampus". `POST /ai/skill-gap` + `target_job_id` (JobSummary: skills, visibility, audience, `listed`), dialog "Skill gap". Web tidak retry error ber-`Retry-After`.

### Skill assessments (S14) — agent decided 2026-11-12 (ADR-0026, Proposed)
- Satu asesmen per skill profil, baris lazy (`UNIQUE(user_id, skill_id)`); 10 soal pilihan ganda × 4 opsi; 15 menit + grace 30 dtk; lulus ≥ 70 (`FINDME_AI_ASSESSMENT_PASS_SCORE`); 3 percobaan; sesi terbuka di-resume tanpa memakai percobaan.
- Kode 409: `ASSESSMENT_ALREADY_PASSED`, `MAX_ATTEMPTS_REACHED`, `SESSION_NOT_ACTIVE`, `ASSESSMENT_TIME_EXPIRED`; 422 `VALIDATION_FAILED`.
- Prompt `assessment_questions` memuat `assessment_id` (cache per seeker + attempt + bahasa); `domain.Prompt.Check` = validasi semantik sebelum cache (dipakai Generator untuk semua prompt yang mengisinya).
- Stub: jawaban benar soal n percobaan a = `(a + n) % 4` (`llm.StubCorrectIndex`); e2e bergantung pada ini.
- Waktu dari server: `remaining_seconds` (sesi) dan `active_session_remaining_seconds` (list); web tidak membandingkan `expires_at` dengan jam perangkat. Jawaban sesi terbuka disimpan di `sessionStorage` `findme:assessment:<session_id>` (hanya jawaban).
- Verifikasi setelah commit dengan key `assessment:<id>`; status badge `pending|verified|skill_missing|failed`; hanya kode gRPC transient yang tetap `pending` (worker 1 menit); listing menandai `pending` untuk skill yang dihapus lalu ditambah lagi.
- Tanpa gambar badge; badge profil publik = skill terverifikasi di User (`PublicSkillBadge`, id = assessment id).
- Job: `ats_analyzed_at` untuk urutan analisis; badge digabung per `skill_id`; daftar pelamar tetap 200 dengan badge kosong saat `GetSkills` gagal.

### AI job description (S15) — agent decided 2026-11-12 (ADR-0027, Proposed)
- `POST /ai/generate-job-description`: hanya `employer` (403 dengan pesan sendiri, endpoint seeker tetap "only seekers…"); tanpa cek organisasi; tidak disimpan; 10/menit per user; cache Generator 24 jam per hash input.
- Batas setelah normalisasi (judul 5–255, ≤20 kata kunci 1–50, perusahaan ≤255, tanpa karakter kontrol termasuk C1); skema OpenAPI hanya batas mentah (1000/100/200).
- Draf: kontrol selain `\n`/`\t` dibuang, trim termasuk U+FEFF, deskripsi ≥50 karakter dan ≤20000 unit UTF-16, persyaratan ≤10000 unit (`Prompt.Check`, gagal 2× → 502).
- Request yang dibatalkan klien → 503 (bukan 500). Stub: template dari input (e2e bergantung pada "Kami membuka posisi …", "Memahami <kata kunci>").
- Web: tombol hanya untuk session role employer; `JobEditor` menerima `companyName` dari `JobEditPage`; "Pakai draf ini" mengisi judul + deskripsi + persyaratan; menutup dialog/meninggalkan halaman meng-abort request.
### Talent pool (S16) — agent decided 2026-11-12 (ADR-0028, Proposed)
- Opt-in `preferences.talent_pool` (default off, hanya seeker); User menerbitkan `findme.user.talent_profile_updated.v1` hanya kalau yang ditampilkan pool berubah (`profile_version` ikut naik); display kosong saat `discoverable=false`.
- Proyeksi Job: kolom `talent_visible`, `full_name`, `headline`, `location_city`, `employment_types`, `experience_levels`, `talent_version`, `talent_source_event_id`; dihapus akun (role seeker) → tombstone (`talent_version` = max bigint) + undangan dihapus.
- Search: `q` (ILIKE nama/headline, wildcard di-escape di adapter), `skill_id`, `badge_skill_id`, `min_ats_score`, `location_city` (case-insensitive utuh), `employment_type`, `experience_level`; urut ATS desc nulls last lalu `updated_at`; `per_page` ≤ 50; display dari `GetUserProfile` per baris (User down → 503).
- Gerbang: role employer (`ROLE_NOT_ALLOWED`), anggota company (`ORGANIZATION_NOT_FOUND`), fitur `talent_pool` (`FORBIDDEN`); granted di-cache 60 dtk.
- Undangan: ulangan → 200 undangan tersimpan sebelum cek lain; kedaluwarsa → diperbarui (id sama, 201); ditolak tidak dikirim ulang; cek ulang di bawah share lock (lowongan publik: satu transaksi); `422 job_id not_found|not_open|not_eligible`; pesan ≤1000; 30 hari; `expired` dihitung saat baca.
- Seed demo: `talent.employer@findme.local` (Nusantara Talenta, Pro aktif, lowongan "Data Analyst Intern"), `siti@findme.local` (opt-in), `andi@findme.local` (tidak opt-in), Budi opt-in; password `DemoPass123!`.

### Admin S17 — agent decided 2026-11-13 (ADR-0029, Proposed)
- Semua `/admin/*` hanya role `admin` (403 `ROLE_NOT_ALLOWED` di app layer Admin). Auth mengecek `admin_user_id` = akun admin live; Job hanya mengandalkan allowlist + `ActorContext{role: admin}`. Akun admin dan diri sendiri tidak bisa dimoderasi (409 `INVALID_STATE`).
- Status akun: suspend dari active/suspended (mengganti akhir+alasan), ban dari active/suspended, banned → 409; restore dari suspended/banned. Suspend/ban/delete me-revoke semua sesi dalam satu transaksi; marker revoked-sid ditulis dengan `context.WithoutCancel`. Delete → `user.deleted.v1` (`deleted_by: admin`), revoke reason `revoke_all`.
- Lazy expiry: suspend yang lewat `suspended_until` dianggap/di-set `active` di login password/OAuth, refresh, forgot-password; tampil `active` di view admin. Refresh akun tidak tersedia tetap 403 `ACCOUNT_UNAVAILABLE`.
- Moderasi job: approve dari pending/flagged; flag dari pending/approved; remove (→ `rejected`, tersembunyi dari publik) dari selain rejected; draft/terhapus → 404. `notify_employer` (default true) → `findme.job.moderated.v1` (flag/remove saja); Notification kind `job_moderated` (data `job_id`, `organization_id`, `job_title`, `moderation_status`, `reason`) + email dwibahasa.
- Verifikasi org: hanya `pending`; verify (note ≤500 opsional) / reject (reason 1–500); event `organization.verification_updated` (reason null saat verify) di transaksi yang sama. Antrean: `updated_at` naik. "Document preview" = materi profil org (logo/foto presigned 5 menit; web refetch 4 menit).
- Log audit: Admin menulis `admin.moderation_logs` setelah RPC sukses; RPC mutasi jalan di `WithoutCancel` + timeout 15 dtk; gagal insert → 500 tanpa rollback. Aksi: suspend/ban/restore/delete (user), verify/reject (org), approve/flag/reject (job; remove dicatat `reject`). old/new hanya status (job old dari `previous_moderation_status`).
- Pagination gRPC admin: `page_token` = offset desimal, `page_size` 0→20, >100→100, response `total`. HTTP admin page/per_page ≤100 + `PageMeta`.
- Dashboard: `GetDailyStats` Auth+Job hari ini (UTC) paralel; `total_users` = seeker+employer+campus; `pending_reports`, `revenue_this_month`, `growth` = null sampai S18. Pencarian user hanya email.
- Error Admin: InvalidArgument→422, NotFound→404, FailedPrecondition→409 `INVALID_STATE`, PermissionDenied→403 `FORBIDDEN`, lainnya→503. Web: hanya `ROLE_NOT_ALLOWED` = halaman forbidden.
- Seed S17: `suspended@`, `banned@`, `pending.company@`, `pending.campus@` (`DemoPass123!`), plus kontak Notification dan profil User-nya.

### Gateway (Traefik)
- Router `api-fallback` (S5): `PathPrefix(/api/) || PathPrefix(/webhooks/)`, priority 2, ke auth. Path API yang tidak dimiliki service mendapat JSON 404 envelope; web tetap priority 1.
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

### Admin S18 — agent decided 2026-11-15 (ADR-0030, Proposed)
- `POST /reports` dilayani Admin (route Traefik `/api/v1/reports`), 10/jam per user; unik terbuka per (pelapor, target_type, target_id) lewat partial index; target tidak dicek.
- Resolve: aksi samping dulu (Auth/Job, timeout 15 s terlepas dari request), lalu update laporan + log dalam satu transaksi; log aksi samping tetap ditulis kalau update kalah race. Aksi log baru: `review`, `dismiss`, `resolve`.
- Aggregator: run terjadwal memakai aktor `uuid.Nil` (Auth `ScheduledRunActor`, Job role admin + id nil, Payment cek UUID) — hanya untuk `GetDailyStats`; kemarin mempertahankan `total_*` dan `active_subscriptions`; gagal → retry 1 menit.
- Dashboard: `pending_reports` = pending+reviewed; revenue bulan = baris stats + Payment untuk hari ini dan hari tanpa baris; growth = rata-rata harian per jendela.
- Payment: `ErrorInfo.reason` `PLAN_IN_USE`/`PLAN_PROTECTED` untuk FailedPrecondition; slug terpakai = AlreadyExists; nama organisasi best-effort maks 8 paralel.
- CMS: slug unik partial (`deleted_at IS NULL`); loop parent 422 (CTE rekursif, batas 100); hapus dengan anak hidup 409; markdown preview in-house escape-first (`lib/features/cms/markdown.ts`), tanpa dependency baru.
- Web: dialog superforms di-reset saat dibuka dengan `form.reset({ newState, data })` (reset saat tutup tertimpa write-back superforms).
- E2E S18 login admin sekali per worker (rate limit login).

### Blog S19 — agent decided 2026-11-15 (ADR-0031, Proposed)
- Publik = `type='blog'`, `status='published'`, `deleted_at IS NULL`; selain itu 404 / tidak muncul di list dan sitemap. Career resources = artikel blog per kategori.
- Kategori = `metadata.category` opsional, enum tetap `career_tips|cv_resume|interview|internship|workplace` (kontrak `BlogCategory`); web hanya mengirimnya untuk tipe blog.
- Excerpt = `seo_description`, kalau tidak 200 karakter teks polos tanpa baris heading `#`–`###` (juga di dalam kutipan); isi heading saja → teks heading; list membaca prefix 2000 karakter isi.
- Urutan `published_at DESC, id DESC` (kolom tersimpan, index `type,status,published_at`); sitemap absolut `FINDME_WEB_ORIGIN/blog/{slug}`, maks 50.000, cache 1 jam.
- Web: 12 per halaman; canonical per locale + hreflang (pola `Meta.svelte`); heading isi artikel diturunkan satu level (`renderMarkdown(src, headingShift)`) supaya hanya satu h1; JSON-LD `Article` lewat `textContent`.
- Skema superforms: field union (mis. `'' | enum`) wajib punya `.default(...)`, kalau tidak editor crash ("Multi-type unions must have a default value").

### Company reviews S20 — agent decided 2026-11-15 (ADR-0032, Proposed)
- **Eligibility.** Hanya seeker. Bukti: aplikasi `offered` ke lowongan perusahaan yang tidak terhapus (lowongan closed/expired tetap dihitung).
  - Tidak eligible → `403 FORBIDDEN`, role lain → `403 ROLE_NOT_ALLOWED`.
  - Kampus, organisasi tidak dikenal atau terhapus → `404` di kedua endpoint.
- **Satu review per (organization_id, user_id)** apa pun statusnya → `409 DUPLICATE_RESOURCE`. Cek duplikat dijalankan sebelum eligibility. Tidak ada edit atau hapus.
- **Batas input.** Empat rating wajib 1–5 (lebih ketat dari ERD yang nullable), judul ≤120 setelah trim (kosong → null), body 20–5000 setelah trim, POST 10/jam per user.
- **List publik.** Approved saja, `created_at DESC, id DESC`, `per_page` default 10 dan maks 50.
  - `data` = `{summary, reviews}`; summary dihitung saat dibaca (rata-rata 1 desimal, `null` kalau 0, distribusi `"1".."5"`).
  - Penulis tidak pernah ditampilkan.
- **Moderasi.** gRPC `CompanyReviewModerationService` (proto `reviews.proto`, allowlist hanya `admin`).
  - Antrean urut dari yang terlama, index `(status, created_at, id)`.
  - Approve dari pending/rejected, reject dari pending/approved dengan alasan; perpindahan lain → `409 INVALID_STATE`.
  - Alasan hanya disimpan di `admin.moderation_logs` (`entity_type=company_review`, action approve/reject); mutasi dibatasi 60/menit per admin.
  - Tidak ada notifikasi ke seeker.
- **Web.**
  - Form review memakai `validationMethod: 'oninput'`: blur menggeser tombol submit sehingga klik pertama hilang.
  - Label log `status` untuk review memakai `review_status_*` ("Ditolak"), bukan label moderasi lowongan ("Dihapus").
  - Report `company_review` ditawarkan ke semua user yang login.

### Gate performa dan aksesibilitas Q3 — agent decided 2026-11-16 (ADR-0035, Proposed)
- Test ID NFR: `TC-NFR-<n>`. k6 lewat image Docker, Lighthouse lewat `pnpm dlx`; keduanya bukan dependency proyek. Dev dependency baru hanya `@axe-core/playwright` 4.14.0.
- Load run: token RS256 di-mint dengan dev key (`tests/perf/scripts/mint-tokens.mjs`); limit per-IP Traefik lewat `FINDME_GATEWAY_RATELIMIT_AVERAGE/_BURST` (default tetap 300/100, kembalikan setelah load run).
- Dataset perf satu file SQL lintas schema (id `0199ffff-`), dijalankan sebagai superuser seperti tooling `db:reset`; hapus dengan `seed.mjs --cleanup` atau `pnpm db:reset`.
- Timing gate tidak masuk CI: `TC-NFR-109` pakai tag `integration && perf`; `web-vitals-q3` di project Playwright `vitals` sendiri, serial.
- CWV di Playwright: throttling CPU 4x tanpa network shaping; Lighthouse slow 4G hanya untuk gate LCP/CLS; TBT dilaporkan, tidak di-gate. INP `< 200 ms` (NFR-807 menang atas NFR-108 `≤`).
- Job: cache Valkey read-through pencarian publik TTL 10 s; apply mengambil lock baris job sebagai statement terakhir; salinan apply konkuren berbagi satu eksekusi lewat singleflight (`golang.org/x/sync`).
- Chat scroller: region bernama non-live dengan `tabIndex=0` di-set saat runtime (keputusan owner tertunda: tetap atau `svelte-ignore` eksplisit).
- Sesi 31 (perbaikan e2e gate):
  - Teks grafik LayerChart yang diaudit axe dirender di layer `<Html>`, dengan background opak sendiri plus padding vertikal. Axe 4.14 menganggap `<svg>` di stack background sebagai image node, dan `text-box` trim LayerChart membuat kotak label lebih kecil dari glyph (`AnalyticsChart.svelte`).
  - Tes e2e yang memeriksa hasil pencarian setelah lowongan berubah (terbit/dihapus) wajib retry minimal sepanjang TTL cache 10 s, kecuali kata kuncinya belum pernah dicari di run itu.
  - Full suite lokal: `pnpm --filter @findme/e2e test:e2e --workers=2` (paritas CI) dengan Traefik 3000/1000, setelah `pnpm gen`. Image **semua** service di-rebuild dari branch yang diuji (`docker compose --profile all build`), karena seed di-embed di image.

### Security gate (Q2) — agent decided 2026-11-16 (ADR-0034, Proposed)
- Default limit 100 req/menit per user yang login, satu bucket per user per service, untuk operasi tanpa `x-rate-limit` sendiri; anonim tetap limit per IP Traefik.
- CSP halaman = `kit.csp` hash mode sebagai `<meta>` (tanpa inline script, tanpa eval: `static/theme-init.js`, Zod jitless). `connect-src` menyebut origin ws(s) web. Traefik: middleware `headers` (halaman) dan `api-headers` (API, `default-src none`).
- Image web butuh build arg wajib `FINDME_WEB_ORIGIN` **dan** `FINDME_S3_PUBLIC_ENDPOINT`.
- Access log Traefik JSON tanpa `RequestPath`/`ClientUsername`; Garage `RUST_LOG=warn`.
- `s3x.Confirm` menolak bytes yang magic-nya tidak cocok dengan Content-Type presign.
- Scan via `pnpm security:scan` (docker/`go run`, versi di-pin). Pengecualian Trivy di `.trivyignore` wajib punya alasan dan expiry.
- Tes security e2e di project Playwright `security` (`workers: 1`, bergantung pada `stack`); butuh `contracts/openapi/dist/findme.yaml` (`pnpm gen`). Role yang ditolak wajib `403 ROLE_NOT_ALLOWED`; operasi kontrak baru wajib masuk tabel matrix.

### Q1 — agent decided 2026-11-16 (ADR-0033, Proposed)
- **Contract conformance:** `testkit.ConformResponses(t, gen.GetSpec, h)` membungkus handler di env tes transport setiap service. Status harus dideklarasikan operasi; 5xx yang tidak dideklarasikan harus `ErrorEnvelope`; `application/xml` harus well-formed. Prefix route = path `servers[0].url`; tes yang semua request-nya di bawah base path tidak cocok operasi apa pun gagal di cleanup. Operasi baru wajib mendeklarasikan semua status, termasuk `422` dari validator untuk parameter path/query/cookie yang dibatasi.
- **Tes timing** (mis. TC-JOB-318) mengukur handler tanpa wrapper (`httpEnv.bare` di Job).
- **Migrasi:** `<svc> migrate reset --confirm=<schema>` (semua Down, dev/CI saja; tanpa konfirmasi nama schema sendiri ditolak sebelum membuka database). `servicetest.MigrationRoundTrip` (build tag integration) dipakai `services/*/migrations/roundtrip_integration_test.go`. `pnpm db:roundtrip` = reset → up → seed untuk 8 service (docker lewat image `<svc>-migrate` lalu restart app dan tunggu healthcheck dengan `up --wait`, native lewat `go run`).
- **E2E:** project `journeys` (Desktop Chrome) dan `journeys-mobile` (Pixel 7) di `tests/e2e/journeys`; data unik per run (`e2e-q1-*`). Register/login/forgot-password di semua tes stack lewat `tests/e2e/support/ratelimit.ts` (tunggu `Retry-After` pada 429, timeout tes ikut diperpanjang). 429 di operasi lain tetap gagal.
- **Limit per-IP gateway:** `ratelimit-ip` Traefik dibaca dari `FINDME_GATEWAY_RATELIMIT_AVERAGE`/`_BURST` (default 300/100). Suite e2e penuh butuh 3000/1000 (job CI `e2e`; lokal: recreate `traefik` dengan env itu, lalu kembalikan ke default). Default untuk dev dan deploy tetap 300/100.
- **Web:** tombol tema disabled sampai hidrasi (klik sebelum hidrasi tidak hilang diam-diam); daftar profil di-refresh juga saat resume baru muncul sudah ter-parse.

### Seri U / FINDME Expressive — owner 2026-11-25 (ADR-0036, Accepted)
- Arah visual M3 Expressive (fokus shape) + tipografi besar + micro-animation + gamifikasi progres profil; acuan `ai_docs/design/findme-expressive.md` (§Z mengoreksi bagian sebelumnya; ADR-0036 di atas dokumen desain).
- Satu AppShell semua peran: rail/sidebar desktop, bottom bar 4 item + "Lainnya" di mobile (U2). Nav publik "Main" tetap terlihat di compact; ThemeToggle tetap satu tombol "Ganti tema"; LanguageSwitcher tetap `<a>` dengan nama "ID · Bahasa Indonesia".
- Sapaan "kamu" di semua area; istilah dari `ai_docs/glossary-id.md` (CV, Keahlian, Tagihan, Perekrut; Pelamar vs Kandidat); en ejaan AS + "log in".
- UC-04 60 % jadi saran (tier "Siap Melamar"), tidak memblokir apply (U4, ADR-0038).
- Konteks laporan admin di-resolve server lewat RPC yang ada (GetJobSummaries/GetOrganizationSummaries/GetUserSummaries), allowlist diperbarui, tanpa migrasi; target pesan label generik (U6).
- Testimoni dan kanal kontak bantuan disembunyikan sampai ada konten asli; lowongan unggulan dari data asli.
- Owner mengizinkan: perubahan kecil kontrak/backend (kontrak dulu), ilustrasi SVG sendiri, ubah teks SRS UI-xx, Docker untuk uji visual.
- ID tes `TC-UX-<slice><nn>`; `TC-UI` tetap untuk FR-12xx.
- Komponen bersama di `components/{patterns,state,shape,illustrations,shell}`, bukan `ui/`; `ui/` boleh dikustomisasi setelah CLI. `cn`/`tv` dari `ui/merge.ts` (tailwind-merge tahu skala token baru).
- Spring terkalibrasi (fast .136/.393, default .068/.361, slow .040/.287, standard .104/.468); hanya `border-radius` boleh memakai easing spring; reduced motion → fade ≤200 ms.
- undoToast flush hanya di `beforeNavigate`; `pagehide` membuang aksi tertunda.
- Splash di `static/splash.css` + JS eksternal (CSP); `--header-h`/`--bottom-bar-h` default 64 px, U2 mengukur dengan ResizeObserver.
- Anggaran bundle seri U: CSS ≤ +15 KB gz, JS ≤ +20 KB gz vs `ai_docs/design/baseline.md`; U1 memakai +5,4 / +8,4 KB. Diubah owner 2026-11-27 (ADR-0036 Amendment U7): JS ≤ +130 KB gz (≤ 903,7 KB), CSS ≤ +15 KB gz (≤ 38,2 KB), dikunci.
- U3: hint sesi `findme.session.hint="1"` di localStorage. Isinya bukan token/id/email dan hanya dibaca lewat `window.localStorage`. Frame peran hanya ditahan bila hint ada. GET publik tanpa hint tidak menunggu bootstrap (daftar di `api/client.ts`). Bila sesi ditemukan, `refetchGuestReads` dijalankan (ADR-0037 Amendment U3).
- U3: splash tamu tertunda 1 s dan bertahan minimal 400 ms setelah terlihat. Di browser ber-hint splash langsung opak.
- U3: root layout dan route detail lowongan tidak boleh mengimpor zod/Superforms secara statis (guard `shell-imports.test.ts`, `job-detail-imports.test.ts`). Form laporan dan form lamaran dimuat on-demand lewat `lib/lazy.svelte.ts`.
- U3: tooltip `TooltipProvider` delay hover 500 ms. Fokus keyboard membuka tooltip seketika (INP).
- U3: register menuju "Cek email kamu" dengan tombol "Lanjutkan" yang membawa `next`. Helper e2e register mengklik "Lanjutkan".

## Temuan / blocker terbuka
- **Perbaikan visual sesi 38:** sudah di-merge di sesi 39 (`slice/U7-role-header-align` + trim, JS 903,42 KB). Tiga worktree percobaan pemangkasan (`wf_879502fb-168-1..3`) masih menyimpan perubahan belum di-commit; isi wf-3 sudah masuk `main`, wf-1 (refactor params admin) dan wf-2 belum dipakai.
- **Keputusan owner yang tertunda:**
  - #30: celah tombol tema–lonceng di frame campus/admin (saran: aturan CSS saja).
  - #24: poin paket Campus Partnership berbahasa Inggris (perlu migrasi payment baru).
- **Perbaikan e2e Q3 (sesi 31):** isinya sudah masuk `main` lewat PR #36; `origin/slice/Q3-e2e-gate-fixes` hanya salinan lama (file di `main` lebih baru), tidak perlu di-merge.
- **CI terjadwal 30 Nov (`46408377198`):** gagal dalam 4 detik dan log-nya tidak tersedia; dugaan `buf breaking` tanpa `github.event.before` pada event `schedule`, belum dipastikan. Run push biasa tidak terpengaruh.
- **`FunnelChart.svelte`** (analytics employer) masih memakai sumbu SVG. Axe akan melaporkan kontras incomplete begitu audit merender funnel; audit sekarang tidak merendernya.
- **Q3:** status partial; tidak ada checkbox Q3 di TODO yang dicentang.
  - NFR-102: burst 200 pelamar apply p95 517–596 ms (> 500 ms, dibatasi Garage dev); ukur ulang di D1.
  - NFR-103 belum terverifikasi: `ai.js` hanya dengan `AI_PROVIDER=stub`.
  - Lighthouse LCP job detail 4,79 s (> 2,5 s) di slow 4G pada gateway HTTP/1.1 dev; setelah U1 4,88 s (target U3).
  - NFR-106 parsial: Auth, AI, Payment, Admin tidak didorong 100 rps.
  - Suite axe/keyboard/web-vitals lulus di full run sesi 31 (200/200, `--workers=2`).
  - Tes browser akhir 1 putaran: semua skenario BLOCKED (gateway `:8080/` 502 karena Traefik masih memakai routing web `host.docker.internal:5173`, sedangkan web jalan di container). Demo browser sebelumnya juga BLOCKED (Docker engine 500).
- **Q2:** ADR-0034 Proposed. Tes browser akhir hanya satu putaran tanpa retest (keputusan owner): halaman `:8080` 502 karena Traefik stack bersama saat itu memakai config native-dev, dan config Traefik branch ini tidak terdeploy; 7 skenario UI BLOCKED. Ulangi di stack yang di-rebuild dari `main` setelah merge. Fix review putaran 2 tidak direview ulang. Residual risk R1 (tanpa throttle login per akun) dan R5 (AI log ≤300 karakter jawaban LLM) menunggu owner.
- **S20:** ADR-0032 masih Proposed (keputusan agen); owner perlu menyetujui atau membatalkan di review PR.
  - Fix putaran 2 (`7cd76a1`) dan fix label log setelah tes akhir (`2d831a6`) belum direview ulang.
  - Temuan dilewati: penulis bisa melaporkan ulasannya sendiri, karena review anonim.
  - Tidak perlu diubah: dialog tolak lambat tertutup di pane yang berjalan di latar belakang; polanya sama dengan S17.
- **S19:** ADR-0031 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 (`f349272`) dan perubahan seed (`d2039cc`) belum direview ulang. Temuan dilewati: count+list dua query, kategori diterima di konten non-blog, `ArticleHead` duplikat `Meta.svelte`, encoder sitemap duplikat Job, fallback heading pada prefix terpotong, sitemap juga di `/api/v1/sitemaps/blog.xml`. Dua `ERR_NAME_NOT_RESOLVED` di konsol (sumber belum diketahui).
- **S18:** ADR-0030 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 (`6292a6f`) dan perubahan e2e (`3391352`) belum direview ulang. Temuan tes akhir yang dibiarkan: format tanggal sumbu X analytics (gaya AS), pesan loop parent CMS generik, teks "Peringatkan" vs opsi "Beri peringatan", antrean laporan hanya menampilkan ID target.
- **Tindak lanjut S18 (belum dikerjakan):** notifikasi peringatan ke user dilaporkan dan hasil ke pelapor (butuh event di katalog); tombol Laporkan di chat (tombol di ulasan perusahaan sudah dikirim di S20); nama target di antrean laporan.
- **S15:** ADR-0027 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 (`042dd65`) belum direview ulang. Temuan dilewati: mapper 403 bersama role-neutral, refactor helper hasControl/collapse/languageName lintas fitur AI, props editor per ketikan. Tes browser dijalankan sesi utama (tool Agent tidak tersedia).
- **S16:** ADR-0028 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 dan fix overflow mobile `152d03e` belum direview ulang. Temuan dilewati: writer proyeksi S8/S14 bisa mengisi baris tombstone, `meta.total` menghitung profil yang hilang, refactor reuse fan-out profil/cache plan, map → struct di User. Kode app/adapter ditulis sebelum file tes (merah dibuktikan dengan handler stub).
- **Tindak lanjut S16 (belum dikerjakan):** notifikasi/email undangan; daftar undangan terkirim untuk employer; persempit `GET /users/{id}`; filter pendidikan bila SRS menambahkannya.
- **S14:** ADR-0026 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 sudah direview inline di sesi 20 (tanpa temuan). Temuan dilewati: dua query list di katalog berfilter, upsert di GET katalog. Sebagian tes AI/Web tidak red-first.
- **Tindak lanjut S14 (belum dikerjakan):** label skill job "Keahlian" saat User cold start (nama skill job null tersimpan, perilaku S6/S8); campus mendapat 200 di `GET /users/profile` (terlihat di tes akhir, belum dicek).
- **S13:** (PR #24 sudah di-merge) ADR-0025 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 (id stabil + upsert batch, skill dua daftar, kata studi generik, filter URL) belum direview ulang. Temuan dilewati: race dismiss vs regenerasi (jendela ms), seed S13 (data turunan), purge dismissed seeker tidak aktif (bertentangan FR-605), paralelisasi Run+Profile.
- **Tindak lanjut S13:** sudah dikerjakan di sesi 18 (lihat arsip 18). Commit terakhir `f185e3f` (dialog 0% + pembulatan badge) tidak direview, hanya dites. Tes follow-up SWR/purge/campus AI/skill gap per lowongan tidak red-first.
- **S12:** (PR #23 sudah di-merge) ADR-0024 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 (hasil terbaru vs halaman riwayat, kode validator, key i18n, `z.uuid`) belum direview ulang. Temuan dilewati: log 500 saat klien batal, cache Valkey `ai:llm:*` tidak dihapus saat user.deleted (TTL 24 jam), e2e mengisi ulang input karena superforms menulis balik nilai submit, count+list dua query, markup riwayat ganda, ekstraksi teks duplikat dari User, batas kata stub per byte.
- **Tindak lanjut S12 (belum dikerjakan):** `target_job_id` skill gap (bersama Job reads S13); pindahkan ekstraksi teks PDF/DOCX ke go-kit; parser User tidak menambahkan skill dari baris "Skills: Go, SQL"; polling notifikasi terlihat sering di tes browser.
- **S11:** ADR-0023 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 dan perbaikan tes akhir (tinggi kotak percakapan/komposer mobile, teks blokir kosong, e2e fallback) belum direview ulang. Temuan dilewati: invalidasi list per pesan (unread count tetap dari server), Unsubscribe di bawah mutex gateway (mencegah race), tes web tidak red-first, duplikat saat retry setelah socket putus (butuh kunci idempotensi di kontrak), cache job 10 menit untuk validasi create.
- **Tindak lanjut S11 (belum dikerjakan):** unblock dan arsip per peserta; push perubahan status (blokir) ke pihak lain; cara seeker memulai percakapan tanpa user id employer (mis. lewat lowongan/S16); permintaan hapus pesan (retensi SRS).
- **S9:** ADR-0021 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 S9 (`a322c97`) dan tindak lanjut sesudah PR (subjek email, target sentuh) belum direview ulang. Temuan dilewati: duplikasi predikat matcher, re-query pencarian tanpa match tiap tick, `signedLogo` duplikat, transaksi per lookup `is_saved`.
- **S10:** ADR-0022 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 S10 (`cd41f7b`), perbaikan dari tes akhir (reset form, target sentuh, teks dialog) dan teks intro afiliasi (setelah retest) belum direview ulang. Temuan dilewati: presign avatar per baris yang tidak dipakai UI, query member org duplikat di `campus.sql`, satu gRPC User per search seeker, kartu search tanpa penanda khusus kampus.
- **Tindak lanjut S10 (belum dikerjakan):** alert untuk lowongan `campus_only` bagi mahasiswa terverifikasi (matcher masih `public`); revoke verifikasi; notifikasi keputusan afiliasi ke mahasiswa (tidak ada event di katalog); pelacakan magang selesai/berhenti (FR-805).
- **S8:** ADR-0020 berstatus Proposed (keputusan agen) — owner perlu menyetujui atau membatalkan di review PR. Fix review putaran 2 S8 (`92b518b`) dan sweeper salinan yatim (ditambahkan setelah PR dibuka) belum direview ulang.
- **Notifikasi:** link notifikasi `application_received` untuk role campus masih null (halaman `/campus/applicants/[id]` sudah ada sejak S10).
- **Review:** fix putaran 2 S5 hanya diperiksa inline, tanpa `/code-review` ketiga (owner: cukup 2×). Temuan S5 yang di-skip: (a) activation "last capture wins": checkout lama yang dibayar belakangan menggantikan plan yang lebih baru; (b) membership gRPC tiap request billing tanpa cache; (c) refactor loop scheduler. Fix review putaran 2 S4 (`2e42088`) belum direview ulang. Kode final S3 (setelah 15 perbaikan) juga belum direview ulang, begitu pula kode final S1 dan S2 (setelah perbaikan), F2, dan F3.
- **Dependensi baru S2:** `ledongthuc/pdf` dan `oapi-codegen/nullable` butuh paragraf justifikasi di PR (S3 juga memakai `nullable` di job).
- **Pagination:** search S7 memakai page (API §6.4.1); list chat S11 memakai cursor (ADR-0023 §6). Konflik cursor (TDD §4.5) vs page (API §1.6) untuk list lain tetap diputuskan per slice.
- **Nama token:** owner perlu mengonfirmasi `FINDME_<SVC>_SERVICE_TOKEN`.
- **SRS LEG-03:** banner persetujuan cookie belum punya slice.
- **Draf hukum:** teks terms dan privacy masih draf; `FINDME_AUTH_TERMS_VERSION` default `2026-11-07`.
- **Untuk S10:** listing/detail `campus_only` untuk mahasiswa terverifikasi (search S7 hanya public; auth opsional sudah ada). Editor campus memakai `JobEditor` dengan `visibility` tetap `campus_only` + audience = org sendiri (backend sudah menegakkan); targeting kampus oleh company butuh UI pemilih kampus.
- **Proses S5:** tes ditulis setelah implementasi (bukan red-first, AGENTS §3); disebutkan di PR.
- **Follow-up S17:** kolom `verification_requested_at` untuk urutan antrean stabil; pencarian user berdasarkan nama (butuh RPC User); dokumen verifikasi asli bila owner mau; penanda flagged/dihapus di daftar lowongan employer; nama admin/entitas di log.
- **Untuk S8/S16:** route employer/campus yang memakai `PublicProfileView` dan `GET /users/{id}`; aturan baca yang lebih ketat kalau diperlukan.
- **Untuk slice producer (S7/S8/S5/S9):** tambah file consumer di `services/notification/internal/transport/events/` yang memanggil `notify.Service.Dispatch`, plus template di `app/mail/templates.go` dan `data.kind` + pesan i18n di `features/notifications/text.ts`.
- **Belum punya slice:**
  - consumer `findme.user.deleted.v1` di User dan Job (Notification sudah, di S4) (erasure, ERD §15.4: hapus anggota, soft-delete org yang owner-nya dihapus);
  - job retensi resume/video yang di-soft-delete (ERD §15.3).

## Batasan yang diketahui
- **Mesin lokal sesi 39 (Windows):**
  - `pnpm` menolak membuka `%LOCALAPPDATA%\pnpm-store-operation-locks\all-stores.lock` ("Access is denied") → `pnpm dev`, `pnpm gen`, dan `pnpm --filter` bisa gagal; service dijalankan langsung dengan `go tool air` dan `node node_modules/vite/bin/vite.js dev`.
  - `buf generate` gagal karena `go` yang dipanggil plugin tidak boleh membuat work dir di `%TEMP%` (`mkdir …: Access is denied`); generated code tidak berubah sehingga `gen` dilewati saat sesi 39.
  - Cache `apps/web/node_modules/.vite` yang menunjuk path `tailwind-variants` lama membuat Vite dev menjawab 504; hapus cache lalu restart Vite.
  - `FINDME_PAYMENT_XENDIT_CALLBACK_TOKEN` kosong di `.env`; payment harus dijalankan dengan token dev `dev-xendit-callback-token`.
- **Vitest browser lokal:** port default 63315 ditolak (`EACCES`) di mesin ini. Jalankan dengan config sementara yang mengatur `browser.api.port` (misalnya 51733).
- **U7:** ruang JS tinggal 0,3 KB dari batas TC-UX-704 (setiap fitur web baru harus memangkas dulu). `ReasonsPopover` native: fokus tidak otomatis masuk popover. `components/ui/popover/*` tidak dipakai. Label rail "Talent po…" terpotong di 768 px dan design-system-11 (panel ad-hoc) ditunda. Detail lowongan LCP ~5,1 s masih di atas target absolut 2,5 s.
- **U1/seri U:** header 320 px masih dua baris sampai U2; helper axe "tunggu `document.getAnimations()`" (TDD §7.8) belum diimplementasikan; screenshot baseline/after di `test-results/ux-{baseline,u1}` hanya lokal; skrip screenshot di scratchpad sesi (`shots.mjs`).
- **Stack lokal sesi 31:**
  - Semua image `findme-*:dev` dibangun dari `slice/Q3-e2e-gate-fixes` (service dari `4c563de`, web dari branch ini di atas U1).
  - Traefik masih 3000/1000 (kembalikan ke 300/100 untuk dev biasa). Data e2e full run tertinggal.
  - Worktree sesi 31 memakai `.env` dan `secrets/` salinan dari checkout utama. `.env` berisi `FINDME_UPSTREAM=host`, jadi setiap `docker compose up` tanpa `FINDME_UPSTREAM=docker` membuat ulang Traefik ke host (502).
- **Full e2e lokal dengan 6 worker (default di 12 core):** sign-in berebut limit login 10/menit per IP. keyboard-q3 bisa menghabiskan 8 percobaan `submitSignIn` walau budget 600 s, dan journey kadang flaky (TC-Q1-EMPLOYER mobile sekali). Pakai `--workers=2`.
- **Company reviews (S20):**
  - Seeker tidak diberi tahu hasil moderasi, dan alasan reject hanya ada di log admin.
  - Hanya aplikasi `offered` di FINDME yang dihitung sebagai bukti; review yang ditolak tidak bisa ditulis ulang.
  - Paginasi publik belum diuji di browser.
  - Di tes akhir, error body baru hilang saat blur.
  - Data dev: akun dan perusahaan e2e "E2E Ulasan …" serta satu laporan QA pending pada review `…2021` masih ada.
  - Migrasi S20 sempat diedit setelah diterapkan di dev DB; DB dev sudah di-down/up dan di-seed ulang.
- **Blog (S19):**
  - e2e UI `TC-UI-1201`/`TC-UI-1204` (localStorage bahasa/tema) flaky saat suite paralel berjalan bersama e2e stack/QA; lulus terpisah dan dengan `--workers=1`;
  - data dev: seed S19 di DB dev masih isi lama (heading judul) karena seed idempoten; artikel `e2e-*` lama di-soft-delete manual.
- **Admin (S18):**
  - hari ketika Admin mati tidak di-backfill di `platform_stats` (RPC melaporkan total live); seed S18 mengisi 45 hari statistik palsu sehingga revenue analytics tidak cocok dengan transaksi;
  - Docker Desktop sempat mati di tengah sesi (engine 500, distro WSL `docker-desktop` stopped): hentikan Docker Desktop, `wsl --shutdown`, jalankan ulang; build stack dari nol pakai `COMPOSE_PARALLEL_LIMIT=2`;
  - run aggregator pertama setelah start Admin bisa DeadlineExceeded (koneksi gRPC hangat) — retry 1 menit;
  - data dev: laporan QA S18 tertinggal (ditinjau/diabaikan/selesai), paket/konten QA sudah dihapus.
- **Admin (S17):**
  - log lama sebelum fix punya `old_value` job null;
  - dialog moderasi default "Hapus" (sesuai default API); log menampilkan UUID, bukan nama;
  - akun seed S16 (`talent.employer@`, `siti@`, `andi@`) belum punya kontak Notification (email tidak terkirim);
  - stack bersama: image auth/job/admin/notification/web dari branch S17; web juga dilayani Vite native `127.0.0.1:5173` untuk upstream `host`; setelah recreate job → restart payment/chat/ai;
  - rate limit per admin bisa memicu 429 kalau e2e dan QA browser berjalan beruntun (tunggu ±60 dtk);
  - data dev: lowongan demo FINDME Demo Tech sebagian approved/flagged/dihapus, org seed S17 sudah direview, org e2e "E2E Moderasi …" pending.
- **AI job description (S15):**
  - LLM asli belum diuji (stub + httptest saja); input sama → draf sama selama 24 jam;
  - container `findme-ai-1`/`findme-web-1` di stack bersama di-rebuild dari branch S15; worktree lain perlu rebuild dari branch-nya sendiri;
  - profil built-in browser dipakai bersama antar sesi (sesi lain bisa sedang login sebagai akun lain);
  - data dev: draf "Mobile Developer Intern" milik employer demo, akun `e2e-jobdesc-*`.
- **Talent pool (S16):**
  - stack docker bersama sekarang memakai image auth/user/job/payment/web + config NATS dari worktree S16 (NATS perlu di-recreate dengan `nats.conf` baru supaya User boleh publish subject talent);
  - setelah recreate container job, payment sempat menggantung gRPC ke Job (503 di talent pool) → `docker restart findme-payment-1`;
  - migrasi `20261112133757_talent_pool` sempat diubah di tempat (`expires_at NOT NULL`); DB dev sudah di-`down`/`up` sekali.
- **Skill assessments (S14):**
  - LLM asli belum diuji untuk `assessment_questions` (hanya stub);
  - seed S14 (User/AI/Job) memakai skill Go `…1303` milik seeker demo; DB dengan id skill acak tidak dapat badge demo — reset DB;
  - integrasi testcontainers di Windows perlu `TESTCONTAINERS_RYUK_DISABLED=true` (Ryuk gagal start "removing") selain `-p 1`;
  - `golangci-lint` dipanggil langsung (binary terpasang), bukan `go tool golangci-lint`;
  - `applications-journey` sempat gagal sekali di publish job tepat setelah `db:reset` (lulus saat diulang).
- **AI recommendations (S13):**
  - scan dibatasi `FINDME_AI_RECOMMEND_MAX_JOBS` (default 2000); `industries` hanya dipakai prompt semantik; LLM asli belum diuji (tanpa kunci);
  - seed: User S2 memberi id tetap skill demo, Job S13 mengisi skill lowongan demo. DB dev lama tetap id acak — jangan jalankan ulang `job seed` di sana (lowongan demo kosong jadi berisi id tak dikenal); reset DB untuk demo skill. Di stack dev, skill job `…0701`, `…0714`, `…0716`, `01a1c91e-cb20-…` diisi manual via SQL;
  - error gateway 502 (service mati, tanpa Retry-After) masih di-retry 2× (±15 dtk); 503 dengan Retry-After langsung tampil;
  - data dev: seeker demo men-dismiss "Frontend kolibri73035 Magang"; akun QA `qa-1794425952244@example.test` dan seeker `e2e-rec-*` tertinggal. Reset: `DELETE FROM ai.job_recommendations/ai.recommendation_runs WHERE user_id=…`;
  - e2e `recommendations-journey` mengandalkan seeker baru tanpa skill tidak pernah mencapai skor 70.
- **AI (S12):**
  - stub rule-based; LLM asli belum diuji dengan kunci;
  - dropdown resume memilih resume utama, hasil yang tampil adalah analisis terbaru (bisa resume lain);
  - hasil lama tampil dalam bahasa saat dibuat; paging riwayat >10 item belum diuji di browser;
  - service ai kini wajib `AI_PROVIDER` (container lama tanpa env akan gagal start).
- **Chat (S11):**
  - presence multi-instance eventually consistent; tab tersembunyi yang di-throttle browser bisa tampil offline di antara ping;
  - blokir tidak dipush live (pihak lain melihatnya saat refetch atau saat kirim → 409);
  - data dev: percakapan demo `…1101` berisi pesan QA; percakapan Sari Kedua `01a1cb1a-…` terblokir. Reset dengan `DELETE FROM chat.conversations` lalu `docker compose --profile all run --rm --no-deps chat seed`;
  - QA dua akun memakai origin `http://127.0.0.1:8080` (jar cookie terpisah): container chat dijalankan dengan `FINDME_CHAT_ALLOWED_ORIGINS="http://localhost:5173,http://127.0.0.1:8080"` dan garage-init dengan `FINDME_S3_CORS_ORIGINS` yang memuat origin itu;
  - Playwright `webServer` (build web) bisa melewati 60 s: build dulu dan jalankan `pnpm --filter @findme/web preview` sebelum `playwright test --project stack`;
  - testcontainers kadang gagal "rootless Docker is not supported on Windows" saat paket integrasi jalan paralel; jalankan dengan `-p 1`.
- **Campus (S10):**
  - kampus demo "Universitas Demo FINDME" belum diverifikasi admin, jadi badge-nya selalu versi muted;
  - campus stats membaca semua id mahasiswa terverifikasi per request (wajar untuk skala kampus);
  - `GET /organizations/campuses` memakai `word_similarity` tanpa index (seq scan, dibatasi rate limit 60/menit per IP);
  - kotak cari picker kampus menyimpan teks terakhir setelah request sukses;
  - E2E stack paralel penuh bisa kena rate limit register (`auth:Register:<ip>` di Valkey); jalankan per journey atau hapus key tersebut.
- **Applications (S8):**
  - lamaran seed `S8.sql` tanpa objek salinan resume (unduhannya 404 di storage);
  - `ats_score`/`skill_badges` kosong sampai slice AI; filter skill tanpa data di stack dev (skill seed tanpa id stabil);
  - timeline seeker tidak menampilkan tahap yang benar dilewati (tidak ada riwayat status);
  - analytics: clicks/sources/profile views/followers belum dilacak (`null`); `views` lifetime, tidak terfilter tanggal.
- **Docker Desktop gRPC:** setelah rebuild stack, gRPC Job→User sempat menggantung (DeadlineExceeded, log User kosong); pulih dengan `docker compose restart user`.
- **Search (S7):**
  - pengunjung anonim selalu memicu 401 `POST /auth/refresh` di konsol (bootstrap sesi S1, bukan bug S7);
  - sitemap index mencantumkan `/sitemaps/blog.xml` yang masih 404 sampai S19;
  - tes perf `TC-JOB-318` berbasis waktu (p95 ~55 ms vs 100 ms);
  - dedup view anonim per IP (NAT dihitung satu);
  - seed S7 menambah 6 job aktif (tes seed menghitung 9/7).
- **Job (S6):**
  - migrasi `20261110045354_jobs` diubah di tempat (bobot ADR-0014); DB yang menjalankan versi lama branch ini harus `job migrate down` lalu `up`;
  - seed S6 tanpa skill;
  - nama kategori berbahasa Inggris;
  - lowongan tanpa lokasi boleh terbit;
  - commit yang masih gagal saat drain → Payment meng-expire reservasi (post kembali).
- **Payment (S5):**
  - Xendit belum diuji dengan kunci asli;
  - label "Close" dialog shadcn masih bahasa Inggris.
- **Docker Desktop (Windows):** port forward Traefik/Mailpit/Garage kadang macet setelah rebuild container lain (curl 000 / ECONNRESET); jalankan `FINDME_UPSTREAM=docker docker compose --profile all up -d --force-recreate --no-deps traefik mailpit garage`.
- **E2E flaky:**
  - `TC-UI-1203` theme toggle gagal saat paralel (lulus dengan `--workers=1`);
  - suite stack hampir menyentuh batas register 10/menit per IP: setiap registrasi tambahan di tes baru bisa membuat tes berikutnya kena 429 (S5 menggabungkan journey billing jadi satu employer).
- **Seed S5:** stack docker perlu `docker compose --profile all run --rm --no-deps payment seed` supaya ada plan.
- **Python di Windows** menulis CRLF; `core.autocrlf=true` menormalkan ke LF saat commit.
- **Notification:**
  - request unread count lonceng kadang terkirim 2× saat halaman dimuat (boros, tapi tidak salah);
  - durable baru mulai dari awal stream (deploy pertama mengirim welcome ke akun 7 hari terakhir);
  - email event tidak punya bahasa per user (dikirim bilingual).
- **E2E flaky:** `TC-USER-201` sekali gagal di run stack paralel (sesi 08), lalu lulus 2× saat diulang.
- **Parser resume:** heuristik. PDF multi-kolom bisa salah urut; pendidikan butuh jenjang yang dikenali (SMA/SMK, D3, S1, S2).
- **Durasi video:** dari browser, tidak diperiksa ulang server-side. `thumbnail_url` selalu null.
- **Port bentrok:** container `spendtime-platform-dev-*` memakai port 5432/6379/8025/3900 yang sama dengan infra FINDME; jalankan hanya salah satu. Stack FINDME (`docker compose --profile all`) masih menyala di akhir sesi 07.
- **Ryuk lokal:** tes integrasi lokal butuh `TESTCONTAINERS_RYUK_DISABLED=true`. Kadang satu tes gagal ~0.07s saat start container ketika banyak paket jalan paralel; lulus di-rerun.
- **Service lain:** belum memakai `authjwt.SpecMiddleware`, `ratelimit`, dan `s3x`. Itu dikerjakan oleh slice masing-masing.
- **Rate limit di e2e:** suite stack tidak bisa diulang dalam satu menit karena 429 (10/menit per IP).
- **Body limit dari host Windows (Q2):** `TC-SEC-206` flaky dari host (lulus 1/5): Traefik menjawab 413 dalam <1 ms, tapi port forwarding Docker Desktop kadang tidak meneruskannya ke klien yang mengirim body 1 MiB penuh tanpa `Expect: 100-continue`. Dari container di network compose 6/6 dapat 413 (security-review.md §8.1).
- **UI i18n/theme flaky (Q2):** `TC-UI-1201`/`1203`/`1204` (`ui/i18n-theme.e2e.ts`) gagal 2/106 per run paralel penuh, juga di build `main` (klik sebelum hidrasi); lulus saat dijalankan sendiri.
- **Stack e2e per file (Q2):** di satu run paralel, ±22 journey kena 429 `Login`/`Register` per IP. Jalankan per file dan hapus key `*:172.18.0.1` di Valkey di antara file (bucket per user tetap).
- **Kunci dev:** `secrets/jwt-private.pem` bermode 0644 (dev-only, gitignored).
- **Consumer start order:** consumer gagal kalau stream producer belum ada.
- **Path absolut:** `/ws` dilayani Chat sejak S11; `/webhooks/xendit` sudah di-route.
- **Atribut `lang`:** HTML prerender `/en` masih `lang="id"` sampai app jalan.
- **Watcher Traefik di Windows:** perubahan `routes.yml` butuh restart Traefik.
- **Belum diuji:**
  - Firefox dan WebKit;
  - `pnpm dev:docker` penuh dengan web;
  - OAuth dengan kredensial asli.
- **Peer warning:** `openapi-typescript@7.13` mengharapkan TypeScript 5.
- **E2E stack di container:** Traefik harus dijalankan dengan `FINDME_UPSTREAM=docker` (default `host` mengarah ke Vite).
- **garage-init:** bisa gagal saat `apk add` (jaringan); jalankan ulang `docker compose --profile all up garage-init`.
- **Anggota organisasi:** daftar anggota hanya punya email undangan; owner tanpa email/nama. Template invite tidak memakai `inviter_name`.
- **Web S3:** saran autofixer (attachment ganti `use:enhance`/`bind:this`) tidak diterapkan demi konsistensi pola S2.
- **S9 digest:** pencarian due tanpa match di-query ulang tiap 15 menit (biaya linear); >20 match baru per window bisa membuat match lama tidak terkirim; off→daily/weekly mengirim backfill maks 20.
- **Tombol:** sejak U1 Button default 40 px, compact ≥44 px, icon target 48 px (TC-UX-104).
- **Refresh terputus (S1, untuk owner):** refresh yang dibatalkan klien (navigasi penuh saat `POST /auth/refresh` belum selesai) bisa sudah me-rotasi token di DB (`pgtx: commit: context canceled`, 499) tanpa cookie baru sampai ke browser; load berikutnya dapat `409 REFRESH_IN_PROGRESS` 4× lalu dianggap logout, dan setelah 10 detik token lama = reuse (family dicabut). Terlihat di e2e TC-ADMIN-720 (tes diperbaiki: tunggu refresh selesai). Perbaikan produk (mis. mengembalikan penerus dalam grace) mengubah keputusan S1 dan beririsan dengan Q2 (replay refresh token), jadi tidak dikerjakan di Q1.
- **Docker Desktop (Q1):** engine sempat hang (`docker ps` 500/timeout, distro tetap Running); `docker desktop restart` memulihkan, container `findme` naik lagi sehat.
- **Data dev:** akun QA S9 di-`suspended` (tidak ada alur hapus akun), lowongan dan organisasi QA di-soft-delete. Akun QA sesi S4/S8 dan data `e2e-*` dari journey e2e masih ada.


## Next action
- Q4 (owner UAT) sesuai TODO, atau lanjutkan sisa Q3 setelah owner memutuskan. Push dan CI sesi 39 sudah selesai.

## Arsip terakhir
- ai_docs/steps_done/39-u7-merge-bundle-trim.md
