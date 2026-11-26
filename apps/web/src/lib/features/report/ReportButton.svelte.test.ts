import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-ADMIN-714 (U3, public-16, ADR-0030 §10): the report dialog never preselects a reason, so
// a report is only sent after the reporter chose one, and its submit button says what it is
// doing while the report is sent.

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
vi.mock('$app/forms', async (importOriginal) => ({
	...(await importOriginal<object>()),
	applyAction: async (result: { type: string; status?: number; data?: unknown }) => {
		const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
		if (result.type !== 'success' && result.type !== 'failure') return;
		Object.assign(fakePage, {
			form: Object.freeze(result.data ?? null),
			status: result.status ?? 200
		});
	}
}));
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('#lib/session.svelte.js', () => ({
	session: {
		status: 'authenticated',
		role: 'seeker',
		user: { id: '0192a3b4-0000-7000-8000-0000000000ad' }
	}
}));

const api = vi.hoisted(() => ({
	mutateAsync: vi.fn<(body: unknown) => Promise<unknown>>(async () => ({}))
}));
vi.mock('./queries', () => ({
	createReport: () => api,
	createViewerOrganizationQuery: () => ({ data: null, isPending: false })
}));

const { default: ReportButton } = await import('./ReportButton.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const TARGET = { type: 'user' as const, id: '0192a3b4-0000-7000-8000-000000000001' };

beforeEach(async () => {
	api.mutateAsync.mockReset();
	const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
	Object.assign(fakePage, { form: null, status: 200 });
});

describe('TC-ADMIN-714 report dialog without a default reason', () => {
	it('TC-ADMIN-714 opens with no reason chosen', async () => {
		render(ReportButton, { props: { target: TARGET } });
		await page.getByTestId('report-open').click();
		const dialog = page.getByTestId('report-dialog');
		await expect.element(dialog).toBeVisible();
		for (const reason of ['spam', 'inappropriate', 'fraud', 'other']) {
			await expect
				.element(dialog.getByTestId(`report-reason-${reason}`))
				.toHaveAttribute('aria-checked', 'false');
		}
	});

	it('TC-ADMIN-714 asks for a reason instead of sending one the reporter never chose', async () => {
		render(ReportButton, { props: { target: TARGET } });
		await page.getByTestId('report-open').click();
		const dialog = page.getByTestId('report-dialog');
		await dialog.getByTestId('report-submit').click();
		await expect.element(dialog.getByText(m.report_v_reason())).toBeVisible();
		expect(api.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-ADMIN-714 sends the chosen reason and says "sending" meanwhile', async () => {
		let release: (value: unknown) => void = () => {};
		api.mutateAsync.mockImplementation(() => new Promise((r) => (release = r)));
		render(ReportButton, { props: { target: TARGET } });
		await page.getByTestId('report-open').click();
		const dialog = page.getByTestId('report-dialog');
		await dialog.getByTestId('report-reason-fraud').click();
		await dialog.getByTestId('report-submit').click();
		await expect.element(dialog.getByTestId('report-submit')).toHaveTextContent(m.common_sending());
		expect(api.mutateAsync).toHaveBeenCalledWith({
			target_type: 'user',
			target_id: TARGET.id,
			reason: 'fraud'
		});
		release({});
		await expect.element(page.getByTestId('report-dialog')).not.toBeInTheDocument();
	});

	it('TC-ADMIN-714 a reopened dialog starts again without a reason', async () => {
		api.mutateAsync.mockResolvedValue({});
		render(ReportButton, { props: { target: TARGET } });
		await page.getByTestId('report-open').click();
		await page.getByTestId('report-dialog').getByTestId('report-reason-spam').click();
		await page.getByRole('button', { name: m.report_cancel() }).click();
		await page.getByTestId('report-open').click();
		await expect
			.element(page.getByTestId('report-dialog').getByTestId('report-reason-spam'))
			.toHaveAttribute('aria-checked', 'false');
	});
});
