import { afterEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';

// TC-UX-702 (U7 audit re-run, seeker-07): "Pencarian tersimpan" and "Lowongan tersimpan" are two
// tabs of one section, so they share the page header (PageHeader) and its spacing: the title, the
// subtitle and the tab strip do not move when the seeker switches tabs.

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
	createSavedSearchesQuery: () => ({
		isPending: false,
		isError: false,
		error: null,
		data: [],
		refetch: async () => {}
	}),
	createUpdateSavedSearch: () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) }),
	createDeleteSavedSearch: () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) })
}));

const { default: SavedSearchesPage } = await import('./SavedSearchesPage.svelte');
const { default: PageHeader } = await import('#lib/components/shell/PageHeader.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function host(): HTMLDivElement {
	const el = document.createElement('div');
	el.style.width = '1024px';
	document.body.append(el);
	return el;
}

afterEach(() => {
	document.body.innerHTML = '';
});

describe('TC-UX-702 saved searches header', () => {
	it('TC-UX-702 the title, subtitle and tabs sit where the saved jobs tab puts them', async () => {
		await browser.viewport(1280, 900);
		const page = host();
		render(SavedSearchesPage, { target: page });
		const reference = host();
		render(PageHeader, {
			target: reference,
			props: { title: m.saved_searches_title(), description: m.saved_searches_subtitle() }
		});

		const h1 = page.querySelector('h1')!;
		const refH1 = reference.querySelector('h1')!;
		expect(h1.className).toBe(refH1.className);

		// The saved jobs page: PageHeader, then the tabs one `gap-4` (16 px) below it.
		const nav = page.querySelector('nav')!;
		const navOffset = nav.getBoundingClientRect().top - page.getBoundingClientRect().top;
		const expected = reference.getBoundingClientRect().height + 16;
		expect(Math.round(navOffset)).toBe(Math.round(expected));
	});
});
