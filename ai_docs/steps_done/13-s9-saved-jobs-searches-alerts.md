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

## Tindak lanjut setelah PR dibuka (permintaan owner, 2026-11-11)
- **Subjek email notifikasi lowongan** sekarang menyebut lowongan pertama, plus jumlah sisanya ("… dan N lainnya" / "… and N more").
  - `mail.Subject` sekarang menerima data placeholder.
  - Tombol email en diganti jadi "View on FINDME".
  - Tes consumer memeriksa subjek persis.
  - Mailpit menampilkan "Lowongan baru untuk pencarian kamu: Frontend merak10495 Magang / New jobs for your saved search: …".
- **Target sentuh:** tombol bookmark dan "Simpan pencarian" jadi 44px di layar < 640px.
  - Diukur di browser pada 375px: bookmark 44×44, simpan pencarian 164×44, tanpa scroll horizontal.
  - Tombol lain di proyek tetap 32px (ukuran default shadcn), di luar slice ini.
- **Label field "Nama":** dicek di DOM, `input.labels = ["Nama"]` (`for` mengarah ke id formsnap). Tidak perlu diubah; laporan sebelumnya berasal dari alat accessibility-tree subagent.
- **Label tombol bookmark ringkas** sengaja tidak diubah. Label tetap ditambah `aria-pressed` adalah pola toggle ARIA yang benar.
- **Data QA S9 di stack dev dibersihkan** (DB dev, bukan migrasi):
  - 3 lowongan `kenari58217`/`camar48213` dan 2 organisasi QA di-soft-delete;
  - pencarian `camar48213` dihapus;
  - 3 akun QA S9 di-`suspended` (tidak ada alur hapus akun, jadi baris user tidak dihapus supaya tidak ada data yatim lintas skema);
  - akun QA dari sesi S4/S8 dibiarkan.
- **Verifikasi:**
  - `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`: gen tanpa drift; lint 22/22, typecheck 21/21, test 21/21;
  - integrasi `services/notification` (events, mail, notify) ok;
  - e2e `saved-journey`, `notification-journey`, `search-journey` 3/3 setelah rebuild notification dan web;
  - perubahan ini tidak lewat code review.

## Batasan saat ini
- Digest me-query ulang pencarian due tanpa match setiap 15 menit, jadi biayanya linear terhadap jumlah pencarian (desain di ADR-0021).
- Kalau lebih dari 20 match baru per window, match yang lebih lama bisa tidak pernah terkirim.
- Pindah dari off ke daily/weekly ikut mengirim backfill: match aktif sejak pencarian dibuat, maksimal 20.
- `campus_only` belum di-alert; ini bagian S10.
- E2E stack selalu meninggalkan data `e2e-*@example.test` dan lowongan `merak*`/`kolibri*`. Ini perilaku semua journey sejak slice sebelumnya.

## Next action
Owner mereview PR S9 dan memutuskan ADR-0021 (serta ADR-0020 kalau belum). Setelah merge, cek CI `main` dan jalankan e2e manual.
