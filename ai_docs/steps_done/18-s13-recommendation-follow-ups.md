# Sesi 18 — S13 tindak lanjut rekomendasi (di PR #24 yang sama)

**Tanggal:** 2026-11-12 WIB
**Status:** completed (lokal; di-push ke PR #24)

## Yang dikerjakan
Owner meminta semua sisa dan batasan S13 diselesaikan di branch `slice/S13-ai-recommendations`.
- **Error lebih cepat:** retry web tidak lagi mengulang error yang membawa `Retry-After` (`apps/web/src/lib/api/query.ts`, berlaku untuk seluruh app).
- **Regenerasi latar (stale-while-revalidate):** list yang hanya kedaluwarsa (24 jam) atau ter-invalidasi langsung disajikan, lalu diregenerasi di latar. Satu proses per seeker, berjalan di lifecycle service (`d.Group`), punya deadline 1 menit, dan dilindungi recover. Profil baru atau berubah tetap diregenerasi sinkron.
- **Purge dismissal:** dismissal lama (>90 hari) dihapus harian, hanya kalau Job tidak lagi me-list lowongannya. Dismissal untuk lowongan yang masih aktif tetap disimpan (FR-605).
- **Lowongan `campus_only`:**
  - `ListActiveJobs` menerima `campus_organization_ids` (maks 50) dan mengembalikan `visibility` serta `audience_organization_id`;
  - AI memanggil User `CheckCampusAudienceAccess` (allowlist + ai), paralel dengan `GetUserProfile`;
  - campus ikut masuk profile hash;
  - migrasi `20261112024014_recommendation_run_campuses` menambah `recommendation_runs.campus_org_ids`; `job.posted` untuk lowongan `campus_only` hanya meng-invalidasi run milik mahasiswa kampus tersebut;
  - kontrak `RecommendedJob.visibility` ditambah, dan web menampilkan badge "Khusus kampus".
- **Skill gap per lowongan:**
  - `POST /ai/skill-gap` menerima `target_job_id` (`SkillGapRequest`: tepat satu dari role atau job);
  - `JobSummary` mendapat field skill, `visibility`, `audience_organization_id`, dan `listed` (aktif, tidak ditolak moderasi, organisasi masih ada);
  - prioritas: skill wajib high/4 minggu, nice-to-have medium/2 minggu, tanpa LLM;
  - dialog "Skill gap" di kartu rekomendasi.
- **Lain-lain:**
  - `industries` ikut dikirim ke prompt semantik dan masuk hash;
  - batas scan bisa diatur lewat `FINDME_AI_RECOMMEND_MAX_JOBS` (default 2000, ditambahkan ke `.env.example` dan compose);
  - liveness rekomendasi kini memakai flag `listed`.
- **Seed:**
  - User `S2.sql` memberi id tetap `01990000-…-0000000013xx` untuk 17 skill;
  - Job `S13.sql` (baru) mengisi skill lowongan demo S6/S7 yang masih kosong.
- **Perbaikan dari tes browser:** baris "0%" disembunyikan untuk lowongan tanpa skill; badge skor dibulatkan ke bawah supaya tidak tampil "50%" untuk skor yang tidak lolos filter 50.

## Perubahan
- Ditambah:
  - migrasi AI `20261112024014_recommendation_run_campuses.sql`;
  - `services/job/seeds/S13.sql`;
  - `apps/web/src/lib/features/recommendations/SkillGapDialog.svelte`;
  - `services/ai/internal/app/career/career_job_test.go`;
  - beberapa tes unit dan integrasi.
- Diubah:
  - proto `job/v1/jobs.proto` (field additive);
  - Job: `jobs.sql` (ListActiveJobs, JobSummaries), port `ActiveJobs`, `ListActive`, handler gRPC, `JobSummary`;
  - User: allowlist dan `seeds/S2.sql`;
  - AI: recommend (service, ports, score, prompt), career (ports, service), adapter job/user/postgres, events, handler, config, main;
  - kontrak `ai/recommendations.yaml` dan `ai/career.yaml`;
  - web: query, card, errors, labels, messages;
  - e2e journey;
  - ADR-0025 §5, §10, §12, §13; ADR-0024 §8; API §9.1, §9.4, §13.2; ERD §9.6; TDD §4.2; TODO.
- Dihapus: tidak ada.

## Keputusan
Semua keputusan dicatat di ADR-0025 (masih Proposed).
- Stale-while-revalidate, bukan regenerasi sinkron, untuk umur dan invalidasi; sinkron hanya untuk profil yang berubah.
- Purge dismissal harian dengan cek liveness, karena kalau dihapus berdasarkan umur saja, lowongan yang masih aktif bisa muncul lagi.
- Field additive pada proto Job, bukan RPC baru.
- Estimasi skill gap per lowongan adalah heuristik tetap.
- Id skill demo yang stabil hanya berlaku untuk DB yang di-seed ulang.

## Verifikasi
- `pnpm gen && pnpm lint && pnpm typecheck && pnpm test`: hijau pada commit terakhir yang mengubah kode (`f185e3f`); tidak ada drift codegen.
- Integrasi `go test -race -tags=integration -p 1 ./...` untuk ai, job, user: semua ok, tanpa FAIL. Dijalankan sebelum fix review dan setelah fix review (AI transport, Job grpc).
- E2E `-g TC-AI`: 4/4 di stack yang di-rebuild, dijalankan setelah perbaikan terakhir.
- Tes red-first:
  - tes retry web dan tes Job campus merah lebih dulu;
  - tes lain (SWR, purge, campus di AI, skill gap per lowongan) ditulis bersamaan dengan implementasinya, tidak red-first.
- Dites manual (subagent Opus low):
  - tes besar: 16 PASS + 1 tidak teruji (data DevOps tidak sengaja di-dismiss oleh subagent);
  - setelah 2 perbaikan UI dan data dikembalikan, retest 5/5 PASS, termasuk skenario yang tadinya tidak teruji.

## Review
Direview: `ea84585..HEAD` (`/code-review xhigh`, 1 putaran) → 8 temuan, 7 fixed (recover goroutine latar, lifecycle shutdown, purge harian, flag `listed`, panggilan campus paralel, pesan 404 dialog, duplikasi visibility), 1 dilewati (seed id di DB lama; hanya didokumentasikan).
Setelah review: commit `f185e3f` (perbaikan dialog 0% dan pembulatan badge dari tes browser) **tidak direview**; dijaga oleh vitest, e2e, dan retest browser.

## Batasan saat ini
- LLM sungguhan belum diuji: tidak ada kunci provider atau Ollama lokal (`AI_PROVIDER=stub`).
- DB dev lama memakai id skill acak. Menjalankan ulang `job seed` akan mengisi lowongan demo yang skill-nya kosong dengan id yang tidak dikenal User; reset DB (`pnpm db:reset`) kalau perlu demo skill.
- Saat service AI mati, error dari gateway (502 tanpa `Retry-After`) masih di-retry dua kali, ±15 detik.
- Data dev:
  - akun QA `qa-*@example.test` tertinggal;
  - dismissal milik Budi sudah direset;
  - skill pada beberapa lowongan dev diisi manual lewat SQL.

## Next action
Owner mereview dan me-merge PR #24, termasuk ADR-0025 yang kini mencakup §12–§13 dan perubahan proto Job.
