# Sesi 32: U2 AppShell adaptif, navigasi dan infrastruktur interaksi

**Tanggal:** 2026-11-26 WIB
**Status:** completed (PR #38)

## Yang dikerjakan
- Satu AppShell untuk semua peran:
  - TopAppBar satu baris di 320px;
  - NavRail 88/264px yang bisa diciutkan dan statusnya disimpan;
  - NavBar bawah dengan 4 item, sheet "Lainnya" dan FAB peran (di bawah md);
  - `PageHeader`, `IconButton` bertooltip, dan AccountMenu yang diringkas.
- Model nav `src/lib/nav.ts`: `navFor`, `barItemsFor`, `fabFor`, `isCurrent` (cocokan prefix terpanjang) dan `roleArea`.
- Helper `urlState`/`backHref` dan `unsavedGuard`/`confirmLeave`. Undo toast di-flush saat rute benar-benar berganti.
- View transition fade-through ≤250ms (chrome tidak ikut), progress bar navigasi yang muncul setelah 150ms, dan splash eksternal.
- ADR-0037, SRS UI-26, TDD §7.7/§7.9, serta TODO U2 dan TRACEABILITY U2 ✅.
- Dikerjakan di sela U2:
  - PR #36 (perbaikan e2e Q3, dari sesi terpisah) direview lalu di-merge.
  - PR #37 (CI: runner kehabisan disk) dibuat lalu di-merge, dan CI `main` hijau sesudahnya.

## Keputusan
- Shell peran juga tampil untuk pengguna yang login di rute publik yang ada di nav-nya (misalnya seeker di `/jobs`). Saat sesi masih memuat, frame ditahan supaya tidak berkedip (ADR-0037 keputusan 1 dan 11).
- Menu "Pengaturan" untuk employer, campus dan admin menuju `/notifications/preferences`.
- Focus trap dialog bits-ui berhenti saat tooltip `IconButton` terbuka. Untuk sementara diperbaiki lokal di `MoreSheet` dengan membungkus Tab di tepi sheet.

## Verifikasi
- `pnpm lint`, `pnpm typecheck`, vitest web 832/832 dan build: hijau.
- E2E UI (chromium + mobile): 148/148.
- E2E penuh `--workers=2` di stack bersih: 212 lulus, 4 gagal. Keempatnya spec U2 baru, dan sudah diperbaiki di `d0a944f`. Setelah itu `stack/u2-shell` 8/8 dan UI 148/148. Suite penuh tidak dijalankan ulang setelah `d0a944f`.
- Lighthouse tidak dijalankan ulang untuk U2.

## Review
3 reviewer menghasilkan 34 temuan, menjadi 24 unik setelah diverifikasi. 23 diperbaiki dan 1 dipersempit di docs. Perbaikan `d0a944f` datang sesudah review dan belum direview ulang.

## Batasan
- Focus trap bisa bocor di dialog lain yang tab stop terakhirnya `IconButton` bertooltip. Perbaikan generik di `ui/dialog`/`ui/sheet` atau upgrade bits-ui menjadi tindak lanjut U4/U5.
- Rate limit Traefik di stack lokal masih 3000/1000 (ADR-0033 no. 9 untuk suite penuh). Kembalikan ke 300/100 setelah seri U.

## Next action
U3 (workflow sedang berjalan di worktree `.claude/worktrees/u3`, bercabang dari U2). Setelah U2 di-merge, rebase U3 ke `main`.
