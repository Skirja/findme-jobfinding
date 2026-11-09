# Sesi 07 — S3 Organizations (company dan campus)

**Tanggal:** 2026-11-09 22:30 WIB
**Status:** completed (lokal; belum di-push, belum ada PR)

## Yang dikerjakan
- S3 FR-221..228 end to end di branch `slice/S3-organizations` (7 commit di atas `8b26f91`):
  - buat dan ubah organisasi company/campus;
  - upload logo (2 MB) dan foto (≤10, 5 MB) lewat presign + confirm;
  - culture dan benefit (company), metadata akademik (campus);
  - permintaan verifikasi;
  - anggota: undang lewat email, terima, hapus, batalkan undangan;
  - profil publik berdasarkan slug, dengan badge terverifikasi dan JSON-LD;
  - gRPC `GetOrganizationSummaries` (chat) dan `GetOrganizationBillingInfo` (payment).
- Template email Notification `TEMPLATE_MEMBER_INVITE` diaktifkan, dengan variabel `organization_name`.
- Web:
  - wizard onboarding (buat organisasi → logo);
  - editor organisasi, galeri, anggota/undangan;
  - halaman publik `/organizations/[slug]`;
  - `/invitations/accept`;
  - prompt di dashboard employer/campus dan tautan di AccountMenu.

## Perubahan
- **Ditambah:**
  - `contracts/openapi/job/organizations{,-schemas}.yaml`;
  - `contracts/proto/findme/job/v1/organization.proto`;
  - `contracts/events/organization/verification_updated.v1.schema.json`;
  - `services/job/internal/{domain,app/organization,adapter/{postgres,redis,s3,notification},transport/{http,grpc}}`;
  - migrasi `20261109144238_organizations.sql` dan `seeds/S3.sql`;
  - `apps/web/src/lib/features/organization/**`;
  - rute `employer/organization`, `campus/organization`, `(public)/organizations/[slug]`, `(public)/invitations/accept`;
  - pesan `org_*` (153 key, id dan en);
  - `tests/e2e/{stack/organization-journey,ui/organization-guards}.e2e.ts`.
- **Diubah:**
  - `contracts/openapi/job.yaml` ($ref);
  - job: `oapi-codegen.yaml` (nullable), `sqlc.yaml`, `go.mod` (contracts-go), `config`, `cmd/job/main.go`, `main_test.go`;
  - notification: `email.go` dan `templates.go` (template invite dan variabel wajib), `email_test.go` (assert Unimplemented diganti tes invite);
  - web: dashboard employer/campus, `AccountMenu.svelte`;
  - `compose.yaml` (env job), `infra/garage/init.sh` (rule lifecycle `job/upload/`);
  - dokumen SRS, API, ERD, TDD, TRACEABILITY (FR-221..228 ✅), TODO.
- **Dihapus:** tidak ada.

## Keputusan
- **Undangan (owner):**
  - tabel `job.organization_invitations` (ERD §6.2.1);
  - token acak, disimpan sebagai hash SHA-256, berlaku 7 hari, sekali pakai;
  - undang ulang alamat yang sama mencabut undangan lama;
  - email lewat `SendTransactionalEmail`.
- **Token sebagai bukti (owner):** access token tidak membawa email. Saat menerima undangan, yang dicek: role akun sesuai tipe organisasi dan akun belum menjadi anggota organisasi mana pun.
- **Role (owner, mengikuti SRS):**
  - company `owner/hr/recruiter`, campus `owner/campus_admin/staff`;
  - pengelola: owner + hr, atau owner + campus_admin;
  - owner tidak bisa dihapus;
  - hanya owner yang boleh mengajukan verifikasi. TDD §5.2 sudah diperbaiki.
- **Verifikasi (owner):** `POST /organizations/me/verification-request` mengubah status unverified/rejected menjadi pending. Status lain → `409 INVALID_STATE`.
- **Metadata akademik campus (owner):** `academic_metadata` JSONB. Field khusus company yang dikirim untuk campus → 422 `invalid_value`. Juga ditegakkan oleh CHECK di DB.
- **Default yang saya terapkan:**
  - logo 2 MB (SRS lebih tinggi dari API);
  - foto berupa `{id,key}` JSONB, dengan endpoint DELETE;
  - publik lewat `GET /organizations/by-slug/{slug}` (path id lama dihapus dari API);
  - slug dibuat sekali saat create, ditambah `-n` kalau bentrok, lalu tidak berubah;
  - satu organisasi per user (UNIQUE `user_id`);
  - kode error baru `ORGANIZATION_NOT_FOUND`, `INVALID_STATE`, `INVITE_INVALID`.
- **Ditunda:**
  - consumer Notification `organization_verification_updated.go` → S4 (butuh tabel notifikasi; event baru dibuat di S17);
  - plan campus FR-517 → S5;
  - dokumen verifikasi → S17;
  - `campus-stats` → S10.
- **Di luar Owns (minimal):**
  - helper upload web memakai ulang `profile/upload.ts` (`putToStorage`, `mediaType`) tanpa mengubah S2;
  - `SectionCard` dan `selectClass` diimpor dari fitur profile;
  - dashboard employer/campus (+1 komponen) dan AccountMenu (+1 item);
  - rute publik `/invitations/accept`.

## Verifikasi
- `pnpm gen` → tidak ada drift (`git status` bersih).
- `pnpm lint`, `pnpm typecheck`, `pnpm test` → lulus (21/22 task turbo hijau). Web vitest 147 lulus.
- Lint Go dengan tag integrasi: `golangci-lint run --build-tags integration ./...` (job, notification) → 0 issue.
- `go test -race -tags=integration ./...`:
  - job: lulus. `TestMigrationsAndEventStore` sekali gagal saat start container, lulus di-rerun dengan `-count=1`;
  - notification: lulus.
- E2E:
  - `docker compose --profile all up -d --build`. garage-init sempat gagal karena apk network; lulus di-rerun;
  - `pnpm db:seed`;
  - Traefik dengan `FINDME_UPSTREAM=docker`;
  - `npx playwright test` → 78 lulus (termasuk TC-ORG stack dan ui).
- Dites manual: tidak (hanya lewat e2e dan curl publik).

## Review
Direview: `main...42890c3` dengan `/code-review xhigh` → 15 temuan, NEEDS CHANGES.

Setelah review, ke-15 temuan diperbaiki dalam 4 commit (`c11395c`, `d5cc1a2`, `990b718`, `c282b66`):
- **Correctness:**
  - urutan lock accept: organisasi dulu, baru undangan;
  - membership di org soft-deleted dibuang (`DeleteStaleMemberships`);
  - nama/kota/provinsi/industri menolak karakter kontrol;
  - teks opsional kosong disimpan null (`domain.Normalize`);
  - pengajuan verifikasi menghapus catatan lama;
  - seed tidak pernah membuat org tanpa owner.
- **Keamanan dan penyalahgunaan:**
  - cache TanStack dibersihkan saat akun berganti atau logout (`accountCacheGuard`);
  - maksimal 50 undangan terbuka per organisasi.
- **go-kit:**
  - validator menamai field wajib yang hilang. Tes job `content_length` dikembalikan ke assert field;
  - urutan 422 sebelum 401 dicatat di API §1.5 dan dikunci dengan tes.
- **Reuse dan efisiensi:**
  - `go-kit/uploadticket` (Redis dan Memory) dipakai bersama User dan Job; adapter redis lama dihapus;
  - `#lib/forms/submit.ts` dipakai profile dan organization;
  - error mail permanen (`ErrPermanent`) tidak dicoba ulang;
  - query slug hanya mencocokkan sufiks angka, dengan index `text_pattern_ops`;
  - `ntime` dihapus.

Kode final belum direview ulang.

Verifikasi setelah perbaikan:
- `pnpm gen` (tanpa drift), `pnpm lint`, `pnpm test` → hijau.
- `golangci-lint --build-tags integration` (go-kit, user, job) → 0 issue.
- Integrasi go-kit, user, job, notification, auth → hijau. Ada flake start container (~0.07s) saat paket jalan paralel; lulus di-rerun.
- Stack di-rebuild (`down -v`, `up --build`), lalu `pnpm db:seed` dan Playwright → 78 lulus.

## Demo browser (built-in browser, stack Docker)
- Seluruh alur S3 dijalankan dengan akun uji `@example.test`:
  - onboarding company (validasi, logo, lewati/selesai);
  - upload foto JPEG/WebP dan hapus foto;
  - penolakan GIF, file >2 MB, dan PNG palsu (magic bytes);
  - culture dengan entri duplikat;
  - edit jumlah karyawan;
  - undang → Mailpit → daftar via `next` → terima → tampilan read-only recruiter;
  - link yang sudah dipakai dan yang dibatalkan → `INVITE_INVALID`;
  - akun kampus menerima undangan perusahaan → ditolak;
  - owner mengeluarkan anggota;
  - pengajuan verifikasi;
  - onboarding campus (slug `cafe` dilipat), metadata akademik, peran undangan campus;
  - halaman publik `/en` (lang, canonical, JSON-LD `CollegeOrUniversity`);
  - mobile 375px tanpa overflow.
- Bug ditemukan dan diperbaiki (`867a837`): input `type=number` (jumlah karyawan/mahasiswa) ter-bind sebagai number/null, sedangkan skema Zod mengharapkan string. Akibatnya setiap nilai, termasuk kosong setelah disentuh, memblokir form dengan pesan Zod Inggris mentah. Tes unit regresi dan langkah e2e ditambahkan.
- Temuan UX minor (belum diubah):
  - hapus foto tanpa dialog konfirmasi;
  - halaman undangan tidak menyebut nama organisasi (belum ada endpoint pratinjau undangan);
  - anggota owner tampil tanpa nama/email.

## Batasan saat ini
- `active_jobs` di profil publik selalu `[]` sampai S6/S7.
- Daftar anggota menampilkan email undangan; owner tidak punya email (Job tidak tahu nama atau email user).
- Template invite tidak memakai `inviter_name`.
- Saran svelte-autofixer (attachment ganti action `enhance`/`bind:this`) tidak diterapkan, demi konsistensi dengan pola S2.
- Stack e2e butuh `FINDME_UPSTREAM=docker` di Traefik kalau web berjalan di container.

## Next action
Minta izin owner untuk push `slice/S3-organizations` dan membuka PR S3. Opsional: `/code-review` dulu.
