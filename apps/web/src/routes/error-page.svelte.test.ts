import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-UX-307 (U3, T15, design-system-10, design doc §B.15): the 404 and 500 pages are whole
// pages. Each has one h1, a decorative illustration hidden from assistive technology, and
// useful exits: home, search jobs, and back to the previous page.

vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return { page: fixture.fakePage };
});
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { default: ErrorPage } = await import('./+error.svelte');
const { m } = await import('#lib/paraglide/messages.js');

beforeEach(() => {
	fakePage.status = 200;
});

/** The page's exits: links by name and href, the back button by name. */
async function expectExits() {
	await expect
		.element(page.getByRole('link', { name: m.error_page_home() }))
		.toHaveAttribute('href', '/');
	await expect
		.element(page.getByRole('link', { name: m.error_page_search_jobs() }))
		.toHaveAttribute('href', '/jobs');
	await expect.element(page.getByRole('button', { name: m.error_page_back() })).toBeVisible();
}

describe('TC-UX-307 404 and 500 pages', () => {
	it('TC-UX-307 404 has an h1, an aria-hidden illustration and home/search/back exits', async () => {
		fakePage.status = 404;
		const view = render(ErrorPage);
		await expect
			.element(page.getByRole('heading', { level: 1, name: m.state_not_found_title() }))
			.toBeVisible();
		expect(view.container.querySelectorAll('h1')).toHaveLength(1);
		const art = view.container.querySelector('svg[data-illustration]');
		expect(art?.getAttribute('aria-hidden')).toBe('true');
		await expectExits();
	});

	it('TC-UX-307 500 has an h1, an aria-hidden illustration, retry and home/search/back exits', async () => {
		fakePage.status = 500;
		const view = render(ErrorPage);
		await expect
			.element(page.getByRole('heading', { level: 1, name: m.state_error_title() }))
			.toBeVisible();
		expect(view.container.querySelectorAll('h1')).toHaveLength(1);
		const art = view.container.querySelector('svg[data-illustration]');
		expect(art?.getAttribute('aria-hidden')).toBe('true');
		await expect.element(page.getByRole('button', { name: m.state_error_retry() })).toBeVisible();
		await expectExits();
	});

	it('TC-UX-307 back returns to the previous page', async () => {
		fakePage.status = 404;
		const length = vi.spyOn(History.prototype, 'length', 'get').mockReturnValue(3);
		const back = vi.spyOn(history, 'back').mockImplementation(() => {});
		render(ErrorPage);
		await page.getByRole('button', { name: m.error_page_back() }).click();
		expect(back).toHaveBeenCalledTimes(1);
		back.mockRestore();
		length.mockRestore();
	});
});
