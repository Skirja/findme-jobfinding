import { createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { URL_REFRESH_MS } from '#lib/features/organization/queries.js';
import { apiQuery, type Filters } from './params';
import type { JobDetail, SearchPage } from './types';

export const searchKeys = {
	all: ['job-search'] as const,
	list: (f: Filters) => ['job-search', 'list', f] as const,
	detail: (slug: string) => ['job-search', 'detail', slug] as const
};

/** `GET /jobs` (FR-311–FR-314): one page of results; the previous page stays while paging. */
export function createJobSearchQuery(filters: () => Filters) {
	return createQuery(() => {
		const f = filters();
		return {
			queryKey: searchKeys.list(f),
			queryFn: async (): Promise<SearchPage> => {
				const res = await api.GET('/jobs', { params: { query: apiQuery(f) } });
				if (!res.data) throw new Error('empty search response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: SearchPage | undefined) => prev,
			refetchInterval: URL_REFRESH_MS
		};
	});
}

/** `GET /public/jobs/{slug}` (FR-315, FR-316); each read may count a view. */
export function createPublicJobQuery(slug: () => string) {
	return createQuery(() => ({
		queryKey: searchKeys.detail(slug()),
		queryFn: async (): Promise<JobDetail> => {
			const res = await api.GET('/public/jobs/{slug}', { params: { path: { slug: slug() } } });
			if (!res.data) throw new Error('empty job response');
			return res.data.data;
		},
		refetchInterval: URL_REFRESH_MS,
		refetchOnWindowFocus: false
	}));
}
