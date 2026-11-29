import { describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-UX-701 (U7 polish, FR-801, FR-805): the campus dashboard shows each figure once. The count
// of verified students is a tile of the affiliation row; the statistics row of the applications
// and internships does not repeat it under the same label.

vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});

const ok = <T>(data: T) => ({
	data,
	isPending: false,
	isSuccess: true,
	isError: false,
	isFetching: false,
	error: null,
	refetch: vi.fn()
});

vi.mock('#lib/features/organization/queries.js', async (original) => ({
	...(await original<object>()),
	createMyOrganizationQuery: () =>
		ok({ id: '0192a3b4-0000-7000-8000-000000000301', type: 'campus', name: 'Kampus Demo' })
}));
vi.mock('./queries', async (original) => ({
	...(await original<object>()),
	createCampusDashboardQuery: () => ok({ affiliations: { pending: 2, verified: 7, rejected: 1 } }),
	createCampusStatsQuery: () =>
		ok({
			verified_students: 7,
			students_with_applications: 4,
			applications_by_status: {
				submitted: 3,
				reviewed: 2,
				shortlisted: 1,
				interview: 1,
				offered: 0,
				rejected: 1
			},
			internship: { total: 5, active: 3, completed: 1, dropped_out: 1 },
			campus_only_jobs_active: 2
		})
}));

const { default: Providers } = await import('#lib/features/applications/Providers.testing.svelte');
const { default: CampusDashboardPage } = await import('./CampusDashboardPage.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

describe('TC-UX-701 campus dashboard tiles', () => {
	it('TC-UX-701 "Mahasiswa terverifikasi" is shown once, in the affiliation row', async () => {
		visit('/campus', '/campus');
		render(Providers, { props: { component: CampusDashboardPage } });
		await expect.element(browser.getByTestId('campus-stats')).toBeVisible();
		await expect.element(browser.getByTestId('count-verified')).toHaveTextContent('7');
		const labels = [...document.querySelectorAll('dt')].map((dt) => dt.textContent?.trim());
		expect(labels.filter((l) => l === m.campus_dash_verified())).toHaveLength(1);
		// The statistics row keeps the figures only it has.
		const stats = browser.getByTestId('campus-stats');
		await expect.element(stats).toHaveTextContent(m.campus_dash_applying());
		await expect.element(stats).toHaveTextContent(m.campus_dash_internship_total());
		await expect.element(stats).toHaveTextContent(m.campus_dash_internship_active());
	});
});
