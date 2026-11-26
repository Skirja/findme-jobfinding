# Sesi 35: U5 area employer

**Tanggal:** 2026-11-27 WIB
**Status:** completed (branch `slice/U5-employer-area`, PR dibuka setelah arsip ini)

## Yang dikerjakan
- **Dasbor employer:** KPI dari `meta.total` dan entitlement (kartu disembunyikan bila datanya tidak ada), "Perlu tindakan", checklist onboarding. Tanpa organisasi, prompt organisasi tetap tampil lewat refetch (sebelumnya loop request sampai 429).
- **ATS:**
  - list-detail dengan URL `?status&q&sort&page&view&selected` (H-02), papan `?view=board` dengan pindah lewat menu dan crossfade;
  - `StatusConfirmDialog` untuk setiap perubahan status (H-08), termasuk bulk lewat `ApplicantBulkBar` (API bulk FR-339) dan copy untuk akun yang sudah dihapus;
  - di bawah 1024 px status dan aksi ada di sel pelamar, di bawah 768 px filter pindah ke bottom sheet;
  - fokus terjaga setelah pindah kartu dan setelah perubahan gagal.
- **Editor lowongan:** stepper, pratinjau live (bisa difokus untuk scroll), split button "Simpan draf | Simpan & terbitkan" saat `tainted` dengan guard (H-09), Enter di picker tidak submit, PublishDialog dengan retry, durasi hanya untuk magang (dikosongkan bila jenis berubah).
- **FAB menu:** Buat lowongan, Undang kandidat, Undang rekan (hanya untuk pengelola), di bottom bar dan di NavRail ≥768 px (`FabMenu` bersama).
- **Talent:** filter di sheet di bawah lg; kata kunci yang diketik tidak hilang saat URL berubah.
- **Billing:** dialog dampak ganti paket, dialog batal spesifik, enum metode bayar diterjemahkan, plural en.
- **Organisasi:** konfirmasi hapus foto dan batal undangan, penjelasan peran, email anggota tampil sekali.
- **Klien API:** body request dikirim sebagai bytes, bukan stream hasil `clone()` (retry tetap).

## Verifikasi (HEAD `8088581`, ulang setelah refix)
- `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm check` 0/0, vitest web 1436/1436.
- E2E: stack 88/88, journeys 8/8, chromium+mobile 300/300, vitals+security 34/34 (TC-SEC-206 lulus di putaran ini).
- Lighthouse: `/` 1 205 ms, `/jobs` 1 206 ms, detail 1 949 / 5 165 ms (gate 5 262). CLS ≤ 0,001, a11y 100. JS gz 896,5 KB (+24,2 KB vs U4), CSS 33,2 KB.
- Setelah pengetatan helper kontras (`1f82f6e`): `u5-employer` 8/8, lint 22/22.

## Review
- 3 lens: 16 temuan, semuanya nyata dan diperbaiki.
- Audit integritas tes: tidak ada assertion dilemahkan. Helper kontras dialog diperketat: semua node yang belum diputuskan axe diukur (bukan hanya 5 pertama), lapisan tembus pandang dikomposit, latar gambar dianggap tidak terukur. Tes slide editor kini memastikan ada `translate`.
- Bukti merah-dulu untuk sebagian perbaikan review tidak terlihat di riwayat git (tes dan fix dalam satu commit).

## Batasan saat ini
- `features/billing/Pager.svelte` masih dipakai campus (dihapus di U6).
- Teks tombol "Pindahkan ke…" terpotong elipsis di 768 dan 1280 px.
- Tidak ada cek screen reader manual (NVDA).
- JS gz di atas anggaran seri (TC-UX-704 di U7). Rate limit Traefik lokal 3000/1000.

## Next action
Push dan merge U5, lalu `git rebase --onto origin/main 1e07da2 slice/U6-campus-admin` dan verifikasi stack U6.
