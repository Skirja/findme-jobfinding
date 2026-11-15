// TC-NFR-107, TC-NFR-807: Lighthouse (mobile, simulated slow 4G and 4× CPU) on the
// landing, search and job detail pages (ADR-0035). Read-only: safe on the shared stack.
//
//   node tests/perf/lighthouse/run.mjs [--base http://localhost:8080]
//
// Lighthouse runs through `pnpm dlx` (pinned below) with the Chromium that Playwright
// installs. Gate: LCP < 2.5 s and CLS < 0.1 per page. Lighthouse cannot measure INP in a
// navigation run; Total Blocking Time is printed as its lab proxy, and real interactions
// are measured by tests/e2e/stack/web-vitals-q3.e2e.ts (TC-NFR-807). Reports land in
// tests/perf/results/lighthouse-<page>.json (gitignored).
import { spawnSync } from 'node:child_process';
import { mkdirSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

const LIGHTHOUSE = 'lighthouse@13.6.0';
const LCP_MS = 2500;
const CLS = 0.1;

const here = dirname(fileURLToPath(import.meta.url));
const results = resolve(here, '..', 'results');
mkdirSync(results, { recursive: true });
const { values } = parseArgs({
	options: {
		base: { type: 'string', default: process.env.PERF_WEB_URL ?? 'http://localhost:8080' }
	}
});

const require = createRequire(resolve(here, '../../e2e/package.json'));
const chrome = require('@playwright/test').chromium.executablePath();

const first = await fetch(`${values.base}/api/v1/jobs?per_page=1`).then((r) => r.json());
const slug = first.data?.[0]?.slug;
if (!slug) {
	console.error('no active job to measure the job detail page on');
	process.exit(1);
}

const pages = [
	{ name: 'landing', path: '/' },
	{ name: 'search', path: '/jobs' },
	{ name: 'job-detail', path: `/jobs/${slug}` }
];

let failed = false;
for (const p of pages) {
	const out = resolve(results, `lighthouse-${p.name}.json`);
	const run = spawnSync(
		'pnpm',
		[
			'dlx',
			LIGHTHOUSE,
			`${values.base}${p.path}`,
			'--only-categories=performance,accessibility',
			'--output=json',
			`--output-path=${out}`,
			'--chrome-flags=--headless=new',
			'--quiet'
		],
		{
			stdio: 'inherit',
			shell: process.platform === 'win32',
			env: { ...process.env, CHROME_PATH: chrome }
		}
	);
	if (run.status !== 0) {
		console.error(`${p.name}: lighthouse failed`);
		failed = true;
		continue;
	}
	const report = JSON.parse(readFileSync(out, 'utf8'));
	const a = report.audits;
	const lcp = a['largest-contentful-paint'].numericValue;
	const cls = a['cumulative-layout-shift'].numericValue;
	const tbt = a['total-blocking-time'].numericValue;
	const ok = lcp < LCP_MS && cls < CLS;
	failed ||= !ok;
	console.log(
		`${ok ? 'PASS' : 'FAIL'} ${p.name} ${p.path}: LCP ${Math.round(lcp)} ms, CLS ${cls.toFixed(3)}, ` +
			`TBT ${Math.round(tbt)} ms, performance ${Math.round(report.categories.performance.score * 100)}, ` +
			`accessibility ${Math.round(report.categories.accessibility.score * 100)}`
	);
}
process.exit(failed ? 1 : 0);
