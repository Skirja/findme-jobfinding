# Sesi 12 — S8 Applications and applicant tracking

**Tanggal:** 2026-11-10 WIB
**Status:** completed (lokal; PR dibuka di akhir sesi lewat `impl-todo`)

## Yang dikerjakan
- Slice S8 (FR-331..339, FR-341) di branch `slice/S8-applications`, dari `main` `f5a3fee`.
- **Seeker:**
  - apply dengan resume pilihan + cover letter;
  - quick apply (resume utama);
  - tracker dengan tab status, sort, dan paging;
  - detail dengan timeline;
  - unduh salinan resume.
- **Employer:**
  - pipeline pelamar per lowongan (filter status/skill/ATS, sort);
  - ubah status per baris dan bulk;
  - dashboard analytics (totals, funnel LayerChart, performa listing).
- **Notification:** consumer `notification-applications`:
  - `application.submitted` → in-app untuk seeker dan owner organisasi;
  - `application.status_changed` → in-app + email ke seeker (FR-338).
- **Proyeksi:** consumer `job-applicant-projection` di `FINDME_USER` (`skill_profile_updated`).
- **gRPC:** `GetApplications` untuk AI sekarang membaca data nyata.

## Perubahan
- **Ditambah:**
  - `ai_docs/adr/0020-applications-and-applicant-tracking.md`;
  - `contracts/openapi/job/{applications,analytics}.yaml`, `contracts/events/application/*`;
  - migrasi `20261110110848_applications.sql` (`applications`, `applicant_search_projection`);
  - `services/job/internal/{domain/application.go, app/applications/**, adapter/{postgres,s3,user}/applications.go, transport/http/applications_handlers.go, transport/events/application_projection.go}`, `seeds/S8.sql`;
  - `services/notification/internal/transport/events/application_{submitted,status_changed}.go`, template `application_status`;
  - `apps/web/src/lib/features/applications/**`, `routes/seeker/applications/**`, `routes/employer/{applicants,analytics}/**`;
  - `tests/e2e/stack/applications-journey.e2e.ts`.
- **Diubah (di luar *Owns*, minimal):**
  - `go-kit/ratelimit`: `x-rate-limit.code`;
  - `go-kit/s3x`: `Put`;
  - `jobs.Entitlements.Analytics` + adapter Payment;
  - `jobs.Service.Applications`;
  - wiring `cmd/job`, `cmd/notification`;
  - `JobDetailView` (panel apply);
  - link "Pelamar (n)" di `MyJobsPage`/`JobEditPage`;
  - `AccountMenu`, dashboard seeker/employer;
  - `notifications/text.ts`;
  - messages;
  - `search-journey.e2e.ts` (CTA apply anonim sekarang link ke login);
  - tes down-migrasi;
  - API.md, ERD.md, TDD.md, TODO.md, TRACEABILITY.md.
- **Dependensi baru:** `layerchart@~2.9.2` (sudah tercantum di TDD §10).
- **Dihapus:** pesan `search_apply_soon`.

## Keputusan
Semua keputusan diambil agen dan dicatat di ADR-0020 (status Proposed, bisa dibatalkan owner):
- **Snapshot:**
  - Job mengunduh lewat `download_url`, cek SHA-256 + magic byte, lalu menyimpan salinan sendiri `findme-resumes/job/applications/<id>`;
  - `resume_url` = `/api/v1/applications/{id}/resume`, yang mengembalikan JSON `{url, expires_at}`.
- **`Idempotency-Key`:**
  - opsional;
  - kolom `idempotency_key` + `idempotency_request_hash`;
  - key + body sama → replay 201; body beda → 409 `IDEMPOTENCY_KEY_REUSED`.
- **Rate limit:** apply dan quick apply masing-masing 10/menit (TDD §5.3), dengan kode 429 `APPLICATION_LIMIT_REACHED`.
- **Transisi status:**
  - maju dan boleh melompat;
  - `rejected` dari status terbuka mana pun;
  - `offered`/`rejected` final;
  - selain itu 409 `INVALID_STATE`;
  - field `note` dihapus dari kontrak.
- **Bulk:** all-or-nothing, 1–100 id. Id asing → 404; transisi invalid → 409 dengan `application_ids[i]`.
- **Data tampilan pelamar:** `GetUserProfile` per baris (maks 50/halaman, 10 paralel).
- **Analytics:**
  - hanya role employer, dengan fitur plan `analytics`;
  - jawaban "punya fitur" di-cache 60 s;
  - clicks/sources/profile views/followers `null` ("belum dilacak").
- **Event:** payload ditambah `job_title`, `organization_name` (+ `organization_owner_user_id` di submitted).
- **Filter `GET /applications?job_id=`:** agar halaman lowongan tahu "sudah melamar" setelah reload (temuan demo 1).
- **Timeline seeker:** hanya submitted, status sekarang, dan tahap berikutnya. Tidak ada riwayat status (ERD), jadi tahap di antaranya tidak diklaim.

## Verifikasi
- **Gen dan repo:**
  - `pnpm gen` bersih (tanpa drift);
  - `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm test` 21/21 task (vitest web 229 passed) pada commit akhir kode `92b518b`.
- **Integrasi:** `go test -race -tags=integration -count=1 ./...` di `services/job`, `services/notification`, `packages/go-kit`: semua ok.
  - Tes konkuren baru (6 seeker, 1 lowongan) menangkap deadlock sebelum fix: 5/6 respons 500.
- **Lint Go:** `golangci-lint` 0 issue untuk job, notification, dan go-kit. Peringatan misspell lama di tes search S7 hanya muncul dengan tag `integration`.
- **E2E (`--project=stack`, Docker):**
  - `applications-journey` dan `search-journey` passed;
  - `jobs-journey` sekali gagal tepat setelah restart stack, lalu passed saat diulang;
  - `notification-journey` passed.
- **Dites manual (subagent Opus low):** ya.
  - Demo 1: 12/13, plus 1 partial (applied state hilang setelah reload). Diperbaiki dan diuji ulang lewat e2e.
  - Tes akhir: 13/13 PASS, termasuk smoke alur S4/S6/S7, mobile, dan `en`.

## Review
- **Putaran 1** (`/code-review xhigh main...HEAD`): 9 temuan, semua diperbaiki (`394f0bf`):
  - deadlock apply konkuren (FOR SHARE → FOR NO KEY UPDATE);
  - bulk mengirim baris tersembunyi;
  - timeline mengklaim tahap yang dilewati;
  - proyeksi di luar transaksi consumer;
  - gate analytics tanpa cache;
  - tombol apply sebelum cek;
  - hitungan UTF-16;
  - HTTP client per unduhan;
  - log 503.
- **Putaran 2:** 6 temuan, 5 diperbaiki (`92b518b`):
  - replay/409 diperiksa sebelum status lowongan;
  - salinan dipertahankan saat commit ambigu;
  - hanya cache izin analytics;
  - key idempotensi di konteks non-secure;
  - refresh analytics setelah ubah status.
  - 1 dilewati: salinan yatim tidak pernah dibersihkan. Dicatat di ADR-0020 untuk slice lain.
- **Kode final:** memuat perbaikan putaran 2 yang tidak direview ulang. Perbaikan itu dijaga oleh tes otomatis dan tes browser akhir.
- **Verdict:** APPROVE WITH SUGGESTIONS (yang tersisa: sweeper salinan yatim).

## Tambahan setelah PR dibuka (permintaan owner)
- **Sweeper salinan yatim** (temuan review putaran 2 yang tadinya dilewati):
  - `applications.Service.Run` berjalan tiap jam;
  - menghapus salinan di `job/applications/` yang lebih tua dari 1 jam dan tidak dirujuk lamaran;
  - menambah `s3x.List`, query `ReferencedSnapshotKeys`, dan `Stale` di port `SnapshotFiles`.
- **Tes:**
  - `TestTC_JOB_341_SweepOrphanSnapshots`;
  - tes integrasi `s3x` diperluas untuk `List` terhadap Garage.
- **Verifikasi:**
  - `go test -race -tags=integration -count=1 ./...` di `services/job` lulus. Paket `adapter/postgres` sempat gagal 0.00s karena flake start container, lalu lulus saat diulang;
  - tes `s3x` lulus;
  - `golangci-lint` 0 issue;
  - Job di Docker start dan sweep pertama berjalan tanpa error.
- **Review:** perubahan ini tidak melewati `/code-review`.

## Batasan saat ini
- **Seed S8:** lamaran seed tidak punya objek salinan resume, jadi unduhannya 404 di storage.
- **Proyeksi:** `ats_score`/`skill_badges` kosong sampai slice AI. Skill seed tidak punya id stabil, jadi filter skill tanpa data di stack dev.
- **Campus:** API mengizinkan, tapi belum ada halaman pipeline campus (route campus, S10).
- **Timeline:** tidak menampilkan tahap yang benar-benar dilewati sebelum status sekarang (tidak ada tabel riwayat).
- **Docker Desktop:** gRPC Job→User sempat menggantung setelah rebuild stack; pulih setelah `docker compose restart user`.

## Next action
Owner review dan merge PR S8. Setelah merge, cek CI `main` dan jalankan e2e manual.
