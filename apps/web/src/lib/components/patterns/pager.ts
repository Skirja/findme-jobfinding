/** One slot of the numbered pager: a page number or a collapsed run of pages. */
export type PagerItem = number | 'ellipsis';

/** A page number forced into `1..total` (at least 1). */
export function clampPage(page: number, total: number): number {
	const last = Math.max(1, Math.floor(total) || 1);
	if (!Number.isFinite(page)) return 1;
	return Math.min(last, Math.max(1, Math.floor(page)));
}

function range(from: number, to: number): number[] {
	return Array.from({ length: Math.max(0, to - from + 1) }, (_, i) => from + i);
}

/**
 * The slots of a numbered pager: the first and last page, the current page with `siblings`
 * neighbours on each side, and an ellipsis for every skipped run of two or more pages. A gap of
 * exactly one page shows that page, and the slot count stays constant (`2 * siblings + 5`) once
 * there are enough pages, so the bar does not jump while paging.
 */
export function pageItems(page: number, total: number, siblings = 1): PagerItem[] {
	const last = Math.max(1, Math.floor(total) || 1);
	const current = clampPage(page, last);
	const slots = 2 * siblings + 5;
	if (last <= slots) return range(1, last);

	// The window around the current page, kept clear of the first and last two slots.
	const start = Math.max(3, Math.min(current - siblings, last - siblings * 2 - 2));
	const end = Math.min(last - 2, Math.max(current + siblings, siblings * 2 + 3));
	return [
		1,
		start > 3 ? 'ellipsis' : 2,
		...range(start, end),
		end < last - 2 ? 'ellipsis' : last - 1,
		last
	];
}
