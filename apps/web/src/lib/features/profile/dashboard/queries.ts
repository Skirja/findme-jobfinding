import { createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { appKeys } from '#lib/features/applications/queries.js';
import type { MyApplicationPage, MyApplicationsSort } from '#lib/features/applications/types.js';
import { savedKeys } from '#lib/features/saved/queries.js';
import type { SavedJobPage } from '#lib/features/saved/types.js';

/**
 * Rows read for the momentum card: the newest applications, enough to count a typical week
 * exactly; a busier week is shown as "at least" (momentum.ts).
 */
export const MOMENTUM_PAGE_SIZE = 50;

/**
 * Keys of the dashboard reads. They sit under the applications and saved-jobs keys, with the
 * same page shape, so every mutation that invalidates those lists refreshes the dashboard too.
 */
export const dashboardKeys = {
	recent: (sort: MyApplicationsSort) => [...appKeys.mine, 'dashboard', sort] as const,
	saved: [...savedKeys.jobs, 'dashboard'] as const
};

/**
 * `GET /applications` (FR-334), newest first by `sort`: the source of the momentum counts and,
 * through `meta.total`, of the number of applications.
 */
export function createRecentApplicationsQuery(sort: MyApplicationsSort) {
	return createQuery(() => ({
		queryKey: dashboardKeys.recent(sort),
		queryFn: async (): Promise<MyApplicationPage> => {
			const res = await api.GET('/applications', {
				params: { query: { sort, page: 1, per_page: MOMENTUM_PAGE_SIZE } }
			});
			if (!res.data) throw new Error('empty application response');
			return { items: res.data.data, meta: res.data.meta };
		},
		refetchOnWindowFocus: true
	}));
}

/** `GET /saved-jobs` (FR-353) with one row: only `meta.total` is shown. */
export function createSavedTotalQuery() {
	return createQuery(() => ({
		queryKey: dashboardKeys.saved,
		queryFn: async (): Promise<SavedJobPage> => {
			const res = await api.GET('/saved-jobs', { params: { query: { page: 1, per_page: 1 } } });
			if (!res.data) throw new Error('empty saved response');
			return { items: res.data.data, meta: res.data.meta };
		},
		refetchOnWindowFocus: true
	}));
}
