import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { AffiliationStatus, CampusStudent } from './types';

// U6 campus area (design doc §B.13, campus-admin-04, -09, -14, -20, -23). TC-UX-601: the campus
// navigation and its "Posting magang" FAB, the student list as a real ARIA tablist (tabpanel,
// arrow keys, a total per tab) whose tab, search, page and open student live in the URL, and the
// verification list-detail with the evidence inside the detail pane (a sheet below 1280 px).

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

const nav = vi.hoisted(() => ({
	goto: vi.fn<(href: string, opts?: { replace?: boolean }) => Promise<void>>(),
	decide: vi.fn(async (v: { id: string; decision: string; reason?: string }) => v)
}));

/** A 1×1 PNG: an image evidence the pane can show inline. */
const PNG =
	'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=';

function makeFixture() {
	const student = (n: number, name: string, state: string, evidence = true) => ({
		id: `0192a3b4-0000-7000-8000-00000000010${n}`,
		user_id: `0192a3b4-0000-7000-8000-00000000020${n}`,
		full_name: name,
		avatar_url: null,
		student_number: `230600000${n}`,
		academic_email: `${name.toLowerCase()}@kampus.ac.id`,
		has_evidence: evidence,
		status: state,
		rejection_reason: state === 'rejected' ? 'Foto KTM buram' : null,
		verified_at: state === 'pending' ? null : '2026-11-10T08:00:00Z',
		created_at: `2026-11-0${n}T08:00:00Z`
	});
	return {
		items: [
			student(1, 'Rina', 'pending'),
			student(2, 'Budi', 'pending', false),
			student(3, 'Sari', 'verified'),
			student(4, 'Tono', 'rejected')
		],
		calls: [] as { status: string; q: string; page: number }[],
		evidence: { url: '' },
		evidenceCalls: [] as string[]
	};
}

// Read lazily by the mocked queries, which only run once the page is imported below.
/** A PDF the browser cannot decode as an image, without a network request. */
const PDF = 'data:application/pdf;base64,JVBERi0xLjQK';

const fx = makeFixture();

vi.mock('./queries', () => ({
	createCampusStudentsQuery: (args: () => { status: string; q: string; page: number }) => ({
		get data() {
			const a = args();
			fx.calls.push(a);
			const items = fx.items.filter(
				(s) =>
					(a.status === 'all' || s.status === a.status) &&
					(a.q === '' || s.full_name.toLowerCase().includes(a.q.toLowerCase()))
			);
			return { items, meta: { page: a.page, per_page: 20, total: items.length, total_pages: 3 } };
		},
		isPending: false,
		isError: false,
		isPlaceholderData: false,
		error: null,
		refetch: vi.fn()
	}),
	createCampusDashboardQuery: () => ({
		data: {
			campus_organization_id: '0192a3b4-0000-7000-8000-000000000301',
			campus_name: 'Universitas Demo',
			affiliations: { pending: 2, verified: 7, rejected: 1 }
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	createEvidenceQuery: (id: () => string) => ({
		get data() {
			fx.evidenceCalls.push(id());
			return { url: fx.evidence.url, expires_at: '2026-11-26T08:05:00Z' };
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	createCampusStatsQuery: () => ({
		data: undefined,
		isPending: true,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	createDecideAffiliation: () => ({ mutateAsync: nav.decide, isPending: false })
}));
vi.mock('#lib/features/organization/queries.js', async (original) => ({
	...(await original<object>()),
	createMyOrganizationQuery: () => ({
		data: { id: '0192a3b4-0000-7000-8000-000000000301', name: 'Universitas Demo' },
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: CampusStudentsPage } = await import('./CampusStudentsPage.svelte');
const { default: CampusDashboardPage } = await import('./CampusDashboardPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');
const { fabFor, navFor } = await import('#lib/nav.js');
const { statusLabel } = await import('./labels');

const [rina, budi, sari] = fx.items as CampusStudent[];
const BASE = '/campus/students';

function open(query = '') {
	visit(BASE + query, '/campus/students');
	return render(Providers, { props: { component: CampusStudentsPage } });
}

function lastHref(): string {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return call[0];
}

function lastQuery(): URLSearchParams {
	return new URL(lastHref(), 'http://localhost').searchParams;
}

function tab(status: AffiliationStatus | 'all') {
	return browser.getByRole('tab', {
		name: new RegExp(`^${status === 'all' ? m.campus_tab_all() : statusLabel(status)}`)
	});
}

function row(s: CampusStudent) {
	return browser.getByTestId('campus-student').filter({ hasText: s.full_name });
}

beforeEach(async () => {
	nav.goto.mockClear();
	nav.decide.mockClear();
	fx.calls.length = 0;
	fx.evidenceCalls.length = 0;
	fx.evidence.url = PNG;
	sessionStorage.clear();
	await browser.viewport(1280, 800);
});

describe('TC-UX-601 campus navigation', () => {
	it('TC-UX-601 the campus rail lists the dashboard, students, internships and organization', () => {
		const hrefs = navFor('campus').flatMap((g) => g.items.map((i) => i.href));
		expect(hrefs).toEqual(['/campus', '/campus/students', '/campus/jobs', '/campus/organization']);
	});

	it('TC-UX-601 the campus FAB is "Posting magang" to the internship editor', () => {
		const fab = fabFor('campus');
		expect(fab?.href).toBe('/campus/jobs/new');
		expect(fab?.label()).toBe(m.shell_nav_post_internship());
	});

	it('TC-UX-601 the dashboard leads with the waiting verifications and links to the queue', async () => {
		visit('/campus', '/campus');
		render(Providers, { props: { component: CampusDashboardPage } });
		const card = browser.getByRole('region', { name: m.campus_dash_waiting_title() });
		await expect.element(card).toHaveTextContent(m.campus_dash_waiting_body({ count: '2' }));
		await expect
			.element(card.getByRole('link', { name: m.campus_dash_waiting_cta() }))
			.toHaveAttribute('href', '/campus/students');
		// The KPI list stays for the journeys (design doc §B.13).
		await expect.element(browser.getByTestId('count-pending')).toHaveTextContent('2');
	});
});

describe('TC-UX-601 the student list is a real tablist', () => {
	it('TC-UX-601 four tabs with a total each, the queue chosen when the URL has no tab', async () => {
		open();
		await expect.element(browser.getByRole('tablist')).toBeVisible();
		await expect.poll(() => browser.getByRole('tab').elements().length).toBe(4);
		await expect.element(tab('pending')).toHaveAttribute('aria-selected', 'true');
		await expect.element(tab('pending')).toHaveTextContent('2');
		await expect.element(tab('verified')).toHaveTextContent('7');
		await expect.element(tab('rejected')).toHaveTextContent('1');
		await expect.element(tab('all')).toHaveTextContent('10');
		expect(fx.calls.at(-1)).toMatchObject({ status: 'pending', q: '', page: 1 });
	});

	it('TC-UX-601 the chosen tab controls the tabpanel that holds the list', async () => {
		open('?status=verified');
		await expect.element(tab('verified')).toHaveAttribute('aria-selected', 'true');
		const controls = tab('verified').element().getAttribute('aria-controls');
		expect(controls).toBeTruthy();
		const panel = browser.getByRole('tabpanel');
		await expect.element(panel).toHaveAttribute('id', controls ?? '');
		await expect.element(panel.getByTestId('campus-student')).toHaveTextContent(sari.full_name);
		expect(fx.calls.at(-1)).toMatchObject({ status: 'verified' });
	});

	it('TC-UX-601 only the chosen tab is in the Tab order (roving tabindex)', async () => {
		open('?status=rejected');
		await expect.element(tab('rejected')).toHaveAttribute('tabindex', '0');
		await expect.element(tab('pending')).toHaveAttribute('tabindex', '-1');
	});

	it('TC-UX-601 arrow keys, Home and End move between tabs and write the tab to the URL', async () => {
		open();
		(tab('pending').element() as HTMLElement).focus();
		await userEvent.keyboard('{ArrowRight}');
		await expect.element(tab('verified')).toHaveFocus();
		await expect.element(tab('verified')).toHaveAttribute('aria-selected', 'true');
		expect(lastQuery().get('status')).toBe('verified');

		await userEvent.keyboard('{End}');
		await expect.element(tab('all')).toHaveFocus();
		expect(lastQuery().get('status')).toBe('all');

		await userEvent.keyboard('{Home}');
		await expect.element(tab('pending')).toHaveFocus();
		// The queue is the default tab, so it leaves the URL.
		expect(lastQuery().has('status')).toBe(false);

		await userEvent.keyboard('{ArrowLeft}');
		await expect.element(tab('all')).toHaveFocus();
	});

	it('TC-UX-601 changing the tab starts at page 1 and closes the open student', async () => {
		open(`?page=2&selected=${rina.id}`);
		await tab('verified').click();
		const q = lastQuery();
		expect(q.get('status')).toBe('verified');
		expect(q.has('page')).toBe(false);
		expect(q.has('selected')).toBe(false);
	});
});

describe('TC-UX-601 search and paging live in the URL', () => {
	it('TC-UX-601 the URL search fills the box and the query; typing writes it back to the URL', async () => {
		open('?q=rin&page=2');
		await expect.element(browser.getByRole('searchbox')).toHaveValue('rin');
		expect(fx.calls.at(-1)).toMatchObject({ q: 'rin', page: 2 });

		await browser.getByRole('searchbox').fill('budi');
		await expect.poll(() => lastQuery().get('q')).toBe('budi');
		expect(lastQuery().has('page')).toBe(false);
	});

	it('TC-UX-601 typing while a tab change lands keeps the typed text and writes it to the URL', async () => {
		open('?status=verified');
		await browser.getByRole('searchbox').fill('budi');
		// The tab chosen just before typing reaches the URL while the search still waits.
		visit(`${BASE}?status=all`, '/campus/students');
		await expect.element(tab('all')).toHaveAttribute('aria-selected', 'true');
		await expect.element(browser.getByRole('searchbox')).toHaveValue('budi');
		await expect.poll(() => lastQuery().get('q')).toBe('budi');
		expect(lastQuery().get('status')).toBe('all');
	});

	it('TC-UX-601 the pager links carry the page, and a click writes it to the URL', async () => {
		open('?status=all');
		const pager = browser.getByRole('navigation', { name: m.common_pager_label() });
		const next = pager.getByRole('link', { name: m.common_pager_page({ page: 2 }) });
		await expect.element(next).toHaveAttribute('href', expect.stringContaining('page=2'));
		await next.click();
		expect(lastQuery().get('page')).toBe('2');
		expect(lastQuery().get('status')).toBe('all');
	});

	it('TC-UX-601 a search without results offers to clear the search', async () => {
		open('?q=zzz');
		await expect
			.element(browser.getByRole('heading', { name: m.campus_search_empty_title({ q: 'zzz' }) }))
			.toBeVisible();
		await browser.getByRole('button', { name: m.campus_search_reset() }).click();
		expect(lastQuery().has('q')).toBe(false);
		await expect.element(browser.getByRole('searchbox')).toHaveValue('');
		await expect.element(browser.getByRole('searchbox')).toHaveFocus();
	});
});

describe('TC-UX-601 verification list-detail', () => {
	it('TC-UX-601 from 1280px "Tinjau" opens the student in the pane, with the evidence inline', async () => {
		open();
		await expect
			.element(browser.getByRole('heading', { name: m.campus_preview_empty_title() }))
			.toBeVisible();
		await row(rina)
			.getByRole('button', { name: m.campus_review_for({ name: rina.full_name }) })
			.click();
		expect(lastQuery().get('selected')).toBe(rina.id);
		expect(nav.goto.mock.calls.at(-1)?.[1]).toMatchObject({ replace: false });

		const pane = browser.getByRole('region', { name: m.campus_preview_label() });
		await expect.element(pane).toHaveTextContent(rina.student_number);
		await expect.element(pane).toHaveTextContent(rina.academic_email ?? '');
		const img = pane.getByRole('img', { name: m.campus_evidence_alt({ name: rina.full_name }) });
		await expect.element(img).toHaveAttribute('src', PNG);
		expect(fx.evidenceCalls).toContain(rina.id);
		await expect
			.element(pane.getByRole('link', { name: m.campus_evidence_open() }))
			.toHaveAttribute('target', '_blank');
		await expect.element(pane.getByRole('button', { name: m.campus_verify() })).toBeVisible();
		await expect.element(pane.getByRole('button', { name: m.campus_reject() })).toBeVisible();
		// No dialog: the pane is part of the page.
		await expect.element(browser.getByRole('dialog')).not.toBeInTheDocument();
	});

	it('TC-UX-601 evidence that is not an image (a PDF) offers the new tab instead', async () => {
		fx.evidence.url = PDF;
		open(`?selected=${rina.id}`);
		const pane = browser.getByRole('region', { name: m.campus_preview_label() });
		await expect.element(pane.getByText(m.campus_evidence_not_image())).toBeVisible();
		await expect
			.element(pane.getByRole('link', { name: m.campus_evidence_open() }))
			.toHaveAttribute('href', PDF);
	});

	it('TC-UX-601 a request without evidence says so and asks for no file', async () => {
		open(`?selected=${budi.id}`);
		const pane = browser.getByRole('region', { name: m.campus_preview_label() });
		await expect.element(pane.getByText(m.campus_evidence_none())).toBeVisible();
		expect(fx.evidenceCalls).not.toContain(budi.id);
	});

	it('TC-UX-601 verifying from the pane asks first, then sends the decision', async () => {
		open(`?selected=${rina.id}`);
		const pane = browser.getByRole('region', { name: m.campus_preview_label() });
		await pane.getByRole('button', { name: m.campus_verify() }).click();
		const dialog = browser.getByRole('dialog');
		await expect.element(dialog.getByRole('button', { name: m.campus_cancel() })).toBeVisible();
		await dialog.getByRole('button', { name: m.campus_verify() }).click();
		expect(nav.decide).toHaveBeenCalledWith({ id: rina.id, decision: 'verify' });
	});

	it('TC-UX-601 closing the pane drops the student from the URL', async () => {
		open(`?selected=${rina.id}`);
		await browser.getByRole('button', { name: m.campus_preview_close() }).click();
		expect(lastQuery().has('selected')).toBe(false);
	});

	it('TC-UX-601 below 1280px the open student shows in a sheet, not a pane', async () => {
		await browser.viewport(1024, 800);
		open(`?selected=${rina.id}`);
		const sheet = browser.getByRole('dialog', { name: rina.full_name });
		await expect.element(sheet).toBeVisible();
		await expect.element(sheet).toHaveTextContent(rina.student_number);
		await expect
			.element(browser.getByRole('region', { name: m.campus_preview_label() }))
			.not.toBeInTheDocument();
		await userEvent.keyboard('{Escape}');
		await expect.poll(() => lastQuery().has('selected')).toBe(false);
	});

	it('TC-UX-601 the row keeps quick decisions for pending requests only', async () => {
		open('?status=all');
		await expect.element(row(rina).getByRole('button', { name: m.campus_verify() })).toBeVisible();
		await expect
			.element(row(sari).getByRole('button', { name: m.campus_verify() }))
			.not.toBeInTheDocument();
	});
});

// A decision must not drop focus to the page body: the dialog closes after the list changed,
// so focus goes to a control that is still there (WCAG 2.4.3).
describe('TC-UX-601 focus after a decision', () => {
	it('TC-UX-601 on the queue, focus goes to the list once the request left it', async () => {
		open();
		await row(rina).getByRole('button', { name: m.campus_verify() }).click();
		const dialog = browser.getByRole('dialog');
		await dialog.getByRole('button', { name: m.campus_verify() }).click();
		expect(nav.decide).toHaveBeenCalledWith({ id: rina.id, decision: 'verify' });
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.poll(() => document.activeElement?.id).toBe('campus-students-results');
	});

	it('TC-UX-601 on another tab, focus goes to the student\'s "Tinjau", which stays listed', async () => {
		open('?status=all');
		await row(rina).getByRole('button', { name: m.campus_reject() }).click();
		const dialog = browser.getByRole('dialog');
		await dialog.getByRole('textbox').fill('Foto KTM tidak terbaca');
		await dialog.getByRole('button', { name: m.campus_reject() }).click();
		await expect.poll(() => nav.decide.mock.calls.length).toBe(1);
		await expect.element(dialog).not.toBeInTheDocument();
		await expect.poll(() => document.activeElement?.getAttribute('data-preview-id')).toBe(rina.id);
	});
});
