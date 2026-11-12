# Sesi 19 — S14 skill assessments, badges, dan sinyal AI pelamar

**Tanggal:** 2026-11-12 19:46 WIB
**Status:** completed (lokal; PR dibuka di akhir sesi)

## Yang dikerjakan
- Slice S14 (FR-631..FR-638, FR-340) dikerjakan lewat `impl-todo` dengan workflow multi-agent paralel: AI, User, Job, Web masing-masing satu agent di checkout yang sama, path terpisah.
- Kontrak dan ADR-0026 ditulis dulu oleh sesi utama, lalu implementasi paralel, verifikasi, demo browser, 2× `/code-review xhigh`, tes browser akhir.
- Catatan: `CURRENT_STATE` sesi 18 masih menyebut PR #24 (S13) terbuka; di awal sesi ini `main` sudah berisi merge S13 (`d6abde1`).

## Perubahan
- Ditambah:
  - Kontrak `contracts/openapi/ai/assessments.yaml` (list/start/submit/badges), event `contracts/events/skill/badge_issued.v1.schema.json`, param `badge_skill_id` di applicants, skema `PublicSkillBadge` di user.
  - AI: migrasi `skill_assessments`/`skill_badges` (+ migrasi status `failed`), `internal/app/assessment/**`, adapter postgres/user/llm stub `assessment_questions`, handler HTTP, worker verifikasi tiap menit, erasure user.deleted, seed `S14.sql`.
  - User: migrasi `skill_verification_requests` (ledger, cascade), gRPC `MarkUserSkillVerified` (allowlist AI), badge profil publik dari skill terverifikasi, seed `S14.sql`.
  - Job: migrasi `ats_analyzed_at`, consumer `job-applicant-ai` (FINDME_AI: analysis_completed + badge_issued), penamaan badge via `GetSkills`, filter `badge_skill_id`, seed `S14.sql`.
  - Web: `/seeker/assessments`, `/seeker/assessments/[id]` (runner bertimer, hasil), `#lib/features/assessments/**`, bagian lencana di profil dan preview, `PublicProfileView` menampilkan badge, filter badge di daftar pelamar, link dasbor, pesan id/en, e2e `assessments-journey`.
  - Docs: ADR-0026, API §5.4/§6/§9.5, ERD §6.6/§9.3–9.4, TDD env, TRACEABILITY ✅, TODO dicentang + delivered note.
- Diubah: `Generator` LLM (AI) kini menjalankan `Prompt.Check` semantik sebelum cache; adapter Job `Skills` mengembalikan kategori; `.env.example`, `compose.yaml` (env asesmen).
- Dihapus: tidak ada.

## Keputusan
Semua di ADR-0026 (Proposed, keputusan agen):
- katalog = satu asesmen per skill profil, baris dibuat lazy (`UNIQUE(user_id, skill_id)`);
- 10 soal pilihan ganda (tanpa soal kode), 4 opsi, batas waktu 15 menit + grace 30 dtk, lulus ≥ 70, 3 percobaan; sesi terbuka di-resume tanpa memakai percobaan; kode 409 `ASSESSMENT_ALREADY_PASSED`/`MAX_ATTEMPTS_REACHED`/`SESSION_NOT_ACTIVE`/`ASSESSMENT_TIME_EXPIRED`, 422 `VALIDATION_FAILED`;
- cache soal per assessment id + attempt + bahasa (kunci jawaban per seeker); jawaban yang lolos schema tapi gagal validasi soal tidak di-cache;
- `remaining_seconds` (sesi) dan `active_session_remaining_seconds` (list) dari server, supaya jam perangkat tidak dipakai;
- tanpa gambar badge (`badge_url` null);
- verifikasi setelah commit: `pending`/`verified`/`skill_missing`/`failed`, worker 1 menit; skill yang dihapus lalu ditambah lagi diverifikasi ulang (listing menandai `pending`, worker memanggil User);
- badge profil publik diturunkan User dari `user_skills` terverifikasi (id = assessment id);
- daftar pelamar tidak gagal saat `GetSkills` mati (badge kosong);
- halaman employer untuk membuka profil publik seeker diserahkan ke S16.

## Verifikasi
- `pnpm gen` (tanpa drift), `pnpm lint`, `pnpm typecheck`, `pnpm test` (web 304 tes): hijau pada commit akhir kode.
- Integrasi `go test -race -tags=integration -p 1 -count=1 ./...` (dengan `TESTCONTAINERS_RYUK_DISABLED=true`) untuk user, job, ai: OK pada commit akhir kode. golangci-lint AI 0 issue; Job dengan tag integration punya 2 temuan misspell lama (`enginer` di tes search, bukan dari slice ini).
- E2E stack: `assessments-journey` 2/2 lulus (sebelum dan sesudah review). Smoke `applications-journey`, `profile-journey`, `ai-journey`: `applications-journey` gagal sekali di langkah publish job tepat setelah reset DB, lulus saat diulang; dua lainnya lulus.
- Dites manual (subagent Opus low, built-in browser): ya.
  - Demo pertama: 7 PASS, 3 FAIL, 2 PARTIAL. Penyebab: DB dev lama dengan id skill acak (seed S14 tidak cocok) dan 3 bug web (empty state filter badge, kategori mentah, badge preview). Setelah perbaikan dan reset DB: ulang 4/5 PASS; satu FAIL label "Keahlian" ternyata nama skill job kosong saat User cold start (perilaku S6/S8, bukan S14).
  - Tes akhir (setelah review 2, DB di-reset): 11/11 PASS, termasuk resume dengan jawaban tersimpan, kuota 3, akses employer/campus/anonim, filter ATS/badge, en, mobile 375px, smoke profil/status lamaran/rekomendasi/resume AI.

## Review
- Putaran 1: `/code-review xhigh main...HEAD` → NEEDS CHANGES, 10 temuan; 8 diperbaiki (cache soal tidak valid, kunci jawaban bersama, error verifikasi permanen, re-verifikasi skill ditambah ulang, jam klien pada countdown, jam katalog beku, 503 daftar pelamar saat GetSkills mati, jawaban hilang saat reload); 2 dilewati (dua query list di katalog berfilter — filter API FR-631 tetap dipakai; upsert di GET — dibutuhkan untuk baris lazy, biaya kecil).
- Putaran 2: → NEEDS CHANGES, 5 temuan, semua diperbaiki (invalidasi skill profil setelah submit, re-verifikasi tidak lagi memblok listing, label badge final, nama opsi filter badge, label resume/start dari server).
- Setelah review: perbaikan putaran 2 (`584b99b`, `f2f8bb3`, `c1ae04c`, `db534e7`) **tidak direview ulang**; dijaga tes otomatis dan tes browser akhir. Empat tes unit AI re-verifikasi dan satu tes integrasi diubah ekspektasinya karena perilaku di ADR-0026 §6 sengaja diganti di putaran 2 (listing menandai pending, worker memanggil User).
- Proses: sebagian tes ditulis setelah kode (agent AI dan Web melaporkan tidak red-first; AI memakai mutation check sebagai gantinya).

## Batasan saat ini
- LLM asli belum diuji untuk `assessment_questions` (hanya stub).
- Belum ada halaman employer/campus untuk membuka profil publik seeker (S16).
- Seed S14 butuh DB dengan id skill stabil (reset DB lama).
- Projection Job tidak menghapus baris saat `user.deleted` (sudah tercatat sebelumnya).
- Antar seeker yang sama-sama mengerjakan percobaan ke-N dari skill yang sama tetap mendapat soal berbeda hanya bila LLM asli; stub deterministik per attempt (untuk tes).

## Next action
Owner mereview PR S14 (termasuk ADR-0026), lalu merge dan jalankan CI `main` + e2e manual.
