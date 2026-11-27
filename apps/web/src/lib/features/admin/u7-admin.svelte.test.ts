import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { AdminPlan, AdminUser } from './types';
import type { AdminCompanyReview } from '#lib/features/reviews/types.js';

// U7 sweep of the admin area (design doc §C U7; audit T9, T10, campus-admin-10, -23, -24).
// TC-UX-107: the admin tables page with the shared Pager (numbered, aria-current, focus moves to
// the list). T9: a pending action names what it does ("Menghapus…", "Menyetujui…", "Menolak…"),
// never "Menyimpan…". campus-admin-24: the review reject dialog can be cancelled like the other
// destructive admin dialogs.

vi.mock('$app/navigation', async () => {
	const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
	const { SvelteURL } = await import('svelte/reactivity');
	fx.goto.mockImplementation(async (href: string) => {
		fakePage.url = new SvelteURL(href, 'http://localhost');
	});
	return {
		afterNavigate: () => {},
		beforeNavigate: () => {},
		onNavigate: () => {},
		disableScrollHandling: () => {},
		goto: fx.goto,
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
vi.mock('svelte-sonner', () => ({
	toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() })
}));

const fx = vi.hoisted(() => ({
	goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>(),
	/** A mutation that never settles: the page stays in its pending state. */
	pending: vi.fn(() => new Promise<never>(() => {}))
}));

const ID = (n: number) => `0192a3b4-0000-7000-8000-0000000001${String(n).padStart(2, '0')}`;

function user(n: number): AdminUser {
	return {
		id: ID(n),
		email: `user${n}@findme.test`,
		role: 'seeker',
		status: 'active',
		email_verified: true,
		created_at: '2026-11-01T08:00:00Z',
		last_login_at: null,
		deleted_at: null
	} as unknown as AdminUser;
}

const plan = {
	id: ID(50),
	slug: 'starter',
	name: 'Starter',
	price_idr: 150000,
	post_limit: 3,
	duration_days: 30,
	features: [],
	is_active: true,
	active_subscriptions: 0
} as unknown as AdminPlan;

const review = {
	id: ID(60),
	organization_id: ID(61),
	organization_name: 'PT Demo',
	organization_slug: 'pt-demo',
	user_id: ID(62),
	title: 'Tempat belajar',
	body: 'Mentor sabar.',
	rating_overall: 4,
	rating_culture: 4,
	rating_compensation: 3,
	rating_work_life_balance: 4,
	status: 'pending',
	moderated_at: null,
	created_at: '2026-11-20T08:00:00Z'
} as unknown as AdminCompanyReview;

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

vi.mock('./queries', async (original) => ({
	...(await original<object>()),
	createUsersQuery: (filter: () => { page: number }) => ({
		...ok(null),
		get data() {
			const page = filter().page;
			return {
				items: [user(page * 2 - 1), user(page * 2)],
				meta: { page, per_page: 2, total: 6, total_pages: 3 }
			};
		}
	}),
	createAdminPlansQuery: () => ok([plan]),
	createPlanDelete: () => ({ mutateAsync: fx.pending, isPending: true }),
	createPlanSave: () => ({ mutateAsync: fx.pending, isPending: false })
}));
vi.mock('#lib/features/reviews/queries.js', async (original) => ({
	...(await original<object>()),
	createAdminReviewsQuery: () =>
		ok({ items: [review], meta: { page: 1, per_page: 20, total: 1, total_pages: 1 } }),
	createReviewDecision: () => ({ mutateAsync: fx.pending, isPending: false })
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: UsersPage } = await import('./UsersPage.svelte');
const { default: PlansPage } = await import('./PlansPage.svelte');
const { default: AdminReviewsPage } = await import('#lib/features/reviews/AdminReviewsPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

beforeEach(async () => {
	fx.goto.mockClear();
	fx.pending.mockClear();
	sessionStorage.clear();
	await browser.viewport(1280, 800);
});

describe('TC-UX-107 admin tables page with the shared pager', () => {
	it('TC-UX-107 the users list has a numbered pager that marks the current page', async () => {
		visit('/admin/users?page=2', '/admin/users');
		render(Providers, { props: { component: UsersPage } });
		const nav = browser.getByRole('navigation', { name: m.admin_pages(), exact: true });
		await expect.element(nav).toBeVisible();
		await expect
			.element(nav.getByRole('button', { name: m.common_pager_page({ page: 2 }) }))
			.toHaveAttribute('aria-current', 'page');
		await expect
			.element(nav.getByRole('button', { name: m.common_pager_page({ page: 1 }) }))
			.not.toHaveAttribute('aria-current');
		await expect.element(nav.getByRole('button', { name: m.common_pager_next() })).toBeEnabled();
	});

	it('TC-UX-107 choosing a page writes it to the URL and moves focus to the list', async () => {
		visit('/admin/users', '/admin/users');
		render(Providers, { props: { component: UsersPage } });
		const nav = browser.getByRole('navigation', { name: m.admin_pages(), exact: true });
		await nav.getByRole('button', { name: m.common_pager_page({ page: 3 }) }).click();
		const href = fx.goto.mock.calls.at(-1)?.[0] ?? '';
		expect(new URL(href, 'http://localhost').searchParams.get('page')).toBe('3');
		await expect.poll(() => document.activeElement?.id).toBe('users-list');
		await expect.element(browser.getByText('user5@findme.test')).toBeVisible();
	});
});

describe('T9 pending labels name the action', () => {
	it('T9 deleting a plan reads "Menghapus…"', async () => {
		visit('/admin/billing/plans', '/admin/billing/plans');
		render(Providers, { props: { component: PlansPage } });
		await browser.getByTestId('plan-delete').click();
		const confirm = browser.getByTestId('plan-delete-confirm');
		await expect.element(confirm).toHaveTextContent(m.common_deleting());
		await expect.element(confirm).not.toHaveTextContent(m.admin_saving());
	});

	it('T9 approving a review reads "Menyetujui…"', async () => {
		visit('/admin/reviews', '/admin/reviews');
		render(Providers, { props: { component: AdminReviewsPage } });
		const approve = browser.getByTestId('review-approve');
		await approve.click();
		await expect.element(approve).toHaveTextContent(m.admin_job_approving());
		expect(fx.pending).toHaveBeenCalledWith({ kind: 'approve', id: review.id });
	});

	it('T9 rejecting a review reads "Menolak…"', async () => {
		visit('/admin/reviews', '/admin/reviews');
		render(Providers, { props: { component: AdminReviewsPage } });
		await browser.getByTestId('review-reject').click();
		await browser
			.getByTestId('review-reject-reason')
			.fill('Isi ulasan melanggar pedoman komunitas.');
		const submit = browser.getByTestId('review-reject-submit');
		await submit.click();
		await expect.element(submit).toHaveTextContent(m.admin_rejecting());
	});
});

describe('campus-admin-24 the review reject dialog can be cancelled', () => {
	it('campus-admin-24 "Batal" closes the dialog without rejecting', async () => {
		visit('/admin/reviews', '/admin/reviews');
		render(Providers, { props: { component: AdminReviewsPage } });
		await browser.getByTestId('review-reject').click();
		const dialog = browser.getByTestId('review-reject-dialog');
		await expect.element(dialog).toBeVisible();
		await dialog.getByRole('button', { name: m.admin_cancel(), exact: true }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		expect(fx.pending).not.toHaveBeenCalled();
	});

	it('campus-admin-24 Escape still closes it too', async () => {
		visit('/admin/reviews', '/admin/reviews');
		render(Providers, { props: { component: AdminReviewsPage } });
		await browser.getByTestId('review-reject').click();
		await expect.element(browser.getByTestId('review-reject-dialog')).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(browser.getByTestId('review-reject-dialog')).not.toBeInTheDocument();
	});
});
