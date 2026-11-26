import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { MyApplication, MyApplicationDetail } from './types';

// TC-UX-404 (U4, seeker-08, design doc §B.8, TDD §7.5): the seeker's applications keep their
// status tab, sort, page and (from 1280px) the previewed application in the URL query, so a
// reload, a shared link and the back button restore them; the detail page goes back to the
// filtered list it came from. TC-JOB-335 (seeker-16): the detail timeline marks every stage with
// its own shape and says what happens next for the current status.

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
vi.mock('svelte-sonner', () => ({ toast: Object.assign(vi.fn(), { error: vi.fn() }) }));

const nav = vi.hoisted(() => ({ goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>() }));

const fx = vi.hoisted(() => {
	const org = { id: 'o1', name: 'PT Contoh', slug: 'pt-contoh', logo_url: null };
	const job = (n: number) => ({
		id: `0192a3b4-0000-7000-8000-00000000000${n}`,
		slug: `lowongan-${n}`,
		title: `Lowongan ${n}`,
		status: 'active' as const,
		organization: org
	});
	const items = [
		{
			id: '0192a3b4-0000-7000-8000-0000000000a1',
			job: job(1),
			status: 'interview' as const,
			applied_at: '2026-11-01T08:00:00Z',
			status_updated_at: '2026-11-10T08:00:00Z'
		},
		{
			id: '0192a3b4-0000-7000-8000-0000000000a2',
			job: job(2),
			status: 'submitted' as const,
			applied_at: '2026-11-02T08:00:00Z',
			status_updated_at: '2026-11-02T08:00:00Z'
		}
	];
	return { items, filters: [] as unknown[], detailStatus: { value: 'interview' as string } };
});

vi.mock('./queries', () => ({
	createMyApplicationsQuery: (filter: () => unknown) => ({
		get data() {
			fx.filters.push(filter());
			return { items: fx.items, meta: { page: 1, per_page: 10, total: 2, total_pages: 3 } };
		},
		isPending: false,
		isError: false,
		isPlaceholderData: false,
		error: null,
		refetch: vi.fn()
	}),
	createMyApplicationQuery: (id: () => string) => ({
		get data(): MyApplicationDetail | undefined {
			const base = fx.items.find((a) => a.id === id());
			if (!base) return undefined;
			return {
				...base,
				status: fx.detailStatus.value as MyApplicationDetail['status'],
				cover_letter: 'Saya tertarik.',
				resume: { url: '/x', file_name: 'cv.pdf', content_type: 'application/pdf' },
				answers: null
			};
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	fetchResumeUrl: vi.fn()
}));

const { default: Providers } = await import('./Providers.testing.svelte');
const { default: MyApplicationsPage } = await import('./MyApplicationsPage.svelte');
const { default: ApplicationDetailPage } = await import('./ApplicationDetailPage.svelte');
const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

const [first] = fx.items as MyApplication[];

function lastFilter() {
	return fx.filters.at(-1);
}

function lastHref(): string {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return call[0];
}

beforeEach(async () => {
	nav.goto.mockClear();
	fx.filters.length = 0;
	fx.detailStatus.value = 'interview';
	sessionStorage.clear();
	await browser.viewport(1024, 800);
});

describe('TC-UX-404 applications keep their state in the URL', () => {
	it('TC-UX-404 reads the status tab, sort and page from the URL', async () => {
		visit(
			'/seeker/applications?status=offered&sort=status_updated_at%3Adesc&page=2',
			'/seeker/applications'
		);
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		await expect.element(browser.getByTestId('my-applications')).toBeVisible();
		expect(lastFilter()).toEqual({ status: 'offered', sort: 'status_updated_at:desc', page: 2 });
		const tabs = browser.getByTestId('status-tabs');
		await expect
			.element(tabs.getByRole('button', { name: m.apps_status_offered() }))
			.toHaveAttribute('aria-pressed', 'true');
	});

	it('TC-UX-404 an invalid status or page falls back to all and page 1', async () => {
		visit('/seeker/applications?status=hired&page=-4', '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		await expect.element(browser.getByTestId('my-applications')).toBeVisible();
		expect(lastFilter()).toEqual({ status: null, sort: 'applied_at:desc', page: 1 });
	});

	it('TC-UX-404 choosing a status tab writes ?status and drops the page', async () => {
		visit('/seeker/applications?page=3', '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		await browser
			.getByTestId('status-tabs')
			.getByRole('button', { name: m.apps_status_interview() })
			.click();
		const href = lastHref();
		expect(href).toContain('status=interview');
		expect(href).not.toContain('page=');
		await expect
			.element(
				browser.getByTestId('status-tabs').getByRole('button', { name: m.apps_status_interview() })
			)
			.toHaveAttribute('aria-pressed', 'true');
		expect(lastFilter()).toEqual({ status: 'interview', sort: 'applied_at:desc', page: 1 });
	});

	it('TC-UX-404 paging writes ?page as a new history entry', async () => {
		visit('/seeker/applications?status=interview', '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		await browser.getByRole('link', { name: m.common_pager_page({ page: 2 }) }).click();
		expect(lastHref()).toContain('page=2');
		expect(lastHref()).toContain('status=interview');
		expect(nav.goto.mock.calls.at(-1)?.[1]).toMatchObject({ replace: false });
	});

	it('TC-UX-404 below 1280px an application opens its own page', async () => {
		visit('/seeker/applications', '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		await expect
			.element(browser.getByTestId('application-detail-link').first())
			.toHaveAttribute('href', `/seeker/applications/${first.id}`);
		expect(
			browser.getByRole('button', { name: m.apps_preview_open({ title: first.job.title }) }).all()
		).toHaveLength(0);
	});

	it('TC-UX-404 from 1280px the previewed application lives in ?selected', async () => {
		await browser.viewport(1400, 900);
		visit('/seeker/applications?status=interview', '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		const pane = browser.getByRole('region', { name: m.apps_preview_label() });
		await expect
			.element(pane.getByText(m.apps_preview_empty_title(), { exact: true }))
			.toBeVisible();

		await browser
			.getByRole('button', { name: m.apps_preview_open({ title: first.job.title }) })
			.click();
		expect(lastHref()).toContain(`selected=${first.id}`);
		expect(lastHref()).toContain('status=interview');
		expect(nav.goto.mock.calls.at(-1)?.[1]).toMatchObject({ replace: false });
		await expect
			.element(pane.getByRole('heading', { level: 2, name: first.job.title }))
			.toBeVisible();
		await expect.element(pane.getByTestId('application-timeline')).toBeVisible();

		// The back button restores the URL without ?selected: the pane is empty again.
		fakePage.url = new URL('http://localhost/seeker/applications?status=interview');
		await expect
			.element(pane.getByText(m.apps_preview_empty_title(), { exact: true }))
			.toBeVisible();
	});

	it('TC-UX-404 from 1280px a visible "Pratinjau" button previews and nothing covers the row', async () => {
		await browser.viewport(1400, 900);
		visit('/seeker/applications', '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		const button = browser.getByRole('button', {
			name: m.apps_preview_open({ title: first.job.title })
		});
		await expect.element(button).toBeVisible();
		// The visible label starts the accessible name (WCAG 2.5.3).
		await expect.element(button).toHaveTextContent(m.apps_preview_button());
		await expect.element(button).toHaveAttribute('aria-controls', 'application-preview');
		const row = button.element().closest('li') as HTMLElement;
		// No control is laid over the row: its text is on top where it is drawn (NFR-302).
		for (const text of row.querySelectorAll<HTMLElement>('p')) {
			const box = text.getBoundingClientRect();
			const hit = document.elementFromPoint(box.left + 2, box.top + box.height / 2);
			expect(text.contains(hit), `"${text.textContent?.trim()}" is covered`).toBe(true);
		}
		// A click on the row's own surface still previews it.
		(row.querySelector('p') as HTMLElement).click();
		await expect.poll(() => nav.goto.mock.calls.length).toBe(1);
		expect(lastHref()).toContain(`selected=${first.id}`);
	});

	it('TC-UX-404 a shared link with ?selected opens the preview at once', async () => {
		await browser.viewport(1400, 900);
		visit(`/seeker/applications?selected=${first.id}`, '/seeker/applications');
		render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		const pane = browser.getByRole('region', { name: m.apps_preview_label() });
		await expect
			.element(pane.getByRole('heading', { level: 2, name: first.job.title }))
			.toBeVisible();
	});

	it('TC-UX-404 the detail page goes back to the filtered list it came from', async () => {
		visit('/seeker/applications?status=interview&page=2', '/seeker/applications');
		const list = render(Providers, { props: { component: MyApplicationsPage, props: {} } });
		await expect.element(browser.getByTestId('my-applications')).toBeVisible();
		list.unmount();

		visit(`/seeker/applications/${first.id}`, '/seeker/applications/[application_id]');
		render(Providers, {
			props: { component: ApplicationDetailPage, props: { applicationId: first.id } }
		});
		await expect
			.element(browser.getByRole('link', { name: m.apps_back_to_list() }))
			.toHaveAttribute('href', '/seeker/applications?status=interview&page=2');
		await expect
			.element(browser.getByRole('heading', { level: 1, name: first.job.title }))
			.toBeVisible();
	});

	it('TC-UX-404 without a remembered list the detail page goes back to all applications', async () => {
		visit(`/seeker/applications/${first.id}`, '/seeker/applications/[application_id]');
		render(Providers, {
			props: { component: ApplicationDetailPage, props: { applicationId: first.id } }
		});
		await expect
			.element(browser.getByRole('link', { name: m.apps_back_to_list() }))
			.toHaveAttribute('href', '/seeker/applications');
	});
});

describe('TC-JOB-335 timeline with shape markers and what comes next', () => {
	const SHAPES = {
		submitted: 'Circle',
		reviewed: 'Pentagon',
		shortlisted: 'Clover4Leaf',
		interview: 'Cookie9Sided',
		offered: 'SoftBurst',
		rejected: 'Cookie4Sided'
	} as const;

	function renderDetail() {
		visit(`/seeker/applications/${first.id}`, '/seeker/applications/[application_id]');
		render(Providers, {
			props: { component: ApplicationDetailPage, props: { applicationId: first.id } }
		});
		return browser.getByTestId('application-timeline');
	}

	it('TC-JOB-335 every stage has its own shape marker and a text label', async () => {
		const timeline = renderDetail();
		await expect.element(timeline).toBeVisible();
		const steps = timeline.element().querySelectorAll('li[data-status]');
		expect(steps.length).toBeGreaterThan(0);
		for (const step of steps) {
			const status = step.getAttribute('data-status') as keyof typeof SHAPES;
			const marker = step.querySelector('[data-shape]');
			expect(marker?.getAttribute('data-shape')).toBe(SHAPES[status]);
			expect(marker?.getAttribute('aria-hidden')).toBe('true');
			expect(step.textContent).toContain(m[`apps_status_${status}` as 'apps_status_submitted']());
		}
		await expect
			.element(timeline.element().querySelector('[aria-current="step"]') as HTMLElement)
			.toHaveAttribute('data-status', 'interview');
	});

	it('TC-JOB-335 the current stage says what happens next', async () => {
		const timeline = renderDetail();
		const next = timeline.getByTestId('application-next-step');
		await expect.element(next).toHaveTextContent(m.apps_next_title());
		await expect.element(next).toHaveTextContent(m.apps_next_interview());
		await expect
			.element(next.getByRole('link', { name: m.apps_next_open_messages() }))
			.toHaveAttribute('href', '/messages');
	});

	it('TC-JOB-335 a rejected application points to recommendations, with a still marker', async () => {
		fx.detailStatus.value = 'rejected';
		const timeline = renderDetail();
		const next = timeline.getByTestId('application-next-step');
		await expect.element(next).toHaveTextContent(m.apps_next_rejected());
		await expect
			.element(next.getByRole('link', { name: m.apps_next_see_recommendations() }))
			.toHaveAttribute('href', '/seeker/recommendations');
		const marker = timeline
			.element()
			.querySelector('li[data-status="rejected"] [data-shape]') as HTMLElement;
		expect(marker.getAttribute('data-shape')).toBe('Cookie4Sided');
		expect(marker.getAttribute('data-motion')).toBe('none');
	});
});
