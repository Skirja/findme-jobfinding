# Sesi 23 — S17 Admin: users, organization verification, job moderation

**Tanggal:** 2026-11-13 WIB
**Status:** completed (PR dibuka; belum di-merge)

## Yang dikerjakan
- S17 (FR-701..FR-713, FR-721) lewat skill `impl-todo` di branch `slice/S17-admin-moderation`, dikerjakan paralel oleh subagent: kontrak, lalu Auth, Job+Notification, Admin service, dan Web.
- **Auth:** `AdminUserService` (GetAllUsers, GetUser, Suspend, Ban, Restore, Delete, GetDailyStats).
  - Aktor harus akun admin yang aktif. Target admin atau diri sendiri → 409.
  - Kolom baru `suspended_until` dan `status_reason`. Suspend yang sudah lewat masanya diakhiri saat login password/OAuth, refresh, dan forgot-password.
  - Suspend, ban, dan delete mencabut semua sesi dalam satu transaksi. Penanda revoked-sid ditulis dengan konteks yang tidak ikut batal bersama request.
- **Job:**
  - RPC `ListOrganizationsForAdmin` dan `ReviewOrganization` (event verifikasi organisasi lewat outbox).
  - Service baru `JobModerationService` (`GetAllJobs`, `ModerateJob` yang mengembalikan `previous_moderation_status`, `GetDailyStats`).
  - Kolom baru `moderation_reason`, `moderated_by`, `moderated_at`.
  - Event baru `findme.job.moderated.v1`.
- **Notification:** consumer `notification-job-moderated` membuat notifikasi in-app `system` (kind `job_moderated`) dan mengirim email.
- **Admin:**
  - 14 endpoint REST.
  - Tabel `admin.moderation_logs` (aksi termasuk `restore` dan `flag`).
  - Log ditulis setelah RPC sukses. RPC mutasi berjalan lepas dari request dengan timeout 15 dtk.
  - Dashboard memanggil `GetDailyStats` Auth dan Job.
- **Web:** halaman `/admin/{dashboard,users,users/[id],organizations,jobs,logs}`, nav admin, teks notifikasi `job_moderated`, 192 key pesan id/en, dan e2e `admin-journey`.

## Perubahan
- **Ditambah:**
  - kontrak `openapi/admin/{dashboard,users,organizations,jobs,logs,schemas}.yaml`, `proto/findme/job/v1/moderation.proto`, `events/job/moderated.v1`;
  - migrasi Auth `20261112190039_admin_user_status`, Job `20261112190208_job_moderation`, Admin `20261112190144_moderation_logs`;
  - seed S17 untuk Auth, User, Job, dan Notification;
  - `ai_docs/adr/0029-admin-users-organizations-job-moderation.md`.
- **Diubah:**
  - `proto auth/admin_user.proto` dan `job/organization.proto`;
  - jalur login/refresh/OAuth/forgot-password di Auth (lazy expiry);
  - wiring `main.go` Auth, Job, Notification, dan Admin;
  - `compose.yaml` (env gRPC untuk Admin);
  - API/ERD/TDD, TRACEABILITY, dan TODO.
- **Dihapus:** stub `admin_stubs.go`.

## Keputusan
Semuanya ada di ADR-0029 (Proposed):
- **Dashboard:** dibangun live dari `GetDailyStats` Auth dan Job. `total_users` = seeker + employer + campus. Revenue, pending reports, dan growth bernilai `null` sampai S18.
- **Pencarian user:** hanya berdasarkan email, karena nama ada di service User.
- **"Document preview":** memakai materi profil organisasi; tidak ada tabel dokumen.
- **Moderasi lowongan:** `remove` memakai body `action: flag|remove`.
  - flag hanya dari pending/approved;
  - remove menjadikan status `rejected`;
  - approve dari pending/flagged.
- **Pemberitahuan employer:** lewat event baru, bukan transactional email.
- **Aturan status akun:**
  - suspend boleh dari active atau suspended (suspend baru menggantikan yang lama);
  - ban dari active atau suspended;
  - akun banned → 409.
- **Refresh token akun yang tidak tersedia:** tetap 403 `ACCOUNT_UNAVAILABLE` sesuai kontrak lama.
- **Hapus akun:** revoke dengan reason `revoke_all`.
- **Pagination gRPC:** `page_token` berisi offset desimal plus `total`.
- **Kegagalan log setelah aksi commit:** menjawab 500 tanpa rollback.
- **Antrean verifikasi:** diurutkan menurut `updated_at`.
- **Moderasi lowongan draft:** 404.

## Verifikasi
- **Verifikasi lokal penuh di commit final:**
  - `pnpm gen` tanpa drift; `pnpm lint`, `pnpm typecheck`, `pnpm test` hijau (web 352 tes);
  - integrasi `-race -p 1 -tags=integration` untuk auth (11 paket ok), job (8), admin (7), notification (11), dan user (6): tanpa FAIL;
  - `golangci-lint run` di auth, job, admin, dan notification: bersih (dijalankan oleh subagent).
- **E2E** `pnpm test:e2e -g "TC-ADMIN"`: 3/3 lulus di kode final.
- **Demo browser pertama** (subagent Opus low): 15 dari 16 skenario lulus; skenario notifikasi/email hanya lulus sebagian, dan skenario log menemukan bug `old_value` lowongan kosong.
  - Keduanya diperbaiki, ditambah 4 temuan UI lain.
  - Uji ulang (Opus low) lulus 8/8.
- **Tes browser akhir** (Opus low), 14 skenario: 13 lulus, 1 N/A (dua sesi paralel tidak bisa dengan satu cookie jar). Mencakup semua FR plus smoke alur lama: login, pencarian dan detail lowongan, lupa password dan email, daftar lowongan employer, profil organisasi publik.
- **Dites manual:** ya, lewat subagent browser seperti di atas.

## Review
- **Direview:** `main...HEAD`, 2× `code-review xhigh`.
- **Putaran 1:** 7 temuan. 6 diperbaiki:
  - lazy expiry di OAuth dan forgot-password;
  - penanda revoked-sid ditulis tanpa ikut batal bersama request;
  - RPC mutasi Admin tidak ikut batal bersama request;
  - `total_users` tanpa akun admin;
  - flag pada lowongan yang sudah flagged → 409;
  - `isRoleRefused` hanya untuk `ROLE_NOT_ALLOWED`.

  1 dicatat sebagai follow-up di ADR: urutan antrean verifikasi.
- **Putaran 2:** 4 temuan. 2 diperbaiki:
  - antrean verifikasi dimuat ulang tiap 4 menit (URL presigned berlaku 5 menit);
  - link di KPI "Total pengguna" dilepas.

  2 diterima di ADR-0029: forgot-password boleh melakukan lazy reactivation, dan kegagalan log setelah commit menjawab 500.
- **Setelah review:** perbaikan putaran 2 (`c4394b1`) tidak direview ulang. Yang menjaganya: unit test, verifikasi penuh, dan tes browser akhir.

## Batasan saat ini
- Dashboard belum lengkap (revenue, laporan, dan growth menunggu S18).
- `old_value` lowongan pada log yang dibuat sebelum perbaikan tetap null.
- Daftar lowongan employer tidak menandai lowongan yang flagged atau dihapus admin; owner hanya tahu lewat notifikasi dan email.
- Dialog moderasi lowongan default ke "Hapus" (sesuai default API).
- Log menampilkan UUID admin dan entitas, bukan nama.
- Antrean verifikasi bergeser kalau profil organisasi diedit.
- Akun seed S16 (`talent.employer@`, `siti@`, `andi@`) belum punya kontak di Notification.
- Data dev:
  - `andi@` punya entri suspend/restore;
  - beberapa lowongan demo FINDME Demo Tech sudah approved, flagged, atau dihapus;
  - organisasi seed S17 sudah direview;
  - ada organisasi e2e pending "E2E Moderasi …".

## Next action
- Owner mereview dan me-merge PR S17, lalu menjalankan CI manual dengan e2e.
