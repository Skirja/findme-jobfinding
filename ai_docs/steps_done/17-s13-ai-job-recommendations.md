# Sesi 17 — S13 AI job recommendations

**Tanggal:** 2026-11-12 WIB
**Status:** completed (lokal; PR dibuka di akhir sesi)

## Yang dikerjakan
- S13 (FR-601..FR-607) dikerjakan lewat `impl-todo` di branch `slice/S13-ai-recommendations`, dibuat dari `037da67`. Saat sesi mulai, S12 sudah di-merge lewat PR #23; `CURRENT_STATE` lama masih menulis "PR dibuka".
- API AI baru:
  - `GET /ai/recommendations` (`limit` 1–50, `min_score` 0–100, `cursor`, `Accept-Language`);
  - `POST /ai/recommendations/{id}/dismiss` (200 `{id, is_dismissed}`, idempoten, 404 untuk milik orang lain).
- Scoring:
  - skor rule deterministik dengan bobot skill 45, pengalaman 20, lokasi 15, tipe 10, gaji 5, pendidikan 5;
  - semantic assist LLM `job_match` untuk 20 kandidat teratas, dicampur 80/20, dengan deadline sendiri 10 dtk; kalau gagal, dipakai skor rule.
- Cache dan regenerasi:
  - cache maksimal 50 baris per seeker di `ai.job_recommendations`, ditambah `job_snapshot`;
  - tabel baru `ai.recommendation_runs` menyimpan profile hash, `generated_at`, `invalidated_at`;
  - regenerasi lazy saat halaman pertama dibaca, kalau umur ≥24 jam, profil berubah, atau ada invalidasi;
  - consumer `ai-job-posted` (FINDME_JOB) menandai stale untuk job public.
- Saat membaca:
  - liveness dicek lewat Job `GetJobSummaries` + `GetApplications`;
  - logo di-presign dari `findme-media` (1 jam).
- Web:
  - `/seeker/recommendations`: kartu dengan skor, chip skill cocok/gap, popover "Kenapa cocok?", tombol Sembunyikan, filter skor minimal 0/50/70 via `?min_score=`, "Muat lebih banyak";
  - widget top-3 dan tombol di dasbor seeker;
  - komponen shadcn `popover`.

## Perubahan
- Ditambah:
  - `ai_docs/adr/0025-ai-job-recommendations.md`;
  - `contracts/openapi/ai/recommendations.yaml`;
  - migrasi `services/ai/migrations/20261111183649_job_recommendations.sql`;
  - `services/ai/internal/{app/recommend/**,domain/recommend.go,adapter/job,adapter/logo,adapter/user/recommend.go,adapter/postgres/recommend.go + queries/recommend.sql,adapter/llm/recommend_stub.go,transport/http/recommend_handlers.go,transport/events/recommend.go}` beserta tesnya;
  - `apps/web/src/lib/features/recommendations/**`;
  - `routes/seeker/recommendations`;
  - `components/ui/popover`;
  - `tests/e2e/stack/recommendations-journey.e2e.ts`.
- Diubah:
  - root `ai.yaml` (2 `$ref`);
  - `cmd/ai/main.go` (dial Job, S3, consumer, retensi);
  - `config.go` (`FINDME_JOB_GRPC_ADDR`, `FINDME_S3_*`);
  - `sqlc.yaml` (numeric → float64);
  - `store.go` (erasure ikut rekomendasi);
  - allowlist Job (`GetOrganizationSummaries`, `GetJobSummaries` + ai) dan User (`GetSkills` + ai), plus tesnya;
  - `compose.yaml` (env ai);
  - dasbor seeker;
  - `messages/{id,en}.json`;
  - API §9.1/§13.2, ERD §9.5–9.6/§15, TDD §4.2, TODO, TRACEABILITY.
- Dihapus: empty state placeholder di dasbor seeker (diganti widget).

## Keputusan
Semua keputusan ada di ADR-0025, dengan status Proposed.
- Regenerasi lazy, bukan background → seeker yang tidak aktif tidak memakan biaya; baca pertama setelah stale lebih lambat.
- Profil berubah dideteksi lewat hash input matching, karena `profile_version` hanya mencakup skill.
- Data tampilan disimpan sebagai snapshot di `job_snapshot` dan dicek liveness saat dibaca; organisasi hanya membawa `verified` (boolean) tanpa slug (API §9.1 diubah).
- Permintaan dengan cursor tidak pernah memicu regenerasi; id baris stabil per (user, job).
- Dismissal hanya dihapus kalau scan yang tidak terpotong tidak lagi mengembalikan job-nya.
- Kata studi generik ("teknik", "sistem", ...) diabaikan; skill yang ada di daftar wajib sekaligus nice-to-have dihitung sekali.
- Reason disimpan terstruktur dan dirender sesuai bahasa request.
- Seed tidak dibuat: datanya turunan, dan id skill tidak stabil lintas schema.

## Verifikasi
- `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`: hijau, dijalankan terakhir setelah fix review putaran 2; tidak ada drift codegen.
- Tes integrasi:
  - `go test -race -tags=integration -p 1 ./...` di `services/ai`: 91 lolos, dijalankan setelah putaran 2;
  - `services/job/internal/transport/grpc` dan `services/user/internal/transport/grpc` (integrasi): ok, dijalankan setelah perubahan allowlist; tidak disentuh lagi sesudahnya.
- E2E `playwright --project=stack -g TC-AI`: 4/4 (2 baru S13 + 2 S12), di stack yang di-rebuild setelah putaran 2.
- Tes red-first:
  - unit Go dan web merah sebelum implementasi;
  - tes integrasi baru gagal compile sebelum store ada;
  - tes tambahan dari review ditulis bersama perbaikannya.
- Dites manual (subagent Opus low):
  - demo pertama 12/13 PASS + 1 parsial (state loading/error tidak dipicu); perbaikan: judul empty state saat difilter;
  - tes akhir 16/17 PASS + 1 PASS parsial: error state baru muncul ±8 dtk karena retry default TanStack;
  - smoke dasbor, AI resume/career, `/messages` seeker+employer, detail job: PASS.

## Review
Direview 2× dengan `/code-review xhigh main...HEAD`:
- Putaran 1: 11 temuan → 9 fixed (cursor tidak meregenerasi, invalidasi selamat saat regenerasi, dismissal selamat dari scan terpotong, deadline assist, org lookup penuh, bahasa dihapus dari prompt, a11y badge, set dismissed, overlap pengalaman). 2 dilewati: race dismiss vs regenerasi (jendela ms; sebagian besar teratasi oleh id stabil di putaran 2) dan seed.
- Putaran 2: 7 temuan → 5 fixed (skill di dua daftar, id stabil + upsert batch, kata studi generik, filter URL dibatasi ke opsi, insert batch). 2 dilewati: purge dismissed milik seeker tidak aktif (bertentangan dengan FR-605) dan paralelisasi Run+Profile (gain kecil).
- Setelah review: **fix putaran 2 tidak direview ulang** — hanya dijaga tes otomatis dan tes browser akhir.

## Batasan saat ini
- Hanya 2000 job aktif terbaru yang di-scan; job `campus_only` tidak pernah direkomendasikan; preferensi `industries` tidak dipakai.
- Baca pertama setelah stale lebih lambat (scan Job + 1 panggilan LLM); dengan stub, hitungan ms.
- Seed job tidak membawa skill. Di stack dev, skill pada job `…0714` (DevOps), `…0701`, `…0716`, dan `01a1c91e-cb20-…` (Frontend kolibri98598) diisi manual lewat SQL (data dev, tidak di-commit).
- Data dev:
  - seeker demo men-dismiss "Frontend kolibri73035 Magang";
  - akun QA `qa-1794425952244@example.test` dan seeker e2e `e2e-rec-*` tertinggal.
- Error state baru tampil setelah retry default TanStack (±8 dtk).
- Dismissed row milik seeker yang tidak pernah kembali tidak pernah di-purge (disengaja, ADR-0025 §10).

## Next action
Owner mereview dan me-merge PR S13 (termasuk keputusan ADR-0025). Setelah merge, cek CI `main` dan jalankan e2e manual.
