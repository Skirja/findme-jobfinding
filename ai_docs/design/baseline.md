# U-series baseline (before U1)

Captured 2026-11-25 on the dev stack (`FINDME_UPSTREAM=docker`, all containers healthy), with the web image built from `main` at `4c563de` (Q3 merged), before any U1 change. Later U slices compare against these numbers. The gate is a regression of more than 10 % (TODO U-series, design doc §E).

## Bundle (`apps/web`, `pnpm build`, gzip of `build/_app`)

| Asset | Files | Size (gz) |
|---|---|---|
| CSS | 11 | 23.2 KB |
| JS | 329 | 773.7 KB |

Budget for the whole U series (TC-UX-704): CSS ≤ +15 KB gz, JS ≤ +20 KB gz. *Amended by the owner on 2026-11-27 (ADR-0036 Amendment U7):* CSS ≤ +15 KB gz (≤ 38.2 KB) and JS ≤ +130 KB gz (≤ 903.7 KB), locked. The "+20 KB" in the per-slice notes below is the original budget at the time of each slice.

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

## After U4 (2026-11-26, branch `slice/U4-seeker-area`)

Same stack, method and seed as U3: the user, ai and web images built from the branch, `pnpm db:reset` and `FLUSHALL` before each run set. Two builds were measured. `57bb0bd` is the branch after the e2e fixes (2 runs). `bf66e1c` is the build after the performance fix (5 runs): the "application sent" moment (`AppliedMoment`, with the shape morph and its spring) was a static import of the apply panel, so every guest's job detail loaded it before its LCP. It now loads on demand with the apply form for a seeker on an open job (guard `applications/apply-panel-imports.test.ts`, TC-NFR-807). Bundle sizes are the gzip (zlib default level) of every `.css` and `.js` file in `_app/immutable` of a local `vite build` of `bf66e1c`.

| Measure | Pre-U baseline | U3 (lazy forms, review fix) | U4 `57bb0bd` | U4 `bf66e1c` (5 runs) |
|---|---|---|---|---|
| CSS gz (all files) | 23.2 KB | 31.7 KB (12 files) | — | 32.6 KB (14 files) |
| JS gz (all files) | 773.7 KB | 822.3 KB (348 files) | — | 872.3 KB (373 files) |
| `/` LCP | 3 758 ms | 1 205 / 1 205 ms | 1 205 / 1 205 ms | 1 207 / 1 218 / 1 209 / 1 213 / 1 206 ms |
| `/` TBT / perf | 435 ms, 78 | — | 501 / 232 ms, 87 / 96 | 371 / 597 / 516 / 355 / 354 ms, 91 / 85 / 87 / 92 / 92 |
| `/jobs` LCP | 1 250 ms | 1 329 / 1 205 ms | 1 362 / 1 330 ms | 1 415 / 1 369 / 1 333 / 1 337 / 1 206 ms |
| `/jobs` TBT / perf | 2 060 ms, 72 | — | 712 / 775 ms, 82 / 81 | 1 013 / 744 / 735 / 706 / 651 ms, 77 / 82 / 82 / 82 / 84 |
| `/jobs/<slug>` LCP | 4 784 ms | 4 776 / 4 777 ms | 1 936 / 5 263 ms | 5 167 / 1 207 / 1 995 / 1 958 / 5 156 ms |
| `/jobs/<slug>` TBT / perf | 480 ms, 71 | 252 / 255 ms, 78 / 77 | 335 / 465 ms, 90 / 68 | 471 / 515 / 433 / 394 / 417 ms, 67 / 87 / 87 / 88 / 70 |
| Script before LCP (`/`, `/jobs`, detail) | — | 274 / 361 / 298 KB | 281 / 370 / 319 KB (detail 122 requests) | 281 / 370 / 312 KB (96 / 125 / 119 requests) |
| CLS (all pages) | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 |
| Accessibility (Lighthouse) | 100 | 100 | 100 | 100 |

Gate (no page more than 10 % worse than the pre-U baseline: `/` ≤ 4 134 ms, `/jobs` ≤ 1 375 ms, detail ≤ 5 262 ms):
- `/` passes. It stays on the shared first-paint floor that U3 measured (1 205 ms), set by the root stylesheet, which U4 leaves at the same 30.0 KB transfer.
- The job detail passes on all five runs of `bf66e1c` (worst 5 167 ms, 95 ms under the gate). The same Lantern bimodality as U3 shows: the 1.2–2.0 s runs had the description in the observed first paint. `57bb0bd` measured 5 263 ms once, 1 ms over the gate. The lazy moment removed 7 KB and 3 requests from the detail. The remaining +14 KB against U3 is U4 code shared with other pages, such as the focus wrap of dialogs and sheets (`components/patterns/focus-wrap.ts`), the larger notification bell and the quick-apply CV line.
- `/jobs` has a median of 1 337 ms over the five runs, within the gate. One run (1 415 ms) is 40 ms (3 %) over it. The page sat on the gate at U3 already (1 205–1 342 ms over nine runs). U4 adds 9 KB of script there (the focus wrap of the filter sheet and the save button). Treat it as on the gate, not safely under it; U7 re-runs it.
- Whole-app JS is +50.0 KB gz against U3 (+98.6 KB against the pre-U baseline), beyond the series budget of +20 KB (TC-UX-704, checked in U7). Most of it is the seeker area's own routes (dashboard, profile, applications, assessments, chat, notifications), which load per page.

## After U5 (2026-11-26, remeasured 2026-11-27, branch `slice/U5-employer-area`)

Same stack, method and seed as U4, remeasured after the last review refix: the `web` image rebuilt from the branch at `8088581` (only `web` carries U5 code; the service images are the branch builds of the earlier U5 runs), `pnpm db:reset` and `FLUSHALL` once before the two runs. The column replaces the first U5 measurement at `e1f77a8`: LCP, CLS and bundle sizes are within 1.3 KB and 20 ms of it except the bimodal detail page; TBT is 60–250 ms higher on these two runs and stays inside U4's range. Bundle sizes are the gzip (zlib default level) of every `.css` and `.js` file in `_app/immutable` of a local `vite build` of the same commit. Script before LCP is the transfer size of the scripts that finished before the LCP time in the Lighthouse network log.

| Measure | Pre-U baseline | U4 `bf66e1c` (5 runs) | U5 `8088581` (2 runs) |
|---|---|---|---|
| CSS gz (all files) | 23.2 KB | 32.6 KB (14 files) | 33.2 KB (14 files) |
| JS gz (all files) | 773.7 KB | 872.3 KB (373 files) | 896.5 KB (380 files) |
| `/` LCP | 3 758 ms | 1 206–1 218 ms | 1 205 / 1 205 ms |
| `/` TBT / perf | 435 ms, 78 | 354–597 ms, 85–92 | 361 / 336 ms, 92 / 92 |
| `/jobs` LCP | 1 250 ms | median 1 337 ms (1 206–1 415) | 1 206 / 1 206 ms |
| `/jobs` TBT / perf | 2 060 ms, 72 | 651–1 013 ms, 77–84 | 587 / 619 ms, 85 / 84 |
| `/jobs/<slug>` LCP | 4 784 ms | 1 207–5 167 ms | 1 949 / 5 165 ms |
| `/jobs/<slug>` TBT / perf | 480 ms, 71 | 394–515 ms, 67–88 | 407 / 427 ms, 87 / 70 |
| Script before LCP (`/`, `/jobs`, detail) | — | 281 / 370 / 312 KB | 285 / 374 / 315 KB |
| CLS (all pages) | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 |
| Accessibility (Lighthouse) | 100 | 100 | 100 |

Gate (no page more than 10 % worse than the pre-U baseline: `/` ≤ 4 134 ms, `/jobs` ≤ 1 375 ms, detail ≤ 5 262 ms): all three pages pass on both runs.
- `/` and `/jobs` sit on the shared first-paint floor (≈1 205 ms). The script the public pages load before their LCP is within 4 KB of U4: U5's code is the employer area, which loads per route.
- The job detail shows the same Lantern bimodality as U3 and U4: one run with the description in the observed first paint (1 949 ms), one without (5 165 ms, 97 ms under the gate and 2 ms under U4's worst run). The runner's own 2.5 s LCP check reports FAIL on that second run, as it did for U3 and U4; the gate of this table is the 10 % rule.
- Whole-app JS is +24.2 KB gz against U4 (+122.8 KB against the pre-U baseline) and CSS +0.6 KB, still beyond the series budget of +20 KB JS (TC-UX-704, checked in U7). The growth is the employer routes (dashboard, ATS list-detail and board, job editor stepper, talent filter sheet, billing dialogs, organisation member flows), which load per page.

## After U6 (2026-11-27, branch `slice/U6-campus-admin`)

Same stack, method and seed as U5. The `web`, `admin`, `job` and `user` images are built from the branch at `3db05ea` (after the campus search and CMS toast fixes, which touch no public page). Lighthouse ran six times on U6, in three pairs, each pair after `pnpm db:reset` and `FLUSHALL`. Because the first pair already showed outliers on `/` and `/jobs`, the `main` web image (U5 `738c261`) was built and measured four times on the same backend right after (one reset), then the U6 image was put back. Bundle sizes are the gzip (zlib default level) of every `.css` and `.js` file in `_app/immutable` of a local `vite build`. *Script* is the transfer size of every script in the Lighthouse network log of the page.

| Measure | U5 `8088581` (2 runs, 2026-11-27) | `main` `738c261` today (4 runs) | U6 (6 runs) | U6 after the refix `7983d90` (2 runs) |
|---|---|---|---|---|
| CSS gz (all files) | 33.2 KB (14 files) | — | 33.3 KB (14 files) | 33.5 KB (14 files) |
| JS gz (all files) | 896.5 KB (380 files) | — | 908.9 KB (384 files) | 909.2 KB (384 files) |
| `/` LCP | 1 205 / 1 205 ms | 1 206, 1 205, 1 205, **4 241** ms | 1 206, 1 205, 1 204, **4 243**, **4 545**, 1 205 ms | 1 205 / 1 205 ms |
| `/` TBT / perf | 361 / 336 ms, 92 / 92 | 268–292 ms, 80–95 | 264–376 ms, 75–95 | 476 / 232 ms, 88 / 96 |
| `/jobs` LCP | 1 206 / 1 206 ms | 1 337, 1 205, **5 694**, 1 205 ms | **5 884**, 1 206, 1 318, 1 205, **5 751**, 1 206 ms | 1 333 / 1 205 ms |
| `/jobs` TBT / perf | 587 / 619 ms, 85 / 84 | 420–484 ms, 67–90 | 493–698 ms (median 550), 61–87 | 426 / 412 ms, 89 / 90 |
| `/jobs/<slug>` LCP | 1 949 / 5 165 ms | 5 159–5 160 ms | 5 165, 1 205, 5 159, 5 159, 5 160, 5 163 ms | 5 154 / 5 157 ms |
| `/jobs/<slug>` TBT / perf | 407 / 427 ms, 87 / 70 | 289–337 ms, 73–74 | 294–347 ms, 71–93 | 263 / 334 ms, 76 / 73 |
| Script (`/`, `/jobs`, detail) | 285 / 374 / 315 KB | 285.3 / 373.7 / 314.6 KB | 285.5 / 374.6 / 314.7 KB | 285.5 / 374.6 / 314.7 KB |
| CLS (all pages) | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 | ≤ 0.001 |
| Accessibility (Lighthouse) | 100 | 100 | 100 | 100 |

Gate (no page more than 10 % worse than the pre-U baseline: `/` ≤ 4 134 ms, `/jobs` ≤ 1 375 ms, detail ≤ 5 262 ms): the job detail passes on all six runs. `/` and `/jobs` pass on four of six runs each, and no U6 pair passes on both of its runs (the bold values fail). `main` fails in the same way on the same day: `/jobs` 5 694 ms and `/` 4 241 ms, against 5 751–5 884 ms and 4 243–4 545 ms on U6.
- The outliers are the Lantern bimodality already seen on the job detail since U3, now on `/` and `/jobs` too. The observed LCP of the outlier runs (272–323 ms on `/`, 707–813 ms on `/jobs`) is the same as in the passing runs, and on `/jobs` the requests that start before it are the same set; only the simulated graph differs. A cold Valkey after the reset does not explain it (run 3, right after a reset, passed).
- The public pages load the same scripts as on `main`: within 0.9 KB and one chunk (`/jobs`, 128 against 127 scripts). U6's code is the campus and admin area, which loads per route. `/jobs` TBT is about 90 ms higher than on `main` today (median 550 against 460 ms) but inside U5's own measurement (587 / 619 ms).
- Whole-app JS is +12.4 KB gz against U5 (+135.2 KB against the pre-U baseline) and CSS +0.1 KB, still beyond the series budget of +20 KB JS (TC-UX-704, checked in U7). The growth is the campus students list-detail, the admin detail sheets and moderation preview, and the CMS editor (parent picker, save bar), which load per page.
- After the review refix, all images were rebuilt from the branch at `7983d90` and Lighthouse ran one pair after `pnpm db:reset` and `FLUSHALL`. All three pages pass the gate on both runs. Whole-app JS is +0.3 KB gz and CSS +0.2 KB against `3db05ea` (the admin rows and sheets, the CMS save bar and the campus detail, which load per route), and the scripts of the public pages are unchanged.

## After U7 (2026-11-29, branch `slice/U7-polish-audit`)

Same stack, method and seed as U6. The `web` image is built from the branch at `469ab57`; no service code changed in U7. Lighthouse ran twice in a row after `pnpm db:reset` and `FLUSHALL`. Bundle sizes are measured as TC-UX-704 does (`scripts/bundle-budget.test.mjs`: `vite build`, then the gzip of every `.js` and `.css` file under `build/_app`).

| Measure | U6 after the refix `7983d90` | U7 `469ab57` (2 runs) |
|---|---|---|
| CSS gz (all files) | 33.5 KB (14 files) | 33.8 KB (16 files) |
| JS gz (all files) | 909.2 KB (384 files) | 903.4 KB (390 files) |
| `/` LCP | 1 205 / 1 205 ms | 1 206 / 1 205 ms |
| `/` TBT / perf | 476 / 232 ms, 88 / 96 | 239 / 281 ms, 95 / 94 |
| `/jobs` LCP | 1 333 / 1 205 ms | 1 205 / 1 205 ms |
| `/jobs` TBT / perf | 426 / 412 ms, 89 / 90 | 441 / 452 ms, 89 / 88 |
| `/jobs/<slug>` LCP | 5 154 / 5 157 ms | 1 899 / 1 205 ms |
| `/jobs/<slug>` TBT / perf | 263 / 334 ms, 76 / 73 | 305 / 245 ms, 91 / 95 |
| CLS (all pages) | ≤ 0.001 | ≤ 0.001 |
| Accessibility (Lighthouse) | 100 | 100 |

- Gate (no page more than 10 % worse than the pre-U baseline: `/` ≤ 4 134 ms, `/jobs` ≤ 1 375 ms, detail ≤ 5 262 ms): all three pages pass on both runs. The job detail's 1 205–1 899 ms is the low mode of the Lantern bimodality recorded since U3, not a change in what the page loads.
- TC-UX-704 (owner decision 2026-11-27, ADR-0036 Amendment U7, locked): JS 903.4 KB gz against the limit of 903.7 KB (baseline 773.7 + 130), CSS 33.8 KB against 38.2 KB (baseline 23.2 + 15). JS is 5.8 KB below U6 although U7 adds the English plural variants, the theme preference and the remaining empty-state illustrations. The trim, without dropping a feature: `AdminPager` replaced by `patterns/Pager`, the old `selectClass` replaced by `NativeSelect`, the zod 4 adapter imported from `sveltekit-superforms/adapters/zod4` instead of the barrel, LayerChart components imported from its `svg` and `html` subpaths, the favicon served from `static/` instead of a data URI, the reasons popover on the native popover API, the nine feature copies of the rate-limit message folded into the shared `state_error_rate_limited(_short)`, and the shape outlines imported by name and stored in `shapes.json` as integer thousandths. The margin is 0.3 KB, so the next slice that adds JS has to remove as much first.
- After the review refix, the `web` image was rebuilt from the branch at `75b44f1` and Lighthouse ran once after `pnpm db:reset` and `FLUSHALL`: `/` LCP 1 204 ms (TBT 361 ms, perf 92), `/jobs` 1 204 ms (TBT 364 ms, perf 91), detail 5 152 ms (TBT 243 ms, perf 76), CLS ≤ 0.001 and accessibility 100 on all three. All three pages pass the 10 % gate; the detail is in the high mode of the Lantern bimodality, 110 ms under its gate, and the runner's own 2.5 s LCP check reports FAIL on it as in U3–U6. TC-UX-704 at `75b44f1`: JS 903.6 KB gz (limit 903.7 KB, margin 0.1 KB) and CSS 33.7 KB (limit 38.2 KB); the refix added 0.2 KB JS (the report tab-stop re-run and the touch-tap press state).
