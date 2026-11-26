import { describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../../routes/layout.css';
import type { Kpi } from './KpiCards.svelte';

// TC-UX-501 (U5, design doc §B.9): a KPI card whose number the contract does not give is not
// drawn, and the cards that are drawn fill their row instead of leaving an empty slot.

vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

const { default: KpiCards } = await import('./KpiCards.svelte');

function card(id: string, value: number): Kpi {
	return {
		id,
		label: id,
		href: '/employer/jobs',
		value,
		pending: false,
		failed: false,
		retry: () => {}
	};
}

const THREE = [card('active', 4), card('draft', 2), card('posts', 7)];

function boxes() {
	const list = document.querySelector('ul')?.getBoundingClientRect();
	const items = [...document.querySelectorAll('li')].map((li) => li.getBoundingClientRect());
	if (!list) throw new Error('no KPI list');
	return { list, items };
}

describe('TC-UX-501 the KPI row has no empty slot', () => {
	it('TC-UX-501 from 1024px three cards share the whole row', async () => {
		await browser.viewport(1280, 800);
		render(KpiCards, { cards: THREE });
		const { list, items } = boxes();
		expect(items).toHaveLength(3);
		expect(new Set(items.map((b) => Math.round(b.top))).size, 'one row').toBe(1);
		expect(Math.abs(items[2].right - list.right)).toBeLessThanOrEqual(1);
	});

	it('TC-UX-501 on a compact screen a last card alone on its row takes the whole row', async () => {
		await browser.viewport(320, 700);
		render(KpiCards, { cards: THREE });
		const { list, items } = boxes();
		expect(Math.abs(items[2].left - list.left)).toBeLessThanOrEqual(1);
		expect(Math.abs(items[2].right - list.right)).toBeLessThanOrEqual(1);
	});

	it('TC-UX-501 four cards still make one row of four from 1024px', async () => {
		await browser.viewport(1280, 800);
		render(KpiCards, { cards: [...THREE, card('applicants', 9)] });
		const { list, items } = boxes();
		expect(new Set(items.map((b) => Math.round(b.top))).size).toBe(1);
		expect(Math.abs(items[3].right - list.right)).toBeLessThanOrEqual(1);
	});
});
