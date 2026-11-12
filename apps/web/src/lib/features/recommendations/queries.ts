import {
	createInfiniteQuery,
	createMutation,
	createQuery,
	useQueryClient,
	type InfiniteData
} from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import type { RecommendationQuery } from './schemas';
import type { Recommendation, RecommendationPage, SkillGap } from './types';

export type RecommendationPages = InfiniteData<RecommendationPage, string | null>;

export const recKeys = {
	all: ['recommendations'] as const,
	gap: (jobId: string, locale: string) => ['recommendation-gap', jobId, locale] as const,
	list: (q: RecommendationQuery, locale: string) =>
		['recommendations', 'list', q.min_score, q.limit, locale] as const
};

/**
 * `GET /ai/recommendations` (FR-601–FR-607): the seeker's best matches, cursor-paged. The
 * reasons come back in the UI language, so the locale is part of the key.
 */
export function createRecommendationsQuery(query: () => RecommendationQuery) {
	return createInfiniteQuery(() => {
		const q = query();
		const locale = getLocale();
		return {
			queryKey: recKeys.list(q, locale),
			queryFn: async ({ pageParam }: { pageParam: string | null }): Promise<RecommendationPage> => {
				const res = await api.GET('/ai/recommendations', {
					params: {
						query: {
							limit: q.limit,
							min_score: q.min_score,
							...(pageParam ? { cursor: pageParam } : {})
						},
						header: { 'Accept-Language': locale }
					}
				});
				if (!res.data) throw new Error('empty recommendations response');
				return { items: res.data.data, meta: res.data.meta };
			},
			initialPageParam: null as string | null,
			getNextPageParam: (last: RecommendationPage) => last.meta.next_cursor ?? undefined
		};
	});
}

/** The cached pages without one recommendation. */
export function withoutRecommendation(
	data: RecommendationPages | undefined,
	id: string
): RecommendationPages | undefined {
	if (!data) return data;
	return {
		...data,
		pages: data.pages.map((p) => ({ ...p, items: p.items.filter((r) => r.id !== id) }))
	};
}

/**
 * `POST /ai/recommendations/{id}/dismiss` (FR-605). The card leaves every cached list at once;
 * the lists are refetched afterwards, and put back when the call fails.
 */
export function createDismissRecommendation() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (rec: Recommendation): Promise<void> => {
			await api.POST('/ai/recommendations/{recommendation_id}/dismiss', {
				params: { path: { recommendation_id: rec.id } }
			});
		},
		onMutate: async (rec: Recommendation) => {
			await client.cancelQueries({ queryKey: recKeys.all });
			const previous = client.getQueriesData<RecommendationPages>({ queryKey: recKeys.all });
			client.setQueriesData<RecommendationPages>({ queryKey: recKeys.all }, (d) =>
				withoutRecommendation(d, rec.id)
			);
			return { previous };
		},
		onError: (
			_err: unknown,
			_rec: Recommendation,
			ctx?: { previous: [readonly unknown[], RecommendationPages | undefined][] }
		) => {
			for (const [key, data] of ctx?.previous ?? []) client.setQueryData(key, data);
		},
		onSettled: () => client.invalidateQueries({ queryKey: recKeys.all })
	}));
}

/**
 * `POST /ai/skill-gap` with `target_job_id` (FR-621, ADR-0025 §13): the gap between the
 * seeker's skills and one job's. Nothing is stored, so it is read like a query, only while
 * `enabled` (the dialog is open).
 */
export function createJobSkillGapQuery(jobId: () => string, enabled: () => boolean) {
	return createQuery(() => {
		const id = jobId();
		const locale = getLocale();
		return {
			queryKey: recKeys.gap(id, locale),
			enabled: enabled(),
			queryFn: async (): Promise<SkillGap> => {
				const res = await api.POST('/ai/skill-gap', {
					body: { target_job_id: id },
					params: { header: { 'Accept-Language': locale } }
				});
				if (!res.data) throw new Error('empty skill gap response');
				return res.data.data;
			}
		};
	});
}
