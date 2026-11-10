# Sesi 11 — S7 job search, detail and SEO

**Tanggal:** 2026-11-10 WIB
**Status:** completed (PR dibuat di akhir sesi)

## Yang dikerjakan
- Slice S7 (FR-311..FR-320) di branch `slice/S7-job-search` (dasar `22c67c5`, S6 sudah di-merge).
- **Search:** `GET /jobs` publik dan opsional-auth.
  - Keyword: FTS `websearch_to_tsquery` ditambah trigram (`<%`, threshold 0.5) pada judul dan nama organisasi.
  - Semua filter FR-312 tersedia (multi-select type/level).
  - Sort: posted, salary, relevance; sponsored lalu featured selalu di atas.
  - Page-based: default 20, maksimal 100.
- **Detail:** `GET /public/jobs/{slug}`. Isinya kartu organisasi, kategori, skills, `similar_jobs` (≤4), dan view count (dedup per viewer per hari di Valkey).
- **SEO:** `/sitemap.xml`, `/sitemaps/jobs.xml`, `/sitemaps/organizations.xml`, `/robots.txt` di root origin.
- **Web:**
  - `(public)/jobs`: filter di URL, paging, empty/past-end/error/loading, mobile toggle.
  - `(public)/jobs/[slug]`: JSON-LD JobPosting dengan `validThrough`, canonical/OG, share, apply placeholder (disabled sampai S8).
  - Link nav "Lowongan"; i18n id/en (plural en).
- **go-kit `authjwt`:** mode opsional (`security: [{}, bearerAuth]`, `Verifier.Optional`).

## Perubahan
- **Ditambah:**
  - Kontrak: `contracts/openapi/job/search.yaml`.
  - Job service:
    - `services/job/internal/{app/jobs/search.go,seo.go,search_test.go}`;
    - `adapter/postgres/{search.go,seo.go,queries/search.sql,queries/seo.sql}`;
    - `adapter/valkey/search_views.go`, `adapter/s3/search_logos.go`, `jobstest/search.go`;
    - `transport/http/{search_handlers.go,seo_handlers.go}` dan tes `search_*`/`seo_*`;
    - `seeds/S7.sql`.
  - Web: `apps/web/src/lib/features/job-search/**`, `routes/(public)/jobs/**`.
  - E2E: `tests/e2e/stack/search-journey.e2e.ts`.
- **Diubah:**
  - Kontrak, wiring, auth, web: `contracts/openapi/{job.yaml,job/jobs.yaml}`, `packages/go-kit/authjwt/{spec.go,authjwt.go}`, job `main.go`/`service.go`/`server.go`/`config.go`, `jobs-manage/{labels.ts,JobSummary.svelte}` (`typeAndLevel` dipindah), `SiteHeader.svelte`, `messages/*.json`.
  - Docs: `ai_docs/{API.md (§6.3, §6.4, §6.4.1 baru, §6.14),TDD.md §6.5,TODO.md,TRACEABILITY.md,adr/0011}`.
  - Tes seed S3/S6 (`TestS3SeedIdempotent`): jumlah job seed 9/7, karena ada seed S7.
- **Dihapus:** tidak ada.

## Keputusan
Semua keputusan didelegasikan owner, dicatat di **ADR-0019** (`ai_docs/adr/0019-public-job-search-and-seo.md`) dan API §6.4.1.
- **Paginasi:** page-based (FR-314). Keyset ADR-0014 hanya untuk feed.
- **Lowongan campus_only:** belum dilisting; detailnya 404 sampai S10 (`CheckCampusAudienceAccess`).
- **Detail:** lowongan closed/expired tetap bisa dibaca (banner, noindex, `validThrough`). Draft, deleted, rejected, campus_only, dan lowongan dari org yang dihapus → 404.
- **Auth opsional:**
  - token valid → caller terisi;
  - token kedaluwarsa → `401 TOKEN_EXPIRED`;
  - token tidak valid/dicabut → diperlakukan anonim.
- **Trigram:** threshold 0.5 di-set per transaksi via `SetSearchThreshold` (default 0.6 tidak menangkap "tokopdia").
- **Filter gaji:**
  - `salary_min` cocok kalau `max` (atau `min`) ≥ nilai;
  - `salary_max` cocok kalau `min` (atau `max`) ≤ nilai;
  - hanya untuk IDR; `min > max` → 422.
- **`experience_years_min`** = pengalaman seeker; artinya lowongan yang meminta ≤ nilai tersebut.
- **View dedup:**
  - key Valkey `job:view:<id>:<yyyymmdd>:<sha256(viewer)[:16]>`, TTL 25 jam;
  - kalau AddView gagal, marker di-`Forget`;
  - view tidak mengubah `updated_at`;
  - ADR-0011 diperbarui.
- **Validasi:** pelanggaran skema query → `422 VALIDATION_FAILED` (konvensi API §1, bukan 400).
- **Total hits:** dari `count(*) OVER ()` dalam satu query. `CountPublicJobs` hanya untuk halaman lewat akhir.
- **Migrasi:** tidak ada yang baru. `search_vector`, GIN, dan trigram sudah ada sejak S3/S6.
- **Form filter:** zod + URL, tanpa Superforms. Ini deviasi yang disengaja: form pencarian GET, bukan submit data.

## Verifikasi
- **Go:**
  - `go test -race -tags=integration ./...` (services/job): semua ok setelah tes seed diperbarui. Run penuh pertama gagal di `TestS3SeedIdempotent` (hitungan seed lama); sudah diperbaiki dan dirun ulang.
  - Run ulang paket `transport/http` dan `adapter/postgres` setelah fix review 2: ok.
- **Perf `TC-JOB-318`:** 10.000 job, p95 sekitar 50–55 ms (race) dan ~50 ms (non-race). Sebelum optimasi 93–104 ms.
- **go-kit:** `go test ./authjwt/` ok; `golangci-lint` 0 issue (job dan go-kit).
- **Repo:** `pnpm lint`, `pnpm typecheck`, `pnpm test` semua sukses (22/21/21 task). Vitest web 201 passed.
- **E2E:**
  - `playwright --project=stack` untuk `search-journey` dan `jobs-journey`: 2 passed;
  - `--project=chromium --project=mobile`: 83 passed, 1 gagal `TC-UI-1204` (theme, flaky). Saat dirun ulang `i18n-theme` 6/6 passed.
- **Manual (browser, subagent Opus low):**
  - demo awal 13/14, lalu ditemukan apply belum disabled, share copy gagal, dan label kurang (diperbaiki);
  - tes akhir 18/18 PASS;
  - kedua run dalam keadaan login;
  - tes anonim di `http://127.0.0.1:8080` (tanpa cookie): 12/13; catatannya hanya 401 `POST /auth/refresh` di konsol (bootstrap sesi S1, bukan S7);
  - tes anonim final setelah fix terakhir (`de86ccd`): 16/16 PASS. Konsol hanya berisi 401 bootstrap S1 dan 404 slug tak dikenal yang memang diharapkan.

## Review
- `/code-review xhigh` putaran 1 pada `main...slice/S7-job-search`: 15 temuan, 11 fixed.
  - Skipped: `blog.xml` di index (wajib API §6.14, S19), round trip set_config, duplikasi jobRow, Superforms.
- Putaran 2: 9 temuan, 7 fixed, 1 no_change (perubahan tes seed dicatat di PR), 1 skipped (ambang perf = NFR-109).
- **Review akhir:** `/code-review xhigh` atas `c8bf556..HEAD` (fix putaran 2 dan e2e) menghasilkan 2 temuan: validasi gaji tidak tampil saat pencarian kata kunci dan baris komentar terlalu panjang. Keduanya diperbaiki di `de86ccd`.
- **Review `de86ccd`** (xhigh): tanpa temuan. Kode final sudah direview seluruhnya, dan lolos tes browser anonim final 16/16 serta e2e `search-journey`.

## Batasan saat ini
- Sitemap index mencantumkan `/sitemaps/blog.xml` yang masih 404 sampai S19.
- Tes perf berbasis waktu bisa flaky di runner lambat.
- Dedup view anonim per IP: pengguna di belakang NAT yang sama dihitung satu view.
- Detail similar-jobs gagal → list kosong (dilog).

## Next action
Owner review dan merge PR S7. Setelah merge, cek CI `main` dan jalankan e2e manual.
