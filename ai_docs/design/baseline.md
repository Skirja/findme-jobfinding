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
