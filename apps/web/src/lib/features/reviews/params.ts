import { ADMIN_PER_PAGE, isUuid, queryString } from '#lib/features/admin/params.js';
import type { AdminCompanyReviewStatus, AdminReviewFilter } from './types';

/** Approved reviews per page of the public list (`per_page` 1..50, default 10). */
export const REVIEW_PER_PAGE = 10;

/** `AdminCompanyReviewStatus` in the order of the queue tabs. */
export const REVIEW_STATUSES: AdminCompanyReviewStatus[] = ['pending', 'approved', 'rejected'];

/** The contract's `page` is an int32. */
const MAX_PAGE = 2_147_483_647;

/** The page of a URL; a value the API would refuse falls back to the first page. */
function pageOf(sp: Pick<URLSearchParams, 'get'>): number {
	const v = sp.get('page');
	if (v === null || !/^\d{1,10}$/.test(v)) return 1;
	const n = Number(v);
	return n >= 1 && n <= MAX_PAGE ? n : 1;
}

/** The page of the public review list in the URL. */
export function parseReviewPage(sp: Pick<URLSearchParams, 'get'>): number {
	return pageOf(sp);
}

/** The path of a page of a company's reviews (the first page without `?page`). */
export function reviewsPath(slug: string, page: number): string {
	return `/organizations/${slug}/reviews${page > 1 ? `?page=${page}` : ''}`;
}

/** `GET /organizations/{organization_id}/reviews` query. */
export function reviewListQuery(page: number) {
	return { page, per_page: REVIEW_PER_PAGE };
}

/** Reads the moderation queue state from the URL; the status tab defaults to `pending`. */
export function parseAdminReviewFilter(sp: Pick<URLSearchParams, 'get'>): AdminReviewFilter {
	const status = REVIEW_STATUSES.find((s) => s === sp.get('status')) ?? 'pending';
	const org = (sp.get('organization_id') ?? '').trim();
	return {
		status,
		organizationId: isUuid(org) ? org.toLowerCase() : '',
		page: pageOf(sp)
	};
}

/** The URL query of the queue state ("" for the defaults). */
export function adminReviewSearch(f: AdminReviewFilter): string {
	const sp = new URLSearchParams();
	if (f.status !== 'pending') sp.set('status', f.status);
	if (f.organizationId) sp.set('organization_id', f.organizationId);
	if (f.page > 1) sp.set('page', String(f.page));
	return queryString(sp);
}

/** `GET /admin/company-reviews` query of the queue state. */
export function adminReviewQuery(f: AdminReviewFilter) {
	return {
		status: f.status,
		...(f.organizationId ? { organization_id: f.organizationId } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

/** Approve moves `pending` or `rejected` to `approved` (ADR-0032 §5). */
export function canApproveReview(status: AdminCompanyReviewStatus): boolean {
	return status === 'pending' || status === 'rejected';
}

/** Reject moves `pending` or `approved` to `rejected` (ADR-0032 §5). */
export function canRejectReview(status: AdminCompanyReviewStatus): boolean {
	return status === 'pending' || status === 'approved';
}
