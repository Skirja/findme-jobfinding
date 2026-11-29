import type { Page } from '@playwright/test';

/** The phone width of the `mobile-320` project (UI-13: mobile from 320px). */
export const VIEWPORT_320 = { width: 320, height: 640 } as const;

/**
 * TC-UX-702 (U7, design doc §C U7): the page does not scroll sideways, that is
 * `scrollWidth ≤ innerWidth` on the document. Returns null when it fits, otherwise a line with
 * the widths and the widest elements that reach past the viewport without a scrolling or
 * clipping ancestor, so the failure names what to fix.
 */
export async function horizontalOverflow(page: Page, label: string): Promise<string | null> {
	const found = await page.evaluate(() => {
		const width = window.innerWidth;
		const scroll = Math.max(document.documentElement.scrollWidth, document.body.scrollWidth);
		if (scroll <= width) return null;
		const clipped = (el: Element) => {
			for (let p = el.parentElement; p && p !== document.body; p = p.parentElement) {
				if (getComputedStyle(p).overflowX !== 'visible') return true;
			}
			return false;
		};
		const culprits = [...document.body.querySelectorAll('*')]
			.map((el) => ({ el, right: el.getBoundingClientRect().right }))
			.filter(({ el, right }) => right > width + 0.5 && !clipped(el))
			.sort((a, b) => b.right - a.right)
			.slice(0, 5)
			.map(({ el, right }) => {
				const id = el.id ? `#${el.id}` : '';
				const testId = el.getAttribute('data-testid');
				const cls = [...el.classList].slice(0, 3).join('.');
				return `${el.tagName.toLowerCase()}${id}${testId ? `[data-testid=${testId}]` : ''}${cls ? `.${cls}` : ''} → ${Math.round(right)}px`;
			});
		return { width, scroll, culprits };
	});
	if (!found) return null;
	return `${label}: scrollWidth ${found.scroll} > innerWidth ${found.width} (${found.culprits.join('; ')})`;
}
