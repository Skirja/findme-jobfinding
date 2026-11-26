import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-NFR-807 (U3, NFR-107, NFR-304): the apply form is loaded on demand, ahead of the dialog,
// once a seeker can apply. While it loads the dialog shows a loading state; if it cannot be
// loaded the dialog says so and offers a retry, which then shows the form.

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
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn(), info: vi.fn() } }));
vi.mock('#lib/session.svelte.js', () => ({
	session: {
		status: 'authenticated',
		role: 'seeker',
		user: { id: '0192a3b4-0000-7000-8000-0000000000ad' }
	}
}));
vi.mock('./queries', () => ({
	createApply: () => ({ mutateAsync: vi.fn(async () => ({})), isPending: false }),
	createApplicationForJobQuery: () => ({
		data: null,
		isPending: false,
		refetch: vi.fn(async () => ({}))
	})
}));
vi.mock('#lib/features/saved/queries.js', () => ({
	createToggleSaved: () => ({ mutateAsync: vi.fn(async () => ({})), isPending: false })
}));
// The seeker has no resume yet, so the loaded form shows its upload prompt.
vi.mock('#lib/features/profile/queries.js', () => ({
	createResumesQuery: () => ({ isPending: false, isError: false, data: [] })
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

const { default: ApplyPanel } = await import('./ApplyPanel.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const PROPS = {
	jobId: '0192a3b4-0000-7000-8000-000000000331',
	jobTitle: 'Data Analyst Intern',
	open: true,
	saved: false
};

beforeEach(() => {
	gate.arm();
});

describe('TC-NFR-807 apply form loaded on demand', () => {
	it('TC-NFR-807 shows loading, then an error with a retry that brings the form', async () => {
		render(ApplyPanel, { props: PROPS });
		await page.getByTestId('apply-button').click();
		const dialog = page.getByTestId('apply-dialog');
		await expect.element(dialog.getByRole('status')).toBeInTheDocument();
		await expect.element(dialog.getByTestId('apply-no-resume')).not.toBeInTheDocument();
		gate.release(true);
		const retry = dialog.getByRole('button', { name: m.state_error_retry() });
		await expect.element(retry).toBeVisible();
		gate.arm();
		await retry.click();
		gate.release(false);
		await expect.element(dialog.getByTestId('apply-no-resume')).toBeVisible();
		await expect.element(retry).not.toBeInTheDocument();
	});

	it('TC-NFR-807 a form loaded ahead is shown as soon as the dialog opens', async () => {
		render(ApplyPanel, { props: PROPS });
		gate.release(false);
		await page.getByTestId('apply-button').click();
		await expect
			.element(page.getByTestId('apply-dialog').getByTestId('apply-no-resume'))
			.toBeVisible();
	});
});
