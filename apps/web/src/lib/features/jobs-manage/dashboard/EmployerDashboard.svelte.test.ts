import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-UX-501 (U5, UI-05, H-07/employer-02, design doc §B.9): the employer dashboard is built from
// the existing endpoints. The page heading is the organization's name with its verification
// state and "Buat lowongan"; the KPI cards show the numbers the contract gives (job status
// counts, posts left) and hide a card whose number it does not give; "Perlu tindakan" lists real
// counts with links; the onboarding checklist reads real data and can be hidden in this browser;
// the recent jobs link to their applicants. The generic Empty is never the whole dashboard.

vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

type Slot = { data?: unknown; error?: unknown; pending?: boolean };

const fx = $state({
	org: {} as Slot,
	recent: {} as Slot,
	busiest: {} as Slot,
	unreviewed: {} as Record<string, number>,
	unreviewedError: null as unknown,
	entitlements: {} as Slot,
	analytics: {} as Slot,
	members: {} as Slot,
	invitations: {} as Slot
});

const refetch = vi.hoisted(() => vi.fn(async () => {}));

vi.mock('./queries', async () => {
	const { isNoOrganization } = await vi.importActual<
		typeof import('#lib/features/organization/queries.js')
	>('#lib/features/organization/queries.js');
	const query = (get: () => Slot) => ({
		get data() {
			return get().data;
		},
		get error() {
			return get().error ?? null;
		},
		get isPending() {
			return get().pending ?? false;
		},
		get isError() {
			return get().error != null;
		},
		get isSuccess() {
			return !get().pending && get().error == null;
		},
		refetch
	});
	return {
		isNoOrganization,
		createMyOrganizationQuery: () => query(() => fx.org),
		createRecentJobsQuery: () => query(() => fx.recent),
		createBusiestJobsQuery: () => query(() => fx.busiest),
		createUnreviewedQueries: (jobs: () => { id: string; title: string }[]) => ({
			get rows() {
				return jobs().map((job) => ({ job, count: fx.unreviewed[job.id] ?? 0 }));
			},
			isPending: false,
			get isError() {
				return fx.unreviewedError != null;
			},
			get error() {
				return fx.unreviewedError;
			},
			refetch
		}),
		createEntitlementsQuery: () => query(() => fx.entitlements),
		createAnalyticsTotalsQuery: () => query(() => fx.analytics),
		createTeamQuery: () => query(() => fx.members),
		createInvitationsQuery: () => query(() => fx.invitations)
	};
});

// The "no organization yet" prompt reads the organization itself.
vi.mock('#lib/features/organization/queries.js', async (importOriginal) => {
	const actual = await importOriginal<typeof import('#lib/features/organization/queries.js')>();
	return {
		...actual,
		createMyOrganizationQuery: () => ({
			get data() {
				return fx.org.data;
			},
			get error() {
				return fx.org.error ?? null;
			},
			get isPending() {
				return fx.org.pending ?? false;
			},
			get isError() {
				return fx.org.error != null;
			},
			refetch
		})
	};
});

const { ApiError } = await import('#lib/api/errors.js');
const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: EmployerDashboard } = await import('./EmployerDashboard.svelte');
const { ONBOARDING_DISMISSED_KEY } = await import('./dismissal.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function organization(o: Record<string, unknown> = {}) {
	return {
		id: 'org-1',
		type: 'company',
		name: 'PT Maju Jaya',
		slug: 'pt-maju-jaya',
		logo_url: 'https://cdn.example/logo.png',
		description: 'Kami membangun produk logistik.',
		verification_status: 'pending',
		verification_note: null,
		my_role: 'owner',
		photos: [],
		...o
	};
}

function job(id: string, title: string, status: string, applications: number, posted = true) {
	return {
		id,
		slug: id,
		title,
		status,
		application_count: applications,
		posted_at: posted ? '2026-11-20T08:00:00Z' : null,
		created_at: '2026-11-19T08:00:00Z',
		updated_at: '2026-11-20T08:00:00Z',
		employment_type: 'full_time',
		experience_level: 'entry',
		location_city: 'Jakarta',
		is_remote: false,
		is_featured: false,
		is_sponsored: false,
		application_deadline: null,
		view_count: 10,
		closed_at: null,
		visibility: 'public',
		moderation_status: 'approved'
	};
}

const counts = { draft: 2, active: 5, closed: 1, expired: 0 };
const BACKEND = job('j2', 'Backend Engineer', 'active', 12);
const ANALYST = job('j1', 'Data Analyst', 'active', 3);
const DRAFT = job('j3', 'Desainer Produk', 'draft', 0, false);

function page1(items: unknown[], c = counts) {
	return {
		items,
		meta: { page: 1, per_page: 5, total: items.length, total_pages: 1, status_counts: c }
	};
}

function entitlements(e: Record<string, unknown> = {}) {
	return {
		plan_name: 'Starter',
		trial: false,
		valid_until: null,
		unlimited_posts: false,
		subscription_posts_remaining: 2,
		post_credits_remaining: 1,
		featured: false,
		sponsored: false,
		...e
	};
}

function ready() {
	fx.org = { data: organization() };
	fx.recent = { data: page1([BACKEND, ANALYST, DRAFT]) };
	fx.busiest = { data: page1([BACKEND, ANALYST]) };
	fx.unreviewed = { j2: 12, j1: 0 };
	fx.unreviewedError = null;
	fx.entitlements = { data: entitlements() };
	fx.analytics = {
		data: {
			profile_views: null,
			followers: null,
			total_jobs: 8,
			active_jobs: 5,
			total_applications: 41
		}
	};
	fx.members = { data: [{ id: 'm1', user_id: 'u1', role: 'owner', email: null, joined_at: null }] };
	fx.invitations = { data: [] };
}

const kpi = (label: string) => page.getByRole('link', { name: new RegExp(`^${label}\\b`) });

beforeEach(() => {
	ready();
	refetch.mockClear();
	try {
		localStorage.clear();
	} catch {
		// Storage blocked: the dismissal lives in memory, which the tests below do not rely on.
	}
});

describe('TC-UX-501 employer dashboard renders status from data', () => {
	it('TC-UX-501 the heading is the organization name with its verification state and "Buat lowongan"', async () => {
		render(Providers, { props: { component: EmployerDashboard } });
		await expect
			.element(page.getByRole('heading', { level: 1, name: 'PT Maju Jaya' }))
			.toBeVisible();
		const verification = page.getByRole('link', {
			name: m.employer_dash_verification({ status: m.org_status_pending() })
		});
		await expect
			.element(verification)
			.toHaveAttribute('href', '/employer/organization#verification');
		await expect
			.element(page.getByRole('link', { name: m.shell_nav_create_job(), exact: true }))
			.toHaveAttribute('href', '/employer/jobs/new');
	});

	it('TC-UX-501 KPI cards show the counts of the contract as large tabular numbers with their links', async () => {
		render(Providers, { props: { component: EmployerDashboard } });
		const active = kpi(m.employer_dash_kpi_active());
		await expect.element(active).toHaveTextContent('5');
		await expect.element(active).toHaveAttribute('href', '/employer/jobs?status=active');
		await expect.element(kpi(m.employer_dash_kpi_draft())).toHaveTextContent('2');
		await expect
			.element(kpi(m.employer_dash_kpi_draft()))
			.toHaveAttribute('href', '/employer/jobs?status=draft');
		await expect.element(kpi(m.employer_dash_kpi_quota())).toHaveTextContent('3');
		await expect.element(kpi(m.employer_dash_kpi_applicants())).toHaveTextContent('41');
		const value = active.element().querySelector('[data-kpi-value]');
		expect(value?.textContent?.trim()).toBe('5');
		expect(value?.className).toContain('text-display-lg');
		expect(value?.className).toContain('tabular-nums');
	});

	it('TC-UX-501 hides a card whose number the contract does not give, never a fake 0', async () => {
		fx.analytics = { error: new ApiError({ status: 403, code: 'FORBIDDEN', message: 'no plan' }) };
		fx.entitlements = {
			data: entitlements({ unlimited_posts: true, subscription_posts_remaining: 0 })
		};
		render(Providers, { props: { component: EmployerDashboard } });
		await expect.element(kpi(m.employer_dash_kpi_active())).toBeVisible();
		await expect.element(kpi(m.employer_dash_kpi_applicants())).not.toBeInTheDocument();
		await expect.element(page.getByText(m.employer_dash_kpi_applicants())).not.toBeInTheDocument();
		await expect
			.element(kpi(m.employer_dash_kpi_quota()))
			.toHaveTextContent(m.employer_dash_kpi_unlimited());
	});

	it('TC-UX-501 a failed count offers a retry in its card instead of a number', async () => {
		fx.entitlements = {
			error: new ApiError({ status: 503, code: 'SERVICE_UNAVAILABLE', message: 'x' })
		};
		render(Providers, { props: { component: EmployerDashboard } });
		const card = page.getByTestId('kpi-quota');
		await expect.element(card).toHaveTextContent(m.employer_dash_kpi_quota());
		await card.getByRole('button', { name: m.state_error_retry() }).click();
		expect(refetch).toHaveBeenCalled();
	});

	it('TC-UX-501 "Perlu tindakan" lists the real counts with links to act on them', async () => {
		fx.entitlements = {
			data: entitlements({ subscription_posts_remaining: 0, post_credits_remaining: 0 })
		};
		render(Providers, { props: { component: EmployerDashboard } });
		const region = page.getByRole('region', { name: m.employer_dash_actions_title() });
		const unreviewed = region.getByRole('link', {
			name: new RegExp(`${m.employer_dash_action_unreviewed({ count: 12 })}.*Backend Engineer`)
		});
		await expect
			.element(unreviewed)
			.toHaveAttribute('href', '/employer/applicants/j2?status=submitted');
		await expect
			.element(region.getByRole('link', { name: m.employer_dash_action_drafts({ count: 2 }) }))
			.toHaveAttribute('href', '/employer/jobs?status=draft');
		await expect
			.element(region.getByRole('link', { name: m.employer_dash_action_quota() }))
			.toHaveAttribute('href', '/employer/billing');
		// Data Analyst has no unreviewed applicant: no row for it.
		await expect.element(region.getByText('Data Analyst')).not.toBeInTheDocument();
	});

	it('TC-UX-501 nothing waiting says so, and the generic Empty is never shown', async () => {
		fx.unreviewed = {};
		fx.recent = { data: page1([], { draft: 0, active: 0, closed: 0, expired: 0 }) };
		fx.busiest = { data: page1([], { draft: 0, active: 0, closed: 0, expired: 0 }) };
		render(Providers, { props: { component: EmployerDashboard } });
		const region = page.getByRole('region', { name: m.employer_dash_actions_title() });
		await expect.element(region).toHaveTextContent(m.employer_dash_actions_none());
		await expect.element(page.getByText(m.area_empty_body())).not.toBeInTheDocument();
		await expect.element(page.getByText(m.state_empty_title())).not.toBeInTheDocument();
		// The recent jobs say what to do next instead of an empty table.
		await expect.element(page.getByText(m.employer_dash_recent_empty())).toBeVisible();
	});

	it('TC-UX-501 the onboarding checklist shows progress from the data and can be hidden here', async () => {
		render(Providers, { props: { component: EmployerDashboard } });
		const region = page.getByRole('region', { name: m.employer_dash_onboarding_title() });
		// Profile done (description and logo), verification in review, a published job, no teammate.
		await expect
			.element(region.getByRole('progressbar', { name: m.employer_dash_onboarding_label() }))
			.toHaveAttribute('aria-valuenow', '50');
		await expect
			.element(region.getByText(m.employer_dash_onboarding_progress({ done: 2, total: 4 })))
			.toBeVisible();
		await expect
			.element(region.getByRole('link', { name: new RegExp(m.employer_dash_onboarding_team()) }))
			.toHaveAttribute('href', '/employer/organization#members');
		await expect
			.element(region.getByRole('listitem').nth(1))
			.toHaveTextContent(m.org_status_pending());

		await region
			.getByRole('button', { name: new RegExp(m.employer_dash_onboarding_hide()) })
			.click();
		await expect.element(region).not.toBeInTheDocument();
		const show = page.getByRole('button', { name: m.employer_dash_onboarding_show() });
		await expect.element(show).toHaveFocus();
		expect(localStorage.getItem(ONBOARDING_DISMISSED_KEY)).toContain('org-1');

		await show.click();
		await expect
			.element(page.getByRole('region', { name: m.employer_dash_onboarding_title() }))
			.toBeVisible();
	});

	it('TC-UX-501 a pending invitation completes the teammate step', async () => {
		fx.invitations = {
			data: [
				{
					id: 'i1',
					email: 'rekan@contoh.id',
					role: 'recruiter',
					expires_at: '2026-12-01T00:00:00Z',
					created_at: '2026-11-24T00:00:00Z'
				}
			]
		};
		render(Providers, { props: { component: EmployerDashboard } });
		const region = page.getByRole('region', { name: m.employer_dash_onboarding_title() });
		await expect
			.element(region.getByRole('progressbar', { name: m.employer_dash_onboarding_label() }))
			.toHaveAttribute('aria-valuenow', '75');
	});

	it('TC-UX-501 recent jobs are a compact table linking each published job to its applicants', async () => {
		render(Providers, { props: { component: EmployerDashboard } });
		const table = page.getByRole('table', { name: m.employer_dash_recent_title() });
		await expect.element(table).toBeVisible();
		await expect
			.element(
				table.getByRole('link', {
					name: m.employer_dash_recent_applicants({ count: 12, title: 'Backend Engineer' })
				})
			)
			.toHaveAttribute('href', '/employer/applicants/j2');
		await expect
			.element(table.getByRole('link', { name: 'Backend Engineer', exact: true }))
			.toHaveAttribute('href', '/employer/jobs/j2');
		// A draft has no applicants yet: no link for it.
		await expect
			.element(
				table.getByRole('link', {
					name: m.employer_dash_recent_applicants({ count: 0, title: 'Desainer Produk' })
				})
			)
			.not.toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: m.employer_dash_recent_all() }))
			.toHaveAttribute('href', '/employer/jobs');
	});

	it('TC-UX-501 without an organization it shows the setup prompt, not the status', async () => {
		fx.org = {
			error: new ApiError({ status: 404, code: 'ORGANIZATION_NOT_FOUND', message: 'none' })
		};
		render(Providers, { props: { component: EmployerDashboard } });
		await expect.element(page.getByTestId('organization-prompt')).toBeVisible();
		await expect.element(page.getByRole('heading', { level: 1 })).toBeVisible();
		await expect.element(kpi(m.employer_dash_kpi_active())).not.toBeInTheDocument();
	});

	it('TC-UX-501 a refetch of the missing organization keeps the prompt instead of reloading it', async () => {
		const missing = new ApiError({ status: 404, code: 'ORGANIZATION_NOT_FOUND', message: 'none' });
		fx.org = { error: missing };
		render(Providers, { props: { component: EmployerDashboard } });
		const prompt = page.getByTestId('organization-prompt');
		await expect.element(prompt).toBeVisible();
		const shown = prompt.element();

		// A refetch of a query without data is pending again (TanStack Query v5) until the next
		// 404. Swapping the prompt for a skeleton then would mount it again, and its mount would
		// refetch: a request loop that ends in 429.
		fx.org = { pending: true };
		await expect.element(page.getByText(m.state_loading())).not.toBeInTheDocument();
		await expect.element(prompt).toBeVisible();
		fx.org = { error: missing };
		await expect.element(prompt).toBeVisible();
		expect(prompt.element(), 'the same prompt stays mounted').toBe(shown);
	});

	it('TC-UX-501 loading shows a skeleton, a failure the error state with a retry', async () => {
		fx.org = { pending: true };
		const view = render(Providers, { props: { component: EmployerDashboard } });
		await expect.element(page.getByText(m.state_loading())).toBeInTheDocument();
		await expect.element(kpi(m.employer_dash_kpi_active())).not.toBeInTheDocument();
		view.unmount();

		fx.org = { error: new ApiError({ status: 500, code: 'INTERNAL', message: 'boom' }) };
		render(Providers, { props: { component: EmployerDashboard } });
		await page.getByRole('button', { name: m.state_error_retry() }).click();
		expect(refetch).toHaveBeenCalled();
	});

	it('TC-UX-501 a member without access sees the permission state', async () => {
		fx.org = { error: new ApiError({ status: 403, code: 'ROLE_NOT_ALLOWED', message: 'no' }) };
		render(Providers, { props: { component: EmployerDashboard } });
		await expect
			.element(page.getByRole('heading', { level: 1, name: m.state_forbidden_title() }))
			.toBeVisible();
	});
});

describe('TC-UX-501 the dashboard claims only what its data shows', () => {
	it('TC-UX-501 the applicants card links to the jobs with the most applicants', async () => {
		render(Providers, { props: { component: EmployerDashboard } });
		await expect
			.element(kpi(m.employer_dash_kpi_applicants()))
			.toHaveAttribute('href', '/employer/jobs?sort=application_count:desc');
	});

	it('TC-UX-501 with more active jobs than it checks, "Perlu tindakan" says which jobs it looked at', async () => {
		fx.unreviewed = {};
		fx.recent = { data: page1([], { draft: 0, active: 7, closed: 0, expired: 0 }) };
		const busiest = page1([BACKEND, ANALYST], { draft: 0, active: 7, closed: 0, expired: 0 });
		fx.busiest = { data: { ...busiest, meta: { ...busiest.meta, total: 7, total_pages: 4 } } };
		render(Providers, { props: { component: EmployerDashboard } });
		const region = page.getByRole('region', { name: m.employer_dash_actions_title() });
		await expect
			.element(region)
			.toHaveTextContent(m.employer_dash_actions_none_partial({ count: 2 }));
		await expect.element(region).not.toHaveTextContent(m.employer_dash_actions_none());
	});

	it('TC-UX-501 unknown entitlements are not "nothing to do": the section offers a retry', async () => {
		fx.unreviewed = {};
		fx.recent = { data: page1([], { draft: 0, active: 0, closed: 0, expired: 0 }) };
		fx.busiest = { data: page1([], { draft: 0, active: 0, closed: 0, expired: 0 }) };
		fx.entitlements = {
			error: new ApiError({ status: 503, code: 'SERVICE_UNAVAILABLE', message: 'x' })
		};
		render(Providers, { props: { component: EmployerDashboard } });
		const region = page.getByRole('region', { name: m.employer_dash_actions_title() });
		await expect.element(region.getByRole('button', { name: m.state_error_retry() })).toBeVisible();
		await expect.element(region).not.toHaveTextContent(m.employer_dash_actions_none());
	});

	it('TC-UX-501 the checklist waits for the team before it counts the teammate step', async () => {
		fx.members = { pending: true };
		render(Providers, { props: { component: EmployerDashboard } });
		await expect.element(kpi(m.employer_dash_kpi_active())).toBeVisible();
		await expect
			.element(page.getByRole('region', { name: m.employer_dash_onboarding_title() }))
			.not.toBeInTheDocument();
	});
});
