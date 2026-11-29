import { afterEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../routes/layout.css';
import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
import { visit } from '#lib/components/shell/app-shell.testing.svelte.js';

// TC-UX-104 (U7, T7, design-system-07): the feature controls that do not go through a primitive
// offer a 44 px touch target in the compact window class too: the native select every feature
// now uses, the admin billing pill links and the blog category chips.

vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});

vi.mock('$app/navigation', () => ({
	goto: vi.fn(async () => {}),
	beforeNavigate: vi.fn(),
	afterNavigate: vi.fn(),
	onNavigate: vi.fn(),
	invalidate: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn()
}));

const { default: BillingNav } = await import('./admin/BillingNav.svelte');
const { default: BlogIndexPage } = await import('./blog/BlogIndexPage.svelte');
const { default: Host } = await import('./cms/Host.testing.svelte');

const COMPACT = { width: 375, height: 812 };
const TARGET = 44;

afterEach(async () => {
	await browser.viewport(1280, 800);
});

describe('TC-UX-104 feature controls at 375px', () => {
	it('TC-UX-104 NativeSelect is at least 44px tall', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		const { container } = await render(NativeSelect, {
			props: {
				'aria-label': 'Status',
				options: [
					{ value: 'a', label: 'A' },
					{ value: 'b', label: 'B' }
				]
			}
		});
		const select = container.querySelector('select')!;
		expect(select.getBoundingClientRect().height).toBeGreaterThanOrEqual(TARGET);
	});

	it('TC-UX-104 admin billing nav links are at least 44px tall', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/admin/billing', '/admin/billing');
		const { container } = await render(BillingNav);
		const links = [...container.querySelectorAll('a')];
		expect(links.length).toBe(3);
		for (const a of links) expect(a.getBoundingClientRect().height).toBeGreaterThanOrEqual(TARGET);
	});

	it('TC-UX-104 blog category chips are at least 44px tall', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/blog', '/(public)/blog');
		const { container } = await render(Host, {
			props: { component: BlogIndexPage, props: { params: { category: null, page: 1 } } }
		});
		const chips = [...container.querySelectorAll<HTMLElement>('[data-testid^="blog-chip-"]')];
		expect(chips.length).toBeGreaterThan(1);
		for (const a of chips) expect(a.getBoundingClientRect().height).toBeGreaterThanOrEqual(TARGET);
	});
});
