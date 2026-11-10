# Sesi 10 — S6 Job posting and management

**Tanggal:** 2026-11-10 (WIB)
**Status:** completed (lokal; PR dibuat di akhir sesi)

## Yang dikerjakan
- FR-301..FR-310 selesai end-to-end di branch `slice/S6-job-posting`, di atas `06ae3cf` (S5 sudah di-merge lewat PR #16).
- Fitur: create draft, PATCH, soft delete, publish dengan entitlement (Reserve → simpan active + outbox `findme.job.posted.v1` → Commit; Release kalau gagal), close, duplicate, list my jobs (filter status, sort, page, `status_counts`), dan tree kategori.
- Endpoint `GET /jobs/entitlements` untuk konfirmasi publish.
- Flag featured/sponsored hanya boleh kalau plan mengizinkan.
- gRPC Job: `ListActiveJobs` dan `GetApplications` (masih kosong sampai S8), keduanya untuk AI.
- gRPC User: `GetSkills` (caller Job).
- Consumer Job `findme.subscription.expired.v1` (durable `job-plan-changes`) untuk unfeature (FR-514).
- Sweep per jam yang mengubah lowongan lewat deadline menjadi `expired`.
- `active_jobs` di profil publik organisasi sekarang terisi.
- Web:
  - `/employer/jobs`: tabel dengan tab status, sort, aksi, dan pager;
  - `/employer/jobs/new` dan `/employer/jobs/[job_id]`: editor, picker skill, pratinjau deskripsi, dialog publish dengan kuota, ringkasan read-only untuk lowongan closed/expired;
  - tautan di menu akun dan dasbor employer; pesan `id` + `en`.

## Perubahan
- Ditambah:
  - Kontrak: `contracts/openapi/job/jobs{,-schemas}.yaml`, `contracts/proto/findme/job/v1/jobs.proto`, `contracts/events/job/posted.v1.schema.json`.
  - Migrasi `services/job/migrations/20261110045354_jobs.sql`, berisi tabel `job_categories` (dengan seed kategori) dan `jobs`.
  - Query `queries/jobs.sql`.
  - Backend: `app/jobs/**`, `domain/jobs.go`, `adapter/{payment,user}`, `adapter/postgres/jobs.go`, `transport/{http/jobs_handlers.go,grpc/jobs.go,events/jobs_plan.go}`.
  - Seed `seeds/S6.sql`.
  - `packages/go-kit/natsx/start.go` (`StartWithRetry`, `TransientStartError`).
  - Web: `apps/web/src/lib/features/jobs-manage/**`, `routes/employer/jobs/**`.
  - E2E: `tests/e2e/{stack/jobs-journey,ui/jobs-guards}.e2e.ts`.
- Diubah:
  - `contracts/openapi/job.yaml` (8 path);
  - `contracts/proto/findme/user/v1/profile.proto` (`GetSkills`);
  - User service: query `SkillsByIDs`, port, service, gRPC handler, allowlist;
  - Job service: `cmd/job/main.go` (klien Payment/User, `JobService`, consumer, `Run`), `config` (wajib `FINDME_PAYMENT_GRPC_ADDR` dan `FINDME_USER_GRPC_ADDR`), `store.go` (outbox di `txRepo`), `organization/{ports,reads}.go` (`PublicActiveJobs`), `sqlc.yaml` (override int8 nullable);
  - `services/notification/cmd/notification/main.go` (pakai `natsx.StartWithRetry`);
  - komentar di `payment/v1/entitlement.proto`;
  - `compose.yaml` (alamat gRPC untuk Job);
  - `AccountMenu.svelte`, `routes/employer/+page.svelte`;
  - `ai_docs/{API,TDD,ERD,TRACEABILITY,TODO}.md`;
  - tes S3 `TestTC_ORG_221_MigrationDownUp` sekarang melakukan down 2× karena ada migrasi jobs di atasnya.
- Dihapus: tidak ada.

## Keputusan
Owner mendelegasikan keputusan ke agent. Semuanya dicatat di API §6.8.1, §13.2, §14, §15, TDD §4.2, ERD §6.4, dan delivered note di TODO S6.
- **Siapa yang mengelola lowongan:** semua anggota organisasi.
  - Admin hanya boleh `GET /jobs/{id}`.
  - Seeker dan admin yang mencoba mengubah mendapat 403 `ROLE_NOT_ALLOWED`.
  - Lowongan milik organisasi lain → 404.
- **Error kuota habis:** kode baru `403 ENTITLEMENT_REQUIRED`. Payment yang tidak bisa dihubungi → 503 `SERVICE_UNAVAILABLE`, dan job tetap draft.
- **Publish:**
  - mengunci baris job selama Reserve, jadi publish konkuren hanya memakan satu post;
  - entitlement untuk flag premium dibaca fresh; cache 60 detik dihapus;
  - commit yang gagal dicoba ulang di background (delay berlipat, 6×);
  - saat shutdown, retry yang tertunda dicoba sekali lagi dan proses menunggunya; commit setelah drain dijalankan inline.
- **Validasi FR-310:**
  - judul ≥5 dan deskripsi ≥50 karakter, dihitung setelah trim;
  - deadline tidak boleh sebelum hari ini menurut Asia/Jakarta, dicek saat deadline diisi dan saat publish;
  - kode field `too_short` dan `past_date`.
- **Skill:**
  - disimpan sebagai ID; ID baru dicek fresh lewat User `GetSkills`;
  - nama skill di-cache 10 menit hanya untuk tampilan;
  - nama yang tidak ter-resolve tampil `null` tapi ID-nya tetap disimpan.
- **Visibility:**
  - organisasi campus hanya boleh `campus_only` untuk kampusnya sendiri;
  - company boleh menargetkan kampus mana pun yang masih hidup;
  - editor web employer hanya membuat lowongan publik; UI campus menyusul di S10.
- **Slug** = `<judul>-<slug org>[-n]` dan tidak berubah setelah dibuat. **Duplicate** tidak menyalin flag premium, dan deadline yang sudah lewat dikosongkan.
- **Deskripsi** berupa plain text: paragraf dan bullet `- `. Tidak ada rich-text editor, jadi tidak ada dependensi baru.
- **Kategori** adalah master data di migrasi. Nama kategori berbahasa Inggris; tidak ada i18n untuk data.
- **Event `posted.v1`** sekarang juga membawa `audience_organization_id`.
- **Timestamp** dipotong ke mikrodetik, sama dengan presisi Postgres.
- **Cek ADR:** keputusan dicocokkan ke ADR-0006/0007/0008/0011/0014/0015 (API §6.8.1). ERD §14.3 bertentangan dengan ADR-0014, jadi `search_vector` dikoreksi menjadi A judul, B requirements (skill/keyword), C deskripsi. Migrasi diubah di tempat karena belum dirilis; DB dev di-down/up lalu di-seed ulang.

## Cek ADR per keputusan

| ADR | Relevansi ke S6 | Hasil |
|---|---|---|
| 0001 microservices + schema ownership | Job hanya menulis schema `job`; skill dibaca lewat User | sesuai |
| 0002 monorepo turbo/pnpm | tidak ada modul Go baru; perintah lewat skrip `package.json` (`pnpm gen/lint/test`) yang sudah ada | sesuai |
| 0003 official CLI | migrasi via `goose create`, kode via `pnpm gen` (oapi-codegen, buf, sqlc) | sesuai |
| 0004 SvelteKit static SPA | route `employer/jobs` SPA, tanpa `+page.server.ts` | sesuai |
| 0005 chi + OpenAPI first | kontrak `jobs.yaml` dulu, handler strict-server | sesuai |
| 0006 gRPC + buf | `GetSkills`, `ListActiveJobs`/`GetApplications`, allowlist, token per service, deadline 2 s | sesuai (timeout sempat 5 s, dikoreksi di review) |
| 0007 NATS + outbox | `posted.v1` via outbox; consumer `job-plan-changes` idempoten (`processed_events`) | sesuai |
| 0008 Postgres per schema, sqlc, goose, uuidv7 | tabel `jobs`/`job_categories`, query sqlc, Up+Down, tanpa FK lintas schema | sesuai |
| 0009 JWT lokal | endpoint lowongan memverifikasi JWT lewat `authjwt` | sesuai |
| 0010 Traefik | `routes.yml` sudah merutekan `/api/v1/jobs` dan `/api/v1/categories` ke Job; Traefik tidak mengotorisasi, Job memverifikasi JWT dan rate limit per user (`x-rate-limit`) | sesuai |
| 0011 Redis hanya ephemeral | tidak ada data bisnis di Redis; cache nama skill di memori proses | sesuai |
| 0012 Garage S3 | S6 tidak menyimpan file (deskripsi teks, tanpa lampiran) | n/a |
| 0013 websocket | hanya untuk Chat | n/a |
| 0014 Postgres search | `search_vector` A judul, B skill/keyword, C deskripsi | dikoreksi (ERD §14.3 bertentangan, ADR menang); sisi query (`websearch_to_tsquery`, keyset pagination feed) belum ada, dikerjakan di S7 |
| 0015 Xendit v3 | alur entitlement tetap di Payment; Job hanya memanggil RPC | sesuai |
| 0016 Docker/Coolify | Dockerfile tidak berubah; `compose.yaml` dev hanya menambah env alamat gRPC Payment/User untuk Job; deploy tetap slice terakhir | sesuai |
| 0017 GitHub Actions | tidak ada perubahan workflow; drift codegen bersih (`pnpm gen` tanpa diff) | sesuai untuk S6; catatan: ADR-0017 menyebut CI di pull request, sedangkan keputusan owner (AGENTS §9) menjalankan CI hanya di `main` setelah merge — deviasi lama tanpa ADR pengganti, bukan dari S6 |
| 0018 test-first | tes red di-commit sebelum implementasi (`79fc785`), ID `TC-JOB-3xx` | sesuai |

## Verifikasi
- Coverage ADR-0018: `app/jobs` + `domain` = 88,4% statement (gabungan tes unit dan integrasi, `-coverpkg`).
- `pnpm gen`: bersih, tanpa drift.
- `pnpm lint`, `pnpm typecheck`, `pnpm test`: hijau semua (turbo 22/21/21 task).
- Tes integrasi:
  - job `go test -race -tags=integration ./...`: hijau;
  - user dan notification: hijau;
  - go-kit `natsx`: hijau.
- E2E:
  - `TC-JOB` di project stack: 1/1;
  - `jobs-guards` chromium + mobile: 4/4;
  - seluruh suite `--workers=1`: 94/95. `TC-UI-1202` (S2) gagal sekali lalu lulus saat diulang; flaky dan tidak terkait S6.
- Dites manual: ya. Delapan kali lewat subagent browser (Opus, effort low): demo awal 9/9, tes setelah review 10/10, tes 8/8 pada build `936f62d`, dan tes akhir 8/8 setelah fix ADR-0014 dan label (publish tertahan di dialog karena kuota trial demo habis, perilaku yang benar), lalu tes penutup 5/5 setelah review range `936f62d^..HEAD`, dan tes final 8/8 di build final dengan akun employer baru (registrasi → organisasi → trial Starter → buat lowongan dengan skill → terbit, sisa post 3→2 → tutup → ringkasan read-only), smoke 5/5 di HEAD, dan tes penutup 5/5 setelah fix tab (list tidak pernah menampilkan lowongan dari status lain; hitungan tab tetap terlihat). Error console 401/404 berasal dari `auth/refresh` (cek sesi tanpa cookie), `organizations/me` (onboarding) dan `users/profile` (akun employer), bukan dari S6.

## Review
Direview: `main...HEAD` dengan `/code-review xhigh` 2×.
- Putaran 1: 13 temuan, semua fixed.
- Putaran 2: 6 temuan, semua fixed.

Setelah review putaran 2 ada satu perubahan web kecil (`936f62d`: judul "Detail lowongan" dan kategori di ringkasan). Diff-nya direview tersendiri di level xhigh tanpa temuan, lalu dites di browser. Fix terakhir (bobot ADR-0014, label "Tutup" di dialog, label "Magang" tunggal) juga direview tersendiri di level xhigh tanpa temuan, lalu e2e `TC-JOB` dan tes browser lulus. Diff `936f62d^..HEAD` lalu direview lagi lewat skill `/code-review xhigh` (4 temuan: 3 fixed — label tipe/level dibandingkan per teks, assert redundan dihapus, e2e memeriksa label "Tutup"; 1 dicatat — migrasi diubah di tempat, hanya DB dev lokal yang pernah menjalankannya dan sudah di-reset). Fix terakhir (placeholder list per filter, hitungan tab tetap) direview lewat `/code-review xhigh` (`HEAD~1..HEAD`, 1 temuan, fixed). Kode final = kode yang direview.

## Batasan saat ini
- **Dari tes browser:**
  - lowongan tanpa lokasi tetap boleh diterbitkan (spec tidak mewajibkan lokasi).
- **Seed S6** tidak berisi skill, karena ID skill berbeda per environment.
- **Commit entitlement** yang masih gagal saat drain di shutdown dicatat di log; reservasinya lalu di-expire oleh Payment (post kembali).
- **Sweep expiry** berjalan di setiap replica; aman karena update-nya idempoten.

## Next action
Owner review dan merge PR S6. Setelah itu cek CI `main` dan jalankan e2e lewat manual run.
