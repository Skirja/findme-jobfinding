import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { Applicant, ApplicantsFilter, TargetStatus } from './types';

// U5 applicant pipeline (design doc §B.10, H-02, H-08, employer-12, -19, -20).
// TC-UX-502: every single status change goes through StatusConfirmDialog, which says the
// applicant gets an email (FR-338); Cancel changes nothing. TC-UX-503: the pipeline keeps its
// status tab, sort, filters, page, view and previewed applicant in the URL, and the applicant
// profile goes back to that filtered list. TC-UX-509: `?view=board` shows one column per status
// and a card moves through its "Pindahkan ke…" menu and the same confirmation, by keyboard too.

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
	goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>(),
	update: vi.fn(async (v: { id: string; status: string }) => v),
	bulk: vi.fn(async (v: { ids: string[]; status: string }) => v)
}));

const JOB_ID = '0192a3b4-0000-7000-8000-0000000000f1';

const fx = vi.hoisted(() => {
	const go = {
		id: 'b1',
		skill: { id: '0192a3b4-0000-7000-8000-0000000000c1', name: 'Go', category: 'tech' },
		score: 85,
		issued_at: '2026-11-01T08:00:00Z'
	};
	const applicant = (
		n: number,
		name: string,
		status: string,
		ats: number | null,
		badges: (typeof go)[]
	) => ({
		id: `0192a3b4-0000-7000-8000-0000000000a${n}`,
		user: {
			id: `0192a3b4-0000-7000-8000-0000000000e${n}`,
			full_name: name,
			avatar_url: null,
			headline: `Headline ${name}`,
			location_city: 'Bandung',
			profile_completeness: 80
		},
		status,
		cover_letter: `Surat dari ${name}`,
		resume: { url: '/x', file_name: `cv-${n}.pdf`, content_type: 'application/pdf' },
		ats_score: ats,
		skill_badges: badges,
		applied_at: `2026-11-0${n}T08:00:00Z`,
		status_updated_at: `2026-11-0${n}T08:00:00Z`
	});
	return {
		items: [
			applicant(1, 'Rina', 'submitted', 78, [go]),
			applicant(2, 'Budi', 'reviewed', null, []),
			applicant(3, 'Sari', 'offered', 90, [])
		],
		filters: [] as unknown[],
		total: { value: 3 },
		empty: { value: false },
		/** Columns whose query fails. */
		failing: new Set<string>(),
		/** Applicants the server counts in their status but that are past its first page. */
		offPage: new Set<string>()
	};
});

/**
 * The server side of the fake queries: a status change the server applied bumps `version`,
 * which the queries read, so the page sees the refetched lists like TanStack Query's refetch
 * after `onSettled`, and `updatedAt` is when that refetch landed.
 */
const server = $state({ version: 0, updatedAt: 0 });
const initialStatuses = fx.items.map((a) => a.status);

/** Makes the next status change land on the server (and refetch the lists) before it resolves. */
function applyOnServer() {
	nav.update.mockImplementationOnce(async (v) => {
		const a = fx.items.find((x) => x.id === v.id);
		if (a) a.status = v.status;
		server.updatedAt = Date.now();
		server.version += 1;
		return v;
	});
}

vi.mock('./queries', () => ({
	createApplicantsQuery: (_jobId: () => string, filter: () => ApplicantsFilter) => ({
		get data() {
			const f = filter();
			void server.version;
			fx.filters.push(f);
			const items = fx.empty.value
				? []
				: fx.items.filter((a) => f.status === null || a.status === f.status);
			return {
				items: items.filter((a) => !fx.offPage.has(a.id)),
				meta: {
					page: f.page,
					per_page: 20,
					total: f.status === null ? fx.total.value : items.length,
					total_pages: 3
				}
			};
		},
		get dataUpdatedAt() {
			return server.updatedAt;
		},
		isPending: false,
		get isError() {
			const f = filter();
			return f.status !== null && fx.failing.has(f.status);
		},
		isPlaceholderData: false,
		error: null,
		refetch: vi.fn()
	}),
	createUpdateStatus: () => ({ mutateAsync: nav.update, isPending: false }),
	createBulkStatus: () => ({ mutateAsync: nav.bulk, isPending: false }),
	fetchResumeUrl: vi.fn()
}));
vi.mock('#lib/features/jobs-manage/queries.js', () => ({
	createJobQuery: () => ({
		data: {
			id: '0192a3b4-0000-7000-8000-0000000000f1',
			title: 'Backend Intern',
			status: 'active',
			application_count: 3,
			required_skills: [{ id: '0192a3b4-0000-7000-8000-0000000000c1', name: 'Go' }],
			nice_to_have_skills: [{ id: '0192a3b4-0000-7000-8000-0000000000c2', name: 'SQL' }]
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));
vi.mock('#lib/features/organization/queries.js', async (original) => ({
	...(await original<object>()),
	createMyOrganizationQuery: () => ({
		data: { id: 'o1', name: 'PT Contoh' },
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));
vi.mock('#lib/features/profile/queries.js', () => ({
	createSeekerProfileQuery: () => ({
		data: undefined,
		isPending: true,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));

const { default: Providers } = await import('./Providers.testing.svelte');
const { default: ApplicantsPage } = await import('./ApplicantsPage.svelte');
const { default: ApplicantProfilePage } = await import('./ApplicantProfilePage.svelte');
const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');
const { statusLabel } = await import('./status');

const [rina, budi] = fx.items as Applicant[];
const BASE = `/employer/applicants/${JOB_ID}`;
const SKILL = '0192a3b4-0000-7000-8000-0000000000c1';
const ROUTE = '/employer/applicants/[job_id]';

function open(query = '') {
	visit(BASE + query, ROUTE);
	return render(Providers, { props: { component: ApplicantsPage, props: { jobId: JOB_ID } } });
}

function lastFilter() {
	return fx.filters.at(-1);
}

function lastHref(): string {
	const call = nav.goto.mock.calls.at(-1);
	if (!call) throw new Error('no navigation');
	return call[0];
}

function row(a: Applicant) {
	return browser.getByTestId('applicant-row').filter({ hasText: a.user.full_name ?? '' });
}

async function chooseStatus(scope: ReturnType<typeof row>, status: TargetStatus) {
	await scope.getByTestId('status-menu').click();
	await browser.getByRole('menuitem', { name: statusLabel(status) }).click();
}

beforeEach(async () => {
	nav.goto.mockClear();
	nav.update.mockClear();
	nav.bulk.mockClear();
	fx.filters.length = 0;
	fx.total.value = 3;
	fx.empty.value = false;
	fx.failing.clear();
	fx.offPage.clear();
	fx.items.forEach((a, i) => (a.status = initialStatuses[i]));
	server.updatedAt = 0;
	server.version = 0;
	document.documentElement.style.removeProperty('scroll-padding-top');
	sessionStorage.clear();
	await browser.viewport(1024, 800);
});

describe('TC-UX-502 a single status change is confirmed first', () => {
	it('TC-UX-502 the status menu is "Pindahkan ke…" and only offers the valid next statuses', async () => {
		open();
		const trigger = row(rina).getByTestId('status-menu');
		await expect.element(trigger).toHaveTextContent(m.apps_move_to());
		await expect
			.element(trigger)
			.toHaveAccessibleName(m.apps_move_to_for({ name: rina.user.full_name ?? '' }));
		await trigger.click();
		await expect
			.element(browser.getByRole('menuitem', { name: statusLabel('reviewed') }))
			.toBeVisible();
		await expect
			.element(browser.getByRole('menuitem', { name: statusLabel('submitted') }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-502 choosing a non-final status opens the dialog, states the email and sends nothing yet', async () => {
		open();
		await chooseStatus(row(rina), 'reviewed');
		const dialog = browser.getByTestId('status-confirm-dialog');
		await expect.element(dialog).toBeVisible();
		await expect
			.element(dialog.getByRole('heading'))
			.toHaveTextContent(m.apps_confirm_move_title({ status: statusLabel('reviewed') }));
		await expect.element(dialog).toHaveTextContent(rina.user.full_name ?? '');
		await expect
			.element(dialog)
			.toHaveTextContent(m.apps_confirm_email_one({ name: rina.user.full_name ?? '' }));
		expect(nav.update).not.toHaveBeenCalled();
	});

	it('TC-UX-502 Cancel is focused first, and cancelling changes nothing', async () => {
		open();
		await chooseStatus(row(rina), 'shortlisted');
		const cancel = browser
			.getByTestId('status-confirm-dialog')
			.getByRole('button', { name: m.apps_cancel() });
		await expect.element(cancel).toHaveFocus();
		await cancel.click();
		await expect.element(browser.getByTestId('status-confirm-dialog')).not.toBeInTheDocument();
		expect(nav.update).not.toHaveBeenCalled();
		await expect
			.element(row(rina).getByTestId('application-status'))
			.toHaveAttribute('data-status', 'submitted');
	});

	it('TC-UX-502 confirming sends the one change and closes the dialog', async () => {
		open();
		await chooseStatus(row(rina), 'interview');
		await browser.getByTestId('status-confirm').click();
		expect(nav.update).toHaveBeenCalledWith({ id: rina.id, status: 'interview' });
		await expect.element(browser.getByTestId('status-confirm-dialog')).not.toBeInTheDocument();
	});

	it('TC-UX-502 a final status also warns that it cannot change later', async () => {
		open();
		await chooseStatus(row(budi), 'rejected');
		const dialog = browser.getByTestId('status-confirm-dialog');
		await expect.element(dialog).toHaveTextContent(m.apps_confirm_final());
		await expect
			.element(dialog)
			.toHaveTextContent(m.apps_confirm_email_one({ name: budi.user.full_name ?? '' }));
	});

	it('TC-UX-502 a deleted account is not promised an email (FR-338)', async () => {
		const name = rina.user.full_name;
		rina.user.full_name = null;
		try {
			open();
			const deleted = browser
				.getByTestId('applicant-row')
				.filter({ hasText: m.apps_deleted_account() });
			await chooseStatus(deleted, 'reviewed');
			const dialog = browser.getByTestId('status-confirm-dialog');
			await expect.element(dialog).toHaveTextContent(m.apps_deleted_account());
			await expect
				.element(dialog.getByTestId('status-confirm-email'))
				.toHaveTextContent(m.apps_confirm_email_deleted());
			await dialog.getByRole('button', { name: m.apps_cancel() }).click();
		} finally {
			rina.user.full_name = name;
		}
	});

	it('TC-UX-502 a bulk change names the count and the email, and waits for the confirmation', async () => {
		open();
		await row(rina).getByTestId('applicant-select').click();
		await row(budi).getByTestId('applicant-select').click();
		const bar = browser.getByTestId('bulk-bar');
		await expect.element(bar).toHaveAttribute('role', 'group');
		await expect.element(bar).toHaveAccessibleName(m.apps_bulk_toolbar());
		await bar.getByTestId('bulk-status').selectOptions('rejected');
		await bar.getByTestId('bulk-apply').click();
		const dialog = browser.getByTestId('status-confirm-dialog');
		await expect.element(dialog).toHaveTextContent(m.apps_confirm_count({ count: 2 }));
		await expect.element(dialog).toHaveTextContent(m.apps_confirm_email());
		expect(nav.bulk).not.toHaveBeenCalled();
		await browser.getByTestId('status-confirm').click();
		expect(nav.bulk).toHaveBeenCalledWith({ ids: [rina.id, budi.id], status: 'rejected' });
	});
});

describe('TC-UX-503 the applicant pipeline keeps its state in the URL', () => {
	it('TC-UX-503 reads the status, sort, skill, badge, minimum ATS score and page from the URL', async () => {
		open(
			'?status=reviewed&sort=ats_score%3Adesc&skill=0192a3b4-0000-7000-8000-0000000000c1&badge=0192a3b4-0000-7000-8000-0000000000c1&min_ats=60&page=2'
		);
		await expect.element(browser.getByTestId('applicants-table')).toBeVisible();
		expect(lastFilter()).toEqual({
			status: 'reviewed',
			sort: 'ats_score:desc',
			skillId: SKILL,
			minAtsScore: 60,
			badgeSkillId: SKILL,
			page: 2
		});
		await expect
			.element(
				browser.getByTestId('status-tabs').getByRole('button', { name: statusLabel('reviewed') })
			)
			.toHaveAttribute('aria-pressed', 'true');
		await expect.element(browser.getByTestId('applicants-sort')).toHaveValue('ats_score:desc');
		await expect.element(browser.getByTestId('applicants-min-ats')).toHaveValue(60);
	});

	it('TC-UX-503 invalid values fall back to their defaults', async () => {
		open('?status=hired&sort=name&min_ats=500&page=-1&view=grid');
		await expect.element(browser.getByTestId('applicants-table')).toBeVisible();
		expect(lastFilter()).toEqual({
			status: null,
			sort: 'applied_at:desc',
			skillId: null,
			minAtsScore: null,
			badgeSkillId: null,
			page: 1
		});
	});

	it('TC-UX-503 a status tab writes ?status and starts again at page 1, keeping the sort', async () => {
		open('?sort=ats_score%3Adesc&page=3');
		await browser
			.getByTestId('status-tabs')
			.getByRole('button', { name: statusLabel('shortlisted') })
			.click();
		const url = new URL(lastHref(), 'http://localhost');
		expect(url.pathname).toBe(BASE);
		expect(url.searchParams.get('status')).toBe('shortlisted');
		expect(url.searchParams.get('sort')).toBe('ats_score:desc');
		expect(url.searchParams.has('page')).toBe(false);
	});

	it('TC-UX-503 the sort applies on change and is written to the URL', async () => {
		open();
		await browser.getByTestId('applicants-sort').selectOptions('ats_score:desc');
		expect(new URL(lastHref(), 'http://localhost').searchParams.get('sort')).toBe('ats_score:desc');
	});

	it('TC-UX-503 the minimum ATS score applies while typing, without leaving the field', async () => {
		open();
		await browser.getByTestId('applicants-min-ats').fill('65');
		await expect
			.poll(() => new URL(lastHref(), 'http://localhost').searchParams.get('min_ats'))
			.toBe('65');
		await expect.element(browser.getByTestId('applicants-min-ats')).toHaveFocus();
	});

	it('TC-UX-503 shows the filtered total and resets every filter at once', async () => {
		fx.total.value = 42;
		open(`?sort=ats_score%3Adesc&skill=${SKILL}&min_ats=50&page=2`);
		await expect
			.element(browser.getByTestId('applicants-total'))
			.toHaveTextContent(m.apps_filtered_total({ count: 42 }));
		await browser.getByRole('button', { name: m.apps_filters_reset() }).click();
		const url = new URL(lastHref(), 'http://localhost');
		expect(url.pathname).toBe(BASE);
		expect(url.search).toBe('');
	});

	it('TC-UX-503 an empty filtered list offers to reset the filters', async () => {
		fx.empty.value = true;
		open(`?skill=${SKILL}`);
		await expect.element(browser.getByText(m.apps_empty_filtered())).toBeVisible();
		const reset = browser.getByRole('link', { name: m.apps_filters_reset() });
		await expect.element(reset).toHaveAttribute('href', BASE);
	});

	it('TC-UX-503 the page is written to the URL with a crawlable link', async () => {
		open('?status=reviewed');
		await browser.getByRole('link', { name: m.common_pager_page({ page: 2 }) }).click();
		const url = new URL(lastHref(), 'http://localhost');
		expect(url.searchParams.get('page')).toBe('2');
		expect(url.searchParams.get('status')).toBe('reviewed');
	});

	it('TC-UX-503 from 1280px a visible "Pratinjau" button previews the applicant through ?selected', async () => {
		await browser.viewport(1280, 900);
		open();
		const preview = row(rina).getByRole('button', {
			name: m.apps_preview_applicant_open({ name: rina.user.full_name ?? '' })
		});
		await expect.element(preview).toHaveTextContent(m.apps_preview_button());
		await preview.click();
		expect(new URL(lastHref(), 'http://localhost').searchParams.get('selected')).toBe(rina.id);
		const pane = browser.getByRole('region', { name: m.apps_preview_applicant_label() });
		await expect
			.element(pane.getByRole('heading', { name: rina.user.full_name ?? '' }))
			.toBeVisible();
		await expect.element(pane).toHaveTextContent(rina.cover_letter ?? '');
	});

	it('TC-UX-503 a shared link with ?selected opens the preview at once', async () => {
		await browser.viewport(1280, 900);
		open(`?selected=${budi.id}`);
		const pane = browser.getByRole('region', { name: m.apps_preview_applicant_label() });
		await expect
			.element(pane.getByRole('heading', { name: budi.user.full_name ?? '' }))
			.toBeVisible();
	});

	it('TC-UX-503 the view switch writes ?view=board', async () => {
		open('?status=reviewed');
		await browser.getByRole('button', { name: m.apps_view_board() }).click();
		const url = new URL(lastHref(), 'http://localhost');
		expect(url.searchParams.get('view')).toBe('board');
	});

	it('TC-UX-503 the applicant profile goes back to the filtered list it came from', async () => {
		const list = open('?status=reviewed&sort=ats_score%3Adesc&page=2');
		await expect.element(browser.getByTestId('applicants-table')).toBeVisible();
		list.unmount();

		visit(`${BASE}/${budi.user.id}`, '/employer/applicants/[job_id]/[user_id]');
		render(Providers, {
			props: {
				component: ApplicantProfilePage,
				props: { jobId: JOB_ID, userId: budi.user.id }
			}
		});
		await expect
			.element(browser.getByTestId('applicant-profile-back'))
			.toHaveAttribute('href', `${BASE}?status=reviewed&sort=ats_score%3Adesc&page=2`);
	});

	it('TC-UX-503 without a stored list the profile goes back to the plain pipeline', async () => {
		visit(`${BASE}/${budi.user.id}`, '/employer/applicants/[job_id]/[user_id]');
		render(Providers, {
			props: {
				component: ApplicantProfilePage,
				props: { jobId: JOB_ID, userId: budi.user.id }
			}
		});
		await expect
			.element(browser.getByTestId('applicant-profile-back'))
			.toHaveAttribute('href', BASE);
	});
});

describe('TC-UX-509 the board moves cards through a menu and the same confirmation', () => {
	function column(status: string) {
		return browser.getByTestId('board-column').and(browser.getByRole('region', { name: status }));
	}

	it('TC-UX-509 ?view=board shows one column per status with its applicants', async () => {
		open('?view=board');
		const board = browser.getByRole('region', { name: m.apps_board_label() });
		await expect.element(board).toBeVisible();
		await expect.poll(() => board.getByTestId('board-column').all().length).toBe(6);
		await expect
			.element(column(statusLabel('submitted')).getByTestId('board-card'))
			.toHaveTextContent(rina.user.full_name ?? '');
		await expect
			.element(column(statusLabel('reviewed')).getByTestId('board-card'))
			.toHaveTextContent(budi.user.full_name ?? '');
		await expect
			.element(column(statusLabel('interview')).getByText(m.apps_board_column_empty()))
			.toBeVisible();
		await expect
			.element(browser.getByRole('button', { name: m.apps_view_board() }))
			.toHaveAttribute('aria-pressed', 'true');
	});

	it('TC-UX-509 a card moves through "Pindahkan ke…" only after the confirmation', async () => {
		open('?view=board');
		const card = column(statusLabel('submitted')).getByTestId('board-card');
		await card.getByTestId('status-menu').click();
		await browser.getByRole('menuitem', { name: statusLabel('shortlisted') }).click();
		const dialog = browser.getByTestId('status-confirm-dialog');
		await expect
			.element(dialog)
			.toHaveTextContent(m.apps_confirm_email_one({ name: rina.user.full_name ?? '' }));
		expect(nav.update).not.toHaveBeenCalled();
		await browser.getByTestId('status-confirm').click();
		expect(nav.update).toHaveBeenCalledWith({ id: rina.id, status: 'shortlisted' });
		await expect
			.element(column(statusLabel('shortlisted')).getByTestId('board-card'))
			.toHaveTextContent(rina.user.full_name ?? '');
		await expect
			.element(column(statusLabel('submitted')).getByTestId('board-card'))
			.not.toBeInTheDocument();
	});

	it('TC-UX-509 the move works by keyboard and Cancel keeps the card where it was', async () => {
		open('?view=board');
		const trigger = column(statusLabel('submitted')).getByTestId('status-menu');
		(trigger.element() as HTMLElement).focus();
		await userEvent.keyboard('{Enter}');
		await expect
			.element(browser.getByRole('menuitem', { name: statusLabel('reviewed') }))
			.toHaveFocus();
		await userEvent.keyboard('{Enter}');
		const cancel = browser
			.getByTestId('status-confirm-dialog')
			.getByRole('button', { name: m.apps_cancel() });
		await expect.element(cancel).toHaveFocus();
		await userEvent.keyboard('{Escape}');
		await expect.element(browser.getByTestId('status-confirm-dialog')).not.toBeInTheDocument();
		expect(nav.update).not.toHaveBeenCalled();
		await expect
			.element(column(statusLabel('submitted')).getByTestId('board-card'))
			.toHaveTextContent(rina.user.full_name ?? '');
		await expect.element(trigger).toHaveFocus();
	});

	it('TC-UX-509 a final status shows no move menu on its card', async () => {
		open('?view=board');
		const card = column(statusLabel('offered')).getByTestId('board-card');
		await expect.element(card.getByTestId('status-final')).toBeVisible();
		await expect.element(card.getByTestId('status-menu')).not.toBeInTheDocument();
		expect(fakePage.url.searchParams.get('view')).toBe('board');
	});
});

describe('TC-UX-502 focus after a status change or a cleared selection', () => {
	it('TC-UX-502 a confirmed change that empties the filtered list moves focus to its empty state', async () => {
		applyOnServer();
		open('?status=submitted');
		await chooseStatus(row(rina), 'reviewed');
		await browser.getByTestId('status-confirm').click();
		const heading = browser.getByRole('heading', { name: m.apps_empty_filtered() });
		await expect.element(heading).toBeVisible();
		await expect.element(heading).toHaveFocus();
	});

	it('TC-UX-502 "Bersihkan pilihan" keeps focus on the list by moving it to "select all"', async () => {
		open();
		await row(rina).getByTestId('applicant-select').click();
		await browser.getByRole('button', { name: m.apps_bulk_clear() }).click();
		await expect.element(browser.getByTestId('bulk-bar')).not.toBeInTheDocument();
		await expect.element(browser.getByTestId('select-all')).toHaveFocus();
	});

	it('TC-UX-502 the sticky bulk toolbar reserves its height in the scroll padding (WCAG 2.4.11)', async () => {
		await browser.viewport(320, 700);
		open();
		const root = document.documentElement;
		expect(root.style.scrollPaddingTop).toBe('');
		await row(rina).getByTestId('applicant-select').click();
		const bar = browser.getByTestId('bulk-bar');
		await expect.element(bar).toBeVisible();
		const height = Math.ceil(bar.element().getBoundingClientRect().height);
		await expect.poll(() => root.style.scrollPaddingTop).toContain(`${height}px`);
		await browser.getByRole('button', { name: m.apps_bulk_clear() }).click();
		await expect.poll(() => root.style.scrollPaddingTop).toBe('');
	});
});

describe('TC-UX-503 the pipeline follows URL changes it did not make', () => {
	it('TC-UX-503 "Reset filter" moves focus to the first filter instead of losing it', async () => {
		open(`?skill=${SKILL}&min_ats=50`);
		await browser.getByRole('button', { name: m.apps_filters_reset() }).click();
		await expect
			.element(browser.getByRole('button', { name: m.apps_filters_reset() }))
			.not.toBeInTheDocument();
		await expect.element(browser.getByTestId('applicants-sort')).toHaveFocus();
	});

	it('TC-UX-503 a URL change from outside the page (Back) clears the selection and the bulk failure', async () => {
		nav.bulk.mockRejectedValueOnce(new Error('conflict'));
		open();
		await row(rina).getByTestId('applicant-select').click();
		await expect.element(browser.getByTestId('bulk-bar')).toBeVisible();
		const { SvelteURL } = await import('svelte/reactivity');
		fakePage.url = new SvelteURL(`${BASE}?page=2`, 'http://localhost');
		await expect.element(browser.getByTestId('bulk-bar')).not.toBeInTheDocument();
		fakePage.url = new SvelteURL(BASE, 'http://localhost');
		await expect.element(browser.getByTestId('applicants-table')).toBeVisible();
		await expect.element(browser.getByTestId('bulk-bar')).not.toBeInTheDocument();
	});

	it('TC-UX-503 a pending minimum ATS score never rewrites a URL reached by Back', async () => {
		open();
		await browser.getByTestId('applicants-min-ats').fill('65');
		const { SvelteURL } = await import('svelte/reactivity');
		fakePage.url = new SvelteURL(`${BASE}?page=2`, 'http://localhost');
		await new Promise((r) => setTimeout(r, 700));
		expect(nav.goto).not.toHaveBeenCalled();
	});
});

describe('TC-UX-509 board focus, counts and column states', () => {
	function column(status: string) {
		return browser.getByTestId('board-column').and(browser.getByRole('region', { name: status }));
	}

	it('TC-UX-509 after a confirmed move focus follows the card to its new column', async () => {
		// The old column keeps another card, so the moved one fades out of it while focus moves.
		budi.status = 'submitted';
		open('?view=board');
		await column(statusLabel('submitted'))
			.getByTestId('board-card')
			.filter({ hasText: rina.user.full_name ?? '' })
			.getByTestId('status-menu')
			.click();
		await browser.getByRole('menuitem', { name: statusLabel('shortlisted') }).click();
		await browser.getByTestId('status-confirm').click();
		const moved = column(statusLabel('shortlisted')).getByTestId('board-card');
		await expect.element(moved).toHaveTextContent(rina.user.full_name ?? '');
		await expect.element(moved).toHaveFocus();
	});

	it('TC-UX-509 each column count is announced with what it counts', async () => {
		open('?view=board');
		const submitted = column(statusLabel('submitted'));
		await expect
			.element(submitted.getByText(m.apps_applicants_total({ count: 1 })))
			.toBeInTheDocument();
	});

	it('TC-UX-509 a column that failed to load shows its error under the column heading', async () => {
		fx.failing.add('reviewed');
		open('?view=board');
		const reviewed = column(statusLabel('reviewed'));
		await expect
			.element(reviewed.getByRole('heading', { level: 3, name: m.state_error_title() }))
			.toBeVisible();
	});

	it('TC-UX-509 a refetched column counts a moved card once, even when it is past its first page', async () => {
		applyOnServer();
		open('?view=board');
		await column(statusLabel('submitted')).getByTestId('status-menu').click();
		await browser.getByRole('menuitem', { name: statusLabel('shortlisted') }).click();
		fx.offPage.add(rina.id);
		await browser.getByTestId('status-confirm').click();
		await expect.element(browser.getByTestId('status-confirm-dialog')).not.toBeInTheDocument();
		const shortlisted = column(statusLabel('shortlisted'));
		await expect
			.element(shortlisted.getByText(m.apps_applicants_total({ count: 1 })))
			.toBeInTheDocument();
		await expect.element(shortlisted.getByTestId('board-card')).not.toBeInTheDocument();
	});
});

describe('TC-UX-502 a refused status change keeps the dialog usable', () => {
	it('TC-UX-502 a refused change shows its error in the open dialog and gives "Batal" focus', async () => {
		nav.update.mockRejectedValueOnce(new Error('conflict'));
		open();
		await chooseStatus(row(rina), 'reviewed');
		await browser.getByTestId('status-confirm').click();
		const dialog = browser.getByTestId('status-confirm-dialog');
		await expect.element(dialog.getByRole('alert')).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: m.apps_cancel() })).toHaveFocus();
	});

	it('TC-UX-502 a bulk change that fails gives "Batal" focus too', async () => {
		nav.bulk.mockRejectedValueOnce(new Error('conflict'));
		open();
		await row(rina).getByTestId('applicant-select').click();
		await row(budi).getByTestId('applicant-select').click();
		const bar = browser.getByTestId('bulk-bar');
		await bar.getByTestId('bulk-status').selectOptions('rejected');
		await bar.getByTestId('bulk-apply').click();
		await browser.getByTestId('status-confirm').click();
		const dialog = browser.getByTestId('status-confirm-dialog');
		await expect.element(dialog.getByRole('alert')).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: m.apps_cancel() })).toHaveFocus();
	});
});

describe('TC-UX-509 board focus when the moved card is not on screen', () => {
	function column(status: string) {
		return browser.getByTestId('board-column').and(browser.getByRole('region', { name: status }));
	}

	it('TC-UX-509 a card moved past the first page of its new column leaves focus on that column', async () => {
		applyOnServer();
		open('?view=board');
		await column(statusLabel('submitted')).getByTestId('status-menu').click();
		await browser.getByRole('menuitem', { name: statusLabel('shortlisted') }).click();
		fx.offPage.add(rina.id);
		await browser.getByTestId('status-confirm').click();
		await expect.element(browser.getByTestId('status-confirm-dialog')).not.toBeInTheDocument();
		await expect
			.element(column(statusLabel('shortlisted')).getByRole('heading', { level: 2 }))
			.toHaveFocus();
	});

	it('TC-UX-509 a card moved into a column that failed to load leaves focus on that column', async () => {
		fx.failing.add('shortlisted');
		open('?view=board');
		await column(statusLabel('submitted')).getByTestId('status-menu').click();
		await browser.getByRole('menuitem', { name: statusLabel('shortlisted') }).click();
		await browser.getByTestId('status-confirm').click();
		await expect.element(browser.getByTestId('status-confirm-dialog')).not.toBeInTheDocument();
		await expect
			.element(column(statusLabel('shortlisted')).getByRole('heading', { level: 2 }))
			.toHaveFocus();
	});
});

describe('TC-UX-509 the board scrolls sideways inside itself, never the page (UI-13)', () => {
	for (const width of [320, 1280]) {
		it(`TC-UX-509 at ${width}px the page is no wider than the viewport`, async () => {
			await browser.viewport(width, 800);
			const screen = open('?view=board');
			// The shell's page gutter, which the board's negative margin bleeds into on compact.
			screen.container.style.paddingInline = '16px';
			await expect.poll(() => browser.getByTestId('board-column').all().length).toBe(6);
			expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
		});
	}
});

describe('TC-UX-503 the badge filter keeps its chosen skill as an option', () => {
	const RUST = '0192a3b4-0000-7000-8000-0000000000c9';

	it('TC-UX-503 on the board a badge skill outside the job skills stays chosen, by its name', async () => {
		open(`?view=board&badge=${RUST}&badge_name=Rust`);
		const select = browser.getByTestId('applicants-badge-skill');
		await expect.element(select).toHaveValue(RUST);
		await expect.element(select.getByRole('option', { name: 'Rust' })).toBeInTheDocument();
		expect(lastFilter()).toMatchObject({ badgeSkillId: RUST });
	});

	it('TC-UX-503 a link without the name still shows the chosen badge skill as chosen', async () => {
		fx.empty.value = true;
		open(`?badge=${RUST}`);
		await expect.element(browser.getByTestId('applicants-badge-skill')).toHaveValue(RUST);
	});

	it('TC-UX-503 choosing a badge skill writes its name next to its id', async () => {
		open();
		await browser.getByTestId('applicants-badge-skill').selectOptions(SKILL);
		const url = new URL(lastHref(), 'http://localhost');
		expect(url.searchParams.get('badge')).toBe(SKILL);
		expect(url.searchParams.get('badge_name')).toBe('Go');
	});
});

describe('TC-UX-503 the pipeline list fits its pane', () => {
	/**
	 * The width the shell leaves the page at each window width (the rail and the page margins,
	 * measured on the stack): 632px at 768, 872px at 1024 and, from 1280, a page whose list
	 * column beside the 26rem preview pane is 512px wide.
	 */
	const PAGE_WIDTH: Record<number, number> = { 768: 632, 1024: 872, 1280: 952 };

	function openIn(width: number) {
		const screen = open();
		screen.container.style.width = `${PAGE_WIDTH[width]}px`;
		return screen;
	}

	function fitsTable() {
		const table = browser.getByTestId('applicants-table').element() as HTMLElement;
		const box = table.parentElement ?? table;
		return box.scrollWidth <= box.clientWidth;
	}

	for (const width of [768, 1024]) {
		it(`TC-UX-503 at ${width}px "Pindahkan ke…" shows in each row without scrolling the table`, async () => {
			await browser.viewport(width, 900);
			const screen = openIn(width);
			await expect.element(row(rina)).toBeVisible();
			expect(fitsTable()).toBe(true);
			const menu = row(rina).getByTestId('status-menu').element().getBoundingClientRect();
			const host = screen.container.getBoundingClientRect();
			expect(menu.right).toBeLessThanOrEqual(Math.min(host.right, window.innerWidth));
		});
	}

	it('TC-UX-503 the list-detail rows stay short: the status sits under the name, no own column', async () => {
		await browser.viewport(1280, 900);
		openIn(1280);
		await expect.element(row(rina)).toBeVisible();
		expect(fitsTable()).toBe(true);
		expect(
			browser.getByRole('columnheader', { name: m.apps_col_status() }).elements()
		).toHaveLength(0);
		const height = row(rina).element().getBoundingClientRect().height;
		expect(height).toBeLessThanOrEqual(120);
	});

	it('TC-UX-503 the preview pane only shows beside a list that has applicants', async () => {
		await browser.viewport(1280, 900);
		fx.empty.value = true;
		open();
		await expect
			.element(browser.getByRole('heading', { name: m.apps_applicants_empty_title() }))
			.toBeVisible();
		await expect
			.element(browser.getByRole('region', { name: m.apps_preview_applicant_label() }))
			.not.toBeInTheDocument();
		await expect
			.element(browser.getByText(m.apps_preview_applicant_empty_title()))
			.not.toBeInTheDocument();
	});
});

describe('TC-UX-503 compact filters', () => {
	it('TC-UX-503 below 768px the filters open from a "Filter" button that counts them', async () => {
		await browser.viewport(375, 800);
		open(`?skill=${SKILL}&min_ats=50`);
		await expect.element(browser.getByTestId('applicants-sort')).toBeVisible();
		await expect.element(browser.getByTestId('applicants-skill')).not.toBeInTheDocument();
		const trigger = browser.getByTestId('applicants-filter-trigger');
		await expect
			.element(trigger)
			.toHaveAccessibleName(new RegExp(m.apps_filters_active_count({ count: 2 })));
		expect(row(rina).element().getBoundingClientRect().top).toBeLessThan(800);

		await trigger.click();
		const sheet = browser.getByRole('dialog', { name: m.apps_filters_title() });
		await expect.element(sheet.getByTestId('applicants-skill')).toHaveValue(SKILL);
		await expect.element(sheet.getByTestId('applicants-min-ats')).toHaveValue(50);
		await sheet.getByTestId('applicants-badge-skill').selectOptions(SKILL);
		expect(new URL(lastHref(), 'http://localhost').searchParams.get('badge')).toBe(SKILL);
	});
});

// U7 leftover from U5: "Pindahkan ke…" was reported cut off at 768 and 1280 px. The "…" is part
// of the label (a menu follows); the label itself must never be clipped. The page is measured at
// the width the shell leaves it: the 88px rail and the main's padding at 768, the expanded rail
// and the list column of the list-detail layout at 1280.
describe('TC-UX-502 the status menu label is never clipped', () => {
	for (const [viewport, main] of [
		[768, 632],
		[1024, 888],
		[1280, 952]
	] as const) {
		it(`TC-UX-502 at ${viewport}px every "Pindahkan ke…" shows its whole label`, async () => {
			await browser.viewport(viewport, 900);
			document.body.style.width = `${main}px`;
			try {
				open();
				await expect.element(row(rina).getByTestId('status-menu')).toBeVisible();
				const triggers = [...document.querySelectorAll<HTMLElement>('[data-testid="status-menu"]')];
				expect(triggers.length).toBeGreaterThan(0);
				for (const t of triggers) {
					expect(t.textContent?.trim()).toBe(m.apps_move_to());
					// Whole pixels: a sub-pixel width rounds the client width down by one.
					expect(t.scrollWidth).toBeLessThanOrEqual(t.clientWidth + 1);
					const cell = t.closest('td');
					if (!cell) throw new Error('no cell');
					expect(t.getBoundingClientRect().right).toBeLessThanOrEqual(
						cell.getBoundingClientRect().right + 0.5
					);
				}
			} finally {
				document.body.style.removeProperty('width');
			}
		});
	}
});

describe('TC-UX-701 (U7 polish) pipeline list layout', () => {
	it('TC-UX-701 at lg the Daftar/Papan toggle is centred on the status chip row', async () => {
		await browser.viewport(1280, 900);
		open();
		const chip = browser.getByTestId('status-tabs').getByRole('button').first();
		await expect.element(chip).toBeVisible();
		const toggle = browser.getByRole('group', { name: m.apps_view_label() }).getByRole('button');
		const mid = (r: DOMRect) => r.top + r.height / 2;
		const a = mid(chip.element().getBoundingClientRect());
		const b = mid(toggle.first().element().getBoundingClientRect());
		expect(Math.abs(a - b)).toBeLessThan(1);
	});

	it('TC-UX-701 on mobile the last applicant card keeps its border', async () => {
		await browser.viewport(375, 800);
		open();
		const rows = browser.getByTestId('applicant-row');
		await expect.element(rows.last()).toBeVisible();
		const widths = rows.elements().map((el) => getComputedStyle(el).borderTopWidth);
		expect(widths).toEqual(widths.map(() => '1px'));
	});
});
