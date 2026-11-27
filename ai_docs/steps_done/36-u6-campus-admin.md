# Sesi 36: U6 area campus dan admin

**Tanggal:** 2026-11-27 WIB
**Status:** completed (branch `slice/U6-campus-admin`, PR dibuka setelah arsip ini)

## Yang dikerjakan
- **Kontrak dan backend (tanpa migrasi, tanpa RPC baru):**
  - `AdminReport` mendapat `target_label`, `target_ref`, `target_resolution` (`resolved|missing|generic|unavailable`), di-resolve Admin lewat `GetJobSummaries`, `GetOrganizationSummaries` (kini membawa `slug`) dan `GetUserSummaries` (allowlist + caller token `admin`). Lowongan `campus_only` tidak ditautkan; `message` dan `company_review` berlabel generik (H-11).
  - `AdminJob` membawa `organization_slug`, `description`, `requirements` untuk pratinjau moderasi (H-12). Client gRPC Admin→Job menerima pesan hingga 16 MB.
  - Log moderasi: `actor_email` tersamar dan filter `admin_email` (tak peka huruf, admin terhapus tetap ditemukan).
  - Allowlist TDD §4.2, API.md, `.env.example`, `compose.yaml` diperbarui.
- **Campus:** tablist mahasiswa asli dengan state di URL, list-detail ≥1280 dengan bukti verifikasi (Sheet di bawahnya, Back menutup), pencarian yang tidak terhapus saat tab berganti, fokus terjaga setelah verifikasi/tolak, URL bukti di-refetch saat tab aktif lagi.
- **Admin:** tabel padat dengan sheet detail, antrean laporan default "Menunggu", "Setujui" hanya di pratinjau, dialog destruktif dengan Batal dan tanpa default tindakan ("Pilih tindakan"), chip filter organisasi berisi nama, pratinjau harga paket, label billing berspasi.
- **CMS (`features/cms`):** unsaved guard, split button "Simpan draf | Simpan & terbitkan" (pas di 320 px, tidak tertutup toast), induk dipilih lewat judul, editor tetap tampil saat refetch gagal, live region simpan yang selalu ada.
- `features/billing/Pager.svelte` dihapus; semua memakai `components/patterns/Pager.svelte`.

## Verifikasi
- Statis: `pnpm gen` tanpa drift, lint 22/22, typecheck 21/21, `pnpm check` 0/0, vitest web 1511/1511.
- Go: unit admin/job/user hijau; integration admin 14 paket (224 tes), job 11 paket (250), user 7 paket (91).
- E2E final: stack 95/95, journeys 8/8, chromium+mobile 370/370, vitals+security 33/34 (TC-SEC-206 flake klien; curl 413 dalam 3,6 ms).
- Cek manual di stack: target user/job public/job campus_only/organisasi/pesan/job terhapus menghasilkan resolution dan ref yang benar; `actor_email` tersamar; seeker/employer/campus mendapat `ROLE_NOT_ALLOWED`, anonim `UNAUTHORIZED` di endpoint admin yang berubah.
- Lighthouse pasangan final: `/` 1 205 ms, `/jobs` 1 333 / 1 205 ms, detail 5 154 / 5 157 ms (gate 4 134 / 1 375 / 5 262). Di putaran sebelumnya `/` dan `/jobs` sempat bimodal (4–5,8 s) dan image `main` U5 menunjukkan pola yang sama, jadi bukan dari U6. JS gz 909,2 KB, CSS 33,5 KB.

## Review
- 3 lens: 15 temuan, semuanya nyata dan diperbaiki dengan commit tes merah lalu fix.
- Audit integritas: tidak ada assertion dilemahkan. Tiga tes lama disesuaikan karena perilaku berubah lebih dulu di design doc: TC-ADMIN-715 menghitung tindakan tanpa opsi kosong (plus cek nilai awal kosong), TC-ADMIN-720 mengharapkan kembali ke daftar terfilter, allowlist `GetUserSummaries` jadi `chat, admin`.

## Keputusan
- Antrean moderasi lowongan tetap default "Semua".
- Link profil organisasi di tabel billing ditunda (Payment tidak membawa slug).
- `target_resolution` ditambahkan agar UI membedakan target terhapus dari service yang down.

## Batasan saat ini
- Antrean verifikasi organisasi admin masih bergantung pada interval refetch yang tidak jalan di tab latar.
- Bar aksi editor lowongan U5 mungkin bertabrakan dengan toast seperti CMS (belum direproduksi).
- Lighthouse bimodal Lantern di stack lokal; detail tetap di atas target absolut 2,5 s.
- JS gz +135,5 KB vs sebelum seri U (keputusan owner: batas total dinaikkan ke ≤ +130 KB, diuji di U7).

## Next action
Push dan merge U6, lalu U7 (`mobile-320`, sweep, tabel penutupan 141 temuan, TC-UX-701..704, rerun gate Q3, pangkas JS ke ≤ +130 KB).
