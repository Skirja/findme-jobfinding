# Sesi 38: posisi logo di atas rail dan pemindaian visual

**Tanggal:** 2026-11-30 WIB
**Status:** partial (fix logo di `main` lewat PR #44; 31 perbaikan visual tertahan di branch)

## Yang dikerjakan
- **Galeri screenshot:** seluruh halaman per peran (publik, seeker, employer tanpa paket, employer Pro, campus, admin), desktop 1440 px dan ponsel 390 px, dari stack lokal. Dipublikasikan sebagai artifact galeri; file lokal di `test-results/{screens,gallery}` (tidak di-commit).
- **Fix logo (PR #44, `4ab4b46`):** di frame peran, top bar kini selebar jendela seperti rail, jadi logo FINDME berada di atas rail dan aksi menempel di kanan. Frame publik tetap berada di kolom tengah `max-w-6xl`. Tes merah dulu: `AppShell.svelte.test.ts` › TC-UX-204 "role-frame top bar lines up with the navigation rail".
- **Pemindaian visual:** dari 43 kandidat, 31 bug terkonfirmasi dan 12 ditolak. Ke-31 bug diperbaiki di branch `slice/U7-role-header-align`, dengan tes merah dulu (`fec0981`, `72b8b64`), lalu fix per area, seed, dan trim. Branch ini **belum di-merge**: TC-UX-704 merah, JS 903,93 KB dari batas terkunci 903,7 KB.
- **Workflow pemangkasan bundle:** dihentikan atas permintaan owner sebelum menghasilkan patch.

## Perubahan
- **Ditambah:** tes TC-UX-204 untuk perataan top bar dan rail (di `main`).
- **Diubah:** `apps/web/src/lib/components/shell/TopAppBar.svelte` (di `main`). Di branch yang belum di-merge: 37 file fitur web, `messages/{id,en}.json`, serta seed `services/admin/seeds/{S18,S19}.sql`, `services/ai/seeds/S12.sql`, dan `services/payment/seeds/{S5,S18}.sql`.
- **Dihapus:** tidak ada.

## Keputusan
- **Batas bundle 903,7 KB tidak diubah.** Batas ini keputusan owner yang dikunci. Karena itu 31 perbaikan visual tidak masuk `main` selama masih melebihi batas.
- **Atas permintaan owner, hanya fix logo yang dikirim.** Pemangkasan dihentikan, dan fix logo di-cherry-pick ke branch `slice/U7-logo-rail` dari `main`.
- **Bug #30 dan #24 ditunda tanpa keputusan owner:**
  - #30: celah antara tombol tema dan lonceng di frame campus/admin.
  - #24: poin paket Campus Partnership masih berbahasa Inggris dari migrasi payment, jadi perlu migrasi baru.

## Verifikasi
- **PR #44 (`slice/U7-logo-rail`):**
  - `pnpm lint` 22/22, `pnpm typecheck` exit 0, `svelte-check` 0/0.
  - Vitest shell (browser) 99/99.
  - TC-UX-704 lulus: JS 903,54 KB, CSS 33,76 KB.
  - E2E tidak dijalankan ulang, karena perubahannya hanya satu class di top bar.
- **Branch `slice/U7-role-header-align`** (dijalankan agen integrasi workflow):
  - gen tanpa drift; lint, typecheck, dan check bersih.
  - Vitest 1 634/1 635. `JobEditor` TC-UX-504 gagal saat suite penuh, tapi 24/24 saat dijalankan sendiri.
  - E2E chromium+mobile 372, journeys/mobile-320 18, stack 95. `TC-PAY-506` sekali gagal, lalu lulus saat diulang sendiri.
  - Screenshot ulang dicek per bug.
  - TC-UX-704 **gagal** (903,93 KB).
- **Dites manual:** sebagian. Posisi logo dicek lewat crop screenshot di 1440 px.

## Review
- Direview: tidak ada `/code-review` untuk PR #44 maupun branch perbaikan visual. Yang ada hanya cek diff oleh agen integrasi.
- Setelah review: tidak ada perubahan.
- PR #44 di-merge **sebelum** arsip ini ditulis. Arsip menyusul lewat PR dokumen terpisah.

## Batasan saat ini
- 31 perbaikan visual belum ada di `main` dan perlu pemangkasan JS sekitar 0,25 KB dulu.
- Vitest browser di mesin ini gagal `listen EACCES 127.0.0.1:63315` (port default browser API). Solusinya config sementara dengan `browser.api.port` lain, misalnya 51733.

## Next action
Bila owner mau, pangkas JS ≥ 0,25 KB tanpa mengubah perilaku, lalu merge `slice/U7-role-header-align`.
