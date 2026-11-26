import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { DateRange } from './types';

// U5 employer analytics (design doc §B.10, §C U5, H-02, employer-19). TC-UX-503: the date range
// lives in the URL (?start&end), so a reload or a shared link keeps it; a reversed range is never
// written. UI-23 (employer-19): the LayerChart funnel labels every bar with its value and share,
// and a "—" is explained next to the numbers that show it.

vi.mock('$app/navigation', async () => {
	const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
	const { SvelteURL } = await import('svelte/reactivity');
	nav.goto.mockImplementation(async (href: string) => {
		fakePage.url = new SvelteURL(href, 'http://localhost');
	});
	return {
		afterNavigate: () => {},
		beforeNavigate: () => {},
		onNavigate: () => {},
		disableScrollHandling: () => {},
		goto: nav.goto,
		invalidate: vi.fn(async () => {}),
		invalidateAll: vi.fn(async () => {}),
		refreshAll: vi.fn(async () => {}),
		preloadCode: vi.fn(async () => {}),
		preloadData: vi.fn(async () => {}),
		pushState: vi.fn(),
		replaceState: vi.fn(),
		snapshot: {}
	};
});
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});

const nav = vi.hoisted(() => ({ goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>() }));

const fx = vi.hoisted(() => ({
	ranges: [] as unknown[],
	avg: { value: null as number | null },
	ok: <T>(data: T) => ({ data, isPending: false, isError: false, error: null, refetch: () => {} })
}));

vi.mock('./queries', () => ({
	createOrganizationAnalyticsQuery: () =>
		fx.ok({
			profile_views: null,
			followers: null,
			total_jobs: 2,
			active_jobs: 1,
			total_applications: 20
		}),
	createFunnelQuery: (range: () => DateRange) => ({
		get data() {
			fx.ranges.push({ ...range() });
			return {
				total_applications: 20,
				by_status: {
					submitted: 10,
					reviewed: 5,
					shortlisted: 2,
					interview: 1,
					offered: 1,
					rejected: 1
				},
				avg_time_to_hire_days: fx.avg.value,
				source_breakdown: null
			};
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	createListingsQuery: () =>
		fx.ok([
			{
				job_id: 'j1',
				job_title: 'Backend Intern',
				views: 0,
				clicks: null,
				applications: 20,
				conversion_rate: null,
				time_to_hire_days: null
			}
		])
}));
vi.mock('#lib/features/organization/queries.js', async (original) => ({
	...(await original<object>()),
	createMyOrganizationQuery: () => fx.ok({ id: 'o1', name: 'PT Contoh' })
}));

const { default: Providers } = await import('./Providers.testing.svelte');
const { default: AnalyticsPage } = await import('./AnalyticsPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');
const { statusLabel } = await import('./status');

const BASE = '/employer/analytics';

function open(query = '') {
	visit(BASE + query, BASE);
	return render(Providers, { props: { component: AnalyticsPage, props: {} } });
}

function lastHref(): string {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return call[0];
}

beforeEach(async () => {
	nav.goto.mockClear();
	fx.ranges.length = 0;
	fx.avg.value = null;
	sessionStorage.clear();
	await browser.viewport(1280, 900);
});

describe('TC-UX-503 analytics keep the date range in the URL', () => {
	it('TC-UX-503 reads the range from ?start and ?end', async () => {
		open('?start=2026-01-01&end=2026-01-31');
		await expect.element(browser.getByTestId('analytics-start')).toHaveValue('2026-01-01');
		await expect.element(browser.getByTestId('analytics-end')).toHaveValue('2026-01-31');
		expect(fx.ranges.at(-1)).toEqual({ start: '2026-01-01', end: '2026-01-31' });
	});

	it('TC-UX-503 an invalid date in the URL reads as no bound', async () => {
		open('?start=yesterday&end=2026-13-99x');
		await expect.element(browser.getByTestId('analytics-funnel')).toBeVisible();
		expect(fx.ranges.at(-1)).toEqual({ start: '', end: '' });
	});

	it('TC-UX-503 an impossible calendar day reads as no bound and is never sent', async () => {
		open('?start=2026-02-30&end=2026-12-31');
		await expect.element(browser.getByTestId('analytics-funnel')).toBeVisible();
		expect(fx.ranges.at(-1)).toEqual({ start: '', end: '2026-12-31' });
		await expect.element(browser.getByTestId('analytics-start')).toHaveValue('');
		await expect.element(browser.getByText(m.analytics_v_range())).not.toBeInTheDocument();
	});

	it('TC-UX-503 a changed date is written to the URL', async () => {
		open();
		await browser.getByTestId('analytics-start').fill('2026-02-01');
		expect(new URL(lastHref(), 'http://localhost').searchParams.get('start')).toBe('2026-02-01');
	});

	it('TC-UX-503 a reversed range shows the error and is not written', async () => {
		open('?start=2026-02-10');
		await browser.getByTestId('analytics-end').fill('2026-02-01');
		await expect
			.element(browser.getByTestId('range-error'))
			.toHaveTextContent(m.analytics_v_range());
		expect(nav.goto.mock.calls.some(([href]) => href.includes('end='))).toBe(false);
	});

	it('TC-UX-503 "Sepanjang waktu" clears the range from the URL', async () => {
		open('?start=2026-01-01&end=2026-01-31');
		await browser.getByRole('button', { name: m.analytics_reset() }).click();
		const url = new URL(lastHref(), 'http://localhost');
		expect(url.pathname).toBe(BASE);
		expect(url.search).toBe('');
	});
});

describe('UI-23 the funnel labels its bars (employer-19)', () => {
	it('UI-23 every status shows its value and its share of all applications', async () => {
		open();
		const funnel = browser.getByTestId('funnel-chart');
		await expect.element(funnel).toBeVisible();
		await expect.poll(() => browser.getByTestId('funnel-row').all().length).toBe(6);
		const submitted = browser
			.getByTestId('funnel-row')
			.filter({ hasText: statusLabel('submitted') });
		await expect.element(submitted).toHaveTextContent('10');
		await expect.element(submitted).toHaveTextContent('50%');
		await expect.element(funnel).toHaveTextContent(m.analytics_funnel_note());
		// The bars themselves carry the value and the share.
		await expect
			.poll(() => funnel.element().querySelector('svg')?.textContent ?? '')
			.toContain('10 · 50%');
	});

	it('UI-23 a "—" is explained where it is shown', async () => {
		open();
		await expect
			.element(browser.getByTestId('analytics-dash-note'))
			.toHaveTextContent(m.analytics_dash_note());
	});
});
