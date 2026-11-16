import { devices, expect, test, type CDPSession, type Page } from '@playwright/test';
import { settle } from './a11y.js';

// Q3 — Core Web Vitals (NFR-107, NFR-108, NFR-807) on the landing, search and job detail
// pages, measured in the browser with the PerformanceObserver APIs the web-vitals library
// uses, on a phone viewport with Lighthouse's 4× CPU slowdown. Thresholds: LCP < 2.5 s,
// INP < 200 ms (NFR-807; stricter than NFR-108's ≤ 200 ms, so both hold), CLS < 0.1.
// `tests/perf/lighthouse` adds the simulated slow-4G network
// (ADR-0035).

const LCP_MS = 2500;
const INP_MS = 200;
const CLS = 0.1;

test.use({ ...devices['Pixel 7'] });

/** Collects LCP, layout shifts and event timings from the first byte on. */
const collector = () => {
	type Shift = PerformanceEntry & { value: number; hadRecentInput: boolean };
	type EventEntry = PerformanceEntry & { interactionId?: number };
	const w = window as unknown as {
		__cwv: { lcp: number; shifts: Shift[]; events: EventEntry[] };
	};
	w.__cwv = { lcp: 0, shifts: [], events: [] };
	new PerformanceObserver((list) => {
		for (const e of list.getEntries()) w.__cwv.lcp = e.startTime;
	}).observe({ type: 'largest-contentful-paint', buffered: true });
	new PerformanceObserver((list) => {
		for (const e of list.getEntries()) w.__cwv.shifts.push(e as Shift);
	}).observe({ type: 'layout-shift', buffered: true });
	new PerformanceObserver((list) => {
		for (const e of list.getEntries()) w.__cwv.events.push(e as EventEntry);
	}).observe({ type: 'event', buffered: true, durationThreshold: 16 } as PerformanceObserverInit);
	// Event entries start at 16 ms; the first input is always reported (as web-vitals does),
	// so a fast interaction still counts as observed.
	new PerformanceObserver((list) => {
		for (const e of list.getEntries()) w.__cwv.events.push(e as EventEntry);
	}).observe({ type: 'first-input', buffered: true });
};

type Vitals = { lcp: number; cls: number; inp: number; interactions: number };

/** Reads the metrics the way web-vitals reports them. */
async function vitals(page: Page): Promise<Vitals> {
	return page.evaluate(() => {
		const c = (
			window as unknown as {
				__cwv: {
					lcp: number;
					shifts: { startTime: number; value: number; hadRecentInput: boolean }[];
					events: { duration: number; interactionId?: number }[];
				};
			}
		).__cwv;
		// CLS: the largest session window (gaps < 1 s, windows ≤ 5 s).
		let cls = 0;
		let session = 0;
		let first = 0;
		let last = 0;
		for (const s of c.shifts.filter((x) => !x.hadRecentInput)) {
			if (session && s.startTime - last < 1000 && s.startTime - first < 5000) {
				session += s.value;
			} else {
				session = s.value;
				first = s.startTime;
			}
			last = s.startTime;
			cls = Math.max(cls, session);
		}
		// INP: the longest interaction (fewer than 50 interactions, so no outlier is dropped).
		const byInteraction = new Map<number, number>();
		for (const e of c.events) {
			if (!e.interactionId) continue;
			byInteraction.set(
				e.interactionId,
				Math.max(byInteraction.get(e.interactionId) ?? 0, e.duration)
			);
		}
		const inp = Math.max(0, ...byInteraction.values());
		return { lcp: c.lcp, cls, inp, interactions: byInteraction.size };
	});
}

/**
 * Lighthouse's mobile CPU profile (4× slowdown). The network is not shaped here: DevTools
 * request throttling adds the full RTT to every one of the SPA's ~90 module requests over
 * the dev gateway's HTTP/1.1 (six connections), which production HTTP/2 does not have; the
 * slow-4G network is covered by the Lighthouse run in `tests/perf/lighthouse` (ADR-0035).
 */
async function throttle(page: Page): Promise<CDPSession> {
	const cdp = await page.context().newCDPSession(page);
	await cdp.send('Emulation.setCPUThrottlingRate', { rate: 4 });
	return cdp;
}

function check(label: string, v: Vitals) {
	test.info().annotations.push({
		type: 'web-vitals',
		description: `${label}: LCP ${Math.round(v.lcp)} ms, INP ${Math.round(v.inp)} ms, CLS ${v.cls.toFixed(3)}`
	});
	expect(v.lcp, `${label} LCP`).toBeGreaterThan(0);
	expect(v.lcp, `${label} LCP`).toBeLessThan(LCP_MS);
	// INP is only measured if the interaction produced an event-timing entry.
	expect(v.interactions, `${label} interactions observed`).toBeGreaterThan(0);
	expect(v.inp, `${label} INP`).toBeLessThan(INP_MS);
	expect(v.cls, `${label} CLS`).toBeLessThan(CLS);
}

test.describe('TC-NFR-807 Core Web Vitals (mobile lab profile)', () => {
	test.describe.configure({ mode: 'serial', timeout: 180_000 });

	test.beforeEach(async ({ page }) => {
		await page.addInitScript(collector);
	});

	test('TC-NFR-807 landing page', async ({ page }) => {
		await throttle(page);
		await page.goto('/');
		await settle(page);
		// One interaction for INP: open the theme toggle.
		await page.getByRole('button', { name: 'Ganti tema' }).click();
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);
		await page.waitForTimeout(500);
		check('/', await vitals(page));
	});

	test('TC-NFR-807 search page', async ({ page }) => {
		await throttle(page);
		await page.goto('/jobs');
		await settle(page);
		await page.getByRole('main').getByLabel('Kata kunci').click();
		await page.keyboard.type('intern');
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/[?&]q=intern/);
		await settle(page);
		check('/jobs', await vitals(page));
	});

	test('TC-NFR-807 job detail page', async ({ page, request }) => {
		// The detail page is the first page of the visit (cold cache), like a search-engine click.
		const res = await request.get('/api/v1/jobs?per_page=1');
		expect(res.ok()).toBe(true);
		const slug = ((await res.json()) as { data: { slug: string }[] }).data[0]?.slug;
		expect(slug, 'seeded data: no active job').toBeTruthy();
		await throttle(page);
		await page.goto(`/jobs/${slug}`);
		await settle(page);
		await page.getByRole('button', { name: 'Ganti tema' }).click();
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);
		await page.waitForTimeout(500);
		check(`/jobs/${slug}`, await vitals(page));
	});
});
