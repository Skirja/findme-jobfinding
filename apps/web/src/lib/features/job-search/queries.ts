import { createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { URL_REFRESH_MS } from '#lib/features/organization/queries.js';
import type { Filters } from './params';
import { apiQuery } from './search-query';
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

/**
 * The number of jobs the filter sheet would show (design doc §B.4): `GET /jobs` with one result
 * per page, only while `enabled` (the sheet is open and its edits are valid).
 */
export function createJobCountQuery(filters: () => Filters, enabled: () => boolean) {
	return createQuery(() => {
		const f = filters();
		return {
			queryKey: [...searchKeys.all, 'count', f] as const,
			queryFn: async (): Promise<number> => {
				const res = await api.GET('/jobs', {
					params: { query: { ...apiQuery({ ...f, page: 1 }), per_page: 1 } }
				});
				if (!res.data) throw new Error('empty search response');
				return res.data.meta.total;
			},
			enabled: enabled(),
			placeholderData: (prev: number | undefined) => prev,
			staleTime: 30_000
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
