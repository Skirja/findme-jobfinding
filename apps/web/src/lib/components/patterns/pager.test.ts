import { describe, expect, it } from 'vitest';
import { clampPage, pageItems } from './pager';

// TC-UX-107 (U1, T10): the numbered pager always shows the first and last page, the current page
// with one neighbour on each side, and an ellipsis for each skipped run of two or more pages.

describe('TC-UX-107 pager items', () => {
	it('TC-UX-107 lists every page when there are few', () => {
		expect(pageItems(1, 1)).toEqual([1]);
		expect(pageItems(2, 5)).toEqual([1, 2, 3, 4, 5]);
		expect(pageItems(4, 7)).toEqual([1, 2, 3, 4, 5, 6, 7]);
	});

	it('TC-UX-107 collapses long runs into an ellipsis on either side', () => {
		expect(pageItems(1, 10)).toEqual([1, 2, 3, 4, 5, 'ellipsis', 10]);
		expect(pageItems(5, 10)).toEqual([1, 'ellipsis', 4, 5, 6, 'ellipsis', 10]);
		expect(pageItems(10, 10)).toEqual([1, 'ellipsis', 6, 7, 8, 9, 10]);
	});

	it('TC-UX-107 never hides a single page behind an ellipsis', () => {
		// A gap of exactly one page shows that page instead of "…".
		expect(pageItems(4, 10)).toEqual([1, 2, 3, 4, 5, 'ellipsis', 10]);
		expect(pageItems(7, 10)).toEqual([1, 'ellipsis', 6, 7, 8, 9, 10]);
	});

	it('TC-UX-107 keeps the item count stable so the bar does not jump', () => {
		for (let p = 1; p <= 20; p++) expect(pageItems(p, 20)).toHaveLength(7);
	});

	it('TC-UX-107 clamps an out-of-range page', () => {
		expect(clampPage(0, 5)).toBe(1);
		expect(clampPage(9, 5)).toBe(5);
		expect(clampPage(3, 5)).toBe(3);
		expect(clampPage(Number.NaN, 5)).toBe(1);
		expect(clampPage(2, 0)).toBe(1);
	});
});
