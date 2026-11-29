import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { TalentCandidate, TalentFilter } from './types';

// TC-UX-503 (U5, H-02, employer-03, TDD §7.5), talent part: the talent pool keeps its keyword,
// filters and page in the URL query, so a reload, a shared link and the back button restore the
// search; an invalid value reads as no filter. The candidate profile goes back to the filtered
// list it came from (`backHref`).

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

const fx = vi.hoisted(() => {
	const candidate = (n: number) => ({
		user_id: `0192a3b4-0000-7000-8000-00000000010${n}`,
		full_name: `Kandidat ${n}`,
		headline: 'Analis data',
		avatar_url: null,
		location_city: 'Bandung',
		profile_completeness: 80,
		ats_score: 70 + n,
		skills: []
	});
	return {
		items: [candidate(1), candidate(2)],
		empty: { value: false },
		profile: { value: undefined as unknown },
		filters: [] as unknown[],
		refetch: vi.fn()
	};
});

vi.mock('./queries', () => ({
	createTalentSearchQuery: (filter: () => unknown) => ({
		get data() {
			fx.filters.push(filter());
			return {
				items: (fx.empty.value ? [] : fx.items) as unknown as TalentCandidate[],
				meta: { page: 2, per_page: 20, total: 42, total_pages: 3 }
			};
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
	createSkillSearch: () => ({ data: [], isPending: false, isError: false }),
	createSeekerProfileQuery: () => ({
		data: fx.profile.value,
		isPending: fx.profile.value === undefined,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: TalentSearchPage } = await import('./TalentSearchPage.svelte');
const { default: CandidateProfilePage } = await import('./CandidateProfilePage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');
const { activeFilterCount, filterFromUrl, talentParams, urlPatch } = await import('./url');
const { emptyFilter } = await import('./params');
const { parseParams, withParams } = await import('#lib/url-state.svelte.js');

const SKILL = '0192a3b4-0000-7000-8000-0000000000a1';
const BADGE = '0192a3b4-0000-7000-8000-0000000000b2';

function read(query: string): TalentFilter {
	return filterFromUrl(parseParams(talentParams, new URLSearchParams(query)));
}

function lastFilter(): TalentFilter {
	return fx.filters.at(-1) as TalentFilter;
}

function lastQuery(): URLSearchParams {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return new URL(call[0], 'http://localhost').searchParams;
}

beforeEach(async () => {
	nav.goto.mockClear();
	fx.filters.length = 0;
	fx.refetch.mockClear();
	fx.empty.value = false;
	fx.profile.value = undefined;
	sessionStorage.clear();
	await browser.viewport(1280, 900);
});

describe('TC-UX-503 talent pool params', () => {
	it('TC-UX-503 reads every filter of the contract from the query', () => {
		expect(
			read(
				`q=budi&city=Bandung&min_ats=70&type=internship&level=entry_level&skill=${SKILL}&skill_name=Svelte&badge=${BADGE}&badge_name=Go&page=2`
			)
		).toEqual({
			q: 'budi',
			city: 'Bandung',
			minAtsScore: 70,
			employmentType: 'internship',
			experienceLevel: 'entry_level',
			skill: { id: SKILL, name: 'Svelte' },
			badgeSkill: { id: BADGE, name: 'Go' },
			page: 2
		});
	});

	it('TC-UX-503 reads a missing or invalid value as no filter', () => {
		expect(read('')).toEqual(emptyFilter());
		expect(
			read(
				`min_ats=101&type=boss&level=senior&skill=not-a-uuid&skill_name=Svelte&badge=${BADGE}&page=0`
			)
		).toEqual(emptyFilter());
		expect(read('min_ats=7.5').minAtsScore).toBeNull();
		expect(read('min_ats=0').minAtsScore).toBe(0);
		expect(read(`q=${'x'.repeat(101)}`).q).toBe('');
	});

	it('TC-UX-503 writes only the set filters, trimmed, and drops the first page', () => {
		const url = new URL('http://localhost/employer/talent?keep=1');
		const written = withParams(
			talentParams,
			url,
			urlPatch({
				...emptyFilter(),
				q: '  budi ',
				city: ' Bandung ',
				minAtsScore: 0,
				skill: { id: SKILL, name: 'Svelte' }
			})
		);
		expect(Object.fromEntries(written.searchParams)).toEqual({
			keep: '1',
			q: 'budi',
			city: 'Bandung',
			min_ats: '0',
			skill: SKILL,
			skill_name: 'Svelte'
		});
		const cleared = withParams(talentParams, written, urlPatch(emptyFilter()));
		expect(cleared.search).toBe('?keep=1');
	});

	it('TC-UX-503 counts the panel filters, not the keyword or the page', () => {
		expect(activeFilterCount(emptyFilter())).toBe(0);
		expect(activeFilterCount({ ...emptyFilter(), q: 'budi', page: 3 })).toBe(0);
		expect(
			activeFilterCount({
				...emptyFilter(),
				city: 'Bandung',
				minAtsScore: 0,
				employmentType: 'internship',
				experienceLevel: 'entry_level',
				skill: { id: SKILL, name: 'Svelte' },
				badgeSkill: { id: BADGE, name: 'Go' }
			})
		).toBe(6);
		expect(activeFilterCount({ ...emptyFilter(), city: '   ' })).toBe(0);
	});
});

describe('TC-UX-503 talent pool page state', () => {
	it('TC-UX-503 searches with the filters and page of the URL', async () => {
		visit(
			`/employer/talent?q=budi&city=Bandung&type=internship&skill=${SKILL}&skill_name=Svelte&page=2`,
			'/employer/talent'
		);
		render(Providers, { props: { component: TalentSearchPage, props: {} } });
		await expect.element(browser.getByTestId('talent-q')).toHaveValue('budi');
		expect(lastFilter()).toEqual({
			...emptyFilter(),
			q: 'budi',
			city: 'Bandung',
			employmentType: 'internship',
			skill: { id: SKILL, name: 'Svelte' },
			page: 2
		});
		await expect.element(browser.getByTestId('talent-city')).toHaveValue('Bandung');
		await expect
			.element(
				browser.getByRole('button', { name: m.talent_filter_skill_remove({ skill: 'Svelte' }) })
			)
			.toBeVisible();
	});

	it('TC-UX-503 writes the page to the URL and pages are links', async () => {
		visit('/employer/talent?city=Bandung&page=2', '/employer/talent');
		render(Providers, { props: { component: TalentSearchPage, props: {} } });
		const next = browser.getByRole('link', { name: m.common_pager_page({ page: 3 }) });
		await expect.element(next).toHaveAttribute('href', expect.stringContaining('page=3'));
		await next.click();
		expect(Object.fromEntries(lastQuery())).toEqual({ city: 'Bandung', page: '3' });
		expect(lastFilter().page).toBe(3);
		expect(lastFilter().city).toBe('Bandung');
	});

	it('TC-UX-503 a new search starts at the first page', async () => {
		visit('/employer/talent?city=Bandung&page=2', '/employer/talent');
		render(Providers, { props: { component: TalentSearchPage, props: {} } });
		await browser.getByTestId('talent-q').fill('siti');
		await browser.getByTestId('talent-apply').click();
		expect(Object.fromEntries(lastQuery())).toEqual({ q: 'siti', city: 'Bandung' });
	});

	it('TC-UX-503 a URL change that keeps the keyword keeps what is typed in the search box', async () => {
		visit('/employer/talent?city=Bandung', '/employer/talent');
		render(Providers, { props: { component: TalentSearchPage, props: {} } });
		await browser.getByTestId('talent-q').fill('siti');
		// A reset of the panel lands while the keyword is being typed: the URL loses the city, the
		// keyword in the URL stays empty, and the typed keyword is not applied yet.
		visit('/employer/talent', '/employer/talent');
		await expect.element(browser.getByTestId('talent-city')).toHaveValue('');
		await expect.element(browser.getByTestId('talent-q')).toHaveValue('siti');
		await browser.getByTestId('talent-apply').click();
		expect(Object.fromEntries(lastQuery())).toEqual({ q: 'siti' });
	});

	it('TC-UX-503 the candidate profile goes back to the filtered list', async () => {
		visit('/employer/talent?city=Bandung&page=2', '/employer/talent');
		const list = render(Providers, { props: { component: TalentSearchPage, props: {} } });
		await expect.element(browser.getByTestId('talent-q')).toBeInTheDocument();
		list.unmount();

		const id = fx.items[0].user_id;
		visit(`/employer/talent/${id}`, '/employer/talent/[user_id]');
		render(Providers, { props: { component: CandidateProfilePage, props: { userId: id } } });
		await expect
			.element(browser.getByRole('link', { name: m.talent_back() }))
			.toHaveAttribute('href', '/employer/talent?city=Bandung&page=2');
	});

	it('TC-UX-701 "Undang melamar" sits in the top row with the back link, not alone', async () => {
		const id = fx.items[0].user_id;
		fx.profile.value = {
			user_id: id,
			full_name: 'Kandidat 1',
			headline: null,
			bio: null,
			location_city: null,
			avatar_url: null,
			verified_campuses: [],
			skills: [],
			skill_badges: [],
			experiences: [],
			educations: [],
			portfolios: []
		};
		visit(`/employer/talent/${id}`, '/employer/talent/[user_id]');
		render(Providers, { props: { component: CandidateProfilePage, props: { userId: id } } });
		const invite = browser.getByTestId('talent-profile-invite');
		await expect.element(invite).toBeVisible();
		const back = browser.getByTestId('talent-profile-back').element();
		expect(invite.element().parentElement).toBe(back.parentElement);
	});

	it('TC-UX-503 a page past the end offers the first page with the same filters', async () => {
		fx.empty.value = true;
		visit('/employer/talent?city=Bandung&page=5', '/employer/talent');
		render(Providers, { props: { component: TalentSearchPage, props: {} } });
		await expect.element(browser.getByText(m.talent_page_out_title())).toBeVisible();
		await expect
			.element(browser.getByRole('link', { name: m.talent_first_page() }))
			.toHaveAttribute('href', '/employer/talent?city=Bandung');
	});
});
