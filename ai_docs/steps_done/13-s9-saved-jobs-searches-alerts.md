# Sesi 13 — S9 saved jobs, saved searches, job alerts

**Tanggal:** 2026-11-11 WIB
**Status:** completed

## Yang dikerjakan
- Slice S9 (FR-351..FR-356) lewat `impl-todo` di branch `slice/S9-saved-jobs-alerts`, dibuat dari `main` `7c67f2b` (S8 sudah di-merge lewat PR #19).
- **Job:**
  - save/unsave idempotent;
  - daftar lowongan tersimpan, berhalaman;
  - CRUD pencarian tersimpan, maksimal 20 per seeker;
  - `is_saved` di hasil search dan detail;
  - matcher instant (consumer `job-alert-matcher` atas `findme.job.posted.v1`);
  - digest harian/mingguan (ticker 15 menit, `FOR UPDATE SKIP LOCKED`);
  - retensi `job_alerts` 90 hari;
  - event `findme.job.alert_triggered.v1`.
- **Notification:** consumer `notification-job-alerts` (notifikasi in-app `job_alert` + email bilingual `job_alert`), mengikuti preferensi `job_alerts`.
- **Web:**
  - tombol bookmark di kartu dan detail lowongan;
  - "Simpan pencarian" di halaman search;
  - `/seeker/saved` (lowongan tersimpan) dan `/seeker/saved/searches` (ubah frekuensi di tempat, lihat hasil, ganti nama, hapus);
  - tautan di AccountMenu dan dashboard seeker;
  - teks notifikasi `job_alert`;
  - pesan `id` dan `en`.

## Perubahan
- **Ditambah:**
  - `contracts/openapi/job/saved.yaml`, `contracts/events/job/alert_triggered.v1.schema.json`;
  - `services/job/migrations/20261110163751_saved_jobs_searches_alerts.sql`, `queries/{saved,alerts}.sql`, `adapter/postgres/{saved,alerts}.go`, `app/saved/**`, `domain/saved.go`, `transport/events/alert_matcher.go`, `transport/http/saved_handlers.go`, `seeds/S9.sql`;
  - `services/notification/internal/transport/events/job_alert_triggered.go`;
  - `apps/web/src/lib/features/saved/**`, `routes/seeker/saved/**`;
  - `tests/e2e/stack/saved-journey.e2e.ts`;
  - `ai_docs/adr/0021-saved-jobs-searches-and-alerts.md`.
- **Diubah (di luar Owns, minimal):**
  - `contracts/openapi/job.yaml` (4 `$ref`);
  - `job/search.yaml` (`is_saved`);
  - `search_handlers.go`, `server.go`, `cmd/job/main.go`;
  - `notification` `templates.go` dan `cmd`;
  - web: `JobCard`, `JobDetailView`, `JobSearchPage`, `AccountMenu`, `notifications/text.ts`, `routes/seeker/+page.svelte`, fixture `job-search.test.ts` (`is_saved`);
  - `organization_integration_test.go` (langkah down S9 di uji down/up migrasi).
- **Docs:** `API.md` §6.12 dan katalog event, `ERD.md` §6.9/6.10, `TRACEABILITY` (FR-351..356 ✅), `TODO` (S9 dicentang; frekuensi `off` ditambahkan sesuai SRS).
- **Dihapus:** tidak ada.

## Keputusan
ADR-0021 berstatus Proposed (keputusan agen; owner boleh membatalkan):
- **`filter_params`** = filter `GET /jobs` (multi-select berupa array). Contoh di API.md dan kolom ERD disesuaikan.
- **Matching** lewat SQL yang mencerminkan WHERE clause search S7.
- **Dedup** lewat `jobs_snapshot @>` plus indeks GIN, tanpa tabel baru.
- **Event** ditambah field `saved_search_name` dan `jobs`.
- **`is_saved`** ditambahkan di `JobListItem`/`JobDetail`; kalau lookup gagal, nilainya `false` (tidak 500).
- **Save** hanya untuk lowongan yang punya halaman publik (active, closed, atau expired). `201` untuk save baru, `200` kalau sudah tersimpan. Unsave selalu `200`.
- **Digest:**
  - kandidat = lowongan yang diposting setelah pencarian dibuat, dalam 90 hari, maksimal 20 per alert;
  - pencarian tanpa match tetap due dan dicek lagi tiap tick;
  - satu pencarian gagal dicatat di log lalu dilewati;
  - `campus_only` tidak di-alert sampai S10.
- **`alert_frequency`** default `off`.

## Verifikasi
- **Monorepo:** `pnpm gen && pnpm lint && pnpm typecheck && pnpm test` setelah fix putaran 2 (commit `a322c97`). Hasil: gen tanpa drift; lint 22/22, typecheck 21/21, test 21/21 task.
- **Integrasi:** `go test -race -tags=integration -count=1 ./...` di `services/job` dan `services/notification` semuanya ok (perlu `TESTCONTAINERS_RYUK_DISABLED=true`).
- **Vitest web:** 239 passed.
- **Lint Go:** `golangci-lint` 0 issue di job dan notification.
- **E2E (`--project=stack`, Docker, setelah rebuild):** `saved-journey`, `search-journey`, `applications-journey`, `notification-journey`, `jobs-journey` 5/5 passed.
  - Sebelumnya `applications-journey` sempat gagal karena gRPC Job→User DeadlineExceeded setelah rebuild. Pulih dengan `docker compose restart user` (batasan lama).
- **Tes manual (subagent Opus low):** ya.
  - Demo 1: 9/9 PASS. Temuan kecil: plural "1 new jobs" di email en, sudah diperbaiki.
  - Tes akhir: 10/10 PASS, termasuk smoke S4/S6/S7/S8, mobile 375px, dan `en`.

## Review
- **Putaran 1** (`/code-review xhigh main...HEAD`): 10 temuan, 7 diperbaiki (`3895d05`):
  - matcher instant mengunci baris pencarian (`FOR UPDATE OF s`);
  - kegagalan digest per pencarian diisolasi (tes baru `DigestSkipsFailingSearch`);
  - error filter dari server ditampilkan;
  - `toOrgCard` dipakai ulang;
  - cabang error no-op dihapus;
  - invalidasi cache dobel dihapus;
  - state busy per baris.

  3 dilewati:
  - duplikasi predikat matcher (sqlc tidak punya fragmen bersama; dicatat di ADR);
  - re-query pencarian tanpa match tiap tick (sengaja, dicatat di ADR);
  - `signedLogo` duplikat lintas paket (helper kecil, beda paket).
- **Putaran 2:** 5 temuan, 4 diperbaiki (`a322c97`):
  - update optimistis bookmark membatalkan query yang sedang jalan dan me-resync search;
  - `is_saved` turun ke `false` kalau lookup gagal;
  - pola slug dicek di consumer email dan di schema event;
  - log palsu saat shutdown dihapus.

  1 dilewati: transaksi per lookup `is_saved` (semua read store memakai `InTx`).
- **Kode final memuat fix putaran 2 yang tidak direview ulang.** Penjaganya hanya tes otomatis dan tes browser akhir.

## Batasan saat ini
- Digest me-query ulang pencarian due tanpa match setiap 15 menit, jadi biayanya linear terhadap jumlah pencarian.
- Kalau lebih dari 20 match baru per window, match yang lebih lama bisa tidak pernah terkirim.
- Pindah dari off ke daily/weekly ikut mengirim backfill: match aktif sejak pencarian dibuat, maksimal 20.
- Subject email tidak menyebut nama lowongan. Tombol email en tertulis "View jobs" juga untuk satu lowongan.
- Temuan a11y kecil dari tes browser:
  - tombol bookmark ringkas memakai label tetap "Simpan …" dengan `aria-pressed`;
  - target sentuh 32px;
  - field nama di dialog terbaca dari placeholder oleh screen reader (belum diperiksa).
- Data QA tertinggal di stack dev: akun employer QA, lowongan `kenari58217`/`camar48213`, dan pencarian tersimpan QA.

## Next action
Owner mereview PR S9 dan memutuskan ADR-0021 (serta ADR-0020 kalau belum). Setelah merge, cek CI `main` dan jalankan e2e manual.
