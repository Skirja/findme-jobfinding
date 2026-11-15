# Sesi 26 — S20 Company reviews

**Tanggal:** 2026-11-16 WIB
**Status:** completed

## Yang dikerjakan
- Slice S20 (FR-1101..FR-1104) selesai di branch `slice/S20-company-reviews`. Pengerjaannya lewat workflow paralel: contract dulu, lalu Job, Admin dan Web bersamaan, lalu verify.
- **Seeker:** menulis satu review per perusahaan. Syaratnya punya aplikasi `offered` di lowongan perusahaan itu. Isinya empat rating 1–5, judul opsional (maks 120), dan body 20–5000 karakter. Statusnya `pending` sampai dimoderasi.
- **Publik:** `/organizations/[slug]/reviews` (juga di `/en`) menampilkan review `approved` secara anonim, ringkasan rata-rata per kategori, distribusi 1–5 dan paginasi. Profil perusahaan dapat link "Ulasan"; kampus tidak.
- **Admin:** `/admin/reviews` berisi tab pending/approved/rejected, tombol approve, dan reject dengan alasan. Keputusan tercatat di `moderation_logs` (`entity_type=company_review`).
- **Report:** tombol "Laporkan" ada di setiap review (ADR-0030 §10).

## Perubahan
- **Ditambah:**
  - ADR-0032;
  - `contracts/openapi/{job,admin}/reviews.yaml` dan `contracts/proto/findme/job/v1/reviews.proto`;
  - migrasi Job `20261115151834_company_reviews.sql` (tabel, 2 index, unique per org+user);
  - `services/job/internal/{app/reviews,adapter/postgres/reviews.go,transport/{http,grpc}/reviews*}`;
  - seed `services/job/seeds/S20.sql`;
  - Admin: `internal/{domain/company_review.go,adapter/job/reviews.go,app/moderation/company_reviews.go,transport/http/reviews_handlers.go}`;
  - Web: `apps/web/src/lib/features/reviews/**`, route `(public)/organizations/[slug]/reviews` dan `admin/reviews`;
  - e2e `tests/e2e/stack/reviews-s20.e2e.ts`.
- **Diubah:**
  - allowlist gRPC Job, `cmd/{job,admin}/main.go`;
  - `logs.yaml`: entity `company_review`;
  - Web: `AdminNav`, `admin/labels.ts` (label status review di log), `admin/params.ts`, `report/*` (target `company_review`), halaman profil organisasi (link Ulasan), messages `id`/`en`;
  - docs: API.md §6.2/§10.10/§13, ERD §6.11/§10.2, TRACEABILITY (FR-1101..1104 ✅), TODO S20.
- **Dihapus:** tidak ada.

## Keputusan
ADR-0032 (Proposed, keputusan agen):
- **Eligibility.** Bukti hanya aplikasi `offered` (pengalaman di profil tidak dipakai: butuh RPC baru dan mudah dipalsukan). Bukan seeker → `403 ROLE_NOT_ALLOWED`. Tidak eligible → `403 FORBIDDEN`. Kampus, organisasi tidak dikenal atau terhapus → `404`.
- **Satu review per seeker per perusahaan,** apa pun statusnya, termasuk setelah ditolak → `409 DUPLICATE_RESOURCE`. Cek duplikat dijalankan sebelum cek eligibility. Tidak ada edit atau hapus.
- **Ringkasan** dihitung saat dibaca dari review approved, tanpa kolom tersimpan. Review publik anonim.
- **Moderasi.** Approve dari pending/rejected; reject dari pending/approved dengan alasan. Alasan hanya disimpan di log Admin karena Job tidak punya kolomnya.
- **Tanpa notifikasi** ke seeker (tidak ada subjek event di katalog).
- **Form review** memakai `validationMethod: 'oninput'`. Validasi saat blur menggeser tombol submit sehingga klik pertama hilang.

## Verifikasi
- Commit kode terakhir (`2d831a6`):
  - `pnpm gen`: OK, tanpa drift;
  - `pnpm lint`: 22/22 tasks;
  - `pnpm typecheck`: 21/21;
  - `pnpm test`: 21/21, web 446 tes.
- **Integrasi** (`go test -race -tags=integration -p 1`): Job semua paket ok, Admin semua paket ok. Keduanya sebelum fix web terakhir; fix itu hanya mengubah web.
- **Migrasi:** `migrate down`/`up` Job berhasil di dev DB, dan `pnpm db:seed` berhasil.
- **e2e:** `npx playwright test --project=stack --grep TC-REVIEW --workers=1` lulus 1/1 setelah rebuild image job/admin/web.
- **Setelah fix label log:** web `lint`/`check`/`vitest` lulus, ditambah tes baru `TC-REVIEW-1104 moderation log labels`. e2e tidak dijalankan ulang.
- **Dites manual:** ya, oleh subagent Opus low.
  - Demo 1: 10/11 lulus. Bintang keyboard, label log dan judul not-found diperbaiki.
  - Tes akhir: 11/12. Gagal di label `rejected` = "Dihapus"; sudah diperbaiki.
  - Uji ulang: 5/5 lulus. Termasuk smoke test `/admin/jobs`, profil organisasi, Report organisasi, dan filter log.

## Review
Direview: `main...HEAD`, dua kali dengan `code-review xhigh`.
- **Putaran 1** → NEEDS CHANGES, 7 temuan:
  - 5 diperbaiki: urutan duplikat/eligibility, index antrean, helper rating, validasi form, casing pesan;
  - 1 tidak perlu diubah: dialog tolak lambat tertutup, karena pane browser di latar belakang; polanya sama dengan S17;
  - 1 dilewati: penulis bisa melaporkan ulasannya sendiri, karena review anonim.
- **Putaran 2** → NEEDS CHANGES, 2 temuan, keduanya diperbaiki: index di ERD, dan migrasi dev DB di-down/up.

Setelah review: fix putaran 2 dan fix label log setelah tes akhir (`2d831a6`) tidak direview ulang. Kode final bukan kode yang terakhir direview.

## Batasan saat ini
- Seeker tidak diberi tahu hasil moderasi.
- Alasan reject hanya ada di log admin.
- Hanya aplikasi `offered` di FINDME yang dihitung sebagai bukti.
- Review yang ditolak tidak bisa ditulis ulang.
- Paginasi publik tidak diuji di browser (approved < 10).
- Di tes akhir, error body baru hilang saat blur, bukan per ketikan (mungkin karena subagent mengisi lewat form_input).
- Dialog tolak menutup lambat di pane yang berjalan di latar belakang.
- Penulis bisa melaporkan ulasannya sendiri.
- Data dev: seed S20 sudah dipulihkan lewat migrasi down/up dan seed ulang. Akun dan perusahaan e2e "E2E Ulasan …" dan satu laporan QA pending pada review `…2021` masih ada (dari agent verify).

## Next action
Owner mereview dan me-merge PR S20, lalu menjalankan CI manual dengan e2e. Setelah itu lanjut ke Q1.
