# Sesi 06 — S2 Seeker profile

**Tanggal:** 2026-11-09 15:40 WIB
**Status:** completed (lokal). Belum di-push dan belum ada PR.

## Yang dikerjakan
- Slice S2 (FR-201..214, FR-1202) selesai end-to-end di branch `slice/S2-seeker-profile`: 11 commit di atas `452853e`.
- **Profil:**
  - GET/PATCH profil (null mengosongkan field);
  - completeness berbobot;
  - avatar lewat presign + confirm;
  - CRUD pendidikan, pengalaman, dan portofolio.
- **Skill:** pencarian master skill (trigram) dan skill user. Setiap perubahan skill menulis event `findme.user.skill_profile_updated.v1` ke outbox.
- **Resume:**
  - presign/confirm, set primary, delete dengan promosi primary;
  - parse async in-process (worker + lease) yang menerapkan hasil secara atomik;
  - retry parse.
- **Video CV:** presign/confirm dengan durasi 1–60 detik (dari browser), maksimal 5 per profil.
- **Baca oleh service lain:**
  - `GET /users/{id}` untuk employer, campus, dan admin;
  - gRPC `ProfileService`: GetUserProfile, GetApplicationResume, GetResumeForAnalysis. MarkUserSkillVerified dan CheckCampusAudienceAccess baru dideklarasikan, belum diimplementasikan;
  - consumer `findme.user.registered.v1` (durable `user-profile-bootstrap`).
- **Web:**
  - `/seeker/profile` (editor + meter completeness), `/seeker/profile/preview`, `/seeker/settings` (bahasa dan preferensi kerja);
  - sinkronisasi bahasa: switcher menyimpan pilihan ke profil, dan setelah login profil diterapkan kalau browser belum punya pilihan sendiri;
  - menu akun punya link "Profil saya" untuk seeker.

## Perubahan
- **Ditambah:**
  - kontrak: `contracts/openapi/user/profile*.yaml`, `contracts/proto/findme/user/v1/profile.proto`, `contracts/events/user/skill_profile_updated.v1.schema.json`;
  - service user: `services/user/internal/{domain,app/profile,adapter/{parser,s3,redis},transport/{grpc,events}}`, migrasi `20261109074510_user_profile.sql`, `seeds/S2.sql`;
  - web: `apps/web/src/lib/features/profile/**`, `routes/seeker/{profile,settings}/**`, shadcn `textarea`, `progress`, `avatar`;
  - e2e: `tests/e2e/{ui/profile-guards,stack/profile-journey}.e2e.ts`.
- **Diubah:**
  - `packages/go-kit/s3x`: `Config.PublicEndpoint` dan `Client.Get`;
  - `services/user/{cmd,config,oapi-codegen.yaml (nullable-type),sqlc.yaml}`;
  - `compose.yaml`: env S3 dan JWKS untuk user, plus `FINDME_S3_CORS_ORIGINS`;
  - `infra/garage/init.sh`: CORS bucket;
  - `.env.example`: `FINDME_S3_PUBLIC_ENDPOINT`, `FINDME_S3_CORS_ORIGINS`;
  - di luar Owns (minimal): `LanguageSwitcher.svelte`, root `+layout.svelte` (sinkronisasi bahasa), `AccountMenu.svelte` (link profil);
  - `messages/{id,en}.json`: kunci `profile_*`;
  - dokumen: `ai_docs/{API,ERD,TDD,SRS,TODO,TRACEABILITY}.md`.
- **Dependensi baru:**
  - `github.com/ledongthuc/pdf` untuk ekstraksi teks PDF;
  - `github.com/oapi-codegen/nullable` untuk membedakan null dan field kosong di PATCH;
  - perlu paragraf justifikasi di PR.
- **Dihapus:** `mountAPI` di `cmd/user/main.go` (template F2), diganti `httptransport.Mount`.

## Keputusan
- **`seeker_profile:read` = role** employer, campus, atau admin (owner) → anonim 401, seeker 403, profil non-seeker 404. Aturan yang lebih ketat bisa ditambahkan di S8/S16.
- **Upload presign + confirm** (owner, ADR-0012) → API §1.8/§5 dikoreksi.
  - Tiket sekali pakai di Redis `user:upload:<user_id>:<key>` dengan TTL 10 menit, jadi user lain tidak bisa memakai atau menghabiskan tiket orang lain.
- **Parse resume async in-process** (owner) → tidak ada subject NATS baru.
  - Worker dibangunkan lewat Kicker dan juga polling 30 detik; lease 2 menit dengan `SKIP LOCKED`.
  - Hasil parse menambah skill master yang cocok (level beginner), serta pengalaman dan pendidikan yang punya tanggal mulai dan belum ada. Nama dan email tidak diterapkan.
- **Bobot completeness** (owner, SRS FR-203): nama 10, headline 10, bio 10, telepon 5, lokasi (kota + provinsi) 5, avatar 10, pendidikan 15, pengalaman 10, skill ≥3 15, resume 10.
- **Perubahan ERD:**
  - kolom baru `profiles.role`, `profiles.profile_version`, `resumes.checksum_sha256`, `resumes.updated_at`;
  - `experiences.company_name` (SRS menang atas ERD).
- **Profil per role:** dibuat untuk semua role non-admin (bahasa juga untuk employer dan campus). Sebelum event tiba, API menjawab `404 PROFILE_NOT_FOUND`; web retry 5× dengan jeda 1 detik.
- **Batas list:** maksimal 50 per jenis list dan 5 video (`422 LIMIT_REACHED`). List tidak dipaginasi; `/users/skills` dipaginasi per halaman.
- **Durasi video:** dibaca browser dari elemen media, server hanya memvalidasi 1–60 detik (asumsi tercatat di SRS FR-211).
- **Presigned URL:** ditandatangani untuk `FINDME_S3_PUBLIC_ENDPOINT`. Bucket media, resumes, dan video diberi CORS lewat `garage-init`.
- **`skill_badges`:** selalu kosong sampai S14.
- **Kode error baru:** `PROFILE_NOT_FOUND`, `UPLOAD_NOT_FOUND`, `LIMIT_REACHED`, `PARSE_NOT_RETRYABLE`.

## Verifikasi
- `pnpm gen` tanpa drift. `pnpm lint`, `pnpm typecheck`, dan `pnpm test` (21 task) semuanya lulus.
- `cd services/user && TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration ./...` lulus. Termasuk:
  - migrasi up→down→up;
  - seed idempoten;
  - IDOR, primary concurrency, parse atomik, event schema-valid;
  - gRPC owner check;
  - consumer.
- `golangci-lint` user (dengan dan tanpa tag integration) dan go-kit/s3x: 0 issue.
- Integrasi go-kit s3x (Garage): lulus.
- `pnpm test:e2e`: 70 lulus, mencakup chromium, mobile, dan stack.
  - Stack S2 dijalankan terhadap `docker compose --profile all` (upload nyata ke Garage, parse, sinkronisasi bahasa).
  - Regresi S1 juga lulus.
  - Run pertama menemukan bug UI: list tidak di-refresh setelah parse selesai. Sudah diperbaiki di `ac1df1d`.
- svelte-autofixer: 0 issue. Sarannya (attachment untuk `enhance`) sengaja tidak diikuti, mengikuti pola S1.
- Dites manual: tidak (di luar e2e Playwright).

## Review
Direview: `/code-review xhigh` atas `main...eb8d111` → 15 temuan (NEEDS CHANGES).
Setelah review: semua 15 diperbaiki di `185b47d` (backend + s3x + Garage lifecycle), `048078b` (web) dan `9794de8` (docs):
- **gRPC:** URL unduhan untuk Job/AI di-sign untuk endpoint internal (`s3x.PresignGetInternal`).
- **Upload:**
  - prefix staging `user/upload/` + lifecycle Garage 1 hari;
  - tiket di-`Peek` lalu di-`Take` setelah objek lolos; error storage sementara tidak menghapus upload.
- **Parse:** gagal dengan `STORAGE_UNAVAILABLE` (file tidak terbaca) atau `TIMEOUT` (30 detik), jadi tidak ada resume yang pending selamanya.
- **Parser:** regex hanya menerima nama bulan asli.
- **Pencarian skill:** escape LIKE + operator trigram `%`.
- **gRPC resume primary:** user tanpa resume → `FailedPrecondition`.
- **Counts:** counter dipakai ulang di `mutate`, tidak di-query dua kali.
- **Web:**
  - list profil ikut retry `PROFILE_NOT_FOUND`;
  - query ber-URL di-refetch tiap 4 menit dan saat fokus;
  - tipe file diambil dari ekstensi kalau browser tidak memberi tipe;
  - sinkronisasi bahasa hanya di URL tanpa prefix, lewat TanStack Query;
  - helper dipakai bersama.

Verifikasi ulang setelah perbaikan:
- `pnpm gen` tanpa drift; `pnpm lint`, `pnpm typecheck`, `pnpm test` lulus;
- integrasi user (race) dan s3x Garage lulus;
- `pnpm test:e2e` 70 lulus terhadap stack yang di-rebuild.

Kode final belum direview ulang.

## Batasan saat ini
- **Parser resume:** heuristik.
  - PDF dibaca per glyph lewat `Page.Content()`. Layout multi-kolom atau berbasis tabel bisa salah urut.
  - Entri pendidikan butuh jenjang yang dikenali (SMA/SMK, D3, S1, S2).
- **Retensi:** resume dan video yang di-soft-delete belum di-hard-delete setelah 30 hari (ERD §15.3); belum ada job untuk itu.
- **Thumbnail video:** belum dibuat (`thumbnail_url` selalu null).
- **Erasure:** consumer `findme.user.deleted.v1` di User belum ada; tidak dijadwalkan di slice mana pun selain Q1.
- **Container proyek lain:** `spendtime-platform-dev-*` memakai port yang sama dengan infra FINDME. Container itu sudah tidak berjalan saat e2e. Stack FINDME (`docker compose --profile all`) masih menyala.

## Next action
- Minta izin owner untuk push `slice/S2-seeker-profile` dan membuka PR S2. Opsional: jalankan `/code-review` dulu.
