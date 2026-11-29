import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type {
	AdminPlan,
	AdminReport,
	AdminSubscription,
	AdminTransaction,
	AdminUser,
	PlatformAnalytics
} from './types';

// TC-UX-701 (U7 polish of the admin area, screenshot review 2026-11-29): a stacked mobile card
// list keeps the border of its last card, the campus partnership plan reads "tanpa batas"
// instead of "0 lowongan" (post_limit 0 = unlimited, ERD §8.1), the analytics x-axis writes
// its dates in the UI language like the y-axis, and the user detail back link starts at the
// content edge like the PageHeader back link.

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: vi.fn(async () => {}),
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	refreshAll: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	snapshot: {}
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
vi.mock('svelte-sonner', () => ({
	toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() })
}));

const ID = (n: number) => `0192a3b4-0000-7000-8000-0000000002${String(n).padStart(2, '0')}`;
const META = { page: 1, per_page: 20, total: 2, total_pages: 1 };

const ok = <T>(data: T) => ({
	data,
	isPending: false,
	isSuccess: true,
	isError: false,
	isFetching: false,
	isPlaceholderData: false,
	error: null,
	refetch: vi.fn()
});

const campusPlan = {
	id: ID(1),
	name: 'Campus Partnership',
	slug: 'campus-partnership',
	price_idr: 0,
	duration_days: 365,
	post_limit: 0,
	is_featured_allowed: false,
	is_sponsored_allowed: false,
	has_analytics: true,
	has_talent_pool: false,
	features: [],
	is_active: true,
	active_subscriptions: 1
} satisfies AdminPlan;
const starter = { ...campusPlan, id: ID(2), name: 'Starter', slug: 'starter', post_limit: 5 };

const subscription = (n: number): AdminSubscription => ({
	id: ID(10 + n),
	organization_id: ID(20 + n),
	organization_name: `Organisasi ${n}`,
	plan_id: starter.id,
	plan_name: 'Starter',
	plan_slug: 'starter',
	status: 'active',
	start_date: '2026-11-01',
	end_date: '2026-12-01',
	posts_used: 1,
	posts_limit: 5,
	activated_at: '2026-11-01T08:00:00Z',
	cancelled_at: null,
	created_at: '2026-11-01T08:00:00Z'
});

const transaction = (n: number): AdminTransaction => ({
	id: ID(30 + n),
	invoice_id: ID(40 + n),
	invoice_number: `INV-2026-90000${n}`,
	organization_id: ID(20 + n),
	organization_name: `Organisasi ${n}`,
	purpose: 'subscription',
	plan_name: 'Starter',
	amount_idr: 299000,
	payment_method: 'qris',
	status: 'success',
	processed_at: '2026-11-01T08:00:00Z',
	created_at: '2026-11-01T08:00:00Z'
});

const report = (n: number): AdminReport => ({
	id: ID(50 + n),
	reporter_id: ID(60 + n),
	target_type: 'job',
	target_id: ID(70 + n),
	reason: 'spam',
	description: null,
	status: 'pending',
	resolved_by: null,
	resolution_note: null,
	resolved_at: null,
	created_at: '2026-11-01T08:00:00Z',
	updated_at: '2026-11-01T08:00:00Z',
	target_label: `Lowongan ${n}`,
	target_ref: null,
	target_resolution: 'resolved'
});

const user = {
	id: ID(80),
	email: 'pengguna@findme.test',
	role: 'seeker',
	status: 'active',
	email_verified: true,
	created_at: '2026-11-01T08:00:00Z',
	last_login_at: null,
	deleted_at: null
} as unknown as AdminUser;

vi.mock('./queries', async (original) => ({
	...(await original<object>()),
	createAdminPlansQuery: () => ok([campusPlan, starter]),
	createPlanDelete: () => ({ mutateAsync: vi.fn(), isPending: false }),
	createPlanSave: () => ({ mutateAsync: vi.fn(), isPending: false }),
	createSubscriptionsQuery: () => ok({ items: [subscription(1), subscription(2)], meta: META }),
	createTransactionsQuery: () => ok({ items: [transaction(1), transaction(2)], meta: META }),
	createReportsQuery: () => ok({ items: [report(1), report(2)], meta: META }),
	createResolveReport: () => ({ mutateAsync: vi.fn(), isPending: false }),
	createUserQuery: () => ok(user),
	createUserAction: () => ({ mutateAsync: vi.fn(), isPending: false })
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: PlansPage } = await import('./PlansPage.svelte');
const { default: SubscriptionsPage } = await import('./SubscriptionsPage.svelte');
const { default: TransactionsPage } = await import('./TransactionsPage.svelte');
const { default: ReportsPage } = await import('./ReportsPage.svelte');
const { default: UserDetailPage } = await import('./UserDetailPage.svelte');
const { default: AnalyticsChart } = await import('./AnalyticsChart.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

beforeEach(async () => {
	await browser.viewport(1280, 800);
});

/** The four border widths of an element, in CSS px. */
function borders(el: Element): number[] {
	const s = getComputedStyle(el);
	return [s.borderTopWidth, s.borderRightWidth, s.borderBottomWidth, s.borderLeftWidth].map(
		parseFloat
	);
}

describe('TC-UX-701 admin stacked card lists keep the border of the last card', () => {
	const pages = [
		{
			name: 'subscriptions',
			path: '/admin/billing',
			page: SubscriptionsPage,
			row: 'admin-subscription-row'
		},
		{
			name: 'transactions',
			path: '/admin/billing/transactions',
			page: TransactionsPage,
			row: 'admin-transaction-row'
		},
		{ name: 'reports', path: '/admin/reports', page: ReportsPage, row: 'admin-report-row' }
	];

	for (const p of pages) {
		it(`TC-UX-701 ${p.name}: every card has a 1 px border below md`, async () => {
			await browser.viewport(375, 800);
			visit(p.path, p.path);
			render(Providers, { props: { component: p.page } });
			const rows = browser.getByTestId(p.row);
			await expect.element(rows.first()).toBeVisible();
			const cards = rows.elements();
			expect(cards).toHaveLength(2);
			for (const card of cards) expect(borders(card), card.textContent ?? '').toEqual([1, 1, 1, 1]);
		});

		it(`TC-UX-701 ${p.name}: the real table still drops the last row's border from md`, async () => {
			visit(p.path, p.path);
			render(Providers, { props: { component: p.page } });
			const rows = browser.getByTestId(p.row);
			await expect.element(rows.first()).toBeVisible();
			const cards = rows.elements();
			expect(borders(cards[0])[2]).toBe(1);
			expect(borders(cards.at(-1)!)).toEqual([0, 0, 0, 0]);
		});
	}
});

describe('TC-UX-701 plan editor: post_limit 0 is unlimited', () => {
	it('TC-UX-701 the campus partnership plan reads "tanpa batas", never "0 lowongan"', async () => {
		visit('/admin/billing/plans', '/admin/billing/plans');
		render(Providers, { props: { component: PlansPage } });
		const cards = browser.getByTestId('admin-plan-row');
		await expect.element(cards.first()).toBeVisible();
		const campus = cards.first();
		await expect.element(campus).toHaveTextContent(m.admin_plan_posts_unlimited({ days: 365 }));
		await expect
			.element(campus)
			.not.toHaveTextContent(m.billing_feature_posts({ count: 0, days: 365 }));
		await expect
			.element(cards.nth(1))
			.toHaveTextContent(m.billing_feature_posts({ count: 5, days: 365 }));
	});
});

describe('TC-UX-701 analytics chart: x-axis dates in the UI language', () => {
	const analytics: PlatformAnalytics = {
		metric: 'users',
		start_date: '2026-10-31',
		end_date: '2026-11-29',
		total: 30,
		series: Array.from({ length: 30 }, (_, i) => {
			const d = new Date(Date.UTC(2026, 9, 31 + i));
			return { date: d.toISOString().slice(0, 10), value: 1 };
		})
	};

	it('TC-UX-701 the bottom ticks read like "1 Nov", never the US "11/1"', async () => {
		render(AnalyticsChart, { props: { analytics } });
		const chart = browser.getByTestId('analytics-chart');
		await expect.element(chart).toBeInTheDocument();
		await expect.poll(() => chart.element().textContent ?? '').toMatch(/Nov/);
		const shown = chart.element().querySelector('[aria-hidden="true"]')?.textContent ?? '';
		expect(shown).not.toMatch(/\b1[01]\/\d{1,2}\b/);
		expect(shown).toMatch(/\b\d{1,2} Nov\b/);
	});

	// TC-NFR-302: a date label that wraps to two lines grows out of the chart's bottom padding
	// and overlaps the content below it, so axe cannot tell its background.
	it('TC-UX-701 every bottom tick label stays on one line, as tall as a left tick label', async () => {
		await browser.viewport(1280, 900);
		render(AnalyticsChart, { props: { analytics } });
		const chart = browser.getByTestId('analytics-chart');
		await expect.poll(() => chart.element().textContent ?? '').toMatch(/Nov/);
		const height = (sel: string) =>
			[...chart.element().querySelectorAll(sel)].map((el) =>
				Math.round(el.getBoundingClientRect().height)
			);
		const left = height('.placement-left .lc-axis-tick-label');
		const bottom = height('.placement-bottom .lc-axis-tick-label');
		expect(bottom.length).toBeGreaterThan(0);
		expect(new Set(bottom)).toEqual(new Set([left[0]]));
	});
});

describe('TC-UX-701 user detail back link', () => {
	it('TC-UX-701 the back arrow starts at the content edge, like the page title', async () => {
		visit(`/admin/users/${user.id}`, '/admin/users/[id]');
		render(Providers, { props: { component: UserDetailPage, props: { userId: user.id } } });
		const back = browser.getByRole('link', { name: m.admin_user_back() });
		await expect.element(back).toBeVisible();
		const title = browser.getByRole('heading', { level: 1 });
		await expect.element(title).toBeVisible();
		const arrow = back.element().querySelector('svg')!;
		const left = (el: Element) => el.getBoundingClientRect().left;
		expect(Math.abs(left(arrow) - left(title.element()))).toBeLessThanOrEqual(1);
	});
});
