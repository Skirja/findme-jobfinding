import { describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import RatingSummary from './RatingSummary.svelte';
import type { CompanyReviewSummary } from './types';

// TC-REVIEW-1103 / TC-UX-701 (audit publik-10): each row of the 1-5 distribution keeps its
// label ("5 bintang") on one line, on desktop and at 320 px, so every bar and count sits on
// the label's line and the rows keep one height.

const summary: CompanyReviewSummary = {
	count: 3,
	average_overall: 4.3,
	average_culture: 4,
	average_compensation: 4.5,
	average_work_life_balance: null,
	distribution: { '1': 0, '2': 0, '3': 1, '4': 0, '5': 2 }
};

async function labels(width: number) {
	await page.viewport(width, 800);
	const screen = await render(RatingSummary, { summary });
	await expect.element(screen.getByTestId('review-distribution-5')).toBeVisible();
	return [5, 4, 3, 2, 1].map((stars) =>
		screen.getByTestId(`review-distribution-${stars}`).element().querySelector('dt')!
	);
}

function lines(el: HTMLElement): number {
	return Math.round(
		el.getBoundingClientRect().height / parseFloat(getComputedStyle(el).lineHeight)
	);
}

describe('TC-REVIEW-1103 rating distribution labels', () => {
	for (const width of [1280, 320]) {
		it(`TC-UX-701 every distribution label stays on one line at ${width} px`, async () => {
			for (const dt of await labels(width)) {
				expect(lines(dt), dt.textContent ?? '').toBe(1);
			}
		});
	}

	it('TC-REVIEW-1103 the bars of the five rows start at the same place', async () => {
		const starts = (await labels(1280)).map((dt) =>
			Math.round((dt.nextElementSibling as HTMLElement).getBoundingClientRect().left)
		);
		expect(new Set(starts).size).toBe(1);
	});
});
