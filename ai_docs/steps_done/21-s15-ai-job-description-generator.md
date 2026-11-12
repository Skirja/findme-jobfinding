# Sesi 21 — S15 AI job description generator

**Tanggal:** 2026-11-12 22:15 WIB
**Status:** completed (lokal; push/PR lihat deskripsi PR atau laporan akhir)

## Yang dikerjakan
- Slice S15 (FR-641, FR-642) lewat `impl-todo`, di worktree terisolasi (`.claude/worktrees/wf_ed5db619-dd8-1`, branch `slice/S15-ai-jobdesc`, dari `main` = `c0bf23b`). Slice S16 dikerjakan paralel oleh agent lain di worktree lain; infra Docker dan stack dibagi lewat lock direktori.
- Urutan: kontrak → tes merah (Go dan web) → backend → frontend → e2e → ADR/docs → verifikasi → demo browser → 2× `/code-review xhigh main...HEAD` → verifikasi ulang → tes browser akhir → docs.

## Perubahan
- Ditambah:
  - Kontrak `contracts/openapi/ai/jobdesc.yaml` (`POST /ai/generate-job-description`, `x-rate-limit` 10/menit per user) dan baris `$ref` di `contracts/openapi/ai.yaml`.
  - AI: `internal/domain/jobdesc.go` (normalisasi input + batas), `internal/app/jobdesc/{jobdesc_ports,jobdesc_prompt,jobdesc_service}.go`, `internal/adapter/llm/jobdesc_stub.go` (stub deterministik), `internal/transport/http/jobdesc_handlers.go`; tes `jobdesc_service_test.go`, `adapter/llm/jobdesc_stub_test.go` (stub + OpenAI-compatible via httptest), `transport/http/jobdesc_integration_test.go`.
  - Web: `#lib/features/jobs-manage/ai-generate.svelte` (dialog), `ai-generate.ts` (Zod, body, pesan error, mutation), `ai-generate.test.ts`, pesan `jobs_ai_*` id/en, e2e `tests/e2e/stack/jobdesc-journey.e2e.ts`.
  - Docs: ADR-0027, API §9 + §9.6, TDD §6.4, TODO (delivered note + centang), TRACEABILITY FR-641/642 ✅.
- Diubah (di luar *Owns*, minimal): `cmd/ai/main.go` dan `transport/http/server.go` (wiring), case `job_description` di `adapter/llm/stub.go`, env tes integrasi bersama, komentar `ErrRoleNotAllowed` di `domain/ai.go`, `JobEditor.svelte` (tombol + `companyName`), `JobEditPage.svelte` (meneruskan nama organisasi).
- Dihapus: tidak ada. Tanpa migrasi dan seed (tidak ada data yang disimpan).

## Keputusan
Semua di ADR-0027 (Proposed, keputusan agen):
- hanya role `employer` (campus dan lainnya `403 ROLE_NOT_ALLOWED` dengan pesan sendiri); tanpa cek keanggotaan organisasi; tidak ada yang disimpan;
- input: judul 5–255, ≤20 kata kunci 1–50 (duplikat diabaikan), tipe/level opsional (enum job), nama perusahaan ≤255; tanpa karakter kontrol; batas berlaku setelah normalisasi, skema OpenAPI hanya batas ukuran mentah (1000/100/200);
- output: `description`, `requirements`, `language`; teks polos format S6; karakter kontrol selain `\n`/`\t` dibuang, trim seperti `String.trim` (termasuk U+FEFF); deskripsi ≥50 karakter dan ≤20000 unit UTF-16, persyaratan 1..10000 unit → draf selalu bisa disimpan;
- cache Generator S12 24 jam per hash input (input sama → draf sama);
- web: dialog di editor (employer saja), diisi dari judul editor + nama skill (≤20, nama >50 dilewati); "Pakai draf ini" mengisi judul, deskripsi, persyaratan (peringatan ganti teks/judul); menutup dialog atau meninggalkan halaman membatalkan request; request yang dibatalkan klien dijawab 503, bukan 500.

## Verifikasi
- `pnpm gen` → sukses, tanpa drift (git status bersih setelahnya).
- `pnpm lint` → exit 0; `pnpm typecheck` → exit 0; `pnpm test` → 21/21 task, web 312 tes lulus (setelah putaran 2).
- `go test -race ./...` (services/ai) → lulus; `golangci-lint run ./...` → bersih.
- Integrasi: `TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration -p 1 ./...` di services/ai → 160 lulus (setelah putaran 2).
- Tes merah: tes Go app/llm dan tes web `ai-generate.test.ts` dijalankan merah sebelum implementasi (commit `1232192`, `5ceca25`). `TestTC_AI_641_AnswerCheck` sudah hijau saat merah karena prompt ditulis bersama kontrak.
- E2E (stack docker, container `ai` dan `web` di-rebuild dari worktree ini): `playwright test --project=stack -g "TC-AI-641|TC-JOB-304"` → 2/2 lulus (sebelum review dan lagi setelah putaran 2). `campus-journey` gagal sekali di langkah afiliasi (line 79, bukan editor), lulus saat diulang.
- Dites manual: ya. Tidak ada tool Agent di sesi ini, jadi **kedua tes browser dijalankan langsung oleh sesi utama lewat built-in browser** (`mcp__Claude_Browser__*`), bukan subagent Opus low (deviasi dari `impl-todo`).
  - Demo pertama: campus tanpa tombol; validasi judul kosong; generate id (perusahaan, tipe, kata kunci muncul), pakai draf → field terisi + toast; en + mobile 375 px: judul ter-prefill, >20 kata kunci ditolak, draf Inggris; 429 tampil "Too many requests. Try again in 25 seconds."; seeker API → 403. Semua sesuai; satu perbaikan UX (judul editor kosong ikut terisi).
  - Tes akhir: anonim → login; seeker (akun `siti@findme.local` milik sesi lain yang sedang login di profil browser bersama) dan campus → "Akses ditolak" di `/employer/jobs/new`; campus tanpa tombol AI; employer id: judul dialog berbeda → peringatan judul, tipe "penuh waktu" terbawa, pakai draf → judul/deskripsi/persyaratan terisi, disunting, disimpan sebagai draf; halaman edit en + mobile: draf Inggris, peringatan ganti teks, Escape tidak mengubah editor, tanpa scroll horizontal; validasi judul pendek (en); 429 (en). Semua lulus.

## Review
Direview: `main...HEAD` dua kali dengan `/code-review xhigh`.
- Putaran 1 (15 temuan): diperbaiki 12 — karakter kontrol di draf, request basi setelah dialog ditutup, error 422 field lain tidak tampil, judul draf vs judul editor, batas kontrak mentah vs ternormalisasi, rune vs UTF-16, kontrol C1 di klien, nama skill >50, duplikasi pesan error (pakai `aiErrorMessage`), double parse, query organisasi di editor, pesan 403 bersama (dikembalikan; handler punya pesan sendiri), race di tes. Dilewati: duplikasi helper domain dengan `NormalizeTargetRole` (kode S12), TRACEABILITY (dikerjakan di tahap docs).
- Putaran 2 (14 temuan): diperbaiki 7 — request dibatalkan → 503 bukan 500, abort saat komponen dilepas, teks ADR "sebelum validasi", 404/422 tanpa teks resume, pesan kontrol kata kunci terpisah + parse sekali, trim U+FEFF, live region "Draf sudah siap". Dilewati: mapper 403 bersama yang role-neutral (mengubah endpoint seeker), refactor helper bersama hasControl/collapse/languageName lintas fitur (di luar slice), alokasi props per ketikan di editor (kecil), TRACEABILITY (tahap docs).
Setelah review: perbaikan putaran 2 (commit `042dd65`) **tidak direview ulang**; dijaga oleh tes otomatis, e2e, dan tes browser akhir.

## Batasan saat ini
- LLM asli belum diuji dengan kunci (hanya stub dan httptest OpenAI-compatible).
- Generate ulang dengan input sama mengembalikan draf yang sama selama 24 jam (cache).
- Employer tanpa organisasi bisa memanggil endpoint langsung (dibatasi rate limit).
- Stub menulis "magang, tingkat magang" bila tipe dan level sama-sama magang.
- Container `findme-ai-1` dan `findme-web-1` di stack bersama di-rebuild dari branch S15; slice lain perlu rebuild dari branch-nya.
- Data dev: draf lowongan "Mobile Developer Intern" milik employer demo dan akun `e2e-jobdesc-*` dari e2e.

## Next action
- Owner review PR S15 (termasuk ADR-0027 yang masih Proposed), lalu merge.

## Tes browser tambahan oleh subagent Opus low (pemenuhan gerbang skill)
Dijalankan dari sesi utama setelah PR dibuka, karena tes browser sebelumnya tidak memakai subagent Opus low. Container `ai` dan `web` di-rebuild dari branch ini. Kode tidak berubah.
- Hasil: 9/9 PASS.
  - anonim diarahkan ke login;
  - seeker mendapat "Akses ditolak";
  - editor campus tanpa tombol AI;
  - alur employer (id): validasi judul < 5 karakter, draf "Draf sudah siap.", "Pakai draf ini" mengisi editor, lalu simpan draf dengan edit manual;
  - lebih dari 20 kata kunci ditolak;
  - 429 "Coba lagi dalam 23 detik" setelah 9 permintaan;
  - en + mobile 375px: peringatan replace dan judul tampil, Escape tidak mengubah editor, scrollWidth 375;
  - API langsung: seeker 403 `ROLE_NOT_ALLOWED`, anonim 401.
- Tidak ada exception JS.
- Efek samping: satu draf lowongan "Data Analyst Intern" untuk employer@findme.local.

## Siklus review tambahan (demo Opus low → 2 putaran review → tes akhir)
Siklus ini dijalankan ulang karena demo pertama tidak dilakukan oleh subagent Opus low. Demo Opus low sebelum siklus ini (bagian di atas) **lulus 9/9**, lalu dua putaran `/code-review xhigh main...HEAD` dijalankan pada kode saat itu.
- Putaran 1 (14 temuan), commit `0002fbd`: diperbaiki 2.
  - Nama skill yang mengandung koma tidak lagi dipakai sebagai kata kunci awal (sebelumnya terpecah jadi potongan seperti `Microsoft Office (Word`); tes web baru, ADR-0027 §7 ditambah "or containing a comma".
  - Tes integrasi request dibatalkan: komentar tidak lagi menyebut "bukan server error" padahal 503, dan kini juga memeriksa kode `SERVICE_UNAVAILABLE`.
  - Dilewati: pemetaan pembatalan di `mapErr` untuk semua endpoint AI atau status non-5xx (handler lain milik slice S12, 499 tidak ada di kontrak); kontrol VT/FF/NEL diubah jadi baris baru (ADR-0027 §3 menyatakan karakter kontrol dibuang, tes sesuai ADR); batas token output 2000 vs panjang 3000+2000 karakter (panjang ditetapkan ADR-0027 §3, konfigurasi token milik S12; dicatat sebagai risiko LLM asli); judul di-collapse sebelum dicek panjangnya (ADR-0027 §2); otorisasi hanya role (ADR-0027 §1); mapper 403 role-neutral, duplikasi helper `hasControl`/`collapse`/normalisasi domain, kode `\n` yang tidak terpakai, efisiensi `units()`/parse ganda, struktur file `ai-generate.ts`, tes komponen dialog (refactor/di luar *Owns* atau kecil).
- Putaran 2 (11 temuan), commit `ff2c947`: diperbaiki 1.
  - Lebih dari 20 kata kunci (setelah duplikat dibuang) kini kode field `maxItems` sesuai ADR-0027 §2 (sebelumnya `too_long`, sehingga web menampilkan "Terlalu panjang" alih-alih pesan batas kata kunci). Ekspektasi tes unit diubah mengikuti ADR (merah dulu), tes integrasi ditambah cek `keywords:maxItems`.
  - Dokumen tertinggal dari putaran 1: ditangani oleh bagian ini.
  - Dilewati: pembatalan → 503 dan batas token (sama seperti putaran 1); `errEmployerOnly`, duplikasi helper/`languageName`, efisiensi (refactor lintas slice atau kecil); membuang skill berkoma (keputusan yang tercatat di ADR); format commit `d27c14e` (riwayat, tidak di-force-push).
- Verifikasi akhir di worktree setelah perbaikan putaran 2: `pnpm gen` tanpa drift; `pnpm lint`, `pnpm typecheck`, `pnpm test` (web 313 lulus) hijau; services/ai `go test -race ./...` → 128 lulus; `TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration -p 1 ./...` → 160 lulus.
- Perbaikan putaran 2 (commit `ff2c947`) **tidak direview ulang**; dijaga oleh tes unit dan integrasi. E2E dan tes browser akhir dijalankan oleh sesi utama, bukan di siklus ini.

### Tes akhir siklus tambahan (subagent Opus low)
- E2E awal gagal flaky: `TC-AI-641` gagal 2 dari 3 run.
  - Akar masalah: superforms SPA memakai ulang data dari saat submit setelah `setTimeout(0)`, sehingga judul yang diketik tepat setelah submit ditolak kembali menjadi "Dev".
  - Diperbaiki di `c159358`: `onUpdate` yang tidak valid sekarang memakai input terkini.
  - Setelah perbaikan: `-g "TC-AI-641|TC-JOB-304" --repeat-each=5` → 10/10 lulus.
- Tes browser akhir (subagent Opus low, container `ai`/`web` dari `c159358`): 9/9 PASS. Cakupan: akses anonim/seeker/campus, input tidak lagi kembali ke nilai lama setelah validasi, draf, "Pakai draf ini", peringatan replace, simpan draf, batas 20 kata kunci, 429 "Coba lagi dalam 4 detik", en + mobile 375, API seeker 403 / anonim 401.
- Verifikasi penuh di `c159358`: `pnpm gen` (drift 0), `lint`, `typecheck`, `test` (21/21) hijau.
- Perbaikan `c159358` muncul dari tes akhir, bukan dari review, jadi tidak direview ulang. Ia dijaga oleh e2e 10/10 dan tes browser akhir.
