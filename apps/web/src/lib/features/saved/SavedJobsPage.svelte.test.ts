import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { SavedJobItem } from './types';

// TC-UX-404 (U4, seeker-08, TDD §7.5): the saved jobs keep their page in the URL query.
// TC-UX-407 (U4, seeker-18, ADR-0036 undoToast): removing a saved job hides it at once and
// offers "Urungkan" for 5 s; undo brings it back without calling the server, and the removal is
// sent only when the window ends.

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
vi.mock('#lib/session.svelte.js', () => ({
	session: { status: 'authenticated', role: 'seeker', user: { id: 'u1' } }
}));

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
		{ dismiss: vi.fn(), error: vi.fn(), success: vi.fn(), info: vi.fn() }
	);
	return { toast, calls };
});
vi.mock('svelte-sonner', () => ({ toast: sonner.toast }));

const fx = vi.hoisted(() => {
	const job = (n: number) => ({
		id: `0192a3b4-0000-7000-8000-00000000000${n}`,
		slug: `lowongan-${n}`,
		title: `Lowongan ${n}`,
		organization: { id: 'o1', name: 'PT Contoh', slug: 'pt-contoh', logo_url: null },
		employment_type: 'internship',
		experience_level: 'internship',
		location_city: 'Bandung',
		location_province: null,
		is_remote: false,
		salary_min: null,
		salary_max: null,
		currency: 'IDR',
		application_deadline: null,
		status: 'active',
		posted_at: '2026-11-01T08:00:00Z',
		saved_at: '2026-11-02T08:00:00Z'
	});
	return {
		items: [job(1), job(2)],
		totalPages: 1,
		pages: [] as number[],
		mutateAsync: vi.fn<(v: { jobId: string; save: boolean }) => Promise<null>>(async () => null)
	};
});

vi.mock('./queries', () => ({
	createSavedJobsQuery: (page: () => number) => ({
		get data() {
			fx.pages.push(page());
			return {
				items: fx.items,
				meta: { page: 1, per_page: 20, total: fx.items.length, total_pages: fx.totalPages }
			};
		},
		isPending: false,
		isError: false,
		isPlaceholderData: false,
		error: null,
		refetch: vi.fn()
	}),
	createToggleSaved: () => ({ mutateAsync: fx.mutateAsync, isPending: false })
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: SavedJobsPage } = await import('./SavedJobsPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { discardPendingUndo } = await import('#lib/components/patterns/undo-toast.js');
const { m } = await import('#lib/paraglide/messages.js');

const [first] = fx.items as SavedJobItem[];

function undoToastCall() {
	const call = sonner.calls.findLast((c) => c.options.action);
	if (!call) throw new Error('no undo toast shown');
	return call;
}

function rows() {
	return browser.getByTestId('saved-job');
}

beforeEach(() => {
	nav.goto.mockClear();
	sonner.calls.length = 0;
	fx.pages.length = 0;
	fx.totalPages = 1;
	fx.mutateAsync.mockClear();
	sessionStorage.clear();
});

afterEach(() => {
	discardPendingUndo();
	vi.useRealTimers();
});

describe('TC-UX-404 saved jobs keep their page in the URL', () => {
	it('TC-UX-404 reads the page from the URL', async () => {
		fx.totalPages = 3;
		visit('/seeker/saved?page=2', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await expect.element(browser.getByTestId('saved-jobs')).toBeVisible();
		expect(fx.pages.at(-1)).toBe(2);
	});

	it('TC-UX-404 paging writes ?page as a new history entry', async () => {
		fx.totalPages = 3;
		visit('/seeker/saved', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await browser.getByRole('link', { name: m.common_pager_page({ page: 3 }) }).click();
		const call = nav.goto.mock.calls.at(-1);
		expect(call?.[0]).toContain('page=3');
		expect(call?.[1]).toMatchObject({ replace: false });
		expect(fx.pages.at(-1)).toBe(3);
	});
});

describe('TC-UX-407 removing a saved job can be undone', () => {
	it('TC-UX-407 hides the job at once and offers undo, without calling the server yet', async () => {
		visit('/seeker/saved', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await expect.poll(() => rows().all().length).toBe(2);
		await rows().first().getByTestId('save-job').click();
		await expect.poll(() => rows().all().length).toBe(1);
		await expect.element(browser.getByText(first.title)).not.toBeInTheDocument();
		const call = undoToastCall();
		expect(call.message).toBe(m.saved_removed_toast());
		expect(call.options.action?.label).toBe(m.common_undo());
		expect(fx.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-UX-407 each remove action names its job, so the list has no two alike', async () => {
		visit('/seeker/saved', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await expect.poll(() => rows().all().length).toBe(2);
		await expect
			.element(
				rows()
					.first()
					.getByRole('button', { name: m.saved_unsave_label({ title: first.title }), exact: true })
			)
			.toBeVisible();
	});

	it('TC-UX-407 the remove action shows "Hapus", so its visible label starts its name (WCAG 2.5.3)', async () => {
		visit('/seeker/saved', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await expect.poll(() => rows().all().length).toBe(2);
		const button = rows().first().getByTestId('save-job');
		await expect.element(button).toBeVisible();
		expect(button.element().textContent?.trim()).toBe(m.saved_remove());
		expect(m.saved_unsave_label({ title: first.title }).startsWith(m.saved_remove())).toBe(true);
	});

	it('TC-UX-407 undo restores the job and never removes it', async () => {
		visit('/seeker/saved', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await rows().first().getByTestId('save-job').click();
		await expect.poll(() => rows().all().length).toBe(1);
		undoToastCall().options.action?.onClick(new MouseEvent('click'));
		await expect.poll(() => rows().all().length).toBe(2);
		await expect.element(browser.getByText(first.title)).toBeVisible();
		expect(fx.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-UX-407 the removal is sent when the undo window ends', async () => {
		vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
		visit('/seeker/saved', '/seeker/saved');
		render(Providers, { props: { component: SavedJobsPage, props: {} } });
		await rows().first().getByTestId('save-job').click();
		expect(fx.mutateAsync).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(5000);
		expect(fx.mutateAsync).toHaveBeenCalledWith({ jobId: first.id, save: false });
	});

	it('TC-UX-407 the last saved job shows the empty state while it can still be undone', async () => {
		fx.items.splice(1);
		try {
			visit('/seeker/saved', '/seeker/saved');
			render(Providers, { props: { component: SavedJobsPage, props: {} } });
			await rows().first().getByTestId('save-job').click();
			await expect.element(browser.getByText(m.saved_jobs_empty_title())).toBeVisible();
		} finally {
			fx.items.push({
				...fx.items[0],
				id: '0192a3b4-0000-7000-8000-000000000002',
				title: 'Lowongan 2',
				slug: 'lowongan-2'
			});
		}
	});
});
