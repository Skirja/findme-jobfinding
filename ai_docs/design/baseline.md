# U-series baseline (before U1)

Captured 2026-11-25 on the dev stack (`FINDME_UPSTREAM=docker`, all containers healthy), with the web image built from `main` at `4c563de` (Q3 merged), before any U1 change. Later U slices compare against these numbers. The gate is a regression of more than 10 % (TODO U-series, design doc §E).

## Bundle (`apps/web`, `pnpm build`, gzip of `build/_app`)

| Asset | Files | Size (gz) |
|---|---|---|
| CSS | 11 | 23.2 KB |
| JS | 329 | 773.7 KB |

Budget for the whole U series (TC-UX-704): CSS ≤ +15 KB gz, JS ≤ +20 KB gz.

## Lighthouse (`node tests/perf/lighthouse/run.mjs`, mobile, simulated slow 4G, 4× CPU)

| Page | LCP | CLS | TBT | Performance | Accessibility |
|---|---|---|---|---|---|
| `/` | 3 758 ms (fail, > 2 500) | 0.001 | 435 ms | 78 | 100 |
| `/jobs` | 1 250 ms | 0.000 | 2 060 ms | 72 | 100 |
| `/jobs/<slug>` | 4 784 ms (fail, > 2 500) | 0.001 | 480 ms | 71 | 100 |

Both failing LCPs are already known open items from Q3 (ADR-0035 follow-up). U3 targets them.

## Screenshots

There are 36 full-page PNGs: landing, jobs, job detail, login, register and pricing, each at 320×640, 768×1024 and 1280×800, in light and dark. They were made by a Playwright script and saved to `test-results/ux-baseline/` (gitignored, local only). They are review material, not a test gate.

## After U1 (2026-11-25, branch `slice/U1-design-system`)

Same stack and method, web image rebuilt from the U1 branch after `pnpm db:reset`.

| Measure | Baseline | After U1 | Change |
|---|---|---|---|
| CSS gz | 23.2 KB | 29.3 KB | +6.1 KB (series budget +15 KB) |
| JS gz | 773.7 KB | 767.9 KB | −5.8 KB (series budget +20 KB); `cn` now runs on the merge engine `tv()` already ships, so one class-merge engine is bundled instead of two (review round 2) |
| `/` LCP / perf | 3 758 ms / 78 | 909 ms / 97 | pass |
| `/jobs` LCP / perf | 1 250 ms / 72 | 1 158 ms / 91 | pass |
| `/jobs/<slug>` LCP / perf | 4 784 ms / 71 | 4 880 ms / 76 | still fails (+2 %, inside the 10 % regression gate; U3 target) |
| Accessibility (Lighthouse) | 100 / 100 / 100 | 100 / 100 / 100 | same |

The large `/` gain is partly run-to-run noise on a loaded machine: the baseline run happened while the U1 build agents were busy. Treat it as "no regression", not as a proven improvement. Screenshots after U1 are in `test-results/ux-u1/` (local only).

## After U3 (2026-11-26, branch `slice/U3-public-funnel`)

Same stack, method and seed: `pnpm db:reset` and `FLUSHALL` before each run set, and 2 Lighthouse runs per build. `main` was measured in the same session from an image built from `bac2957` (U2 merged). The two U3 builds are the branch tip before the performance fix (`3e0779a`) and after it (`3015533`, ADR-0037 *Amendment U3*). Bundle sizes are the gzip (zlib default level) of every `.css` and `.js` file in `_app`, copied out of each image (the fixed build measured at `50c545c`; `3015533` only changes how the hint is read). The review fixes (`cbcc87f`: in-flight guest reads refetched with the token, the splash at once on a hinted browser and a 400 ms minimum once the delayed splash shows) were measured the same way (Lighthouse only; their bundle sizes were not re-measured). The lazy-forms build (`1795f52`: the report dialog body and the apply form load on demand, and the `GET /jobs` query, the report limits and the saved-search limit live apart from their zod schemas) was measured with 3 Lighthouse runs after its own reset; the review-fix build was re-measured in the same session as its reference (2 runs: `/` 1 205 / 1 204 ms, `/jobs` 1 205 / 1 205 ms, detail 5 317 / 5 310 ms).

| Measure | U1 | `main` (U2) | U3 before fix | U3 after fix | U3 review fixes | U3 lazy forms |
|---|---|---|---|---|---|---|
| CSS gz (all files) | 29.3 KB | 30.5 KB (12 files) | — | 31.7 KB (12 files) | — | — |
| JS gz (all files) | 767.9 KB | 780.3 KB (321 files) | — | 822.3 KB (348 files) | — | — |
| `/` LCP | 909 ms | 1 055 / 1 054 ms | 1 205 / 1 204 ms | 1 205 / 1 205 ms | 1 206 / 1 205 ms | 1 206 / 1 214 / 1 236 ms |
| `/` TBT / perf | — / 97 | 246 / 235 ms, 96 | 314 / 326 ms, 93 | 299 / 337 ms, 94 / 92 | 339 / 262 ms, 92 / 95 | 335 / 1 134 / 1 358 ms, 92 / 77 / 75 |
| `/jobs` LCP | 1 158 ms | 4 846 / 4 903 ms | 5 396 / 5 370 ms | 1 337 / 1 205 ms | 1 340 / 1 205 ms | 1 212 / 1 313 / 1 342 ms |
| `/jobs` TBT / perf | — / 91 | 310 / 383 ms, 76 / 73 | 901 / 311 ms, 59 / 73 | 411 / 430 ms, 90 / 89 | 386 / 440 ms, 91 / 89 | 1 842 / 611 / 1 950 ms, 72 / 84 / 72 |
| `/jobs/<slug>` LCP | 4 880 ms | 4 911 / 4 919 ms | 5 321 / 5 320 ms | 5 312 / 5 305 ms (fails) | 5 312 / 1 912 ms (run 1 fails) | 5 209 / 4 977 / 4 787 ms (within the gate) |
| `/jobs/<slug>` TBT / perf | — / 76 | 262 / 305 ms, 77 / 75 | 285 / 237 ms, 74 / 76 | 264 / 292 ms, 75 / 74 | 560 / 297 ms, 66 / 92 | 927 / 1 333 / 297 ms, 59 / 56 / 76 |
| CLS (all pages) | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 |
| Accessibility (Lighthouse) | 100 | 100 | 100 | 100 | 100 | 100 |

Script that a page loads before its LCP (Lighthouse transfer size): `/` 242 KB on `main`, 306 KB on U3 before the fix, 280 KB after it (zod left the root layout). `/jobs` and the detail stay at about 368 KB, because their own routes still load zod and the form code. The lazy-forms build loads 298 KB on the detail (106 requests, from 360 KB and 118 requests on the review-fix build measured the same session) and no zod schemas, Superforms or Formsnap before its LCP: the only zod code there is its ~4.6 KB transfer core config chunk, which `hooks.client.ts` loads to turn zod's JIT off (`z.config({ jitless: true })`, ADR-0034) (TC-NFR-807 guard `job-detail-imports.test.ts`, which walks the client hooks and the root layout too); `/jobs` stays at 361 KB (its filter form still uses zod) and `/` at 274 KB.

Reading the numbers:
- `/jobs` is back near U1. Five runs of the fixed code gave 1 205–1 338 ms against 1 158 ms (+4 % to +16 %), so it sits on the 10 % gate rather than safely under it. The U2 regression came from the splash becoming the first contentful paint, which moved Lantern to its whole-graph LCP estimate. The held frame waiting for the bootstrap added to it. See ADR-0037 *Amendment U3*, causes 1–2.
- `/` is 1 205 ms on U3 both before and after the fix: +14 % against `main` and +33 % against U1, so it fails the 10 % gate. The page LCP is its first contentful paint, and every page shares the same floor (`/about` 1 208 ms). That floor is set by the root stylesheet, which U3's new utilities grew past one more TCP round trip (28.7 → 30.1 KB on the wire). Open: move area-only utilities out of the root stylesheet.
- The job detail failed the gate until the lazy-forms build: about 5.3–5.5 s against 4 880 ms at U1. Its LCP element, the description, is painted after the job request, so Lantern uses the whole-graph estimate and the route script dominates it. With the report dialog body and the apply form loaded on demand, the three runs gave 5 209, 4 977 and 4 787 ms: all within the 10 % gate against the 4 784 ms baseline (≤ 5 262 ms), and one run below the U1 figure. Run 1 sits 53 ms under the gate, so it is within it but not safely; the detail still fails the absolute 2.5 s LCP target (known open item, ADR-0035 follow-up). URL filters on `/jobs` are still parsed with zod; the detail no longer loads them.
- The second review-fix build of the lazy forms (the report dialog returns focus to the "Report" action again; both on-demand forms share `#lib/lazy.svelte.ts`) measured the detail at 4 776 and 4 777 ms (TBT 252 / 255 ms, performance 78 / 77; 106 scripts, 298 KB), under the 5 262 ms gate and the 4 880 ms U1 figure, with `/` at 1 205 / 1 205 ms and `/jobs` at 1 329 / 1 205 ms (after `db:reset` and a Valkey flush).
- TBT was high on every page in the lazy-forms runs (up to 1 950 ms on `/jobs`), including `/`, whose code did not change; the machine was busier than in the earlier runs. The LCPs of `/` and `/jobs` match the earlier builds within that noise.
- Whole-app JS is +48.6 KB gz against the U0 baseline, beyond the series budget of +20 KB (TC-UX-704, checked in U7). Most of it is U3's new feature code; the measurements above are per page.
- The review-fix build measured the job detail at 5 312 ms and then 1 912 ms. Two more runs of the same build gave 5 313 and 5 313 ms. In the 1 912 ms run the description was already in the first contentful paint of the observed load, so Lantern used its first-paint estimate; that is run-to-run variance of the observed trace, not an improvement. The other pages match the fixed build (`/` 1 204–1 206 ms, `/jobs` 1 204–1 340 ms over four runs).
- TBT varies between runs on this machine. For example, the detail page measured 327 and then 1 023 ms on the previous build of the same fix (`50c545c`).
