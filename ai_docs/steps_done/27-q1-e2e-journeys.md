# Sesi 27 — Q1 Journey end-to-end penuh dan regresi

**Tanggal:** 2026-11-16 WIB
**Status:** completed with deviations (ketiga item TODO Q1 terkirim dan lulus di gate run eksklusif; tes browser akhir BLOCKED, lihat Deviasi)

## Yang dikerjakan
- Gerbang Q1 di branch `slice/Q1-e2e-journeys` (worktree `findme-wt/Q1`), dikerjakan paralel dengan Q2 dan Q3 di worktree lain.
- **Contract conformance:** `testkit.ConformResponses` membungkus handler HTTP di tes transport kedelapan service. Setiap respons divalidasi ke spec bundel (status harus dideklarasikan, body sesuai schema; 5xx yang tidak dideklarasikan harus berupa `ErrorEnvelope`; XML sitemap harus well-formed).
- **Temuan nyata dari conformance:** 26 operasi mengembalikan `422 VALIDATION_FAILED` dari validator request (UUID/slug/cookie yang salah format) tanpa mendeklarasikan `422` di kontrak. Kontrak diperbaiki; handler tidak berubah.
- **Migrasi down lalu up:** subcommand baru `migrate reset` (goose `DownTo(0)`), helper `servicetest.MigrationRoundTrip`, dan tes `TC-Q1-MIGRATIONS` untuk 8 service di Postgres testcontainers. Script `pnpm db:roundtrip` untuk database compose disiapkan dan ditambahkan ke job CI `e2e` (manual).
- **Journey Playwright:** `tests/e2e/journeys/{seeker,employer,campus,admin}.journey.e2e.ts` di project `journeys` (Desktop Chrome) dan `journeys-mobile` (Pixel 7). Semua data dibuat unik per run.
- **Rate limit e2e:** `tests/e2e/support/ratelimit.ts` menunggu `Retry-After` pada 429 untuk register/login/forgot-password (per IP). Dipakai journey Q1 dan semua tes `stack` lama.
- **Stabilitas suite:** `TC-AI-601` kini mengisi kota profil dulu (kartu pertama tidak lagi bergantung pada lowongan e2e lain); `TC-UI-1201`: klik switcher bahasa sebelum hidrasi kini juga menyimpan pilihan (perbaikan produk `apps/web/static/locale-choice.js`, dimuat di `app.html`), dengan tes baru yang menahan bundle `_app` agar klik pasti terjadi sebelum hidrasi.

## Perubahan
- **Ditambah:** ADR-0033; `packages/go-kit/testkit/conformance{,_test}.go`; `packages/go-kit/service/servicetest/**`; `services/*/migrations/roundtrip_integration_test.go`; `scripts/db-roundtrip.mjs`; `tests/e2e/journeys/**`; `tests/e2e/support/ratelimit.ts`.
- **Diubah:** `go-kit/service` (`migrate reset`); env tes transport 8 service (bungkus conformance; Job: tes performa mengukur handler tanpa wrapper); 13 file `contracts/openapi/**` (+422) beserta kode generate; `package.json` (`db:roundtrip`); `.github/workflows/ci.yml` (langkah round trip, timeout e2e 40 menit); `tests/e2e/playwright.config.ts`; 20 tes `tests/e2e/stack/*`; `tests/e2e/ui/i18n-theme.e2e.ts`; docs API.md §1.5, TDD §3/§12.1/§13/§14.1, TODO Q1.
- **Dihapus:** tidak ada.

## Keputusan
ADR-0033 (Proposed, keputusan agen):
- Conformance di tes API Go (bukan validasi respons Playwright dengan ajv, bukan Schemathesis): tanpa dependency baru, mencakup semua jalur error.
- Status yang tidak dideklarasikan = gagal, kecuali 5xx yang tetap harus berbentuk error envelope.
- `migrate reset` + tes round trip testcontainers + `pnpm db:roundtrip` (bukan hanya loop `migrate down` di script).
- 429 per-IP di e2e ditunggu (bukan menaikkan limit lewat env, bukan retry di `page.route`).

## Verifikasi
- `pnpm gen` bersih (exit 0); `pnpm lint` 22/22; `pnpm typecheck` 21/21; `pnpm test` 21/21.
- `golangci-lint run --build-tags=integration` di go-kit, job, auth, admin: 0 issues.
- Integrasi transport HTTP 8 service dengan conformance: semua ok (job 230 s, ai 64 s, dst.).
- `TC-Q1-MIGRATIONS` 8 service: semua ok; `servicetest` dan `TestMigrateReset` go-kit: ok.
- Playwright `journeys` + `journeys-mobile` paralel (6 worker) terhadap stack bersama: 8/8 lulus, tetapi pada versi sebelum commit `efdc58b`. Versi journey yang di-commit (walker antrean verifikasi admin, daftar lowongan admin difilter `organization_id`, `expectSearchSettled` di campus/admin) belum pernah dijalankan; item journey di TODO Q1 dibuka lagi (`[ ]`) sampai dijalankan ulang di stack yang responsif.
- Suite Playwright penuh (chromium, mobile, stack, journeys, journeys-mobile) terhadap stack bersama: 128/130 lulus; 2 yang gagal (`TC-AI-601`, `TC-UI-1201`) diperbaiki lalu lulus saat dijalankan ulang terpisah.
- Integrasi penuh `go test -p 1 -race -tags=integration ./...` di 9 modul: go-kit, auth, user, chat, payment, ai, admin, notification lulus. Job: paket `transport/grpc` gagal sekali saat start container (17 tes 0.00s) lalu lulus saat diulang sendiri (137 s); `TC-JOB-318` (p95 pencarian < 100 ms) gagal di bawah `-race`, dan gagal juga di `main` (dicek di worktree `main` terpisah), jadi bukan regresi Q1 (overhead race detector; ranah Q3).
- Run ulang suite penuh setelah perbaikan tidak bisa diselesaikan: gateway `:8080` dan `docker compose ps` berhenti merespons (timeout) di tengah sesi, sementara Q2/Q3 memakai stack yang sama. Hasil suite penuh terakhir yang valid adalah 128/130 di atas.
- Catatan: stack bersama dibangun dari `main`, jadi journey menguji kode `main`; perubahan branch ini kontrak, tes, guard `migrate reset --confirm=<schema>` dan listener pilihan bahasa di web, tanpa perubahan handler.

## Gate run dengan akses eksklusif
- Docker Desktop hang di awal (`docker ps`/`info` 500 lalu timeout); dipulihkan dengan `docker desktop restart`.
- Stack di-rebuild dan di-recreate dari branch ini (`FINDME_UPSTREAM=docker COMPOSE_PARALLEL_LIMIT=2 docker compose --profile all up -d --build --wait`), semua container healthy.
- `pnpm db:reset` lalu `pnpm db:roundtrip`: exit 0; 32 Down section (8 service) sampai versi 0, lalu up dan seed, app di-restart dan sehat.
- Run penuh pertama (`pnpm test:e2e`): 129 lulus, 3 gagal:
  - `TC-Q1-SEEKER` dan `TC-AI-638`: `429` dari limit per-IP Traefik (300/menit, burst 100); suite mengirim 600–800 request API per menit dari satu IP. Keputusan ADR-0033 no. 9: limit dibaca dari env `FINDME_GATEWAY_RATELIMIT_AVERAGE`/`_BURST` (default tetap 300/100), suite penuh memakai 3000/1000 (job CI `e2e` juga).
  - `TC-UI-1203`: klik tombol tema sebelum hidrasi hilang. Fix produk: `ThemeToggle` disabled sampai `onMount`; tes baru menahan bundle `_app` (merah dulu di build lama, lalu hijau).
- Run kedua di DB fresh (limit dinaikkan): 132 lulus, 2 gagal:
  - `TC-USER-201`: resume baru yang sudah ter-parse sebelum polling melihat `pending` tidak me-refresh daftar pengalaman. Fix produk `parseFinished` (resume baru yang sudah selesai juga dihitung), unit test baru (merah dulu).
  - `TC-ADMIN-720`: halaman admin bersama ter-logout karena `goto` berikutnya membatalkan `POST /auth/refresh` yang sudah me-rotasi token (499, lalu 4× `409`). Fix tes: tunggu refresh 200 sebelum lanjut. Kelemahan produk dicatat untuk owner (CURRENT_STATE).
- Run ketiga di DB fresh (`db:reset` + `db:roundtrip` lagi): **134/134 lulus** (4.7 menit; chromium, mobile, stack, journeys, journeys-mobile). Run keempat di data yang sama: **134/134 lulus**.
- Ketiga item TODO Q1 dicentang.
- Verifikasi lokal di commit akhir: `pnpm gen` bersih tanpa drift; `pnpm lint` 22/22; `pnpm typecheck` 21/21; `pnpm test` 21/21; `go test -race -tags=integration -p 1 ./...` (`TESTCONTAINERS_RYUK_DISABLED=true`) di 9 modul semuanya lulus (go-kit, auth, user, job termasuk TC-JOB-318 kali ini, chat, payment, ai, admin, notification).
- Stack ditinggalkan dengan `pnpm db:reset` (seed normal) dan `traefik` kembali ke limit default 300/100.

## Isu terbuka
- E2E hanya Chromium (Desktop Chrome, Pixel 7); Firefox/WebKit dicatat sebagai gap di ADR-0033 keputusan 7 (SRS C3 tetap berlaku).
- `TC-AI-601` dulu bergantung data (kartu teratas bisa lowongan e2e tanpa skill di kota lain, tanpa alasan). Setelah review putaran 2 profil tes memilih semua jenis pekerjaan, jadi setiap lowongan punya alasan "Jenis pekerjaan cocok" tanpa mengubah urutan; belum dijalankan ulang di stack.
- Data dev: akun/organisasi/lowongan `e2e-q1-*` dari journey tertinggal di stack bersama.

## Review putaran 2 (fix)
- `TODO.md`: item journey dibuka lagi; journey hasil `efdc58b` belum pernah lulus (gateway `:8080` masih timeout saat fix ini).
- `findInVerificationQueue` (admin journey): seluruh walk diulang dalam `expect(...).toPass()` (90 s), jadi baris yang hilang dari halaman sebelumnya (diverifikasi worker lain) tidak membuat walker melewatkan perusahaan.
- `app.html`: `locale-choice.js` dimuat dengan `defer`, tidak lagi memblokir first paint (LCP, ranah Q3). Tidak di-inline karena CSP ketat `self` (TDD §5) akan memblokir script inline.
- `ratelimit.ts`: timeout 0 (`--debug`, `--timeout=0`) tetap tak terbatas setelah 429.
- `testkit.ConformResponses`: prefix diambil dari path `servers[0].url` (juga untuk URL absolut); tes gagal di cleanup kalau semua request di bawah base path tidak cocok operasi mana pun (cek conformance diam-diam mati).
- `TC-AI-601`: komentar yang salah diperbaiki; profil memilih kelima jenis pekerjaan sehingga kartu teratas selalu punya alasan. Skor rule maks 65 (gabungan stub maks 58), filter 70 tetap kosong.

## Tahap 4–8 (demo, review, tes akhir, PR)
- **Demo browser (tahap 4):** semua 9 skenario BLOCKED. Docker engine hang (Q2 build terpasang), gateway `:8080` dan Mailpit `:8025` tidak menjawab. Tidak ada perubahan.
- **Review putaran 1** (xhigh manual atas `main...HEAD`, karena skill code-review berjalan forked tanpa mengembalikan temuan) → NEEDS CHANGES, 6 temuan (1 medium, 5 low). Semua 6 diperbaiki (`efdc58b`, `b946407`, `9e7104b`, `0dee0a7`). Dilewati: pola `networkidle` di `tests/e2e/stack/campus-journey.e2e.ts` (bukan diff Q1); proyek Firefox/WebKit (dicatat sebagai gap, ADR-0033 keputusan 7).
- **Review putaran 2** (xhigh manual; skill forked berjalan di checkout `main` dan 14 temuannya tentang kode S20, dibuang) → NEEDS CHANGES, 6 temuan (1 medium, 5 low). Semua 6 diperbaiki (`46b49b9`, `af48354`, `7699a0f`, `522e4a6`), 0 dilewati.
- **Gate run eksklusif** sesudah review putaran 2: lihat bagian di atas; menemukan dan memperbaiki 3 bug lagi (`d6a294e`, `c26e263`, `ff1ec8f`, `0950ffe`).
- **Tes browser akhir (tahap 7), satu putaran saja:** 8/8 skenario BLOCKED. Semua route web di `:8080` membalas `502` karena Traefik terakhir di-recreate tanpa `FINDME_UPSTREAM=docker` (router `web@file` → `host.docker.internal:5173`, tidak ada yang listen). API (`GET /api/v1/jobs` 200) jalan. Stack tidak diubah.

## Review
Direview: `main...HEAD` dua kali (putaran 1 di `323bd5f`, putaran 2 di `0dee0a7`) → NEEDS CHANGES dua kali.
Setelah review: fix putaran 2 (`46b49b9`..`522e4a6`) dan fix gate run eksklusif (`d6a294e`..`4f412b4`) **tidak direview ulang**. Kode final bukan kode yang terakhir direview; fix tersebut hanya diverifikasi oleh `pnpm lint/typecheck/test`, integrasi Go, dan dua run e2e 134/134.

## Deviasi (keputusan owner di chat, demi waktu)
- Tes browser akhir hanya satu putaran, tanpa fix/uji ulang; semua 8 skenario BLOCKED (502 di route web, penyebab: konfigurasi upstream Traefik, bukan kode).
- Rebuild container per gate dilewati bila image tidak berubah.
- Tuning load test Q3 dipotong (ranah Q3, dicatat untuk konteks).
- Demo browser tahap 4 juga BLOCKED (Docker hang).
- Bukti end-to-end Q1 karenanya berasal dari gate run Playwright otomatis (134/134 dua kali), bukan dari demo manual.

## Batasan saat ini
- ADR-0033 masih Proposed (termasuk keputusan 9: limit per-IP gateway dari env).
- E2E hanya Chromium (Desktop Chrome, Pixel 7).
- Refresh yang dibatalkan klien bisa me-rotasi token tanpa cookie sampai (S1, untuk owner/Q2).
- Q1, Q2, Q3 dikembangkan paralel; `CURRENT_STATE.md`, `TODO.md`, `TRACEABILITY.md` kemungkinan konflik saat merge. Urutan merge yang disarankan Q1 → Q2 → Q3.
- Traefik stack bersama saat ini berjalan tanpa `FINDME_UPSTREAM=docker` (web 502).

## Next action
Owner mereview dan me-merge PR Q1, recreate traefik dengan `FINDME_UPSTREAM=docker`, lalu menjalankan CI manual dengan e2e.
