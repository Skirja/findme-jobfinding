import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';

// TC-UX-702 (U7 audit re-run, seeker-12): the evidence picker of the student affiliation form
// speaks the app's language. The browser's own file button ("Choose File" / "No file chosen")
// is hidden; an outline button with the app's text opens the picker, the field's label still
// names the input, and the chosen file's name is shown.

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
vi.mock('./queries', () => ({
	createSubmitAffiliation: () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) }),
	createCampusDirectoryQuery: () => ({
		isPending: false,
		isError: false,
		error: null,
		data: { items: [] },
		refetch: async () => {}
	})
}));

const { default: AffiliationForm } = await import('./AffiliationForm.svelte');
const { m } = await import('#lib/paraglide/messages.js');

afterEach(() => {
	document.body.innerHTML = '';
});

describe('TC-UX-702 affiliation evidence picker', () => {
	it('TC-UX-702 hides the native file button and shows the app-language picker and file name', async () => {
		await page.viewport(1280, 900);
		const screen = await render(AffiliationForm);
		const input = screen.container.querySelector<HTMLInputElement>('input[type="file"]')!;
		const box = input.getBoundingClientRect();
		expect(box.width).toBeLessThanOrEqual(1);
		expect(box.height).toBeLessThanOrEqual(1);

		await expect
			.element(screen.getByLabelText(m.campus_field_evidence(), { exact: false }))
			.toBe(input);
		await expect.element(screen.getByText(m.campus_evidence_pick())).toBeVisible();

		const file = new File(['%PDF-1.4'], 'ktm-saya.pdf', { type: 'application/pdf' });
		await userEvent.upload(input, file);
		await expect.element(screen.getByText('ktm-saya.pdf')).toBeVisible();
	});
});
