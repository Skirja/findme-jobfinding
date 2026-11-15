import { z } from 'zod';
import type { BlogCategory } from './types';

/** `BlogCategory` of the contract (ADR-0031 §2), in the order the chips show them. */
export const BLOG_CATEGORIES: BlogCategory[] = [
	'career_tips',
	'cv_resume',
	'interview',
	'internship',
	'workplace'
];

/** Articles per page of the index (`per_page` is 1..100, ADR-0031 §3). */
export const BLOG_PER_PAGE = 12;

/** The contract's `page` is an int32. */
const MAX_PAGE = 2_147_483_647;

/** The index state in the URL, mirroring the `GET /content/blog` parameters. */
export const blogParamsSchema = z.object({
	category: z.enum(BLOG_CATEGORIES).nullable(),
	page: z.number().int().min(1).max(MAX_PAGE)
});

export type BlogParams = z.infer<typeof blogParamsSchema>;

/**
 * Reads the index state from the page URL. A value the API would refuse is dropped, so a
 * hand-edited or stale link still lists articles instead of an error.
 */
export function parseBlogParams(sp: Pick<URLSearchParams, 'get'>): BlogParams {
	const category = blogParamsSchema.shape.category.safeParse(sp.get('category') ?? null);
	const raw = sp.get('page');
	const page = blogParamsSchema.shape.page.safeParse(
		raw !== null && /^\d{1,10}$/.test(raw) ? Number(raw) : 1
	);
	return {
		category: category.success ? category.data : null,
		page: page.success ? page.data : 1
	};
}

/** The URL query of the state ("" for the defaults), so links stay short. */
export function blogSearch(p: BlogParams): string {
	const sp = new URLSearchParams();
	if (p.category) sp.set('category', p.category);
	if (p.page > 1) sp.set('page', String(p.page));
	const qs = sp.toString();
	return qs ? `?${qs}` : '';
}

/** The `GET /content/blog` query of the state. */
export function blogApiQuery(p: BlogParams) {
	return {
		...(p.category ? { category: p.category } : {}),
		page: p.page,
		per_page: BLOG_PER_PAGE
	};
}

/**
 * The numbered pager: the first and last page, the current one and its neighbours, with a
 * `gap` where two or more pages are skipped (a single skipped page is shown instead).
 */
export function pageItems(current: number, total: number): (number | 'gap')[] {
	const keep = new Set([1, total, current - 1, current, current + 1]);
	const shown = (p: number) => keep.has(p) || (keep.has(p - 1) && keep.has(p + 1));
	const items: (number | 'gap')[] = [];
	for (let p = 1; p <= total; p++) {
		if (shown(p)) items.push(p);
		else if (items.at(-1) !== 'gap') items.push('gap');
	}
	return items;
}
