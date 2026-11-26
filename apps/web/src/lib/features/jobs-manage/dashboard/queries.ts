import { createQueries, createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type { operations } from '#lib/api/schema.js';
import { appKeys } from '#lib/features/applications/queries.js';
import type { OrganizationAnalytics } from '#lib/features/applications/types.js';
import { orgKeys } from '#lib/features/organization/queries.js';
import type { Member } from '#lib/features/organization/types.js';
import { jobKeys } from '../queries';
import type { MyJobPage } from '../types';

export { createEntitlementsQuery } from '../queries';
export {
	createInvitationsQuery,
	createMyOrganizationQuery,
	isNoOrganization
} from '#lib/features/organization/queries.js';

/** Rows of the recent jobs table and jobs checked for unreviewed applicants. */
export const DASHBOARD_JOBS = 5;

/**
 * Keys of the dashboard reads. They sit under the job lists and the applicant lists, so every
 * job or status change that refreshes those lists refreshes the dashboard too.
 */
export const dashboardKeys = {
	recent: [...jobKeys.lists, 'dashboard', 'recent'] as const,
	busiest: [...jobKeys.lists, 'dashboard', 'busiest'] as const,
	unreviewed: (jobId: string) => [...appKeys.applicants(jobId), 'dashboard', 'unreviewed'] as const
};

type MyJobsQuery = NonNullable<operations['listMyJobs']['parameters']['query']>;

async function myJobs(query: MyJobsQuery): Promise<MyJobPage> {
	const res = await api.GET('/jobs/my', { params: { query } });
	if (!res.data) throw new Error('empty job response');
	return { items: res.data.data, meta: res.data.meta };
}

/**
 * `GET /jobs/my` (FR-306), newest first: the recent jobs table and, through
 * `meta.status_counts`, the job counts of the whole organization.
 */
export function createRecentJobsQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: dashboardKeys.recent,
		queryFn: () => myJobs({ sort: 'posted_at:desc', page: 1, per_page: DASHBOARD_JOBS }),
		enabled: enabled(),
		refetchOnWindowFocus: true
	}));
}

/** `GET /jobs/my?status=active`, most applications first: the jobs most likely to need review. */
export function createBusiestJobsQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: dashboardKeys.busiest,
		queryFn: () =>
			myJobs({
				status: 'active',
				sort: 'application_count:desc',
				page: 1,
				per_page: DASHBOARD_JOBS
			}),
		enabled: enabled(),
		refetchOnWindowFocus: true
	}));
}

/**
 * `GET /organizations/me/members` once the organization is known, under the member list's key
 * so both share one cache entry.
 */
export function createTeamQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: orgKeys.members,
		queryFn: async (): Promise<Member[]> => {
			const res = await api.GET('/organizations/me/members');
			if (!res.data) throw new Error('empty organization response');
			return res.data.data;
		},
		enabled: enabled()
	}));
}

/**
 * `GET /analytics/organization` once the organization is known, under the analytics page's key:
 * `total_applications`. A plan without analytics answers `403 FORBIDDEN` and the card is hidden.
 */
export function createAnalyticsTotalsQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: [...appKeys.analytics, 'organization'] as const,
		queryFn: async (): Promise<OrganizationAnalytics> => {
			const res = await api.GET('/analytics/organization');
			if (!res.data) throw new Error('empty application response');
			return res.data.data;
		},
		enabled: enabled()
	}));
}

/**
 * `GET /jobs/{job_id}/applicants?status=submitted` with one row per job (FR-336): `meta.total`
 * is the number of applicants nobody has reviewed yet.
 */
export function createUnreviewedQueries(jobs: () => { id: string; title: string }[]) {
	return createQueries(() => {
		const list = jobs();
		return {
			queries: list.map((job) => ({
				queryKey: dashboardKeys.unreviewed(job.id),
				queryFn: async (): Promise<number> => {
					const res = await api.GET('/jobs/{job_id}/applicants', {
						params: {
							path: { job_id: job.id },
							query: { status: 'submitted', page: 1, per_page: 1 }
						}
					});
					if (!res.data) throw new Error('empty application response');
					return res.data.meta.total;
				},
				refetchOnWindowFocus: true
			})),
			combine: (results) => ({
				rows: list.map((job, i) => ({ job, count: results[i]?.data ?? 0 })),
				isPending: results.some((r) => r.isPending),
				isError: results.some((r) => r.isError),
				error: results.find((r) => r.isError)?.error ?? null,
				refetch: () => Promise.all(results.filter((r) => r.isError).map((r) => r.refetch()))
			})
		};
	});
}
