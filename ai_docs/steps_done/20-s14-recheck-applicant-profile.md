# Sesi 20 — S14 cek ulang: halaman profil pelamar dan review perbaikan putaran 2

**Tanggal:** 2026-11-12 WIB
**Status:** completed

## Yang dikerjakan
- Owner meminta cek ulang dan menyelesaikan sisa S14 saja.
- Sisa yang benar-benar bagian S14: FR-638 meminta badge tampil di profil publik untuk employer, tetapi UI belum punya halaman yang membuka profil publik pelamar (sebelumnya diserahkan ke S16). Sekarang sudah dibuat.
- Perbaikan review putaran 2 (`584b99b`, `f2f8bb3`, `c1ae04c`), yang sebelumnya belum direview ulang, direview inline bersama perubahan baru: tidak ada cacat baru.

## Perubahan
- Ditambah:
  - `apps/web/src/lib/features/applications/ApplicantProfilePage.svelte`: `GET /users/{id}` via `createSeekerProfileQuery`, state loading/403/404/error, tautan kembali.
  - Route `/employer/applicants/[job_id]/[user_id]` dan `/campus/applicants/[job_id]/[user_id]`.
  - Pesan id/en `apps_profile_title`, `apps_back_to_applicants`, `apps_profile_not_found(_body)`, `apps_view_profile_of`.
  - E2E `TC-AI-638` di `tests/e2e/stack/assessments-journey.e2e.ts`: employer melihat ATS dan badge Go di pipeline, membuka profil pelamar, badge "Skor 85", lalu kembali.
- Diubah: nama pelamar di `ApplicantsPage.svelte` menjadi tautan (akun terhapus tetap teks); ADR-0026 (konsekuensi) dan TODO delivered note.
- Dihapus: tidak ada.

## Keputusan
- Halaman profil pelamar ada di bawah daftar pelamar satu lowongan (`/{employer|campus}/applicants/{job_id}/{user_id}`). Otorisasi tetap di API (role reader, keputusan owner 2026-11-09); S16 bisa memakai `PublicProfileView` yang sama.

## Verifikasi
- `pnpm gen` (drift 0), `pnpm lint`, `pnpm typecheck`, `pnpm test`: hijau.
- Svelte autofixer: halaman dan route baru bersih; `ApplicantsPage` hanya menyisakan saran lama soal `$effect` pada `page`.
- E2E stack: `assessments-journey` 3/3; `applications-journey` dan `campus-journey` lulus.
- Integrasi Go: tidak dijalankan ulang, karena kode Go tidak berubah sejak run hijau terakhir (user/job/ai di sesi 19 setelah putaran 2).
- Dites manual (subagent Opus low): ya. 6 PASS, 1 N/A: pipeline → profil (badge JavaScript 100, Go 85, tanpa kontak), 404 "Profil tidak ditemukan", akses anonim/seeker/campus ditolak, en, mobile 375px, regresi seeker. Campus N/A karena lowongan campus tidak punya pelamar; route campus hanya dicek lewat typecheck.

## Review
Direview inline: diff `584b99b~1..HEAD` (perbaikan putaran 2 + halaman baru) → APPROVE, tanpa temuan.
Setelah review: tidak ada perubahan kode.

## Batasan saat ini
- LLM asli belum diuji untuk `assessment_questions`: tidak ada kunci provider (butuh owner).
- Sebagian tes S14 tidak red-first (tercatat sejak sesi 19, tidak bisa diulang).
- Dua temuan efisiensi review 1 tetap dilewati (alasan di PR).
- Route profil pelamar campus belum dites di browser (tidak ada data pelamar campus).

## Next action
Owner mereview dan merge PR #25.
