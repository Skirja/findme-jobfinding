import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { adminKeys } from '#lib/features/admin/queries.js';
import type { AdminPage } from '#lib/features/admin/types.js';
import { adminReviewQuery, reviewListQuery } from './params';
import type {
	AdminCompanyReview,
	AdminReviewFilter,
	CompanyReviewCreate,
	MyCompanyReview,
	ReviewPage
} from './types';

export const reviewKeys = {
	all: ['reviews'] as const,
	list: (organizationId: string, page: number) => ['reviews', organizationId, page] as const,
	// Under the admin key, so the dashboard and the log are read again with every decision.
	admin: (f: AdminReviewFilter) =>
		['admin', 'company-reviews', f.status, f.organizationId, f.page] as const
};

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty review response');
	return res.data.data;
}

/** `GET /organizations/{organization_id}/reviews` (FR-1102, FR-1103); no token needed. */
export function createOrganizationReviewsQuery(
	organizationId: () => string | null,
	page: () => number
) {
	return createQuery(() => {
		const id = organizationId() ?? '';
		const p = page();
		return {
			queryKey: reviewKeys.list(id, p),
			queryFn: async (): Promise<ReviewPage> => {
				const res = await api.GET('/organizations/{organization_id}/reviews', {
					params: { path: { organization_id: id }, query: reviewListQuery(p) }
				});
				if (!res.data) throw new Error('empty review response');
				return { ...res.data.data, meta: res.data.meta };
			},
			enabled: id !== '',
			// The previous page of the same company stays on screen while the next one loads.
			placeholderData: (
				prev: ReviewPage | undefined,
				prevQuery?: { queryKey: readonly unknown[] }
			) => (prevQuery?.queryKey[1] === id ? prev : undefined)
		};
	});
}

/** `POST /organizations/{organization_id}/reviews` (FR-1101); stored as `pending`. */
export function createSubmitReview(organizationId: () => string) {
	return createMutation(() => ({
		mutationFn: async (body: CompanyReviewCreate): Promise<MyCompanyReview> =>
			data(
				await api.POST('/organizations/{organization_id}/reviews', {
					params: { path: { organization_id: organizationId() } },
					body
				})
			)
	}));
}

/** `GET /admin/company-reviews` (FR-1104). */
export function createAdminReviewsQuery(filter: () => AdminReviewFilter) {
	return createQuery(() => {
		const f = filter();
		const key = reviewKeys.admin(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminCompanyReview>> => {
				const res = await api.GET('/admin/company-reviews', {
					params: { query: adminReviewQuery(f) }
				});
				if (!res.data) throw new Error('empty review response');
				return { items: res.data.data, meta: res.data.meta };
			},
			// The previous page of the same tab stays on screen while the next one loads.
			placeholderData: (
				prev: AdminPage<AdminCompanyReview> | undefined,
				prevQuery?: { queryKey: readonly unknown[] }
			) =>
				prevQuery &&
				prevQuery.queryKey.length === key.length &&
				key.slice(0, -1).every((v, i) => v === prevQuery.queryKey[i])
					? prev
					: undefined
		};
	});
}

/** The decisions of FR-1104. */
export type ReviewDecision =
	{ kind: 'approve'; id: string } | { kind: 'reject'; id: string; body: { reason: string } };

/**
 * Approve or reject a review. The queue, the dashboard and the log are read again, and so is
 * every public review list (the summary changes at once, ADR-0032 §4).
 */
export function createReviewDecision() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: ReviewDecision): Promise<AdminCompanyReview> => {
			const path = { review_id: v.id };
			return v.kind === 'approve'
				? data(await api.POST('/admin/company-reviews/{review_id}/approve', { params: { path } }))
				: data(
						await api.POST('/admin/company-reviews/{review_id}/reject', {
							params: { path },
							body: v.body
						})
					);
		},
		onSettled: async () => {
			await Promise.all([
				client.invalidateQueries({ queryKey: adminKeys.all }),
				client.invalidateQueries({ queryKey: reviewKeys.all })
			]);
		}
	}));
}
