import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-NFR-807 (U3, NFR-107, NFR-304, ADR-0030 §10): the report form is loaded on demand. While
// it loads the dialog shows a loading state; if it cannot be loaded the dialog says so and
// offers a retry; when it arrives after the dialog opened, focus moves to its first control
// and closing the dialog still puts focus back on the "Report" action.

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
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('#lib/session.svelte.js', () => ({
	session: {
		status: 'authenticated',
		role: 'seeker',
		user: { id: '0192a3b4-0000-7000-8000-0000000000ad' }
	}
}));
vi.mock('./queries', () => ({
	createReport: () => ({ mutateAsync: vi.fn(async () => ({})) }),
	createViewerOrganizationQuery: () => ({ data: null, isPending: false })
}));

/** Holds every on-demand load back until the test lets it finish or fail. */
const gate = vi.hoisted(() => {
	let pending: Promise<boolean> = Promise.resolve(false);
	let settle: (fail: boolean) => void = () => {};
	return {
		arm() {
			pending = new Promise<boolean>((r) => (settle = r));
		},
		release: (fail: boolean) => settle(fail),
		wait: () => pending
	};
});
vi.mock('#lib/lazy.svelte.js', async (importOriginal) => {
	const real = await importOriginal<typeof import('#lib/lazy.svelte.js')>();
	return {
		...real,
		lazyComponent: <T>(importer: () => Promise<{ default: T }>) =>
			real.lazyComponent(async () => {
				if (await gate.wait()) throw new TypeError('Failed to fetch dynamically imported module');
				return importer();
			})
	};
});

const { default: ReportButton } = await import('./ReportButton.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const TARGET = { type: 'user' as const, id: '0192a3b4-0000-7000-8000-000000000001' };

beforeEach(() => {
	document.body.focus();
	gate.arm();
});

describe('TC-NFR-807 report form loaded on demand', () => {
	it('TC-NFR-807 shows an error with a retry when the form cannot be loaded', async () => {
		render(ReportButton, { props: { target: TARGET } });
		await page.getByTestId('report-open').click();
		const dialog = page.getByTestId('report-dialog');
		await expect.element(dialog).toBeVisible();
		await expect.element(dialog.getByTestId('report-submit')).not.toBeInTheDocument();
		gate.release(true);
		const retry = dialog.getByRole('button', { name: m.state_error_retry() });
		await expect.element(retry).toBeVisible();
		gate.arm();
		await retry.click();
		gate.release(false);
		await expect.element(dialog.getByTestId('report-submit')).toBeVisible();
		await expect.element(retry).not.toBeInTheDocument();
	});

	it('TC-NFR-807 a form arriving after the dialog opened takes focus, and closing returns it', async () => {
		render(ReportButton, { props: { target: TARGET } });
		const action = page.getByTestId('report-open');
		await action.click();
		const dialog = page.getByTestId('report-dialog');
		await expect.element(dialog).toBeVisible();
		gate.release(false);
		await expect.element(dialog.getByTestId('report-reason-spam')).toHaveFocus();
		await userEvent.keyboard('{Escape}');
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.element(action).toHaveFocus();
	});
});
