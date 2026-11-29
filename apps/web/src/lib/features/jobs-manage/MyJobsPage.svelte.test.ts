import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { JobStatus, MyJob } from './types';

// TC-UX-503 (U5, H-02, employer-03, TDD §7.5/§7.9): "Lowongan saya" keeps its status tab, sort
// and page in the URL query, so a reload, a shared link and the back button restore them. A
// filter change starts again at page 1; a filtered list without jobs offers a way back to all
// jobs. The job editor's back link returns to the list with the query it came from.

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
	toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() })
}));

const nav = vi.hoisted(() => ({ goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>() }));

const fx = vi.hoisted(() => ({
	params: [] as { status: JobStatus | null; sort: string; page: number }[],
	totalPages: 3
}));
/** The jobs the fake list query returns; a delete removes its job, like the refetch after it. */
const store = $state({ items: [] as MyJob[] });

vi.mock('./queries', async () => {
	const { jobFixture } = await import('./fixtures.testing');
	const mutation = () => ({ mutateAsync: vi.fn(), isPending: false });
	const deleteJob = () => ({
		mutateAsync: vi.fn(async (id: string) => {
			store.items = store.items.filter((j) => j.id !== id);
			return id;
		}),
		isPending: false
	});
	return {
		createMyJobsQuery: (
			params: () => { status: JobStatus | null; sort: string; page: number }
		) => ({
			get data() {
				fx.params.push(params());
				return {
					items: store.items,
					meta: {
						page: 1,
						per_page: 10,
						total: store.items.length,
						total_pages: fx.totalPages,
						status_counts: { draft: 1, active: 2, closed: 0, expired: 0 }
					}
				};
			},
			isPending: false,
			isError: false,
			isPlaceholderData: false,
			error: null,
			refetch: vi.fn()
		}),
		createJobQuery: () => ({
			data: jobFixture(),
			isPending: false,
			isError: false,
			error: null,
			refetch: vi.fn()
		}),
		createCategoriesQuery: () => ({ data: [], isPending: false, isError: false }),
		createEntitlementsQuery: () => ({
			data: undefined,
			isPending: true,
			isError: false,
			isSuccess: false,
			refetch: vi.fn()
		}),
		createCreateJob: mutation,
		createUpdateJob: mutation,
		createPublishJob: mutation,
		createCloseJob: mutation,
		createDuplicateJob: mutation,
		createDeleteJob: deleteJob
	};
});
vi.mock('#lib/features/organization/queries.js', async (importOriginal) => {
	const { orgFixture } = await import('./fixtures.testing');
	return {
		...(await importOriginal<object>()),
		createMyOrganizationQuery: () => ({
			data: orgFixture,
			isPending: false,
			isError: false,
			isSuccess: true,
			error: null,
			refetch: vi.fn()
		}),
		isNoOrganization: () => false
	};
});

const { default: Host } = await import('./Host.testing.svelte');
const { default: MyJobsPage } = await import('./MyJobsPage.svelte');
const { default: JobEditPage } = await import('./JobEditPage.svelte');
const { myJobFixture } = await import('./fixtures.testing');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

function lastParams() {
	return fx.params.at(-1);
}

function lastHref(): string {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return call[0];
}

beforeEach(async () => {
	nav.goto.mockClear();
	fx.params.length = 0;
	store.items = [myJobFixture(1), myJobFixture(2, { status: 'draft', posted_at: null })];
	fx.totalPages = 3;
	sessionStorage.clear();
	await browser.viewport(1024, 800);
});

describe('TC-UX-503 my jobs keep their state in the URL', () => {
	it('TC-UX-503 reads the status tab, sort and page from the URL', async () => {
		visit('/employer/jobs?status=draft&sort=application_count%3Adesc&page=2', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await expect.element(screen.getByRole('link', { name: 'Lowongan 1' })).toBeVisible();
		expect(lastParams()).toEqual({ status: 'draft', sort: 'application_count:desc', page: 2 });
		await expect
			.element(screen.getByRole('button', { name: new RegExp(`^${m.jobs_status_draft()}`) }))
			.toHaveAttribute('aria-pressed', 'true');
		await expect
			.element(screen.getByRole('combobox', { name: m.jobs_sort() }))
			.toHaveValue('application_count:desc');
	});

	it('TC-UX-503 an invalid value reads as the default', async () => {
		visit('/employer/jobs?status=archived&sort=title&page=-4', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await expect.element(screen.getByRole('link', { name: 'Lowongan 1' })).toBeVisible();
		expect(lastParams()).toEqual({ status: null, sort: 'posted_at:desc', page: 1 });
	});

	it('TC-UX-503 a status tab writes ?status= and starts again at page 1', async () => {
		visit('/employer/jobs?page=3', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await screen.getByRole('button', { name: new RegExp(`^${m.jobs_status_active()}`) }).click();
		expect(lastHref()).toBe('/employer/jobs?status=active');
		await expect
			.poll(() => lastParams())
			.toEqual({ status: 'active', sort: 'posted_at:desc', page: 1 });
	});

	it('TC-UX-503 a status tab adds a history entry, so Back returns to the previous tab', async () => {
		visit('/employer/jobs?status=active', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await screen.getByRole('button', { name: new RegExp(`^${m.jobs_status_draft()}`) }).click();
		expect(lastHref()).toBe('/employer/jobs?status=draft');
		expect(nav.goto.mock.calls.at(-1)?.[1]).toMatchObject({ replace: false });
	});

	it('TC-UX-503 the sort writes ?sort= and keeps the status', async () => {
		visit('/employer/jobs?status=draft&page=2', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await userEvent.selectOptions(
			screen.getByRole('combobox', { name: m.jobs_sort() }),
			'application_count:desc'
		);
		expect(lastHref()).toBe('/employer/jobs?status=draft&sort=application_count%3Adesc');
	});

	it('TC-UX-503 the pager links every page with the current filter', async () => {
		visit('/employer/jobs?status=active', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		const second = screen.getByRole('link', { name: m.common_pager_page({ page: 2 }) });
		await expect.element(second).toHaveAttribute('href', '/employer/jobs?status=active&page=2');
		await second.click();
		expect(lastHref()).toBe('/employer/jobs?status=active&page=2');
	});

	it('TC-UX-503 a filtered list without jobs links back to every job', async () => {
		store.items = [];
		fx.totalPages = 0;
		visit('/employer/jobs?status=closed', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await expect
			.element(screen.getByRole('heading', { name: m.jobs_empty_filtered() }))
			.toBeVisible();
		await expect
			.element(screen.getByRole('link', { name: m.jobs_empty_filtered_reset() }))
			.toHaveAttribute('href', '/employer/jobs');
	});

	it('TC-UX-503 the editor goes back to the list with its query', async () => {
		visit('/employer/jobs?status=draft&page=2', '/employer/jobs');
		const list = render(Host, { props: { component: MyJobsPage, props: {} } });
		await expect.element(list.getByRole('link', { name: 'Lowongan 1' })).toBeVisible();
		list.unmount();

		visit('/employer/jobs/0192a3b4-0000-7000-8000-0000000000b1', '/employer/jobs/[job_id]');
		const editor = render(Host, {
			props: { component: JobEditPage, props: { jobId: '0192a3b4-0000-7000-8000-0000000000b1' } }
		});
		await expect
			.element(editor.getByRole('link', { name: m.jobs_back() }))
			.toHaveAttribute('href', '/employer/jobs?status=draft&page=2');
	});
});

describe('TC-UX-503 focus after a job is deleted from the list', () => {
	async function deleteJob(screen: ReturnType<typeof render>, title: string) {
		await screen.getByRole('button', { name: m.jobs_actions_for({ title }) }).click();
		await browser.getByRole('menuitem', { name: m.jobs_delete() }).click();
		const dialog = browser.getByRole('dialog');
		await expect.element(dialog).toHaveTextContent(title);
		await dialog.getByRole('button', { name: m.jobs_delete() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
	}

	it('TC-UX-503 deleting a job moves focus to the list that is left', async () => {
		visit('/employer/jobs', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await deleteJob(screen, 'Lowongan 1');
		await expect.element(screen.getByRole('link', { name: 'Lowongan 1' })).not.toBeInTheDocument();
		await expect.element(screen.getByTestId('my-jobs')).toHaveFocus();
	});

	it('TC-UX-503 deleting the last job moves focus to the empty state', async () => {
		store.items = [myJobFixture(1)];
		fx.totalPages = 1;
		visit('/employer/jobs', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await deleteJob(screen, 'Lowongan 1');
		await expect.element(screen.getByRole('heading', { name: m.jobs_empty_title() })).toHaveFocus();
	});
});

describe('TC-UX-701 (U7 polish, employer-02) one applicant count per job row', () => {
	it('TC-UX-701 a published job names its applicant count once, in the applicants link', async () => {
		visit('/employer/jobs', '/employer/jobs');
		const screen = render(Host, { props: { component: MyJobsPage, props: {} } });
		await expect.element(screen.getByRole('link', { name: 'Lowongan 1' })).toBeVisible();
		const row = screen.getByRole('listitem').filter({ hasText: 'Lowongan 1' });
		await expect.element(row.getByTestId('applicants-link')).toBeVisible();
		const terms = row
			.getByRole('term')
			.elements()
			.map((el) => el.textContent?.trim());
		expect(terms).not.toContain(m.jobs_applications());
	});
});
