import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import { m } from '#lib/paraglide/messages.js';
import ActiveFilters from './ActiveFilters.svelte';
import type { FilterChip } from './chips';
import { emptyFilters } from './params';

// TC-UX-305 (U3, design doc §B.4, audit public-08): the active filters are a labelled group of
// chips with their count; each chip has its own remove button (named after the chip) and the
// group has "clear all". Below sm every control is a 44px target (TC-UX-104).

const chips: FilterChip[] = [
	{
		key: 'employment_type:internship',
		label: 'Magang',
		next: emptyFilters()
	},
	{
		key: 'location_city',
		label: 'Kota: Bandung',
		next: { ...emptyFilters(), employment_type: ['internship'] }
	}
];

beforeEach(async () => {
	await browser.viewport(1024, 768);
});

describe('TC-UX-305 ActiveFilters', () => {
	it('TC-UX-305 lists every chip in a labelled group with the count', async () => {
		const screen = await render(ActiveFilters, { chips, onremove: () => {}, onclear: () => {} });
		const group = screen.getByRole('group', { name: m.search_active_filters() });
		await expect.element(group).toBeVisible();
		await expect.element(group.getByText(m.search_active_count({ count: 2 }))).toBeVisible();
		await expect.element(group.getByText('Magang', { exact: true })).toBeVisible();
		await expect.element(group.getByText('Kota: Bandung', { exact: true })).toBeVisible();
	});

	it('TC-UX-305 a chip remove button names the chip and reports it', async () => {
		const onremove = vi.fn();
		const screen = await render(ActiveFilters, { chips, onremove, onclear: () => {} });
		await screen
			.getByRole('button', { name: m.search_chip_remove({ label: 'Kota: Bandung' }) })
			.click();
		expect(onremove).toHaveBeenCalledTimes(1);
		expect(onremove.mock.calls[0][0]).toEqual(chips[1]);
	});

	it('TC-UX-305 "clear all" clears every filter at once', async () => {
		const onclear = vi.fn();
		const screen = await render(ActiveFilters, { chips, onremove: () => {}, onclear });
		await screen.getByRole('button', { name: m.search_clear_chips(), exact: true }).click();
		expect(onclear).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-305 renders nothing without chips', async () => {
		const screen = await render(ActiveFilters, {
			chips: [],
			onremove: () => {},
			onclear: () => {}
		});
		expect(screen.container.querySelector('[role="group"]')).toBeNull();
	});

	it('TC-UX-305 remove buttons are 44px targets on a phone', async () => {
		await browser.viewport(375, 800);
		// Room around the group, so the hit area above the first row is inside the viewport.
		const host = document.body.appendChild(document.createElement('div'));
		host.style.padding = '48px 16px';
		const screen = await render(ActiveFilters, {
			target: host,
			props: { chips, onremove: () => {}, onclear: () => {} }
		});
		const remove = screen.getByRole('button', { name: m.search_chip_remove({ label: 'Magang' }) });
		await expect.element(remove).toBeVisible();
		// The 24px button carries a 44px hit area (after:-inset-[11px]); check the point grid.
		const el = remove.element() as HTMLElement;
		const r = el.getBoundingClientRect();
		const cx = r.left + r.width / 2;
		const cy = r.top + r.height / 2;
		for (const [dx, dy] of [
			[-21, 0],
			[21, 0],
			[0, -21],
			[0, 21]
		]) {
			const hit = document.elementFromPoint(cx + dx, cy + dy);
			expect(hit === el || el.contains(hit), `point ${dx},${dy}`).toBe(true);
		}
		const clear = screen.getByRole('button', { name: m.search_clear_chips(), exact: true });
		const c = (clear.element() as HTMLElement).getBoundingClientRect();
		expect(c.height).toBeGreaterThanOrEqual(44);
		host.remove();
	});
});
