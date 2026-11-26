# Sesi 33: U3 halaman publik, funnel konversi dan auth

**Tanggal:** 2026-11-26 WIB
**Status:** completed (branch `slice/U3-public-funnel`, PR dibuka setelah arsip ini)

## Yang dikerjakan
- **Landing:**
  - hero display dengan mosaik shape;
  - pencarian berupa `<form action="/jobs">`, dan kartu audiens menuju `/register?role=`;
  - "Cara kerja";
  - lowongan unggulan dari data asli dengan ruang yang dicadangkan;
  - testimoni disembunyikan.
- **`/jobs`:**
  - list-detail mulai 1280 px dengan `?selected=<slug>`;
  - tombol "Pratinjau" yang terlihat (overlay kartu dihapus);
  - chip filter aktif, gaji `5.000.000`, `Pager` dengan link, dan sheet filter di mobile.
- **Detail lowongan:**
  - supporting pane dan sticky CTA di mobile (H-04);
  - tamu mendapat "Daftar untuk melamar" atau "Masuk", dengan `next` yang dibawa melewati login dan register (H-03);
  - lowongan organisasi bisa diklik (H-05).
- **Auth:**
  - layout split;
  - `PasswordInput` dengan tombol tampil/sembunyi dan checklist;
  - layar "Cek email kamu" dengan kirim ulang;
  - CTA "Minta tautan baru".
- **Halaman lain:**
  - 404/500;
  - pricing dengan tabel perbandingan;
  - blog;
  - anchor FAQ;
  - copy undangan;
  - hint kelayakan ulasan.
- **Performa (gate rencana: tidak ada halaman >10% lebih buruk dari baseline):**
  - Tooltip `IconButton` memakai delay hover 500 ms. INP toggle tema sempat 240–392 ms karena tooltip ter-mount di dalam klik.
  - Hint sesi `findme.session.hint` (bukan token) disimpan di localStorage. Tanpa hint, frame tidak ditahan, dan GET publik tidak menunggu bootstrap.
  - Bila bootstrap menemukan sesi, query tamu dibatalkan lalu di-refetch dengan token.
  - Splash transparan selama 1 s untuk tamu, dan langsung tampil di browser yang punya hint. Bila sudah terlihat, splash bertahan minimal 400 ms.
  - zod keluar dari root layout (`auth/roles.ts`).
  - Form laporan dan form lamaran dimuat on-demand (`lib/lazy.svelte.ts`). Dialog laporan mengembalikan fokus ke tombol "Laporkan".
- **Dokumen:**
  - SRS UI-02;
  - ADR-0030 §10;
  - ADR-0037 (Amendment U3: hint, guest reads, splash);
  - TDD §5.1, §6, §7.4;
  - glosarium dan design doc;
  - `ai_docs/design/baseline.md` "After U3";
  - TODO U3 ✅ dan TRACEABILITY U3 ✅.

## Perubahan
- **Ditambah:**
  - `features/auth/{AuthBrand,CheckEmail,PasswordInput,PasswordChecklist}.svelte`, `auth/{next,password,check-email,roles}.ts`;
  - `features/report/ReportForm.svelte`, `report/limits.ts`, `saved/limits.ts`, `applications/{guest-links,submit}.ts`, `job-search/search-query.ts`;
  - `lib/lazy.svelte.ts`;
  - guard `shell/shell-imports.test.ts`, `job-search/job-detail-imports.test.ts`;
  - spec `tests/e2e/ui/u3-*.e2e.ts`, `tests/e2e/stack/u3-funnel.e2e.ts`.
- **Diubah:**
  - `routes/{(marketing),(public),(auth)}/**`, `routes/+error.svelte`, `routes/+layout.svelte`, `routes/layout.css`;
  - `lib/{session.svelte.ts,api/{client,index,query}.ts}`;
  - `components/shell/{AppShell.svelte,splash.ts}`, `static/splash.{js,css}`;
  - `ui/{tooltip/tooltip-provider,skeleton/skeleton,sonner/sonner}.svelte`, `patterns/Pager.svelte`;
  - 19 spec e2e stack/journey (klik "Lanjutkan" setelah register; `admin-s18` memilih alasan laporan).
- **Dihapus:** overlay tombol kartu lowongan, dan `<style>` di skeleton.

## Keputusan
- **Register menuju "Cek email kamu" dengan "Lanjutkan"** yang membawa `next` ke login. Tujuannya menghindari jalan buntu saat verifikasi dilakukan di perangkat lain.
- **Hint sesi di localStorage hanya berisi `"1"`.** Isinya bukan rahasia dan dihapus di setiap clear. Konsekuensinya, pengguna login tanpa hint (load pertama setelah rilis, atau storage diblokir) melihat frame publik lalu frame peran satu kali.
- **Delay splash 1 s untuk tamu adalah perubahan desain** (ADR-0037 Proposed). Owner bisa membatalkannya.
- **Penyebab regresi `/jobs` adalah splash U2,** yang membuat LCP dihitung Lantern dengan graf penuh, bukan held frame.

## Verifikasi
- **Lighthouse akhir** (mobile, slow 4G, CPU 4x; baseline sebelum U1 / U1):

  | Halaman | Baseline / U1 | Hasil akhir |
  |---|---|---|
  | `/` | 3 758 / 909 ms | 1 205 / 1 205 ms |
  | `/jobs` | 1 250 / 1 158 ms | 1 329 / 1 205 ms |
  | Detail | 4 784 / 4 880 ms | 4 776 / 4 777 ms |

  Semua di bawah gate +10% dari baseline. CLS ≤ 0.001 dan a11y 100.
- **Workflow perbaikan (per build):** `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm check` 0/0. Vitest web penuh 1001/1001; tes timing TC-UX-110/TC-NFR-807/TC-REVIEW-1101 sesekali flaky di run penuh dan lulus saat dijalankan sendiri.
- **E2E per batch selama perbaikan:**
  - UI 298;
  - u3/u2/csp 176 dan 114;
  - stack subset 34 dan 18;
  - journeys 8;
  - vitals 3/3 (berulang);
  - security 31/31.
- **E2E penuh di build akhir `56ffdf4`:** stack 70/70, journeys 8/8, UI 300/300, vitals+security 33/34.
  - Satu kegagalan, TC-SEC-206. curl mendapat 413 dari Traefik dalam 3 ms, baik dengan maupun tanpa token. Client request Playwright/Node 26 sesekali hang ketika Traefik menolak body sebelum upload selesai. Ini bukan regresi U3, karena tidak ada perubahan service/infra. Tindak lanjut harness ada di U7.
- **Dites manual:** sebagian, lewat Playwright di stack (fokus dialog laporan dan splash ber-hint).

## Review
- Review workflow U3, lalu 2 reviewer a11y dan integritas tes untuk perbaikan overlay. 2 temuan diperbaiki (`a5ecf02`).
- Perbaikan LCP direview oleh 2 reviewer (correctness, perf-UX). 3 temuan diperbaiki (`e154ac6`…`cbcc87f`).
- Lazy form direview oleh 2 reviewer. 2 temuan diperbaiki (`540d747`, `29d26b8`).
- Setelah refix terakhir hanya ada commit docs. Kode final belum direview ulang setelah refix itu.

## Batasan saat ini
- **Radio alasan di dialog laporan semuanya `tabindex=-1` saat belum ada yang dipilih.** Penyebabnya `getTabIndex` roving-focus bits-ui berjalan sebelum root ter-attach. Akibatnya grup tidak bisa dicapai lewat Tab. Masalah ini sudah ada sejak sebelum U3, dan perbaikannya masuk ke sweep a11y U7.
- **LCP detail tetap di atas target absolut 2,5 s** (open item Q3). `/jobs` masih memuat zod lewat form filter.
- **JS gz +48,6 KB vs baseline U0,** melewati anggaran seri +20 KB (TC-UX-704 di U7).
- **Rate limit Traefik lokal 3000/1000.**

## Next action
Push `slice/U3-public-funnel`, buka PR, merge, lalu rebase U4 (`git rebase --onto origin/main c82c051 slice/U4-seeker-area`).
