import { createRawSnippet } from 'svelte';
import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { resampleShape, shapePath, toPath } from '#lib/design/shapes/index.js';
import { LoadingIndicator, ProgressShape, ShapeClip, ShapeIcon, ShapeMorph } from './index.js';

const content = createRawSnippet(() => ({
	render: () => '<button type="button">Logo</button>'
}));

describe('TC-UX-102 shape components', () => {
	it('TC-UX-102 ShapeClip clips its content with a unique objectBoundingBox clipPath', async () => {
		const first = await render(ShapeClip, { shape: 'Cookie9Sided', children: content });
		await expect.element(first.getByRole('button', { name: 'Logo' })).toBeVisible();
		const second = await render(ShapeClip, { shape: 'Clover4Leaf', children: content });
		const paths = [first.container, second.container].map((c) => c.querySelector('clipPath'));
		expect(paths[0]?.getAttribute('clipPathUnits')).toBe('objectBoundingBox');
		expect(paths[0]?.querySelector('path')?.getAttribute('d')).toBe(shapePath('Cookie9Sided'));
		expect(paths[1]?.querySelector('path')?.getAttribute('d')).toBe(shapePath('Clover4Leaf'));
		const ids = paths.map((p) => p?.id);
		expect(ids[0]).toBeTruthy();
		expect(ids[0]).not.toBe(ids[1]);

		const clipped = first.container.querySelector<HTMLElement>('[data-shape-content]');
		expect(clipped?.style.clipPath).toContain(`#${ids[0]}`);
		// The focus ring lives on the unclipped wrapper, never on the clipped content.
		const wrapper = first.container.querySelector<HTMLElement>('[data-shape]');
		expect(wrapper?.className).toContain('has-focus-visible:outline-2');
		expect(clipped?.className ?? '').not.toContain('outline');
	});

	it('TC-UX-102 ShapeIcon is decorative unless it has a label', async () => {
		const plain = await render(ShapeIcon, { shape: 'Sunny', size: 16 });
		const svg = plain.container.querySelector('svg');
		expect(svg?.getAttribute('aria-hidden')).toBe('true');
		expect(svg?.getAttribute('width')).toBe('16');
		expect(svg?.querySelector('path')?.getAttribute('d')).toBe(shapePath('Sunny'));

		const labelled = await render(ShapeIcon, { shape: 'Sunny', label: 'Skill cocok' });
		await expect.element(labelled.getByRole('img', { name: 'Skill cocok' })).toBeVisible();
	});

	it('TC-UX-102 ShapeMorph starts on its shape and settles on a new one', async () => {
		const view = await render(ShapeMorph, { shape: 'Circle' });
		const path = () => view.container.querySelector('path')?.getAttribute('d');
		expect(path()).toBe(toPath(resampleShape('Circle')));
		await view.rerender({ shape: 'SoftBurst' });
		await expect.poll(path, { timeout: 4000 }).toBe(toPath(resampleShape('SoftBurst')));
	});

	it('TC-UX-102 LoadingIndicator is a labelled 48px progressbar', async () => {
		const view = await render(LoadingIndicator, {});
		const bar = view.getByRole('progressbar', { name: 'Memuat…' });
		await expect.element(bar).toBeVisible();
		const box = (bar.element() as HTMLElement).getBoundingClientRect();
		expect(box.width).toBe(48);
		expect(box.height).toBe(48);

		const custom = await render(LoadingIndicator, { label: 'Mengirim lamaran' });
		await expect
			.element(custom.getByRole('progressbar', { name: 'Mengirim lamaran' }))
			.toBeVisible();
	});

	it('TC-UX-102 LoadingIndicator pauses while it is offscreen', async () => {
		const visible = await render(LoadingIndicator, {});
		const offscreen = await render(LoadingIndicator, { style: 'margin-top: 4000px' });
		const state = (v: typeof visible) =>
			v.container.querySelector('[role="progressbar"]')?.getAttribute('data-active');
		await expect.poll(() => state(visible)).toBe('true');
		await expect.poll(() => state(offscreen)).toBe('false');
	});

	it('TC-UX-102 ProgressShape exposes its value and draws it along the track', async () => {
		const view = await render(ProgressShape, { value: 40, label: 'Kelengkapan profil' });
		const bar = view.getByRole('progressbar', { name: 'Kelengkapan profil' });
		await expect.element(bar).toHaveAttribute('aria-valuenow', '40');
		await expect.element(bar).toHaveAttribute('aria-valuemin', '0');
		await expect.element(bar).toHaveAttribute('aria-valuemax', '100');
		const indicator = view.container.querySelector('[data-progress-indicator]');
		expect(indicator?.getAttribute('pathLength')).toBe('100');
		expect(indicator?.getAttribute('stroke-dashoffset')).toBe('60');
		const track = view.container.querySelector('[data-progress-track]');
		expect(track?.getAttribute('d')).toBe(toPath(resampleShape('Cookie12Sided')));

		await view.rerender({ value: 140, label: 'Kelengkapan profil' });
		await expect.element(bar).toHaveAttribute('aria-valuenow', '100');
		await view.rerender({ value: -5, label: 'Kelengkapan profil' });
		await expect.element(bar).toHaveAttribute('aria-valuenow', '0');
	});

	it('TC-UX-102 ProgressShape morphs to SoftBurst once it reaches 100%', async () => {
		const view = await render(ProgressShape, { value: 90, label: 'Kelengkapan profil' });
		const track = () => view.container.querySelector('[data-progress-track]')?.getAttribute('d');
		await view.rerender({ value: 100, label: 'Kelengkapan profil' });
		await expect.poll(track, { timeout: 4000 }).toBe(toPath(resampleShape('SoftBurst')));
	});
});
