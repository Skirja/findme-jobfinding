import { tick } from 'svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-NFR-302 (U3, NFR-302, ADR-0030 §10): the report form is loaded when the reporter points
// at or focuses the "Report" action (NFR-107), so it is usually ready before the dialog opens.
// The dialog then moves focus to the form's first control, and closing it (Escape, Cancel)
// puts focus back on the "Report" action (WCAG 2.4.3).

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

const { default: ReportButton } = await import('./ReportButton.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const TARGET = { type: 'user' as const, id: '0192a3b4-0000-7000-8000-000000000001' };

/** Lets the on-demand form, already fetched by pointing at or focusing the action, mount. */
async function formLoaded() {
	await import('./ReportForm.svelte');
	await new Promise((r) => setTimeout(r, 0));
	await tick();
}

/** Focus is on one of the report form's controls (the dialog picks the first one it can tab to). */
async function focusInForm() {
	await expect
		.poll(() =>
			document.querySelector('[data-testid="report-dialog"] form')?.contains(document.activeElement)
		)
		.toBe(true);
}

beforeEach(() => {
	document.body.focus();
});

describe('TC-NFR-302 report dialog focus with the form loaded ahead', () => {
	it('TC-NFR-302 Escape puts focus back on the action opened with the keyboard', async () => {
		render(ReportButton, { props: { target: TARGET } });
		const action = page.getByTestId('report-open');
		(action.element() as HTMLElement).focus();
		await formLoaded();
		await userEvent.keyboard('{Enter}');
		const dialog = page.getByTestId('report-dialog');
		await expect.element(dialog).toBeVisible();
		await focusInForm();
		await userEvent.keyboard('{Escape}');
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.element(action).toHaveFocus();
	});

	it('TC-NFR-302 Cancel puts focus back on the action opened with the mouse', async () => {
		render(ReportButton, { props: { target: TARGET } });
		const action = page.getByTestId('report-open');
		await action.hover();
		await formLoaded();
		await action.click();
		const dialog = page.getByTestId('report-dialog');
		await expect.element(dialog).toBeVisible();
		await focusInForm();
		await dialog.getByRole('button', { name: m.report_cancel() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.element(action).toHaveFocus();
	});

	it('TC-NFR-302 the close button puts focus back on the action', async () => {
		render(ReportButton, { props: { target: TARGET } });
		const action = page.getByTestId('report-open');
		await action.hover();
		await formLoaded();
		await action.click();
		const dialog = page.getByTestId('report-dialog');
		await expect.element(dialog).toBeVisible();
		await focusInForm();
		await dialog.getByRole('button', { name: m.common_close() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.element(action).toHaveFocus();
	});
});

// public-16 (U7): no reason is preselected, so the radio group must still be reachable with Tab:
// exactly one reason radio is in the tab order (the first one) until the reporter picks one,
// and Shift+Tab from the details field lands on it.
describe('public-16 report reasons are reachable by keyboard with nothing chosen', () => {
	it('public-16 the first reason radio is tabbable and Shift+Tab from details reaches it', async () => {
		render(ReportButton, { props: { target: TARGET } });
		const action = page.getByTestId('report-open');
		await action.hover();
		await formLoaded();
		await action.click();
		await expect.element(page.getByTestId('report-dialog')).toBeVisible();
		await focusInForm();
		const radios = () => [...document.querySelectorAll<HTMLElement>('[role="radio"]')];
		await expect.poll(() => radios().length).toBeGreaterThan(1);
		expect(radios().every((r) => r.getAttribute('aria-checked') === 'false')).toBe(true);
		await expect
			.poll(() => radios().filter((r) => r.getAttribute('tabindex') === '0').length)
			.toBe(1);
		expect(radios()[0].getAttribute('tabindex')).toBe('0');

		(page.getByTestId('report-description').element() as HTMLElement).focus();
		await userEvent.keyboard('{Shift>}{Tab}{/Shift}');
		expect(document.activeElement?.getAttribute('role')).toBe('radio');
		expect(document.activeElement).toBe(radios()[0]);
	});
});

// public-16 (U7 review): once a reason other than the first is chosen, the group still has a
// single tab stop, the checked reason, and Shift+Tab from details leaves the group in one step.
describe('public-16 report reasons keep one tab stop after a choice', () => {
	it('public-16 choosing the third reason leaves exactly one tab stop, the checked one', async () => {
		render(ReportButton, { props: { target: TARGET } });
		const action = page.getByTestId('report-open');
		await action.hover();
		await formLoaded();
		await action.click();
		await expect.element(page.getByTestId('report-dialog')).toBeVisible();
		await focusInForm();
		const radios = () => [...document.querySelectorAll<HTMLElement>('[role="radio"]')];
		await expect
			.poll(() => radios().filter((r) => r.getAttribute('tabindex') === '0').length)
			.toBe(1);

		await page.getByTestId('report-reason-fraud').click();
		await expect
			.element(page.getByTestId('report-reason-fraud'))
			.toHaveAttribute('aria-checked', 'true');
		await expect
			.poll(() => radios().filter((r) => r.getAttribute('tabindex') === '0').length)
			.toBe(1);
		const stops = radios().filter((r) => r.getAttribute('tabindex') === '0');
		expect(stops[0]).toBe(page.getByTestId('report-reason-fraud').element());

		(page.getByTestId('report-description').element() as HTMLElement).focus();
		await userEvent.keyboard('{Shift>}{Tab}{/Shift}');
		expect(document.activeElement).toBe(page.getByTestId('report-reason-fraud').element());
		await userEvent.keyboard('{Shift>}{Tab}{/Shift}');
		expect(document.activeElement?.getAttribute('role')).not.toBe('radio');
	});
});
