# Sesi 34: U4 area seeker dan komunikasi

**Tanggal:** 2026-11-26 WIB
**Status:** completed (branch `slice/U4-seeker-area`, PR dibuka setelah arsip ini)

## Yang dikerjakan
- **Kontrak dan backend:**
  - `profile_completeness_items[]` di skema profil (`contracts/openapi/user`), dihitung `services/user` dari aturan FR-203 sehingga frontend tidak menduplikasi aturan;
  - metadata asesmen (durasi, jumlah soal, skor lulus) di `contracts/openapi/ai/assessments.yaml`, disajikan `services/ai`.
- **Dasbor seeker (gamifikasi etis, ADR-0038):**
  - ring progres, tier Mulai / Berkembang / Siap Melamar / Bintang. "Siap Melamar" hanya saran (UC-04 direvisi), dan tier di bawah 61% menampilkan "Kamu sudah bisa melamar kapan saja";
  - kartu "Misi berikutnya", kartu momentum tanpa streak, badge yang benar-benar didapat;
  - perayaan hanya saat ambang terlewati di sesi itu, dengan `aria-live`. Semua kartu bisa disembunyikan, dan menyembunyikan kartu progres juga menghentikan perayaan.
- **Profil:** navigasi bagian dengan scrollspy, bagian CV dinaikkan, guard draf di dialog, `/seeker/profile?next=…#resumes`.
- **Lamaran:** tab status `?status`, list-detail, timeline dengan marker shape dan "Apa selanjutnya". Momen "Lamaran terkirim" dimuat on-demand bersama form lamaran.
- **Aksi destruktif:** konfirmasi hapus CV, video CV, keahlian (H-06); `undoToast` untuk sembunyikan rekomendasi, hapus tersimpan, hapus notifikasi.
- **Asesmen:** timer sticky dengan peringatan teks dan live region, guard saat keluar. Panel progres AI bertahap.
- **Chat:** list-detail, pemisah hari, `last_seen` (FR-409), auto-scroll pintar, Enter di pointer coarse menambah baris, inbox kosong dengan CTA. Mode cadangan muncul walau socket terus mencoba ulang.
- **Notifikasi dan akun:** state di URL (koreksi halaman mengganti entri riwayat), label perangkat kontekstual, fokus terjaga setelah "Tandai dibaca" dan hapus.
- **Shared:** `focus-wrap` di `ui/dialog/dialog-content` dan `ui/sheet/sheet-content`, `ConfirmAction`.

## Verifikasi
- **Statis dan unit:** `pnpm gen` tanpa drift, `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm check` 0/0. Vitest web 1213/1213 (run penuh kadang timeout saat mesin sibuk; setiap tes yang gagal lulus saat diulang).
- **Go:** unit user 58, ai 129; integration user 7 paket, ai 14 paket, semua lulus.
- **E2E di stack (build `d39fd5e`):** stack 80/80, journeys 8/8, chromium+mobile 300/300, security 31/31 (termasuk TC-SEC-206), vitals 3/3.
- **Setelah refix review:** subset stack 13/14, satu kegagalan TC-AI-611 karena AI 503 saat `--workers=2`, lulus 2/2 saat sendiri; UI 66/66; journeys seeker 2/2.
- **Lighthouse (5 run, build `bf66e1c`):**

  | Halaman | U3 | U4 | Gate (+10% baseline) |
  |---|---|---|---|
  | `/` | 1 205 ms | 1 206–1 218 ms | 4 134 ms, lulus |
  | `/jobs` | 1 329 ms | median 1 337 ms (1 206–1 415) | 1 375 ms, satu run lewat 3 % |
  | Detail | 4 776 ms | 1 207–5 167 ms | 5 262 ms, lulus |

  CLS ≤ 0,001, a11y 100. JS gz 872,3 KB (+50 KB vs U3).

## Review
- 3 lens (correctness, a11y/UX, etika gamifikasi): 9 temuan, 8 diperbaiki dengan tes merah dulu (`aef2333`, `917aa2e`, `a7027cc`). Satu ditolak: skeleton `Loading` dengan `role=status` adalah pola bersama di luar Owns.
- Kode final belum direview ulang setelah refix.

## Perubahan tes (bukan pelemahan)
- `tests/e2e/stack/a11y.ts`: tunggu rate limit login menambah timeout tes, assertion tetap.
- TC-UX-408: profil kembali ke lowongan setelah upload, jadi nama CV dicek di halaman yang tampil, lalu `#resumes` dibuka ulang untuk memastikan file ada.
- `ReviewForm.svelte.test.ts`: `fill` menggantikan `type` (flake timing), assertion tetap.

## Batasan saat ini
- `/jobs` tepat di batas gate (satu dari lima run lewat 3 %).
- JS gz di atas anggaran seri (TC-UX-704 di U7).
- TC-AI-611 bisa 503 bila dijalankan paralel dengan spec AI lain.
- Rate limit Traefik lokal 3000/1000.

## Next action
Push dan merge U4, lalu `git rebase --onto origin/main d21c2cb slice/U5-employer-area` dan verifikasi stack U5.
