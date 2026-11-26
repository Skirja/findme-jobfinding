import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { Job, PublishEntitlements } from './types';

// TC-UX-506 (U5, employer-09, employer-10, FR-304): the publish confirmation never leaves the
// employer stuck. When the post quota cannot be loaded it offers "Coba lagi"; a publish that
// failed for a temporary reason can be tried again from the same dialog; and with no posts left
// the billing link carries the draft as `next`, so buying a quota leads back to this draft.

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

const fx = vi.hoisted(() => ({
	entitlements: {
		data: undefined as PublishEntitlements | undefined,
		isPending: false,
		isError: false,
		isSuccess: false,
		refetch: vi.fn(async () => {})
	},
	publish: {
		mutateAsync: vi.fn<(id: string) => Promise<Job>>(),
		isPending: false
	}
}));

vi.mock('./queries', () => ({
	createEntitlementsQuery: () => fx.entitlements,
	createPublishJob: () => fx.publish
}));

const { default: Host } = await import('./Host.testing.svelte');
const { default: PublishDialog } = await import('./PublishDialog.svelte');
const { entitlementsFixture, jobFixture } = await import('./fixtures.testing');
const { ApiError } = await import('#lib/api/errors.js');
const { m } = await import('#lib/paraglide/messages.js');

const draft = { id: '0192a3b4-0000-7000-8000-0000000000b1', title: 'Frontend Intern' };

function quota(data: PublishEntitlements | undefined, state: { error?: boolean } = {}) {
	fx.entitlements.data = data;
	fx.entitlements.isPending = false;
	fx.entitlements.isError = state.error ?? false;
	fx.entitlements.isSuccess = !state.error && data !== undefined;
}

beforeEach(async () => {
	fx.entitlements.refetch.mockClear();
	fx.publish.mutateAsync.mockReset();
	await browser.viewport(1024, 800);
});

describe('TC-UX-506 the publish dialog can always go on', () => {
	it('TC-UX-506 offers "Coba lagi" when the quota cannot be loaded', async () => {
		quota(undefined, { error: true });
		const screen = render(Host, { props: { component: PublishDialog, props: { job: draft } } });
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(m.jobs_quota_error())).toBeVisible();
		await dialog.getByRole('button', { name: m.jobs_retry() }).click();
		expect(fx.entitlements.refetch).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-506 a temporary publish failure can be tried again from the dialog', async () => {
		quota(entitlementsFixture());
		const onPublished = vi.fn();
		fx.publish.mutateAsync
			.mockRejectedValueOnce(
				new ApiError({ status: 503, code: 'SERVICE_UNAVAILABLE', message: 'down' })
			)
			.mockResolvedValueOnce(jobFixture({ status: 'active' }));
		const screen = render(Host, {
			props: { component: PublishDialog, props: { job: draft, onPublished } }
		});
		const dialog = screen.getByRole('dialog');
		await dialog.getByRole('button', { name: m.jobs_publish_confirm() }).click();
		await expect.element(dialog.getByText(m.jobs_err_unavailable())).toBeVisible();
		await dialog.getByRole('button', { name: m.jobs_retry() }).click();
		expect(fx.publish.mutateAsync).toHaveBeenCalledTimes(2);
		await expect.poll(() => onPublished.mock.calls.length).toBe(1);
	});

	it('TC-UX-506 with no posts left the billing link returns to this draft', async () => {
		quota(entitlementsFixture({ subscription_posts_remaining: 0, post_credits_remaining: 0 }));
		const screen = render(Host, { props: { component: PublishDialog, props: { job: draft } } });
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(m.jobs_quota_none())).toBeVisible();
		await expect
			.element(dialog.getByRole('button', { name: m.jobs_publish_confirm() }))
			.toBeDisabled();
		const buy = dialog.getByRole('link', { name: m.jobs_quota_buy() });
		const href = buy.element().getAttribute('href') ?? '';
		const url = new URL(href, 'http://localhost');
		expect(url.pathname).toBe('/employer/billing');
		expect(url.searchParams.get('next')).toBe(`/employer/jobs/${draft.id}`);
		await expect.element(dialog.getByText(m.jobs_quota_return_note())).toBeVisible();
	});

	it('TC-UX-506 a campus, which has no billing area, gets no billing link', async () => {
		quota(entitlementsFixture({ subscription_posts_remaining: 0, post_credits_remaining: 0 }));
		const screen = render(Host, {
			props: { component: PublishDialog, props: { job: draft, area: 'campus' } }
		});
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(m.jobs_quota_none())).toBeVisible();
		await expect
			.element(dialog.getByRole('link', { name: m.jobs_quota_buy() }))
			.not.toBeInTheDocument();
	});
});

describe('TC-UX-506 the publish dialog stays honest while and after it publishes', () => {
	it('TC-UX-506 cannot be dismissed while the publish is in flight', async () => {
		quota(entitlementsFixture());
		const onClosed = vi.fn();
		let finish: (job: Job) => void = () => {};
		fx.publish.mutateAsync.mockReturnValueOnce(new Promise<Job>((r) => (finish = r)));
		const screen = render(Host, {
			props: { component: PublishDialog, props: { job: draft, onClosed } }
		});
		const dialog = screen.getByRole('dialog');
		await dialog.getByRole('button', { name: m.jobs_publish_confirm() }).click();
		await expect.element(dialog.getByRole('button', { name: m.jobs_cancel() })).toBeDisabled();
		await userEvent.keyboard('{Escape}');
		await expect.element(dialog).toBeVisible();
		expect(onClosed).not.toHaveBeenCalled();
		finish(jobFixture({ status: 'active' }));
		await expect.element(dialog).not.toBeInTheDocument();
		expect(onClosed).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-506 a refusal that a retry cannot fix shows the reason without "Coba lagi"', async () => {
		quota(entitlementsFixture());
		fx.publish.mutateAsync.mockRejectedValueOnce(
			new ApiError({ status: 409, code: 'INVALID_STATE', message: 'already published' })
		);
		const screen = render(Host, { props: { component: PublishDialog, props: { job: draft } } });
		const dialog = screen.getByRole('dialog');
		await dialog.getByRole('button', { name: m.jobs_publish_confirm() }).click();
		await expect.element(dialog.getByRole('alert')).toBeVisible();
		await expect
			.element(dialog.getByRole('button', { name: m.jobs_retry() }))
			.not.toBeInTheDocument();
		await expect
			.element(dialog.getByRole('button', { name: m.jobs_publish_confirm() }))
			.toBeDisabled();
	});

	it('TC-UX-506 after closing, focus goes to the target the owner names', async () => {
		quota(entitlementsFixture());
		const target = document.createElement('button');
		target.textContent = 'target';
		document.body.append(target);
		const screen = render(Host, {
			props: { component: PublishDialog, props: { job: draft, focusAfter: () => target } }
		});
		const dialog = screen.getByRole('dialog');
		await dialog.getByRole('button', { name: m.jobs_cancel() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		expect(document.activeElement).toBe(target);
		target.remove();
	});
});
