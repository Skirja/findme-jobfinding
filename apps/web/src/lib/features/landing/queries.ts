import { createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type { JobListItem } from '#lib/features/job-search/types.js';

/** Most cards the landing carousel shows. */
export const FEATURED_LIMIT = 8;
/** The first page of `GET /jobs` it reads (the contract default page size). */
const FEATURED_SCAN = 20;

export const landingKeys = {
	featured: ['landing', 'featured'] as const
};

/** Featured or sponsored jobs only, in the order the search returned them. */
export function pickFeatured(items: JobListItem[], limit = FEATURED_LIMIT): JobListItem[] {
	return items.filter((j) => j.is_sponsored || j.is_featured).slice(0, limit);
}

/**
 * The featured jobs of the landing page (UI-01): the search has no featured filter, but it puts
 * sponsored, then featured jobs first in every order (FR-307, FR-308, API §6.4.1), so the
 * first page holds them. Runs only in the browser after hydration (the query client disables
 * queries while prerendering, TDD §7.1).
 */
export function createFeaturedJobsQuery() {
	return createQuery(() => ({
		queryKey: landingKeys.featured,
		queryFn: async (): Promise<JobListItem[]> => {
			const res = await api.GET('/jobs', { params: { query: { per_page: FEATURED_SCAN } } });
			if (!res.data) throw new Error('empty search response');
			return pickFeatured(res.data.data);
		}
	}));
}
