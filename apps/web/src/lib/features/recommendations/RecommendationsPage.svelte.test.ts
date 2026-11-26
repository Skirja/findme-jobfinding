import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { Recommendation } from './types';

// TC-UX-407 (U4, seeker-18, ADR-0036 undoToast): hiding a recommendation takes it off the list
// at once and offers "Urungkan" for 5 s; undo brings it back without calling the server, and the
// dismissal (FR-605) is sent only when the window ends. The minimum score stays in the URL.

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

type ToastOptions = {
	id?: string | number;
	duration?: number;
	action?: { label: string; onClick: (e: MouseEvent) => void };
	onDismiss?: () => void;
	onAutoClose?: () => void;
};

const nav = vi.hoisted(() => ({ goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>() }));
const sonner = vi.hoisted(() => {
	const calls: { message: string; options: ToastOptions }[] = [];
	let next = 0;
	const toast = Object.assign(
		vi.fn((message: string, options: ToastOptions = {}) => {
			calls.push({ message, options });
			return options.id ?? ++next;
		}),
		{ dismiss: vi.fn(), error: vi.fn(), success: vi.fn() }
	);
	return { toast, calls };
});
vi.mock('svelte-sonner', () => ({ toast: sonner.toast }));

const fx = vi.hoisted(() => {
	const rec = (n: number, score: number) => ({
		id: `0192a3b4-0000-7000-8000-0000000000r${n}`,
		match_score: score,
		match_reasons: ['Keahlian cocok'],
		matched_skills: ['Go'],
		gap_skills: [],
		generated_at: '2026-11-20T08:00:00Z',
		job: {
			id: `0192a3b4-0000-7000-8000-00000000000${n}`,
			slug: `lowongan-${n}`,
			title: `Lowongan ${n}`,
			organization: {
				id: 'o1',
				name: 'PT Contoh',
				slug: 'pt-contoh',
				logo_url: null,
				verified: false,
				type: 'company'
			},
			employment_type: 'internship',
			experience_level: 'internship',
			location_city: null,
			location_province: null,
			is_remote: true,
			salary_min: null,
			salary_max: null,
			status: 'active',
			visibility: 'public'
		}
	});
	return {
		items: [rec(1, 82), rec(2, 64)],
		queries: [] as unknown[],
		mutateAsync: vi.fn<(r: unknown) => Promise<void>>(async () => {})
	};
});

vi.mock('./queries', () => ({
	createRecommendationsQuery: (query: () => unknown) => ({
		get data() {
			fx.queries.push(query());
			return {
				pages: [{ items: fx.items, meta: { next_cursor: null, has_more: false, limit: 10 } }]
			};
		},
		isPending: false,
		isError: false,
		error: null,
		hasNextPage: false,
		isFetchingNextPage: false,
		refetch: vi.fn(),
		fetchNextPage: vi.fn()
	}),
	createDismissRecommendation: () => ({ mutateAsync: fx.mutateAsync, isPending: false }),
	createJobSkillGapQuery: () => ({ data: undefined, isPending: true, isError: false })
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: RecommendationsPage } = await import('./RecommendationsPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { discardPendingUndo } = await import('#lib/components/patterns/undo-toast.js');
const { m } = await import('#lib/paraglide/messages.js');

const [first] = fx.items as unknown as Recommendation[];

function undoToastCall() {
	const call = sonner.calls.findLast((c) => c.options.action);
	if (!call) throw new Error('no undo toast shown');
	return call;
}

function cards() {
	return browser.getByTestId('rec-card');
}

beforeEach(() => {
	nav.goto.mockClear();
	sonner.calls.length = 0;
	fx.queries.length = 0;
	fx.mutateAsync.mockClear();
	visit('/seeker/recommendations', '/seeker/recommendations');
});

afterEach(() => {
	discardPendingUndo();
	vi.useRealTimers();
});

describe('TC-UX-407 hiding a recommendation can be undone', () => {
	it('TC-UX-407 hides the card at once and offers undo, without calling the server yet', async () => {
		render(Providers, { props: { component: RecommendationsPage, props: {} } });
		await expect.poll(() => cards().all().length).toBe(2);
		await cards().first().getByTestId('rec-dismiss').click();
		await expect.poll(() => cards().all().length).toBe(1);
		const call = undoToastCall();
		expect(call.message).toBe(m.rec_hidden());
		expect(call.options.action?.label).toBe(m.common_undo());
		expect(fx.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-UX-407 focus moves to the next card instead of the page body', async () => {
		render(Providers, { props: { component: RecommendationsPage, props: {} } });
		await cards().first().getByTestId('rec-dismiss').click();
		await expect.poll(() => cards().all().length).toBe(1);
		await expect.poll(() => document.activeElement?.textContent?.trim()).toBe('Lowongan 2');
	});

	it('TC-UX-407 undo restores the card and never dismisses it', async () => {
		render(Providers, { props: { component: RecommendationsPage, props: {} } });
		await cards().first().getByTestId('rec-dismiss').click();
		await expect.poll(() => cards().all().length).toBe(1);
		undoToastCall().options.action?.onClick(new MouseEvent('click'));
		await expect.poll(() => cards().all().length).toBe(2);
		await expect.element(browser.getByText(first.job.title)).toBeVisible();
		expect(fx.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-UX-407 the dismissal is sent when the undo window ends', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
		render(Providers, { props: { component: RecommendationsPage, props: {} } });
		await cards().first().getByTestId('rec-dismiss').click();
		expect(fx.mutateAsync).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(5000);
		expect(fx.mutateAsync).toHaveBeenCalledTimes(1);
		expect(fx.mutateAsync.mock.calls[0][0]).toMatchObject({ id: first.id });
	});
});

describe('TC-UX-404 the minimum score lives in the URL', () => {
	it('TC-UX-404 reads ?min_score and writes a new one', async () => {
		visit('/seeker/recommendations?min_score=0', '/seeker/recommendations');
		render(Providers, { props: { component: RecommendationsPage, props: {} } });
		await expect.poll(() => cards().all().length).toBe(2);
		expect(fx.queries.at(-1)).toMatchObject({ min_score: 0 });
		await browser
			.getByTestId('rec-min-score')
			.getByRole('button', { name: m.rec_min_score_option({ score: 70 }) })
			.click();
		expect(nav.goto.mock.calls.at(-1)?.[0]).toContain('min_score=70');
		expect(fx.queries.at(-1)).toMatchObject({ min_score: 70 });
	});
});
