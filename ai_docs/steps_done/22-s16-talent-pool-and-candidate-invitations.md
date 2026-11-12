# Sesi 22 — S16 Talent pool dan undangan kandidat

**Tanggal:** 2026-11-12 WIB
**Status:** completed

## Yang dikerjakan
- FR-361 (pencarian talent pool), FR-362 (undangan melamar), FR-363 (gerbang paket `talent_pool`) end to end di branch `slice/S16-talent-pool` (di atas `c0bf23b`), dikerjakan paralel dengan S15 di worktree lain.
- Seeker opt-in lewat `preferences.talent_pool` di `/seeker/settings`; User menerbitkan `findme.user.talent_profile_updated.v1`; Job menyimpan data talent di `applicant_search_projection`.
- Employer: `/employer/talent` (filter kata kunci, kota, skor ATS minimal, preferensi jenis/level, skill, lencana skill), kartu kandidat, `/employer/talent/[user_id]` (profil via `GET /users/{id}`), dialog undangan. Link di dasbor employer dan menu akun.
- Seeker: widget "Undangan melamar" di `/seeker` (Terima & lamar → halaman lowongan, Tolak, status, sudah melamar).

## Perubahan
- Ditambah: `contracts/openapi/job/talent.yaml`, `contracts/events/user/talent_profile_updated.v1.schema.json`, migrasi `services/job/migrations/20261112133757_talent_pool.sql` (kolom talent di proyeksi + `candidate_invitations` dengan `responded_at`, `expires_at NOT NULL`), `services/job/internal/{app/talent,adapter/postgres/talent.go,adapter/postgres/queries/talent.sql,adapter/user/talent.go,adapter/payment/talent.go,transport/http/talent_handlers.go,transport/events/talent_projection.go}`, seed `S16.sql` di auth/user/job/payment, `apps/web/src/lib/features/talent/**`, `apps/web/src/routes/employer/talent/**`, e2e `tests/e2e/stack/talent-journey.e2e.ts`, ADR-0028.
- Diubah (wiring minimal di luar *Owns*): `contracts/openapi/job.yaml` (4 baris `$ref`), `contracts/openapi/user/profile-schemas.yaml` (`talent_pool`), Job `cmd/job/main.go`, `transport/http/server.go`, tes migrasi/seed di `organization_integration_test.go`; User `domain/profile.go`, `app/profile/{profile,service}.go`, `transport/http/convert.go`, `cmd/user/main.go` (subject stream); `infra/nats/nats.conf` (izin publish User); web `PreferencesForm.svelte` + `profile/schemas.ts`, `routes/seeker/+page.svelte`, `routes/employer/+page.svelte`, `AccountMenu.svelte`, `messages/{id,en}.json`; docs SRS/API/ERD/TDD/TODO/TRACEABILITY.
- Dihapus: tidak ada.

## Keputusan
Semua di ADR-0028 (Proposed, keputusan agen):
- Opt-in eksplisit `preferences.talent_pool` (default off) → tanpa backfill; hanya role seeker.
- Event baru `findme.user.talent_profile_updated.v1`, diterbitkan hanya kalau yang ditampilkan pool berubah; `profile_version` kini juga naik pada event ini.
- Job: durable `job-talent-profile` (FINDME_USER) dan `job-user-deleted` (FINDME_AUTH, hanya role seeker) → tombstone proyeksi (`talent_version` = max bigint) + hapus undangan.
- Filter sesuai FR-361 + `badge_skill_id`; tanpa filter pendidikan (SRS menang atas TODO).
- Gerbang: role employer, anggota company, fitur plan `talent_pool` (granted di-cache 60 dtk, penolakan tidak).
- Undangan: job milik company yang menerima lamaran hari ini (`not_found`/`not_open`), campus_only butuh mahasiswa terverifikasi (`not_eligible`), pesan ≤1000; ulangan → 200 dengan undangan tersimpan sebelum cek lain; undangan kedaluwarsa diperbarui (id sama, 201); ditolak tidak dikirim ulang; kedaluwarsa 30 hari, `expired` dihitung saat baca. Pengecekan ulang di bawah share lock sebelum insert.
- Tidak ada notifikasi/email untuk undangan (follow-up).

## Verifikasi
- Tes merah dulu: `TestTC_JOB_361/362/363` dijalankan terhadap handler stub (commit kontrak `dc56553`) → 3 FAIL (500), lalu hijau setelah implementasi. Catatan proses: kode app/adapter ditulis sebelum file tes (urutan AGENTS §3 tidak persis), merahnya dibuktikan dengan handler stub.
- Commit kode terakhir (`152d03e` web; Go terakhir `6e53cc6`): `pnpm gen` ok (tanpa drift), `pnpm lint` ok, `pnpm typecheck` ok, `pnpm test` ok (21/21 task) — dijalankan setelah putaran review 2; setelah fix mobile terakhir hanya web lint/typecheck/test dijalankan ulang (ok).
- Integrasi (`TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration -p 1 -count=1 ./...`): job 209 passed, user 85 passed (setelah review 2); payment 45 dan auth 94 passed (setelah seed S16, sebelum review). `TestTC_JOB_318` (perf berbasis waktu) sekali gagal saat paralel dengan build Docker, lulus saat diulang sendiri.
- E2E stack (stack docker dari worktree ini): `talent-journey` 2/2 + smoke `profile-journey` 2/2 dan `applications-journey` 1/1 → 5 passed pada build akhir.
- Dites manual (browser): ya. **Deviasi:** tool Agent (subagent Opus effort low) tidak tersedia di sesi ini, jadi kedua tes browser dijalankan sendiri lewat built-in browser (mcp__Claude_Browser).
  - Demo pertama: upsell plan (employer tanpa plan), daftar kandidat, filter skill, validasi skor, state kosong terfilter, undangan + validasi + "sudah pernah diundang", profil kandidat, en, mobile, widget seeker, terima → halaman lowongan, opt-out/opt-in lewat settings (dicek via API). Temuan: overflow horizontal mobile (filter), label tombol setelah diterima, judul dialog kosong saat menutup → diperbaiki.
  - Tes akhir (setelah review 2): anonim → login?next, upsell, seeker → akses ditolak, filter jenis/level/lencana/kata kunci, undangan Budi & Siti, dropdown hanya lowongan yang bisa diundang, en + mobile (ditemukan overflow kartu kandidat → diperbaiki `152d03e`, dites ulang: lebar 375 = 375), Budi tolak, Siti terima → halaman lowongan → status "Diterima" + "Lamar sekarang". Putaran terakhir bersih.

## Review
- Putaran 1 (`code-review xhigh main...HEAD`): 15 temuan. Diperbaiki: tombstone deletion, ulangan idempoten sebelum cek, re-check terkunci sebelum insert, Terapkan me-refetch, kembali ke halaman 1 saat lewat akhir, `expires_at NOT NULL`, timer SkillFilter, dialog hanya lowongan yang bisa diundang, otorisasi sebelum validasi pesan (catatan: `maxLength` skema tetap 422 lebih dulu di middleware), plural `en`, event hanya bila data pool berubah, `domain.JobToday`. Dilewati: total yang menghitung profil hilang (didokumentasikan di ADR), refactor reuse fan-out/plan cache di kode applications (di luar *Owns*), TRACEABILITY/TODO (dikerjakan di tahap docs).
- Putaran 2: 14 temuan. Diperbaiki: undangan kedaluwarsa diperbarui, terima saat sudah melamar, reset halaman hanya saat total 0, satu transaksi untuk lowongan publik, escaping LIKE pindah ke adapter (reuse `campusLike`), tombstone hanya untuk seeker, kata-kata ERD. Dilewati: writer proyeksi S8/S14 (skill/analisis/badge) masih bisa mengisi baris tombstone (perilaku lama, di luar *Owns*, tidak terlihat di talent pool), refactor reuse, map → struct di User, keberatan proses (perubahan di User dan keputusan via ADR — memang didelegasikan oleh skill `impl-todo`).
- Setelah review: kode final memuat perbaikan putaran 2 dan fix mobile `152d03e` yang **tidak direview ulang**; dijaga tes otomatis dan tes browser akhir.

## Batasan saat ini
- Tidak ada notifikasi/email undangan; employer belum punya daftar undangan terkirim.
- `meta.total` menghitung kandidat yang profilnya hilang di User sampai tombstone tiba.
- Writer proyeksi non-talent bisa mengisi baris tombstone setelah akun dihapus (lihat review 2).
- `GET /users/{id}` belum dipersempit ke pelamar/kandidat talent pool.
- Stack docker bersama kini menjalankan image auth/user/job/payment/web dan NATS (config) dari worktree S16; migrasi talent di DB dev di-`down`/`up` sekali (data S16 dev di-reset).

## Next action
- Owner review PR S16 (termasuk ADR-0028) lalu merge; setelah merge cek CI `main` dan jalankan e2e manual.

## Tes browser tambahan oleh subagent Opus low (pemenuhan gerbang skill)
Dijalankan dari sesi utama setelah PR dibuka, karena tes browser sebelumnya tidak memakai subagent Opus low. Stack docker dari branch ini. Kode tidak berubah.
- Hasil: semua skenario PASS.
  - anonim diarahkan ke login;
  - seeker dan campus mendapat "Akses ditolak";
  - employer tanpa paket melihat upsell Pro/Enterprise;
  - filter kota, ATS minimal dan skill bekerja, ATS 150/-5 ditolak, state kosong muncul;
  - profil kandidat tampil;
  - undangan baru 201 + toast, ulangan 200 dengan undangan yang sama (idempoten);
  - dasbor seeker: "Baru" → Tolak menjadi "Ditolak"; Terima & lamar membuka halaman lowongan, lalu "Diterima" + "Lamar sekarang";
  - opt-out mengeluarkan kandidat dari pencarian, lalu dipulihkan;
  - en + mobile: scrollWidth 375 dan dialog muat di layar.
- Untuk menguji undangan baru, dua baris `job.candidate_invitations` sisa tes sebelumnya (Budi dan Siti) dihapus dari DB dev.
- Catatan tester yang tidak ditindaklanjuti:
  - "dialog kosong" setelah submit ternyata animasi tutup di pane yang tidak me-render (`data-state="closed"`), bukan bug;
  - profil seeker yang opt-out tetap bisa dibaca lewat `/employer/talent/<id>`. Ini sesuai FR-212 / API §5.4: employer boleh membaca profil seeker mana pun. Talent pool hanya mengatur kemunculan di pencarian.

## Siklus review tambahan (demo Opus low → 2 putaran review → tes akhir)
Siklus ini dijalankan karena demo browser pertama tidak dilakukan oleh subagent Opus low. Demo Opus low sebelum siklus ini (bagian di atas) PASS. Setelah itu dijalankan dua putaran `code-review xhigh` atas `main...slice/S16-talent-pool`, lalu verifikasi penuh di worktree ini. Tes e2e/browser tidak dijalankan di siklus ini, karena dikerjakan oleh sesi utama.

- Catatan proses: panggilan review pertama di putaran 1 membaca worktree lain (slice S15, AI jobdesc). Ke-15 temuannya bukan tentang S16, jadi dibuang, lalu review diulang dengan path worktree S16 yang eksplisit.
- **Putaran 1** (14 temuan), commit `ef58543`:
  - Diperbaiki:
    - Tombstone akun terhapus kini juga mengunci `profile_version` (max bigint) dan `ats_analyzed_at` (`infinity`), dan `ApplySkillBadge` melewati baris tombstone. Jadi event skill, analisis, atau badge yang telat tidak lagi mengisi ulang data user yang dihapus. Temuan ini sebelumnya dilewati; ERD §12.3 dan ADR-0028 diperbarui.
    - Undangan untuk lowongan yang ditolak moderasi kini tidak tampil dan tidak bisa dijawab (`404`).
    - Seed User S16 meng-opt-in Budi hanya pada run pertama, sehingga opt-out tidak hilang saat seed ulang. Ada tes baru `TestS16SeedKeepsOptOut`.
    - Batas pesan 1000 karakter didokumentasikan berlaku pada pesan seperti yang dikirim, lalu di-trim (ADR, API, deskripsi kontrak).
    - Pager tetap tampil di halaman kosong yang masih punya halaman lain.
    - Label `SkillFilter` kini mengikuti kontrol yang terlihat.
    - Judul `InviteDialog` kini berupa `$derived` murni.
    - `nonNil` dibuat generik.
  - Dilewati:
    - Satu timeout 2 s untuk seluruh fan-out profil: sama dengan pola S9, dan ada deadline per panggilan.
    - Usulan kolom `erased_at`: butuh migrasi baru; sentinel sudah menutup semua writer.
    - Refactor reuse fan-out dan cache plan: kode S9 di luar *Owns*.
    - Map cache plan tanpa pruning: dibatasi jumlah organisasi, sama dengan cache applications.
    - Keberatan proses soal endpoint/ADR Proposed: keputusan memang didelegasikan owner (catatan TODO).
- **Putaran 2** (13 temuan), commit `18b93b0`:
  - Diperbaiki:
    - Lowongan `active` yang lewat deadline dilaporkan `expired` di daftar undangan seeker, sebelum sweeper jalan (ADR-0028).
    - Respons undangan yang datang telat menyebut kandidat yang benar dan hanya menutup dialog kandidat itu.
    - Daftar lowongan terbuka di dialog undangan dibaca ulang setiap kali dialog dibuka (`staleTime: 0`).
    - Widget memakai aturan bersama `canApply`.
    - Komentar proto `profile_version` mencakup `talent_profile_updated.v1`.
  - Dilewati:
    - Opt-out hanya ditegakkan lewat proyeksi async: sesuai desain eventual consistency ADR-0028; menambah field di proto berarti kontrak baru.
    - Timeout fan-out: sama seperti putaran 1.
    - Batas 100 lowongan di dialog undangan: batas `per_page` API.
    - Seed Job vs User bisa beda bila hanya satu DB di-reset: khusus dev.
    - Tie-break `updated_at` pada urutan pencarian: sesuai aturan terdokumentasi.
    - Sentinel vs `erased_at` dan refactor reuse: sama seperti putaran 1.
    - Form filter talent belum memakai Superforms: refactor tanpa perubahan perilaku; pola sama dengan form pencarian di `JobSearchPage`. Dicatat sebagai hal terbuka untuk owner.
- **Verifikasi akhir** (setelah fix putaran 2), semuanya hijau:
  - `pnpm gen` tanpa drift;
  - `pnpm lint`, `pnpm typecheck`, `pnpm test`;
  - `go test -race ./...` dan `TESTCONTAINERS_RYUK_DISABLED=true go test -race -tags=integration -p 1 ./...` untuk `services/job` dan `services/user`.
- Fix putaran 2 **tidak direview ulang** (tidak ada putaran ketiga). Tes baru ditulis bersamaan dengan fix, jadi status merahnya sebelum fix tidak dibuktikan terpisah.

### Tes akhir siklus tambahan (subagent Opus low)
- E2E sebelum tes akhir: `talent-journey`, `profile-journey`, `applications-journey` → 5/5 lulus.
- Tes browser akhir putaran 1: 10/10 skenario PASS dengan 2 bug UI.
  - (1) Filter ATS tetap terkunci setelah nilai tidak valid lalu field dikosongkan.
  - (2) Pesan undangan terbawa ke kandidat berikutnya.
- Diperbaiki di `651a18c`:
  - `scoreFieldInvalid` menganggap field kosong (null/undefined) sebagai tanpa minimum, dengan tes unit baru;
  - form undangan dikosongkan setelah terkirim.
- Uji ulang (Opus low): A–D PASS.
  - Kosongkan field lewat keyboard lalu filter Bandung → 1 kandidat.
  - Dialog Siti kosong 0/1000, undangan tanpa pesan → `message: null`.
  - Tolak dan terima tetap jalan; en + mobile 375.
- E2E `talent-journey` 2/2 setelah perbaikan.
- Verifikasi penuh di `651a18c`: `pnpm gen` (drift 0), `lint`, `typecheck`, `test` (21/21) hijau.
- Perbaikan `651a18c` tidak direview ulang; ia dijaga oleh tes unit, e2e, dan uji ulang browser.
