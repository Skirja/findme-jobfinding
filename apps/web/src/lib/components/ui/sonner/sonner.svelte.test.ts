import { afterEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { toast } from 'svelte-sonner';
import '../../../../routes/layout.css';
import { m } from '#lib/paraglide/messages.js';
import Toaster from './sonner.svelte';

/**
 * The app toaster as rendered with the app stylesheet: TC-UX-101 (the close icon and the focus
 * indicator reach 3:1 on the inverse toast in light and dark) and TC-UX-104 (the undo action and
 * the close button offer 44×44px targets at 375px). svelte-sonner ships unlayered global styles,
 * so these check what wins in the browser, not the classes.
 */

const COMPACT = { width: 375, height: 812 };
const DESKTOP = { width: 1280, height: 800 };
const TARGET = 44;

type Rgb = [number, number, number];

/** sRGB of any colour the browser can paint (oklch included), read back from a canvas. */
function rgb(color: string): Rgb {
	const ctx = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
	if (!ctx) throw new Error('no 2d canvas');
	ctx.fillStyle = color;
	ctx.fillRect(0, 0, 1, 1);
	const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data;
	return [r, g, b];
}

function luminance([r, g, b]: Rgb): number {
	const lin = (c: number) => {
		const v = c / 255;
		return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
	};
	return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
}

function contrast(a: string, b: string): number {
	const [x, y] = [luminance(rgb(a)), luminance(rgb(b))].sort((p, q) => q - p);
	return (x + 0.05) / (y + 0.05);
}

/** True when every point of a TARGET×TARGET grid centred on `el` hit-tests to `el` or a child. */
function hitGridMisses(el: Element): string[] {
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
	return misses;
}

async function showUndoToast(theme: 'light' | 'dark') {
	if (theme === 'dark') document.documentElement.classList.add('dark');
	await render(Toaster, { theme });
	toast('Lowongan disembunyikan', { action: { label: m.common_undo(), onClick: () => {} } });
	const action = page.getByRole('button', { name: m.common_undo() });
	const close = page.getByRole('button', { name: m.common_close() });
	await expect.element(action).toBeVisible();
	await expect.element(close).toBeVisible();
	const toastEl = action.element().closest<HTMLElement>('[data-sonner-toast]');
	if (!toastEl) throw new Error('no toast rendered');
	// Wait for sonner's enter transition so measured boxes are final.
	await expect.poll(() => toastEl.getAttribute('data-mounted')).toBe('true');
	await Promise.all(document.getAnimations().map((a) => a.finished.catch(() => {})));
	return {
		action: action.element() as HTMLElement,
		close: close.element() as HTMLElement,
		toastEl
	};
}

afterEach(async () => {
	toast.dismiss();
	document.documentElement.classList.remove('dark');
	await page.viewport(DESKTOP.width, DESKTOP.height);
});

describe('TC-UX-101 toaster contrast and focus', () => {
	for (const theme of ['light', 'dark'] as const) {
		it(`TC-UX-101 ${theme}: the close icon reaches 3:1 on a default toast, also on hover`, async () => {
			const { close } = await showUndoToast(theme);
			const rest = getComputedStyle(close);
			expect(contrast(rest.color, rest.backgroundColor)).toBeGreaterThanOrEqual(3);

			await userEvent.hover(close);
			// Sonner fades the hover colours in: read them once the transition has run.
			await Promise.all(close.getAnimations().map((a) => a.finished.catch(() => {})));
			const hovered = getComputedStyle(close);
			expect(contrast(hovered.color, hovered.backgroundColor)).toBeGreaterThanOrEqual(3);
		});

		it(`TC-UX-101 ${theme}: the undo and close buttons show a solid 3:1 focus outline`, async () => {
			const { action, close, toastEl } = await showUndoToast(theme);
			const toastBg = getComputedStyle(toastEl).backgroundColor;
			for (const el of [action, close]) {
				el.focus();
				expect(el.matches(':focus-visible')).toBe(true);
				const style = getComputedStyle(el);
				expect(style.outlineStyle, el.getAttribute('aria-label') ?? el.textContent ?? '').toBe(
					'solid'
				);
				expect(parseFloat(style.outlineWidth)).toBeGreaterThanOrEqual(2);
				expect(contrast(style.outlineColor, toastBg)).toBeGreaterThanOrEqual(3);
			}
		});
	}
});

describe('TC-UX-104 toaster touch targets at 375px', () => {
	it('TC-UX-104 the undo action is at least 44px tall', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { action } = await showUndoToast('light');
		expect(action.getBoundingClientRect().height).toBeGreaterThanOrEqual(TARGET);
		expect(hitGridMisses(action)).toEqual([]);
	});

	it('TC-UX-104 the close button hit area covers 44×44px', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { close } = await showUndoToast('light');
		expect(hitGridMisses(close)).toEqual([]);
	});
});
