import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { InvoiceDetail, Plan, Subscription } from './types';

// U5 billing dialogs (employer-10, -11, -21; API §8): changing a live plan first shows what the
// change costs, what changes and when (TC-PAY-502 web); cancelling says exactly what is lost and
// from when (TC-PAY-511 web); a failed payment offers "Coba bayar lagi" (TC-PAY-520 web); payment
// methods read as words (TC-PAY-510 web).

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
vi.mock('svelte-sonner', () => ({
	toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn(), info: vi.fn() })
}));

const nav = vi.hoisted(() => ({ goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>() }));

const fx = vi.hoisted(() => {
	const plan = (over: Record<string, unknown>) => ({
		id: '0192a3b4-0000-7000-8000-000000000001',
		name: 'Starter',
		slug: 'starter',
		price_idr: 299000,
		duration_days: 30,
		post_limit: 5,
		is_featured_allowed: false,
		is_sponsored_allowed: false,
		has_analytics: true,
		has_talent_pool: false,
		features: [],
		...over
	});
	const starter = plan({});
	const pro = plan({
		id: '0192a3b4-0000-7000-8000-000000000002',
		name: 'Pro',
		slug: 'pro',
		price_idr: 999000,
		post_limit: 20,
		is_featured_allowed: true,
		is_sponsored_allowed: true,
		has_talent_pool: true
	});
	return {
		starter,
		pro,
		subscription: { value: null as unknown },
		invoice: { value: null as unknown },
		subscribe: vi.fn(),
		cancel: vi.fn(),
		purchase: vi.fn(),
		openCheckout: vi.fn()
	};
});

// The subscription the fake query returns, reactive like a refetch; and the cancel mutation's
// pending flag, which TanStack Query clears only after the rejection has reached the caller.
const live = $state({ subscription: null as unknown, cancelPending: false });
fx.subscription = {
	get value() {
		return live.subscription;
	},
	set value(v: unknown) {
		live.subscription = v;
	}
};

const query = (data: () => unknown) => ({
	get data() {
		return data();
	},
	isPending: false,
	isError: false,
	isFetching: false,
	isPlaceholderData: false,
	error: null,
	refetch: vi.fn()
});

vi.mock('./queries', () => ({
	PER_PAGE: 10,
	RESULT_POLL_LIMIT_MS: 120_000,
	billingKeys: { all: ['billing'] },
	createPlansQuery: () => query(() => [fx.starter, fx.pro]),
	createSubscriptionQuery: () =>
		query(() => ({ subscription: fx.subscription.value, trialAvailable: false })),
	createPricingQuery: () => query(() => ({ price_idr: 99000, currency: 'IDR' })),
	createPurchasesQuery: () =>
		query(() => ({
			items: [],
			meta: { page: 1, per_page: 10, total: 0, total_pages: 0, credits_remaining: 0 }
		})),
	createInvoicesQuery: () =>
		query(() => ({ items: [], meta: { page: 1, per_page: 10, total: 0, total_pages: 0 } })),
	createInvoiceQuery: () => query(() => fx.invoice.value),
	createSubscribe: () => ({ mutateAsync: fx.subscribe, isPending: false }),
	createStartTrial: () => ({ mutateAsync: vi.fn(), isPending: false }),
	createCancelSubscription: () => ({
		mutateAsync: fx.cancel,
		get isPending() {
			return live.cancelPending;
		}
	}),
	createPurchaseCredits: () => ({ mutateAsync: fx.purchase, isPending: false })
}));
vi.mock('./checkout', () => ({ openCheckout: fx.openCheckout }));
vi.mock('#lib/features/organization/queries.js', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createMyOrganizationQuery: () =>
		query(() => ({ id: 'o1', type: 'company', my_role: 'owner', name: 'PT Contoh' }))
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: BillingPage } = await import('./BillingPage.svelte');
const { default: InvoiceView } = await import('./InvoiceView.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');
const { ApiError } = await import('#lib/api/errors.js');
const { formatDate, formatIDR } = await import('./format');

function subscription(of: Plan, over: Partial<Subscription> = {}): Subscription {
	return {
		id: '0192a3b4-0000-7000-8000-0000000000c1',
		plan: {
			id: of.id,
			name: of.name,
			slug: of.slug,
			is_featured_allowed: of.is_featured_allowed,
			is_sponsored_allowed: of.is_sponsored_allowed,
			has_analytics: of.has_analytics,
			has_talent_pool: of.has_talent_pool
		},
		status: 'active',
		start_date: '2026-11-10',
		end_date: '2026-12-10',
		posts_used: 2,
		posts_limit: of.post_limit,
		posts_remaining: of.post_limit - 2,
		...over
	};
}

function invoice(over: Partial<InvoiceDetail>): InvoiceDetail {
	return {
		id: '0192a3b4-0000-7000-8000-0000000000e1',
		invoice_number: 'INV-2026-000001',
		purpose: 'subscription',
		subscription: { id: '0192a3b4-0000-7000-8000-0000000000c9', plan_name: 'Pro' },
		post_purchase: null,
		amount_idr: 999000,
		currency: 'IDR',
		status: 'failed',
		checkout_url: null,
		due_date: '2026-11-27',
		paid_at: null,
		created_at: '2026-11-26T08:00:00Z',
		transactions: [],
		...over
	};
}

const starter = fx.starter as Plan;
const pro = fx.pro as Plan;
const lastDay = () => formatDate('2026-12-09', 'id');
/** `Intl` puts a no-break space after "Rp"; the matcher reads text with plain spaces. */
const plain = (text: string) => text.replace(/\s/g, ' ');

function showBilling() {
	visit('/employer/billing', '/employer/billing');
	render(Providers, { props: { component: BillingPage, props: {} } });
}

function showInvoice(result = true) {
	visit('/employer/billing/result', '/employer/billing/result');
	render(Providers, {
		props: { component: InvoiceView, props: { invoiceId: 'inv-1', result } }
	});
}

function planCard(name: string) {
	return browser
		.getByRole('listitem')
		.filter({ has: browser.getByRole('heading', { name, exact: true }) });
}

beforeEach(async () => {
	nav.goto.mockClear();
	fx.subscribe.mockReset();
	fx.subscribe.mockResolvedValue({ checkout_url: 'https://checkout.test/pay' });
	fx.cancel.mockReset();
	fx.cancel.mockResolvedValue({});
	fx.purchase.mockReset();
	fx.purchase.mockResolvedValue({ checkout_url: 'https://checkout.test/credits' });
	fx.openCheckout.mockReset();
	fx.subscription.value = null;
	live.cancelPending = false;
	fx.invoice.value = null;
	sessionStorage.clear();
	await browser.viewport(1280, 900);
});

describe('TC-PAY-502 (web, employer-11) plan change impact dialog', () => {
	it('TC-PAY-502 shows the price difference, what changes and when before paying', async () => {
		fx.subscription.value = subscription(starter);
		showBilling();
		await planCard('Pro').getByRole('button', { name: m.billing_subscribe() }).click();

		const dialog = browser.getByRole('dialog', { name: m.billing_change_title({ plan: 'Pro' }) });
		await expect.element(dialog).toBeVisible();
		await expect
			.element(dialog)
			.toHaveTextContent(
				plain(m.billing_change_diff_more({ amount: formatIDR(700000, 'id'), plan: 'Starter' }))
			);
		await expect
			.element(dialog)
			.toHaveTextContent(m.billing_change_posts({ before: 5, after: 20 }));
		await expect.element(dialog.getByText(m.billing_feature_talent_pool())).toBeVisible();
		await expect.element(dialog.getByText(m.billing_feature_featured())).toBeVisible();
		await expect
			.element(dialog)
			.toHaveTextContent(m.billing_change_when_next({ next: 'Pro', days: 30 }));
		await expect
			.element(dialog)
			.toHaveTextContent(m.billing_change_when_current({ current: 'Starter', date: lastDay() }));
		await expect
			.element(dialog)
			.toHaveTextContent(m.billing_change_when_posts({ count: 3, current: 'Starter' }));
		// Focus starts on Cancel: a stray Enter never pays.
		await expect.element(dialog.getByRole('button', { name: m.common_cancel() })).toHaveFocus();
		expect(fx.subscribe).not.toHaveBeenCalled();

		await dialog.getByRole('button', { name: m.billing_change_confirm() }).click();
		expect(fx.subscribe).toHaveBeenCalledWith({ planId: pro.id, key: expect.any(String) });
		expect(fx.openCheckout).toHaveBeenCalledWith('https://checkout.test/pay');
	});

	it('TC-PAY-502 a downgrade names the features that go away', async () => {
		fx.subscription.value = subscription(pro);
		showBilling();
		await planCard('Starter').getByRole('button', { name: m.billing_subscribe() }).click();
		const dialog = browser.getByRole('dialog', {
			name: m.billing_change_title({ plan: 'Starter' })
		});
		await expect
			.element(dialog)
			.toHaveTextContent(
				plain(m.billing_change_diff_less({ amount: formatIDR(700000, 'id'), plan: 'Pro' }))
			);
		await expect.element(dialog.getByText(m.billing_change_lost())).toBeVisible();
		await expect.element(dialog.getByText(m.billing_feature_talent_pool())).toBeVisible();
	});

	it('TC-PAY-502 "Batal" leaves the plan as it is', async () => {
		fx.subscription.value = subscription(starter);
		showBilling();
		await planCard('Pro').getByRole('button', { name: m.billing_subscribe() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_change_title({ plan: 'Pro' }) });
		await dialog.getByRole('button', { name: m.common_cancel() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		expect(fx.subscribe).not.toHaveBeenCalled();
	});

	it('TC-PAY-502 a refused checkout keeps the dialog open with the reason', async () => {
		fx.subscription.value = subscription(starter);
		fx.subscribe.mockRejectedValue(
			new ApiError({ status: 502, code: 'PAYMENT_GATEWAY_ERROR', message: 'gateway' })
		);
		showBilling();
		await planCard('Pro').getByRole('button', { name: m.billing_subscribe() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_change_title({ plan: 'Pro' }) });
		await dialog.getByRole('button', { name: m.billing_change_confirm() }).click();
		await expect.element(dialog.getByRole('alert')).toHaveTextContent(m.billing_err_gateway());
		await expect.element(dialog).toBeVisible();
		expect(fx.openCheckout).not.toHaveBeenCalled();
	});

	it('TC-PAY-502 a first subscription goes straight to checkout', async () => {
		showBilling();
		await planCard('Starter').getByRole('button', { name: m.billing_subscribe() }).click();
		expect(fx.subscribe).toHaveBeenCalledWith({ planId: starter.id, key: expect.any(String) });
		expect(fx.openCheckout).toHaveBeenCalledWith('https://checkout.test/pay');
		expect(browser.getByRole('dialog').elements()).toHaveLength(0);
	});
});

describe('TC-PAY-511 (web, employer-11) cancel subscription dialog', () => {
	it('TC-PAY-511 states what is lost and from when', async () => {
		fx.subscription.value = subscription(pro);
		showBilling();
		await browser.getByRole('button', { name: m.billing_cancel() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_cancel_title() });
		await expect.element(dialog).toBeVisible();
		await expect
			.element(dialog)
			.toHaveTextContent(m.billing_cancel_when({ plan: 'Pro', date: lastDay() }));
		for (const feature of [
			m.billing_feature_analytics(),
			m.billing_feature_featured(),
			m.billing_feature_sponsored(),
			m.billing_feature_talent_pool()
		]) {
			await expect.element(dialog.getByText(feature)).toBeVisible();
		}
		await expect.element(dialog).toHaveTextContent(m.billing_cancel_lost_posts({ count: 18 }));
		await expect.element(dialog).toHaveTextContent(m.billing_cancel_kept());
		await expect
			.element(dialog.getByRole('button', { name: m.billing_cancel_keep() }))
			.toHaveFocus();

		await dialog.getByRole('button', { name: m.billing_cancel_confirm() }).click();
		expect(fx.cancel).toHaveBeenCalledOnce();
		await expect.element(dialog).not.toBeInTheDocument();
	});

	it('TC-PAY-511 a trial says it cannot be started again', async () => {
		fx.subscription.value = subscription(starter, { status: 'trial', posts_remaining: 3 });
		showBilling();
		await browser.getByRole('button', { name: m.billing_cancel() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_cancel_title() });
		await expect.element(dialog).toHaveTextContent(m.billing_cancel_lost_trial());
		await expect.element(dialog).toHaveTextContent(m.billing_cancel_lost_posts({ count: 3 }));
	});
});

describe('TC-PAY-520 (web, employer-10) "Coba bayar lagi" after a failed payment', () => {
	it('TC-PAY-520 buys the same number of credits again', async () => {
		fx.invoice.value = invoice({
			purpose: 'post_purchase',
			subscription: null,
			post_purchase: { id: '0192a3b4-0000-7000-8000-0000000000d1', quantity: 2 }
		});
		showInvoice();
		await expect.element(browser.getByText(m.billing_result_failed())).toBeVisible();
		await browser.getByRole('button', { name: m.billing_retry_pay() }).click();
		expect(fx.purchase).toHaveBeenCalledWith({ quantity: 2, key: expect.any(String) });
		expect(fx.openCheckout).toHaveBeenCalledWith('https://checkout.test/credits');
	});

	it('TC-PAY-520 subscribes to the same plan again when none is live', async () => {
		fx.invoice.value = invoice({ status: 'void' });
		showInvoice(false);
		await browser.getByRole('button', { name: m.billing_retry_pay() }).click();
		expect(fx.subscribe).toHaveBeenCalledWith({ planId: pro.id, key: expect.any(String) });
		expect(fx.openCheckout).toHaveBeenCalledWith('https://checkout.test/pay');
	});

	it('TC-PAY-520 a plan change paid again shows its impact first', async () => {
		fx.subscription.value = subscription(starter);
		fx.invoice.value = invoice({});
		showInvoice();
		await browser.getByRole('button', { name: m.billing_retry_pay() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_change_title({ plan: 'Pro' }) });
		await expect.element(dialog).toBeVisible();
		expect(fx.subscribe).not.toHaveBeenCalled();
	});

	it('TC-PAY-520 a plan no longer offered sends to the plans instead', async () => {
		fx.invoice.value = invoice({ subscription: { id: 'x', plan_name: 'Legacy' } });
		showInvoice();
		await expect
			.element(browser.getByRole('link', { name: m.billing_retry_choose() }))
			.toHaveAttribute('href', '/employer/billing#billing-plans');
		expect(browser.getByRole('button', { name: m.billing_retry_pay() }).elements()).toHaveLength(0);
	});

	it('TC-PAY-520 a paid or pending invoice offers no retry', async () => {
		fx.invoice.value = invoice({ status: 'paid', paid_at: '2026-11-26T09:00:00Z' });
		showInvoice(false);
		await expect.element(browser.getByText('INV-2026-000001').first()).toBeVisible();
		expect(browser.getByRole('button', { name: m.billing_retry_pay() }).elements()).toHaveLength(0);
	});
});

describe('TC-PAY-510 (web, employer-21) transactions', () => {
	it('TC-PAY-510 names the payment method in words', async () => {
		fx.invoice.value = invoice({
			status: 'failed',
			transactions: [
				{
					id: '0192a3b4-0000-7000-8000-0000000000f1',
					payment_method: 'va',
					status: 'failed',
					amount_idr: 999000,
					processed_at: '2026-11-26T08:05:00Z'
				},
				{
					id: '0192a3b4-0000-7000-8000-0000000000f2',
					payment_method: 'ewallet',
					status: 'failed',
					amount_idr: 999000,
					processed_at: '2026-11-26T08:10:00Z'
				}
			]
		});
		showInvoice(false);
		await expect.element(browser.getByText(/Transfer virtual account/)).toBeVisible();
		await expect.element(browser.getByText(/Dompet digital/)).toBeVisible();
		expect(browser.getByText(/^VA ·/).elements()).toHaveLength(0);
	});
});

// TC-UX-506 (employer-09, employer-10, design doc §B.11): the publish dialog sends an employer
// with no posts left to billing with the draft as `next`. Billing offers the way back to that
// draft, also on the payment result page after the provider checkout; only a job draft path of
// this app is followed.
describe('TC-UX-506 back to the draft after buying a quota', () => {
	const DRAFT = '/employer/jobs/0192a3b4-0000-7000-8000-0000000000b1';

	function showBillingWith(next: string) {
		visit(`/employer/billing?next=${encodeURIComponent(next)}`, '/employer/billing');
		return render(Providers, { props: { component: BillingPage, props: {} } });
	}

	it('TC-UX-506 billing opened from the publish dialog links back to the draft', async () => {
		showBillingWith(DRAFT);
		const back = browser.getByRole('link', { name: m.billing_return_draft() });
		await expect.element(back).toBeVisible();
		await expect.element(back).toHaveAttribute('href', DRAFT);
		await expect.element(browser.getByText(m.billing_return_note())).toBeVisible();
	});

	it('TC-UX-506 a next that is not a job draft of this app is ignored', async () => {
		for (const next of [
			'//evil.example/employer/jobs/x',
			'https://evil.example',
			'/employer/billing'
		]) {
			sessionStorage.clear();
			const screen = showBillingWith(next);
			await expect
				.element(browser.getByRole('heading', { name: m.billing_plans_title() }))
				.toBeVisible();
			expect(browser.getByRole('link', { name: m.billing_return_draft() }).elements()).toHaveLength(
				0
			);
			screen.unmount();
		}
	});

	it('TC-UX-506 after paying at the provider the result page links back to the draft', async () => {
		const billing = showBillingWith(DRAFT);
		await planCard('Pro').getByRole('button', { name: m.billing_subscribe() }).click();
		expect(fx.openCheckout).toHaveBeenCalledWith('https://checkout.test/pay');

		billing.unmount();
		fx.invoice.value = invoice({ status: 'paid', paid_at: '2026-11-26T08:05:00Z' });
		showInvoice();
		const back = browser.getByRole('link', { name: m.billing_return_draft() });
		await expect.element(back).toBeVisible();
		await expect.element(back).toHaveAttribute('href', DRAFT);
	});

	it('TC-UX-506 an unpaid result does not offer the draft yet', async () => {
		const billing = showBillingWith(DRAFT);
		await planCard('Pro').getByRole('button', { name: m.billing_subscribe() }).click();
		billing.unmount();
		fx.invoice.value = invoice({ status: 'failed' });
		showInvoice();
		await expect.element(browser.getByText(m.billing_result_failed())).toBeVisible();
		expect(browser.getByRole('link', { name: m.billing_return_draft() }).elements()).toHaveLength(
			0
		);
	});
});

describe('TC-PAY-511 (web) the billing dialogs keep keyboard focus', () => {
	it('TC-PAY-511 a refused cancel brings focus back to "Tetap berlangganan"', async () => {
		fx.subscription.value = subscription(pro);
		fx.cancel.mockImplementation(async () => {
			live.cancelPending = true;
			// Like TanStack Query: the rejection reaches the caller before the flag is cleared.
			setTimeout(() => (live.cancelPending = false), 0);
			throw new ApiError({ status: 409, code: 'INVALID_STATE', message: 'x' });
		});
		showBilling();
		await browser.getByRole('button', { name: m.billing_cancel() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_cancel_title() });
		await dialog.getByRole('button', { name: m.billing_cancel_confirm() }).click();
		await expect.element(dialog.getByRole('alert')).toBeVisible();
		await expect
			.element(dialog.getByRole('button', { name: m.billing_cancel_keep() }))
			.toHaveFocus();
	});

	it('TC-PAY-511 after a cancel focus moves to the current plan, whose cancel button is gone', async () => {
		fx.subscription.value = subscription(pro);
		fx.cancel.mockImplementation(async () => {
			live.subscription = subscription(pro, { status: 'cancelled' });
			return {};
		});
		showBilling();
		await browser.getByRole('button', { name: m.billing_cancel() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_cancel_title() });
		await dialog.getByRole('button', { name: m.billing_cancel_confirm() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		await expect
			.element(browser.getByRole('button', { name: m.billing_cancel() }))
			.not.toBeInTheDocument();
		await expect
			.element(browser.getByRole('heading', { name: m.billing_current_title() }))
			.toHaveFocus();
	});

	it('TC-PAY-502 a refused checkout brings focus back to "Batal"', async () => {
		fx.subscription.value = subscription(starter);
		fx.subscribe.mockRejectedValue(
			new ApiError({ status: 502, code: 'PAYMENT_GATEWAY_ERROR', message: 'gateway' })
		);
		showBilling();
		await planCard('Pro').getByRole('button', { name: m.billing_subscribe() }).click();
		const dialog = browser.getByRole('dialog', { name: m.billing_change_title({ plan: 'Pro' }) });
		await dialog.getByRole('button', { name: m.billing_change_confirm() }).click();
		await expect.element(dialog.getByRole('alert')).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: m.common_cancel() })).toHaveFocus();
	});
});

describe('TC-UX-701 (employer-pro-05) the invoice back link', () => {
	it('TC-UX-701 "Kembali ke tagihan" leads with the arrow like every other back link', async () => {
		fx.invoice.value = invoice({ status: 'paid', paid_at: '2026-11-26T09:00:00Z' });
		showInvoice(false);
		const back = browser.getByRole('link', { name: m.billing_back() });
		await expect.element(back).toBeVisible();
		const icon = back.element().firstElementChild;
		expect(icon?.tagName.toLowerCase()).toBe('svg');
		expect(icon?.getAttribute('aria-hidden')).toBe('true');
	});
});
