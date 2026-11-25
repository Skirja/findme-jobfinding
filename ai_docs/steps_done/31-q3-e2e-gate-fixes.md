# Sesi 31 — Perbaikan kegagalan e2e gate Q3

**Tanggal:** 2026-11-25 WIB
**Status:** completed

## Yang dikerjakan
Sesi turunan dari sesi U1. Mendiagnosis kegagalan e2e yang juga muncul di `main`, lalu menjalankan full `pnpm test:e2e` sampai hijau di stack segar.

Akar masalah per kegagalan:
- **a11y-q3 campus area** (tidak ada link `/campus/applicants/<job>/<app>`):
  - Image `findme-*:dev` dibangun 2026-11-16 05:43, sebelum Q1–Q3 di-merge. Seed di-`go:embed`, sehingga `job seed` menjalankan `S16.sql` versi pra-Q3 tanpa lamaran Siti `…1622` ke lowongan kampus `…1011`.
  - Setelah `docker compose --profile all build`, lamaran ada dan tes lulus. Tidak ada perubahan kode.
- **a11y-q3 admin area** (tick "0" `/admin/analytics`, incomplete `shortTextContent`):
  - Axe 4.14 (`elementHasImage`) menganggap `SVG` di stack background sebagai image node, sehingga kontras semua label tick SVG tidak bisa diputuskan. Label satu karakter hanya menampilkan key `shortTextContent`; label lain `imgNode`.
  - Layer HTML saja belum cukup, karena `<svg>` tetap di bawah label di grid axe. Label juga butuh background opak sendiri.
  - Padding juga dibutuhkan, karena `text-box: trim-both cap alphabetic` LayerChart membuat kotak label lebih kecil dari glyph (`elmPartiallyObscured`).
- **TC-SEC-210/205/211:** lulus di image yang di-rebuild (`--project security --no-deps` setelah full run, 30/31). Akar masalahnya sama: image basi dari sebelum fix Q2.
- **Ditemukan saat full run di stack segar:**
  - TC-Q1-ADMIN (desktop+mobile) dan TC-JOB-354 (dilaporkan sesi U1): journey mencari kata unik sebelum lowongan berubah, lalu mengharapkan perubahan terlihat dalam 5 s. Padahal halaman pencarian di-cache 10 s (ADR-0035 keputusan 12; Q1 ditulis sebelum cache Q3).
  - keyboard-q3 sign-in: `submitSignIn` menunggu `Retry-After` limit login, tapi tes memakai timeout default 30 s.
  - 429 dari Traefik (TC-Q1-SEEKER, TC-AUTH-101) saat limit gateway default 300/100. Ini sudah terdokumentasi (ADR-0033 no. 9): full suite butuh 3000/1000.
  - `contracts/openapi/dist/findme.yaml` tidak ada di worktree baru, sehingga security project gagal sebelum jalan. Jalankan `pnpm gen` dulu.
  - TC-SEC-206: batasan host Windows yang sudah tercatat sejak Q2. Dari host 413 tidak sampai; dari dalam network `nc traefik 8080` langsung 413. Tidak diubah.
  - TC-ORG-221 (gagal sekali di run U1): tidak terulang dalam 6 full run.

## Perubahan
- Ditambah: `ai_docs/steps_done/31-q3-e2e-gate-fixes.md`
- Diubah:
  - `apps/web/src/lib/features/admin/AnalyticsChart.svelte`: `axis={false}`, sumbu di snippet `aboveContext` `<Html>`, label tick `bg-background px-0.5 py-1 text-foreground`.
  - `tests/e2e/journeys/admin.journey.e2e.ts`, `tests/e2e/stack/saved-journey.e2e.ts`: cek hasil pencarian di-retry sampai 30 s (`toPass`). Assertion tidak dilemahkan.
  - `tests/e2e/stack/keyboard-q3.e2e.ts`: `test.setTimeout(600_000)`, sama dengan sign-in a11y-q3.
  - `ai_docs/CURRENT_STATE.md`.
- Dihapus: tidak ada.
- Branch `slice/Q3-e2e-gate-fixes`, di-rebase ke `main` `60174d0` (U1): `99faee6`, `ecae576`, `abab826`, `4230290`.

## Keputusan
- Perubahan tes mengikuti keputusan yang lebih tinggi (ADR-0035: perubahan lowongan terlihat di pencarian maksimal 10 s). Assertion tetap sama, hanya menunggu TTL yang terdokumentasi.
- Helper `a11y.ts` tetap menggagalkan contrast incomplete; perbaikannya ada di produk.
- `FunnelChart.svelte` tidak diubah, karena audit tidak merender funnel (di luar kegagalan yang ditangani). Tercatat sebagai temuan terbuka.
- Nama branch `slice/Q3-e2e-gate-fixes` (perbaikan gate Q3).

## Verifikasi
- `pnpm gen`: bersih, tanpa drift.
- `apps/web`:
  - `pnpm typecheck`: 0 error.
  - `prettier --check` dan `eslint` pada file yang diubah: bersih.
  - `pnpm test` (setelah rebase): 665/665.
- Svelte autofixer pada `AnalyticsChart.svelte`: tanpa issue.
- Playwright `a11y-q3 -g admin`: lulus; diagnostik axe tanpa incomplete di light/dark; screenshot grafik light/dark diperiksa.
- Full `pnpm test:e2e` di stack segar (`db:reset`, FLUSHALL, image dari branch, Traefik 3000/1000):
  - 6 worker: 165 lulus / 1 gagal (keyboard-q3), lalu 164 / 2 gagal (keyboard-q3, TC-Q1-EMPLOYER mobile). Penyebabnya perebutan limit login.
  - `--workers=2` sebelum rebase: **200/200 lulus**, termasuk `security` dan `vitals`.
  - `--workers=2` setelah rebase ke U1 (web image dari branch, 08:42Z): **200/200 lulus** (8,9 menit).
- `pnpm lint` / `pnpm test` seluruh monorepo dan tes integrasi Go: tidak dijalankan (tidak ada kode Go yang diubah).
- Dites manual: sebagian, yaitu screenshot grafik analytics light/dark.

## Review
Direview: tidak ada `/code-review`; perubahan kecil (4 file), diverifikasi dengan tes. PR direview sesi U1 sebelum merge.
Setelah review: tidak ada perubahan.

## Batasan saat ini
- Full e2e lokal dengan 6 worker tidak stabil karena limit login 10/menit per IP. Pakai `--workers=2`.
- TC-SEC-206 dari host Windows (batasan Q2).
- Traefik stack bersama masih 3000/1000.

## Next action
Review dan merge PR `slice/Q3-e2e-gate-fixes`, lalu U2.
