# Sesi 30 — U1 FINDME Expressive: design system, primitive, shape dan motion

**Tanggal:** 2026-11-25 WIB
**Status:** completed; di-push, PR #35 terbuka (menunggu review dan merge)

## Yang dikerjakan
- Audit UI/UX (141 temuan, `ai_docs/ui-ux-audit.md`), interview owner, plan seri U1–U7 (M3 Expressive + tipografi besar + micro-animation + gamifikasi profil; AppShell rail/bottom bar).
- Slice U1 di branch `slice/U1-design-system` (7 commit, `b010b9e..0b241c6`):
  - token M3 (warna OKLCH teal/oranye, success/warning/info, shape, tipe, elevation, state layer, focus, forced-colors, motion + preset spring terkalibrasi);
  - primitive shadcn disesuaikan (Button 40/56/xl, target 44px compact, morph sudut, chip, tone Badge/Alert, Card varian) + `tooltip`, `sheet`, `toggle-group`, `breadcrumb`, `select` via CLI; `cn`/`tv` memakai `ui/merge.ts`;
  - port MaterialShapes saat build (15 shape, Apache-2.0, `NOTICE`), komponen `shape/`, 10 ilustrasi SVG;
  - `state/` (heading level, error manusiawi tanpa pesan server, skeleton berbentuk konten) dan `patterns/` (Pager, ConfirmAction, undoToast, SubmitError, NativeSelect, field, focusAndReveal);
  - copy: sapaan "kamu" di semua id, glosarium `ai_docs/glossary-id.md`, en ejaan AS;
  - docs: ADR-0036, SRS UI-16/UI-19, TDD §7.3/§7.6/§7.8/§18, TODO U1–U7, TRACEABILITY U-series, `ai_docs/design/{findme-expressive,m3-research,baseline}.md`.

## Perubahan
- Ditambah: `apps/web/src/lib/design/**`, `apps/web/src/lib/components/{patterns,shape,illustrations}/**`, `ui/{merge.ts,tooltip,sheet,toggle,toggle-group,breadcrumb,select,separator}`, `apps/web/scripts/shapes/generate.ts`, `NOTICE`, `ai_docs/{ui-ux-audit.md,glossary-id.md,adr/0036-*,design/*}`.
- Diubah: `apps/web/src/routes/layout.css`, `components/{ui,state}/**`, `messages/{id,en}.json`, `lib/utils.ts`, `routes/+error.svelte`, `package.json` (skrip `shapes:gen`).
- Sentuhan minimal di luar Owns (catat di PR): warna mentah → token di 10 file fitur (ai, chat, reviews, assessments, jobs-manage), `Forbidden asPageHeading` di 4 halaman fitur, `border-accent` → `border-tertiary` di landing, literal e2e yang berubah karena glosarium (`support.ts`, `admin.journey`, `ai-journey`, `applications-journey`, `profile-journey`, `reviews-s20`, `admin-s18`).
- Dihapus: tidak ada.

## Keputusan
- Nilai spring §A.6 diganti hasil kalibrasi (fast .136/.393, default .068/.361, slow .040/.287, standard .104/.468); `--ease-spring` default/slow memakai kurva ζ 0.8 → ADR-0036 keputusan 6.
- `--accent` jadi netral; brand-orange hanya dekorasi/CTA marketing (bintang rating pakai garis tertiary demi 3:1).
- `--card` dark = surface-container-low; Card outlined memakai `bg-card`.
- Hanya `border-radius` yang boleh memakai easing spring; warna/shadow memakai effects.
- `--bottom-bar-h`/`--header-h` default 64px (diukur ulang U2).
- undoToast: flush hanya di `beforeNavigate`; `pagehide` membuang aksi tertunda (jangan flush di `visibilitychange`).
- Istilah: Tagihan (bukan Invoice/Faktur), Perekrut, CV, Keahlian; Pelamar vs Kandidat.
- `xl` button 64px di bawah lg, 96px mulai lg (deviasi tercatat di ADR-0036).

## Verifikasi
- `pnpm lint` (22/22), `pnpm typecheck` (21/21, svelte-check 0/0), vitest web 55 file / 636 tes, `pnpm build` web: lulus (dijalankan agen workflow verify + fix).
- TC-UX-101..111 semuanya hijau; red-first dibuktikan per agen (kecuali tes level h1 yang merah hanya di typecheck).
- E2E penuh di stack bersih (`db:reset`, Valkey flush, image web U1): 163 lulus, 3 gagal, 34 tidak jalan (project `security`/`vitals` bergantung `stack`).
  - a11y-q3 campus area (link seed `/campus/applicants/<id>/<id>` tidak ada) dan admin area (`/admin/analytics` tick chart "0" → axe incomplete `shortTextContent`) **gagal identik di image `main`** dengan seed segar → bug lama Q3, bukan U1.
  - keyboard-q3: gagal di full run karena menunggu rate limit login; lulus saat dijalankan sendiri.
  - `--project=security --project=vitals --no-deps`: 25 lulus, 3 gagal (TC-SEC-210 limit 100/menit, TC-SEC-205 IDOR seeker, TC-SEC-211 polyglot). Ketiganya API-only (`request`), U1 tidak menyentuh backend; tidak dibandingkan dengan `main`.
  - i18n-theme, security-csp, guards, journeys + journeys-mobile: lulus.
- Lighthouse (mobile slow 4G): `/` LCP 909 ms perf 97, `/jobs` 1 158 ms perf 91, detail 4 880 ms perf 76 (masih gagal, +2 % vs baseline). A11y 100 semua.
- Bundle: CSS +5,4 KB gz, JS +8,4 KB gz.
- Dites manual: sebagian — 36 screenshot 320/768/1280 light/dark (`test-results/ux-u1/`), dicek visual landing/jobs dark/login 320.

## Review
Direview: diff U1 sebelum fix → 2 reviewer read-only (correctness/a11y dan kesetiaan M3) → NEEDS CHANGES (7+4 important, nits).
Setelah review: agen fix menangani semua temuan (undoToast pause, h1 Forbidden, scroll-padding, Card dark, outline field, chip, tone Badge, transisi spring, sheet, dsb.); ditambah dua perubahan kecil saya (landing `border-tertiary`, §A.6 dokumen desain). Putaran 2 (sesudah PR dibuka): 3 reviewer (correctness/a11y, kesetiaan desain, aturan/copy) + 1 verifikator adversarial → 24 temuan terkonfirmasi (fokus/kontras/target toast, fokus Undo, Pager/ConfirmAction, kontras tab terpilih, satu mesin merge −14 KB JS, easing warna, copy) → semua diperbaiki di `f27331b` (vitest 665/665, lint, typecheck, build hijau). Kode sesudah `f27331b` belum direview lagi.

E2E penuh sesudah `f27331b` (stack bersih, image web U1, Traefik rate limit 3000/1000 dari sesi perbaikan Q3): 161 lulus, 5 gagal, 34 tidak jalan. Gagal: a11y-q3 admin (bug lama), keyboard-q3 dan TC-Q1-ADMIN (cache pencarian/limit login, sudah diperbaiki di branch `slice/Q3-e2e-gate-fixes`), TC-JOB-354 (race cache pencarian 10 s di backend, konsisten), TC-ORG-221 (lulus saat sendiri). Tidak ada yang berasal dari perubahan frontend U1; diserahkan ke sesi perbaikan Q3.

## Batasan saat ini
- Header 320px masih dua baris dan nav lama tetap (AppShell = U2).
- LCP detail lowongan masih > 2,5 s (target U3).
- a11y-q3 campus/admin dan 3 tes security merah di lingkungan lokal (lihat Verifikasi), belum ada slice yang memperbaikinya.
- Helper axe "tunggu `document.getAnimations()`" baru aturan di TDD §7.8, belum ada kodenya (wajib sebelum U2/U3 menambah animasi halaman).

## Next action
Review dan merge PR #35; setelah merge, mulai U2 (AppShell).
