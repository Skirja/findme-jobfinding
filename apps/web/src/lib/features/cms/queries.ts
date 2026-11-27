import { createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type { AdminContentSummary } from '#lib/features/admin/types.js';

/** `GET /admin/content` query of the parent picker: a title search, first page only. */
export interface ParentSearch {
	q: string;
	page: 1;
	per_page: number;
}

/**
 * The parent picker's title search (FR-720, `GET /admin/content?q=`). It is keyed under the
 * CMS list (`['admin', 'content', 'list', …]`), so a save or delete that refreshes the list
 * refreshes it too. Nothing is asked while the search is blank.
 */
export function createParentSearch(query: () => ParentSearch | null) {
	return createQuery(() => {
		const q = query();
		return {
			queryKey: ['admin', 'content', 'list', 'parent', q?.q ?? ''] as const,
			queryFn: async (): Promise<AdminContentSummary[]> => {
				const res = await api.GET('/admin/content', { params: { query: q ?? undefined } });
				if (!res.data) throw new Error('empty admin response');
				return res.data.data;
			},
			enabled: q !== null,
			staleTime: 30_000
		};
	});
}
