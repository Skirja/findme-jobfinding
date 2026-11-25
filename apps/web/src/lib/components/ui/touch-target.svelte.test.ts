import { afterEach, describe, expect, it } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';
import '../../../routes/layout.css';
import { Button, type ButtonSize } from '#lib/components/ui/button/index.js';
import { Checkbox } from '#lib/components/ui/checkbox/index.js';
import { Input } from '#lib/components/ui/input/index.js';
import { Textarea } from '#lib/components/ui/textarea/index.js';

/**
 * TC-UX-104 (U1, T7, NFR-302): every primitive offers a touch target of at least 44×44 CSS px in
 * the compact window class (375px), measured on the element itself or by hit-testing a grid of
 * points with `elementFromPoint` (a pseudo-element hit area counts as its host, its box does not).
 */

const COMPACT = { width: 375, height: 812 };
const DESKTOP = { width: 1280, height: 800 };
const TARGET = 44;

const label = createRawSnippet(() => ({ render: () => '<span>Simpan</span>' }));
const icon = createRawSnippet(() => ({
	render: () =>
		'<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8"></circle></svg>'
}));

/** True when every point of a TARGET×TARGET grid centred on `el` hit-tests to `el` or a child. */
function hitGridCovers(el: Element): { ok: boolean; misses: string[] } {
	const box = el.getBoundingClientRect();
	const cx = box.left + box.width / 2;
	const cy = box.top + box.height / 2;
	const half = TARGET / 2 - 0.5;
	const steps = [-half, -half / 2, 0, half / 2, half];
	const misses: string[] = [];
	for (const dx of steps) {
		for (const dy of steps) {
			const hit = document.elementFromPoint(cx + dx, cy + dy);
			if (!hit || !(hit === el || el.contains(hit))) misses.push(`(${dx},${dy})`);
		}
	}
	return { ok: misses.length === 0, misses };
}

function slot(container: HTMLElement, name: string): HTMLElement {
	const el = container.querySelector<HTMLElement>(`[data-slot="${name}"]`);
	if (!el) throw new Error(`no [data-slot="${name}"] rendered`);
	return el;
}

/** Renders into a padded box so the hit grid never leaves the page. */
const padded = { target: undefined as HTMLElement | undefined };
function host(): HTMLElement {
	const div = document.createElement('div');
	div.style.padding = '48px';
	document.body.appendChild(div);
	padded.target = div;
	return div;
}

afterEach(async () => {
	padded.target?.remove();
	padded.target = undefined;
	await page.viewport(DESKTOP.width, DESKTOP.height);
});

describe('TC-UX-104 touch targets in the compact window class (375px)', () => {
	const sizes: ButtonSize[] = [
		'default',
		'xs',
		'sm',
		'lg',
		'icon',
		'icon-xs',
		'icon-sm',
		'icon-lg'
	];

	for (const size of sizes) {
		it(`TC-UX-104 Button size=${size} is at least 44×44px at 375px`, async () => {
			await page.viewport(COMPACT.width, COMPACT.height);
			const isIcon = size?.startsWith('icon');
			const { container } = await render(Button, {
				target: host(),
				props: {
					size,
					children: isIcon ? icon : label,
					'aria-label': isIcon ? 'Simpan' : undefined
				}
			});
			const el = slot(container, 'button');
			const box = el.getBoundingClientRect();
			expect(box.height).toBeGreaterThanOrEqual(TARGET);
			expect(box.width).toBeGreaterThanOrEqual(TARGET);
			expect(hitGridCovers(el).misses).toEqual([]);
		});
	}

	it('TC-UX-104 Input is at least 44px tall at 375px', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { container } = await render(Input, {
			target: host(),
			props: { 'aria-label': 'Nama' }
		});
		const el = slot(container, 'input');
		expect(el.getBoundingClientRect().height).toBeGreaterThanOrEqual(TARGET);
		expect(hitGridCovers(el).misses).toEqual([]);
	});

	it('TC-UX-104 Textarea is at least 44px tall at 375px', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { container } = await render(Textarea, {
			target: host(),
			props: { 'aria-label': 'Catatan' }
		});
		const el = slot(container, 'textarea');
		expect(el.getBoundingClientRect().height).toBeGreaterThanOrEqual(TARGET);
	});

	it('TC-UX-104 Checkbox hit area covers 44×44px at 375px', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { container } = await render(Checkbox, {
			target: host(),
			props: { 'aria-label': 'Setuju' }
		});
		const el = slot(container, 'checkbox');
		expect(hitGridCovers(el).misses).toEqual([]);
	});
});

describe('TC-UX-104 Button sizes in the expanded window class (1280px)', () => {
	const expected: Array<[ButtonSize, number]> = [
		['default', 40],
		['sm', 32],
		['lg', 56],
		['icon', 40]
	];

	for (const [size, height] of expected) {
		it(`TC-UX-104 Button size=${size} is ${height}px tall on desktop`, async () => {
			await page.viewport(DESKTOP.width, DESKTOP.height);
			const isIcon = size?.startsWith('icon');
			const { container } = await render(Button, {
				target: host(),
				props: {
					size,
					children: isIcon ? icon : label,
					'aria-label': isIcon ? 'Simpan' : undefined
				}
			});
			expect(slot(container, 'button').getBoundingClientRect().height).toBe(height);
		});
	}
});
