# Sesi 37: U7 polish dan audit ulang

**Tanggal:** 2026-11-29 WIB
**Status:** completed (branch `slice/U7-polish-audit`, PR dibuka setelah arsip ini)

## Yang dikerjakan
- **Anggaran bundle (keputusan owner 2026-11-27):** amandemen ADR-0036 U7, JS gz ≤ 903,7 KB (baseline + 130 KB) dan CSS gz ≤ 38,2 KB (+15 KB). Diperbarui juga di `design/baseline.md`, `design/findme-expressive.md` §C, TDD, TODO, TRACEABILITY.
- **Tes baru:**
  - proyek Playwright `mobile-320` (journeys bertag `@TC-UX-701` + `stack/u7-overflow-320.e2e.ts`);
  - helper `tests/e2e/support/overflow.ts` (TC-UX-702, versi stack dan `ui/`);
  - `messages-plural.test.ts` (TC-UX-703, 28 pesan en "1 days" dsb. diperbaiki);
  - `scripts/bundle-budget.test.mjs` (TC-UX-704, ikut `pnpm test` web).
- **Pemangkasan JS (909,2 → 903,6 KB):** import adapter `zod4` lewat subpath, LayerChart lewat subpath `svg`/`html`, favicon ke `static/favicon.svg`, `ReasonsPopover` memakai popover bawaan browser, `shapes.json` sebagai bilangan bulat ×1000.
- **Sweep audit:** perbaikan sisa temuan shell, publik, auth, komunikasi, seeker, employer, campus, admin (target sentuh, plural, ilustrasi empty state, varian skeleton per halaman, Batal di semua dialog admin, satu tab stop di radio laporan, tap sentuh di asesmen tidak hilang karena scroll fokus).
- **TC-SEC-206:** harness memakai `node:http` dengan `Expect: 100-continue`, tidak hang lagi.
- **Tabel penutupan:** `ai_docs/ui-ux-audit-followup.md`, 141 temuan: 139 fixed, 1 deferred (design-system-11, menunggu entri polish baru di TODO), 1 menunggu owner (public-19, konten). Tidak ada High/Medium terbuka.

## Perubahan
- Ditambah: `ai_docs/ui-ux-audit-followup.md`, `tests/e2e/support/overflow.ts`, `tests/e2e/{stack,ui}/u7-overflow-320.e2e.ts`, `apps/web/src/lib/messages-plural.test.ts`, `apps/web/scripts/bundle-budget.test.mjs`, `apps/web/static/favicon.svg`, tes sweep per area.
- Diubah: 165 file total (fitur web, `messages/{id,en}.json`, `tests/e2e/playwright.config.ts`, journeys bertag, ADR-0036, dokumen desain).
- Dihapus: `features/admin/AdminPager.svelte`, favicon data URI di `+layout.svelte`.

## Keputusan
- `ReasonsPopover` native: fokus tidak otomatis masuk popover (bisa dicapai dengan Tab, Escape mengembalikan fokus ke tombol). Hemat ±2,4 KB, tetap popover sesuai ADR-0025.
- "Pindahkan ke…" (employer-04) tidak bisa direproduksi di shell nyata 768/1024/1280: elipsis adalah bagian teks label. Pesan commit `095ffa9` yang mengklaim "fixed" keliru; dikoreksi di tabel dan PR.
- Label rail "Talent po…" di 768 px ditunda (komponen U2, di luar Owns U7).
- Tidak memakai `pnpm.overrides` atau perubahan chunking untuk bundle.

## Verifikasi (HEAD `75b44f1`, lalu journey admin diulang di `cb60ffa`)
- `pnpm gen` tanpa drift, `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm check` 0/0, vitest web 1 592/1 592, TC-UX-703 2/2, TC-UX-704 lulus (JS 903,6 / 903,7 KB, CSS 33,7 / 38,2 KB).
- E2E (reset sebelum tiap grup, `--workers=2`): journeys 8/8, `mobile-320` 10/10, chromium+mobile 372/372, vitals+security 34/34 (TC-SEC-206 lulus), stack 95/95.
- Lighthouse: `/` 1 204 ms, `/jobs` 1 204 ms, detail 5 152 ms (gate 4 134 / 1 375 / 5 262). CLS ≤ 0,001, a11y 100. Cek absolut 2,5 s detail tetap FAIL (sama seperti U3–U6).
- Setelah format ulang `admin.journey.e2e.ts` (`cb60ffa`): `TC-Q1-ADMIN` di `journeys` dan `mobile-320` 2/2.
- Go: tidak dijalankan (tidak ada kode service yang berubah).
- Dites manual: sebagian (cek klaim review di stack: radio laporan, "Pindahkan ke…" di 768/1024/1280).

## Review
Direview: `origin/main..aa52628` (3 lens) → NEEDS CHANGES, 9 temuan (8 valid, 1 tidak terbukti sebagai bug kode).
Setelah review: `73353ec..75b44f1` (tes merah dulu lalu fix: tab stop radio laporan, tap sentuh asesmen, Batal `PlanFormDialog`, varian skeleton, tabel penutupan) plus `cb60ffa` (journey admin dikembalikan ke format repo). Kode final tidak direview ulang; verifikasi penuh diulang di `75b44f1`. Audit integritas: tidak ada assertion dilemahkan.

## Batasan saat ini
- Ruang JS tinggal 0,1 KB dari batas: penambahan kode berikutnya kemungkinan melanggar TC-UX-704.
- `components/ui/popover/*` tidak dipakai lagi tetapi dibiarkan.
- Detail lowongan LCP > 2,5 s (Lantern bimodal di stack lokal).
- Tidak ada pass screen reader manual (NVDA).
- Traefik lokal masih 3000/1000.

## Next action
Push dan merge U7, lalu kembalikan rate limit Traefik lokal ke 300/100.
