# Sesi 29 — Q3 Gate performa dan aksesibilitas

**Tanggal:** 2026-11-16 WIB
**Status:** partial (completed with deviations untuk tooling; tiga checkbox Q3 di TODO tetap belum dicentang)

## Yang dikerjakan
- Gate Q3 di branch `slice/Q3-perf-a11y-gate` (worktree `findme-wt/Q3`), paralel dengan Q1 dan Q2.
- **k6** (`tests/perf/k6`, image `grafana/k6:2.3.0` lewat `scripts/run-k6.mjs`): `read.js` (TC-NFR-101/105), `search.js` (TC-NFR-106), `write.js` (TC-NFR-102), `apply.js` (TC-NFR-410), `ws.js` (TC-NFR-104), `ai.js` (TC-NFR-103). Dataset perf `seed/perf-seed.sql` (10 010 jobs, 50 000 applications, 5 050 users, 250 conversations) + cleanup, mint token RS256, Lighthouse runner `tests/perf/lighthouse/run.mjs`.
- **Go:** `TC-NFR-109` (query pencarian p95 < 100 ms di 10k jobs, tag `integration,perf`), `TC-NFR-410` (replay apply konkuren berbagi satu eksekusi), `TC-NFR-503` (cache pencarian Valkey).
- **WCAG 2.2 AA:** `a11y-q3.e2e.ts` (axe di setiap route, light+dark, per role), `keyboard-q3.e2e.ts` (skip link, tab order, indikator fokus dibanding blur), `messages.test.ts` (TC-NFR-310, kelengkapan id/en).
- **Core Web Vitals:** `web-vitals-q3.e2e.ts` (TC-NFR-807) di project Playwright `vitals`.
- **Fix produk dari gate:** token kontras light, tab trigger, language switcher (2.5.3), `dl` dashboard kampus, link karier, teks amber, waktu bubble chat, fokus skip link, chat scroller fokus (region non-live), CLS (footer, baris save-search), badge destructive dark, ikon panah admin logs, link organisasi admin jobs. Job: cache Valkey pencarian publik TTL 10 s, lock baris job terakhir saat apply, singleflight apply.

## Perubahan
- **Ditambah:** ADR-0035; `tests/perf/**`; `tests/e2e/stack/{a11y.ts,a11y-q3,keyboard-q3,web-vitals-q3}.e2e.ts`; `apps/web/src/lib/messages.test.ts`; `services/job/internal/adapter/postgres/search_perf_integration_test.go`, adapter cache Valkey + tesnya; seed job/user `S16.sql` (afiliasi dan aplikasi kampus Siti).
- **Diubah:** `apps/web/src/**` (kontras, layout, chat, admin); `services/job/**` (apply, search); `infra/traefik/dynamic/routes.yml`, `compose.yaml`, `.env.example` (knob rate limit, default 300/100); `tests/e2e/playwright.config.ts` (`E2E_WEB_PORT`, project `vitals`); `admin-journey.e2e.ts` (regex mengikuti ikon panah, tidak melemah); docs TDD §6.5/§12/§13, API §6.4, ADR-0020, TRACEABILITY NFR, TODO Q3 (catatan status), CURRENT_STATE.
- **Dihapus:** tidak ada.

## Keputusan
ADR-0035 (Proposed, keputusan agen): skema `TC-NFR-<n>`; k6 di Docker dan Lighthouse lewat `pnpm dlx`; dataset perf satu SQL lintas schema; token di-mint dengan dev key; knob rate limit Traefik; kriteria lulus per skrip; CWV dengan CPU 4x tanpa network shaping + Lighthouse slow 4G (TBT tidak di-gate); INP `< 200 ms`; timing gate di luar CI (tag `perf`, project `vitals`); dev dependency `@axe-core/playwright` 4.14.0; `E2E_WEB_PORT`; §12 cache pencarian, urutan lock apply, singleflight (`golang.org/x/sync`). Target yang tidak tercapai dicatat sebagai known limit karena batas waktu owner.

**Deviasi atas keputusan owner (waktu):** tes browser akhir hanya 1 putaran tanpa fix/retest; tuning load test dipotong; rebuild container per gate dilewati bila image tidak berubah.

## Verifikasi
- `pnpm gen` (tanpa drift), `pnpm lint` 22/22, `pnpm typecheck` 21/21, `pnpm test` 21/21 (web 451 tes): lulus setelah fix putaran 2.
- Setelah commit terakhir web/job: `services/job` `go build`/`go vet`/`go test -race ./...` lulus (111 tes); web `typecheck` 0 error dan `lint` bersih.
- Integrasi testcontainers `TC-NFR-109`: tidak dijalankan di sesi ini (Docker 500 saat itu).
- k6 load (exclusive window): read p95 173 ms @1 000 VU ✅; search p95 6 ms ✅ (140 ms tanpa cache); write p95 6,7 ms ✅; ws p95 40 ms, 300/300 upgrade, 0 unanswered ✅; apply benar di 6 run, tetapi burst p95 517–596 ms ❌ (> 500 ms); ai hanya stub, p95 86 ms (NFR-103 tidak terverifikasi). Ringkasan 300-VU ws tersimpan sebagai `ws-smoke.json`.
- Lighthouse: landing LCP 908 ms ✅, search LCP 1 165 ms ✅, job detail LCP 4,79 s ❌.
- Playwright stack: a11y+keyboard 10/10 dan vitals 3/3 lulus sebelum review; run gabungan terakhir 10 lulus / 3 gagal (chat scrollable-region, kemudian diperbaiki; CLS /jobs 0,112 dan LCP 2 692 ms di mesin sibuk). Setelah review putaran 1–2 dan fix `d7761b8`: tidak dijalankan ulang.
- `pnpm db:reset` setelah load run: lulus; Traefik dikembalikan ke 300/100.
- Dites manual: tidak. Demo browser: 11/11 BLOCKED (Docker engine 500). Tes browser akhir (1 putaran): 8/8 BLOCKED — `GET :8080/` 502 karena router `web@file` Traefik mengarah ke `host.docker.internal:5173`, sementara web berjalan di container tanpa port publik; `/api/v1/jobs` 200.

## Review
Direview: `main...HEAD` dua kali (xhigh, manual karena skill code-review fork tidak mengembalikan temuan).
- **Putaran 1** → NEEDS CHANGES, 12 temuan: 11 diperbaiki (SharedArray token, live region chat, TC-NFR-109 Go, cakupan axe, incomplete contrast, indikator fokus, project vitals, metrik ws, klaim NFR-106, min-h-dvh, cleanup); 1 sebagian (apply/ws/ai belum dijalankan saat itu).
- **Putaran 2** → NEEDS CHANGES, 7 temuan: 5 diperbaiki (transisi fokus, Origin ws-ticket, header search.js, INP `<`, tag `perf`); 2 dilewati (vitals di full e2e karena e2e CI manual; tabIndex runtime chat menunggu owner) + 1 catatan konflik merge dengan Q2.

Setelah review: fix putaran 2, perubahan Job (cache, lock, singleflight, `3e7827e`..`5d8b4cd`), fix web `d7761b8`, seed `c658cfc` dan docs `7e68739` **tidak direview ulang**. Kode final bukan kode yang terakhir direview.

## Batasan saat ini
- NFR-102 burst apply > 500 ms (Garage dev); NFR-103 belum diukur dengan provider nyata; Lighthouse job detail LCP > 2,5 s; NFR-106 parsial.
- Suite TC-NFR-302/807 harus lulus lagi di stack sebelum checkbox WCAG/CWV dicentang.
- Stack bersama menjalankan image job dan Traefik dari worktree Q3; Traefik perlu `FINDME_UPSTREAM=docker` agar web lewat gateway.
- Ringkasan k6 hanya di `tests/perf/results/` (gitignored) worktree Q3; catatan permanen di ADR-0035 *Results*.
- Q1/Q2/Q3 paralel: konflik di CURRENT_STATE/TODO/TRACEABILITY/TDD §13; urutan merge Q1 → Q2 → Q3.

## Next action
Owner mereview PR Q3 dan ADR-0035, recreate Traefik dengan `FINDME_UPSTREAM=docker`, jalankan `pnpm test:e2e -g "TC-NFR-302|TC-NFR-807"`, lalu merge setelah Q1 dan Q2.
