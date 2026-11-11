# Sesi 14 — S10 Campus integration

**Tanggal:** 2026-11-11 WIB
**Status:** completed

## Yang dikerjakan
Slice S10 (FR-801–FR-805) dikerjakan lewat `impl-todo` dari kontrak sampai PR:
- **Seeker:** mengajukan afiliasi kampus (NIM, email akademik opsional, bukti KTM) di `/seeker/campus` dan melihat statusnya.
- **Staf kampus:** memverifikasi atau menolak di `/campus/students` dan melihat dashboard serta statistik magang di `/campus`. Staf juga memasang lowongan khusus kampus dan memantau pelamarnya di `/campus/jobs` dan `/campus/applicants/[id]`.
- **Lowongan `campus_only`:** hanya terlihat oleh mahasiswa yang diverifikasi kampus audiens, dan hanya mereka yang bisa melamar dan menyimpannya. Lowongan ini tidak pernah muncul untuk anonim, role lain, atau sitemap.
- **Badge:** lencana mahasiswa tampil di profil. Kampus yang belum diverifikasi admin mendapat badge versi muted.

## Perubahan
- **Ditambah:**
  - Kontrak:
    - `contracts/openapi/user/affiliations.yaml`, `contracts/openapi/job/campus.yaml`;
    - RPC `ListCampusStudentIDs`;
    - field `verified_organization_ids` (respons `CheckCampusAudienceAccess`), `verified_campuses` (+`campus_verified`).
  - User: migrasi `20261111040025_student_affiliations.sql`, `domain/affiliation.go`, `app/profile/affiliation*.go`, `adapter/postgres/affiliations.go` + query, `adapter/job` (client gRPC ke Job), handler HTTP/gRPC, seed `S10.sql`.
  - Job: `app/campus` (direktori + statistik), `adapter/postgres/campus.go` + `campus.sql`, `adapter/user/campus_audience.go`, port audiens di jobs/applications/saved, `campus_handlers.go`, seed `S10.sql`.
  - Web: fitur `lib/features/campus/**` (picker, form afiliasi, dashboard, daftar mahasiswa, form tolak, badge), route `/seeker/campus` dan `/campus/**`.
  - Tes:
    - integrasi `affiliation_integration_test.go` (store, HTTP, gRPC) dan `campus_integration_test.go`;
    - unit `campus.test.ts`;
    - e2e `campus-journey.e2e.ts`.
  - ADR-0022.
- **Diubah:**
  - Query search/apply/save Job (audiens).
  - `jobs.Update` (audiens terkunci setelah publish).
  - Allowlist gRPC Job (+user) dan User.
  - Editor lowongan (seksi "Sasaran", prop `campus`) dan halaman job/pelamar (prop `area`).
  - Profil dan preview (badge), `PublishDialog` (teks paket tanpa batas), `AccountMenu`, `OrganizationPrompt` (target sentuh).
  - `go-kit/service` Seed: urut per nomor slice.
  - `compose.yaml` dan `.env.example`: wiring gRPC User→Job.
  - Tes seed S3 (jumlah lowongan +2).
  - API/TDD/ERD/TODO/TRACEABILITY.
- **Dihapus:** tidak ada.

## Keputusan
Semua tercatat di ADR-0022 (Proposed):
- User memakai RPC Job yang sudah ada, tanpa RPC baru.
- Ada direktori kampus publik.
- Bukti afiliasi wajib.
- Satu request terbuka per kampus, maksimal 10 per seeker; request yang ditolak dibuka ulang dengan tanggal baru.
- Setiap anggota kampus boleh memutuskan request, sekali saja, dan verifikasi bersifat final.
- Satu panggilan audiens per search; kalau User down, search turun ke lowongan publik saja.
- Mahasiswa terverifikasi boleh melamar dan menyimpan lowongan `campus_only`.
- Audiens lowongan terkunci setelah publish.
- `completed` dan `dropped_out` di statistik magang bernilai `null`.
- Badge membawa `campus_verified`, nama kampus di-cache 10 menit, bukti dihapus 30 hari setelah keputusan.
- RPC dieja `ListCampusStudentIDs` supaya lolos revive. API, TDD, dan TODO ikut diubah.

## Verifikasi
- `pnpm gen` (tanpa drift), `pnpm lint` (22/22), `pnpm typecheck` (21/21), `pnpm test` (21/21): hijau setelah putaran review 2.
- `go test -race -tags=integration ./...` (`TESTCONTAINERS_RYUK_DISABLED=true`):
  - user dan job hijau setelah perbaikan terakhir di masing-masing service;
  - go-kit hijau.
- Vitest web: 250/250.
- E2E stack, dijalankan per journey:
  - `TC-CAMPUS` lolos, termasuk asersi reset form setelah perbaikan tes akhir;
  - smoke `TC-JOB-301|304`, `TC-JOB-311`, `TC-JOB-354`, `TC-JOB-331`, `TC-USER-201` lolos.
- Run e2e paralel penuh gagal karena rate limit register. Itu efek run massal, bukan regresi: journey yang sama lolos saat dijalankan satu per satu.
- Dites manual: ya, lewat subagent Opus low.
  - Demo pertama 12/12.
  - Tes akhir 13/14: gagal pada reset form afiliasi dan target sentuh mobile.
  - Setelah perbaikan, retest 5/5 (validasi, submit + reset + duplikat, verifikasi + badge, mobile 44px, smoke).
  - Klik di subagent memakai JS karena pane tersembunyi, jadi buka bukti di tab baru dengan klik asli belum terverifikasi.
- Teks intro `/seeker/campus` diubah setelah retest dan hanya dicek dengan typecheck.

## Review
Direview: `main...HEAD`, dua putaran `/code-review xhigh`.
- **Putaran 1, NEEDS CHANGES (12 temuan):**
  - 10 fixed: link billing di editor kampus, audiens terkunci, cache nama, sweep di luar tx, query dashboard, paging dibatasi, rate limit direktori, `pickFile`, TC-ID, fallback pop-up.
  - 2 dilewati: presign avatar (field kontrak) dan query member duplikat (paket `campus` tanpa Tx `jobs`).
- **Putaran 2, NEEDS CHANGES (4 temuan):**
  - 2 fixed: badge kampus belum terverifikasi, tanggal request yang dibuka ulang.
  - 2 dilewati: gRPC per search sudah ditimbang di ADR; penanda di kartu search butuh perubahan kontrak list.

Setelah review, kode final berubah dan perubahan ini belum direview ulang:
- fix putaran 2 (`cd41f7b`);
- perbaikan dari tes browser akhir: reset form, target sentuh, teks dialog verifikasi;
- teks intro afiliasi.

## Batasan saat ini
- Alert lowongan `campus_only` belum ada.
- Tidak ada revoke verifikasi dan tidak ada notifikasi keputusan ke mahasiswa.
- Statistik magang selesai/berhenti tidak dilacak.
- Kampus demo belum diverifikasi admin, jadi badge-nya selalu versi muted.
- Picker menyimpan teks cari terakhir.
- Data QA di DB dev:
  - Budi terverifikasi di kampus demo;
  - lamaran dan lowongan tersimpan Budi;
  - lowongan `QA *` dari tes browser;
  - organisasi dan akun `e2e-*`.

## Next action
Owner mereview PR S10 dan memutuskan ADR-0022. Setelah merge, cek CI `main` dan jalankan e2e manual.
