import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { TalentCandidate } from './types';

// TC-UX-507 (U5, employer-13, design doc §C U5): one "Terapkan" model for the talent pool
// filters. Below 1024px (lg) the panel is a bottom sheet opened from a "Filter" button that
// counts the active filters; at lg and up it is a side panel. Edits are a draft: nothing reaches
// the URL until "Terapkan" (or the keyword search) applies them; "Hapus semua filter" clears the
// draft (the side panel applies it at once, the sheet waits for "Terapkan"); leaving the sheet
// drops its edits. Candidate cards carry visible actions and no overlay button over the content.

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

const fx = vi.hoisted(() => ({
	items: [
		{
			user_id: '0192a3b4-0000-7000-8000-000000000101',
			full_name: 'Siti Rahma',
			headline: 'Analis data junior',
			avatar_url: null,
			location_city: 'Jakarta Selatan',
			profile_completeness: 80,
			ats_score: 78,
			skills: [{ skill_id: 's1', name: 'SQL', level: 'intermediate', verified: true }]
		}
	],
	refetch: vi.fn()
}));

vi.mock('./queries', () => ({
	createTalentSearchQuery: () => ({
		data: {
			items: fx.items as unknown as TalentCandidate[],
			meta: { page: 1, per_page: 20, total: 1, total_pages: 1 }
		},
		isPending: false,
		isError: false,
		isFetching: false,
		isPlaceholderData: false,
		error: null,
		refetch: fx.refetch
	}),
	createOpenJobsQuery: () => ({
		data: [],
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	createInvite: () => ({ mutateAsync: vi.fn(), isPending: false })
}));
vi.mock('#lib/features/organization/queries.js', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createMyOrganizationQuery: () => ({
		data: { id: 'o1', type: 'company', my_role: 'owner', name: 'PT Contoh' },
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));
vi.mock('#lib/features/profile/queries.js', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createSkillSearch: () => ({ data: [], isPending: false, isError: false })
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: TalentSearchPage } = await import('./TalentSearchPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

function lastQuery(): Record<string, string> {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return Object.fromEntries(new URL(call[0], 'http://localhost').searchParams);
}

function open(query = '') {
	visit(`/employer/talent${query}`, '/employer/talent');
	render(Providers, { props: { component: TalentSearchPage, props: {} } });
}

const sheet = () => browser.getByRole('dialog', { name: m.talent_filters() });

beforeEach(() => {
	nav.goto.mockClear();
	fx.refetch.mockClear();
	sessionStorage.clear();
});

describe('TC-UX-507 talent filters below lg: a sheet', () => {
	beforeEach(async () => {
		await browser.viewport(800, 900);
	});

	it('TC-UX-507 hides the panel behind a trigger that counts the applied filters', async () => {
		open('?q=siti&city=Bandung&type=internship');
		const trigger = browser.getByTestId('talent-filter-trigger');
		await expect.element(trigger).toBeVisible();
		await expect.element(trigger).toHaveAttribute('aria-haspopup', 'dialog');
		// The keyword is not a panel filter: two filters are applied.
		await expect.element(browser.getByTestId('talent-filter-count')).toHaveTextContent('2');
		expect(browser.getByTestId('talent-city').elements()).toHaveLength(0);
		expect(
			browser.getByRole('complementary', { name: m.talent_filters() }).elements()
		).toHaveLength(0);
		// The keyword search stays on the page.
		await expect.element(browser.getByTestId('talent-q')).toBeVisible();
		await expect.element(browser.getByTestId('talent-apply')).toBeVisible();
	});

	it('TC-UX-507 has no count badge without filters', async () => {
		open('?q=siti');
		await expect.element(browser.getByTestId('talent-filter-trigger')).toBeVisible();
		expect(browser.getByTestId('talent-filter-count').elements()).toHaveLength(0);
	});

	it('TC-UX-507 applies the sheet edits only on "Terapkan"', async () => {
		open('?q=siti&city=Bandung');
		await browser.getByTestId('talent-filter-trigger').click();
		await expect.element(sheet()).toBeVisible();
		const city = sheet().getByTestId('talent-city');
		await expect.element(city).toHaveValue('Bandung');
		await city.fill('Jakarta Selatan');
		await sheet().getByTestId('talent-employment').selectOptions('internship');
		expect(nav.goto).not.toHaveBeenCalled();

		await sheet().getByTestId('talent-filters-apply').click();
		expect(lastQuery()).toEqual({ q: 'siti', city: 'Jakarta Selatan', type: 'internship' });
		await expect.element(sheet()).not.toBeInTheDocument();
		await expect.element(browser.getByTestId('talent-filter-count')).toHaveTextContent('2');
	});

	it('TC-UX-507 "Hapus semua filter" clears the draft and waits for "Terapkan"', async () => {
		open('?q=siti&city=Bandung&min_ats=70');
		await browser.getByTestId('talent-filter-trigger').click();
		await sheet().getByTestId('talent-reset').click();
		await expect.element(sheet().getByTestId('talent-city')).toHaveValue('');
		await expect.element(sheet().getByTestId('talent-min-ats')).toHaveValue(null);
		expect(nav.goto).not.toHaveBeenCalled();

		await sheet().getByTestId('talent-filters-apply').click();
		// The keyword is kept; every panel filter is gone.
		expect(lastQuery()).toEqual({ q: 'siti' });
	});

	it('TC-UX-507 leaving the sheet without applying drops its edits', async () => {
		open('?city=Bandung');
		await browser.getByTestId('talent-filter-trigger').click();
		await sheet().getByTestId('talent-city').fill('Surabaya');
		await userEvent.keyboard('{Escape}');
		await expect.element(sheet()).not.toBeInTheDocument();
		expect(nav.goto).not.toHaveBeenCalled();

		await browser.getByTestId('talent-filter-trigger').click();
		await expect.element(sheet().getByTestId('talent-city')).toHaveValue('Bandung');
	});

	it('TC-UX-507 an invalid minimum score blocks "Terapkan" with an inline error', async () => {
		open();
		await browser.getByTestId('talent-filter-trigger').click();
		await sheet().getByTestId('talent-min-ats').fill('150');
		await expect.element(sheet().getByText(m.talent_v_score())).toBeVisible();
		await sheet().getByTestId('talent-filters-apply').click();
		expect(nav.goto).not.toHaveBeenCalled();
		await expect.element(sheet()).toBeVisible();
	});

	it('TC-UX-507 the keyword search keeps the applied filters and starts at page 1', async () => {
		open('?city=Bandung&page=3');
		await browser.getByTestId('talent-q').fill('Siti');
		await browser.getByTestId('talent-apply').click();
		expect(lastQuery()).toEqual({ q: 'Siti', city: 'Bandung' });
	});
});

describe('TC-UX-507 talent filters at lg and up: a side panel', () => {
	beforeEach(async () => {
		await browser.viewport(1280, 900);
	});

	it('TC-UX-507 shows the panel beside the results without a trigger', async () => {
		open('?city=Bandung');
		const panel = browser.getByRole('complementary', { name: m.talent_filters() });
		await expect.element(panel).toBeVisible();
		await expect.element(panel.getByTestId('talent-city')).toHaveValue('Bandung');
		expect(browser.getByTestId('talent-filter-trigger').elements()).toHaveLength(0);
	});

	it('TC-UX-507 choices are a draft too: "Terapkan" applies them', async () => {
		open('?q=siti');
		await browser.getByTestId('talent-level').selectOptions('entry_level');
		await browser.getByTestId('talent-city').fill('Bandung');
		expect(nav.goto).not.toHaveBeenCalled();
		await browser.getByTestId('talent-filters-apply').click();
		expect(lastQuery()).toEqual({ q: 'siti', city: 'Bandung', level: 'entry_level' });
	});

	it('TC-UX-507 the keyword search applies the panel edits with the keyword', async () => {
		open();
		await browser.getByTestId('talent-city').fill('Bandung');
		await browser.getByTestId('talent-q').fill('Siti');
		await browser.getByTestId('talent-apply').click();
		expect(lastQuery()).toEqual({ q: 'Siti', city: 'Bandung' });
	});

	it('TC-UX-507 the same search again refreshes the results', async () => {
		open('?q=siti&city=Bandung');
		await expect.element(browser.getByTestId('talent-q')).toHaveValue('siti');
		await browser.getByTestId('talent-apply').click();
		expect(nav.goto).not.toHaveBeenCalled();
		expect(fx.refetch).toHaveBeenCalledOnce();
	});

	it('TC-UX-507 "Hapus semua filter" in the side panel applies at once and keeps the keyword', async () => {
		open('?q=siti&city=Bandung&type=internship&page=2');
		await browser.getByTestId('talent-reset').click();
		expect(lastQuery()).toEqual({ q: 'siti' });
		await expect.element(browser.getByTestId('talent-city')).toHaveValue('');
	});

	it('TC-UX-507 an invalid minimum score focuses its field instead of searching', async () => {
		open();
		const score = browser.getByTestId('talent-min-ats');
		await score.fill('-5');
		await browser.getByTestId('talent-apply').click();
		expect(nav.goto).not.toHaveBeenCalled();
		await expect.element(score).toHaveFocus();
		await expect.element(score).toHaveAttribute('aria-invalid', 'true');
	});
});

describe('TC-UX-507 candidate cards', () => {
	beforeEach(async () => {
		await browser.viewport(1280, 900);
	});

	it('TC-UX-507 has visible actions and no overlay over the content', async () => {
		open();
		const card = browser.getByTestId('talent-candidate');
		await expect.element(card).toBeVisible();
		await expect
			.element(card.getByRole('link', { name: m.talent_view_profile() }))
			.toHaveAttribute('href', `/employer/talent/${fx.items[0].user_id}`);
		await expect.element(card.getByTestId('talent-invite')).toBeVisible();
		expect(card.element().querySelector('.absolute.inset-0')).toBeNull();
	});

	it('TC-UX-507 a click on the card surface opens the profile; the actions keep their meaning', async () => {
		open();
		const card = browser.getByTestId('talent-candidate');
		await card.getByText('Analis data junior').click();
		expect(nav.goto).toHaveBeenCalledWith(`/employer/talent/${fx.items[0].user_id}`);

		nav.goto.mockClear();
		await card.getByTestId('talent-invite').click();
		await expect.element(browser.getByTestId('invite-dialog')).toBeVisible();
		expect(nav.goto).not.toHaveBeenCalled();
	});
});
