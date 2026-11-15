# Sesi 24 — S18 Admin: reports, analytics, billing administration, CMS

**Tanggal:** 2026-11-15 WIB
**Status:** completed (PR dibuka; belum di-merge)

## Yang dikerjakan
- FR-714–FR-720 dan FR-722 di branch `slice/S18-admin-reports-billing-cms` (ADR-0030, Proposed).
- **Laporan:**
  - `POST /reports` untuk semua role yang login: maks 10/jam, satu laporan terbuka per pelapor+target, target tidak dicek.
  - Antrean `/admin/reports` dan resolve dengan aksi review/dismiss/warn/suspend_user/ban_user/remove_job/flag_job.
  - Aksi samping dijalankan di Auth/Job lebih dulu, lalu update laporan dan log ditulis dalam satu transaksi.
- **Statistik harian:**
  - Aggregator `platform_stats` (interval `FINDME_ADMIN_STATS_INTERVAL`, default 1h; retry 1 menit kalau gagal) untuk hari ini dan kemarin.
  - Analytics dengan seri harian (hari tanpa data bernilai null).
  - Dashboard: laporan terbuka, pendapatan bulan ini, growth berbasis rata-rata harian.
- **Billing admin:** Payment `PaymentAdminService` (7 RPC, termasuk `GetAllPlans` baru) untuk tabel langganan/transaksi dan editor paket.
- **CMS:** CRUD + publish, preview markdown in-house yang escape-first.
- **Tombol "Laporkan":** di job publik, organisasi publik, dan `PublicProfileView`.

## Perubahan
- **Ditambah:**
  - `contracts/openapi/admin/{reports,analytics,billing,cms}.yaml`, `contracts/proto/findme/payment/v1/admin.proto`;
  - migrasi Admin `20261115045947_s18_reports_cms_stats` (reports, cms_content, platform_stats, CHECK aksi log);
  - `services/admin/internal/{app/{billing,cms,stats},adapter/payment,…}`;
  - `services/payment/internal/{app/admin,transport/grpc/admin.go,…}`;
  - web `routes/admin/{reports,analytics,billing,cms}`, `lib/features/{cms,report}`;
  - e2e `tests/e2e/stack/admin-s18.e2e.ts`;
  - seed Admin/Payment `S18.sql`;
  - ADR-0030.
- **Diubah:**
  - dashboard S17;
  - Auth dan Job `DailyStats` (aktor nil = run terjadwal Admin);
  - route Traefik `/api/v1/reports`; `compose.yaml`; `.env.example`;
  - label/log web S17; asersi e2e `admin-journey` (revenue kini terisi);
  - API/ERD/TDD/TODO/TRACEABILITY.
- **Dihapus:** stub 501 sementara (`s18_stubs.go`).

## Keputusan
- Semua keputusan ada di ADR-0030 (Proposed, owner bisa membatalkan).
- **Laporan:** create report di Admin; aturan aksi per target_type; aksi log `review`/`dismiss`/`resolve`. Untuk `remove_job`/`flag_job` tanpa catatan, alasan laporan dikirim ke Job, dan `flag_job` ikut memberi tahu employer.
- **Statistik harian:**
  - Seri analytics = jumlah baru per hari.
  - Aggregator mempertahankan total baris kemarin dan memakai aktor nil. Auth/Job/Payment menerimanya hanya untuk `GetDailyStats`.
  - Growth = rata-rata harian per jendela 30 hari, sehingga jendela yang baru sebagian terisi tidak menggelembungkan angka.
  - Pendapatan bulan ini menanyakan Payment untuk hari tanpa baris.
- **Billing admin:**
  - Hapus paket: 409 `PLAN_IN_USE` kalau masih ada langganan pending/active/suspended. Selain itu paket dihapus kalau belum pernah dipakai, atau dinonaktifkan kalau pernah.
  - Paket campus partnership tidak bisa diubah.
  - Nama organisasi diambil best-effort lewat Job, maks 8 paralel.
- **CMS:**
  - Slug unik di antara konten hidup.
  - Loop parent → 422; hapus item yang masih punya anak → 409.
  - Markdown di-render dengan renderer in-house, bukan dependency baru (kategori baru butuh owner).
- **Tombol "Laporkan":** tidak ada UI ulasan perusahaan, jadi review belum punya tombol.

## Verifikasi
- `pnpm gen` (tanpa drift), `pnpm lint`, `pnpm typecheck`, `pnpm test`: hijau pada commit `6292a6f` (verifikasi penuh sesudah perbaikan review putaran 2). Web: 405 tes.
- Integrasi (`TESTCONTAINERS_RYUK_DISABLED=true go test -race -p 1 -tags=integration ./...`) admin, payment, auth, job: hijau pada `6292a6f`.
- `golangci-lint run ./...` admin/auth/payment/job: 0 isu. Pada job dengan `--build-tags=integration` ada 2 hit misspell lama (sengaja, S7), bukan dari slice ini.
- E2E stack `admin-s18` + `admin-journey`: 8/8 lulus pada `3391352`. Run sebelumnya gagal karena rate limit login admin; spec diubah supaya login sekali per worker, asersi tidak diubah.
- Dites manual:
  - Demo browser pertama (subagent Opus low): 10/11 PASS. `flag_job` pada job yang sudah di-flag → 409 (aturan S17). Tiga bug UI diperbaiki di `3bc8a16`.
  - Tes browser akhir (subagent Opus low) pada image dari `6292a6f`: 11/11 PASS, tanpa FAIL. Mencakup semua FR, akses ditolak, mobile 375 px, id/en, dan smoke halaman S17/publik.

## Review
- **Putaran 1:** `code-review xhigh main...HEAD` (pada `6ffc1f2`) → NEEDS CHANGES, 8 temuan, semua diperbaiki di `54b54a7`:
  - aktor nil ditolak Auth;
  - log aksi samping hilang saat race;
  - nama org sekuensial;
  - loop parent CMS;
  - link `//host`;
  - total kemarin tertimpa;
  - hapus parent yang punya anak;
  - baca dashboard sekuensial.
- **Putaran 2:** `code-review xhigh main...HEAD` (pada `3bc8a16`) → NEEDS CHANGES, 4 temuan, semua diperbaiki di `6292a6f`:
  - growth jendela parsial;
  - revenue hari yang hilang;
  - pesan 409 aksi samping;
  - label log laporan.
- **Setelah review:**
  - Perbaikan putaran 2 (`6292a6f`) dan perubahan e2e (`3391352`) **tidak direview ulang**. Keduanya hanya dijaga tes otomatis dan tes browser akhir.
  - Review putaran 1 dimulai sebelum demo browser pertama, karena stack Docker sedang dibangun ulang. Urutan ini menyimpang dari skill.

## Batasan saat ini
- **Temuan tes akhir yang tidak diperbaiki** (kode sengaja dibekukan sesudah tes akhir):
  - label sumbu X analytics memakai format bulan/hari AS;
  - pesan loop parent CMS terlalu umum;
  - pesan 409 menyebut "Peringatkan", padahal di dropdown tertulis "Beri peringatan";
  - antrean laporan hanya menampilkan ID target.
- **Laporan:**
  - peringatan (`warn`) tidak dikirim ke user yang dilaporkan, dan pelapor tidak diberi tahu hasilnya (tidak ada event);
  - laporan pesan hanya bisa warn/dismiss.
- **Statistik:** hari ketika Admin mati tidak di-backfill, karena total RPC bersifat live.
- **Lingkungan dev:** Docker Desktop sempat mati (engine 500, distro WSL berhenti). Pulih dengan menghentikan Docker Desktop, `wsl --shutdown`, lalu menjalankan ulang. Build stack penuh dari nol butuh `COMPOSE_PARALLEL_LIMIT=2`, dan `garage-init`/build bisa gagal karena jaringan (ulangi saja).
- **Data dev:** laporan QA (job Data Analyst Nusantara Talenta: ditinjau; organisasinya: diabaikan; "QA S18 fraud test": selesai); paket QA dan konten QA sudah dihapus.

## Next action
- Owner mereview dan me-merge PR S18, lalu memutuskan ADR-0030 (dan ADR-0020..0029 yang masih Proposed).
