import { describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import Harness from './IconButtonHarness.testing.svelte';

// TC-NFR-807 (NFR-108, ADR-0035; ADR-0037 decision 4): the tooltip of an icon button opens on
// hover only after a delay, so a pointer that lands on the button and clicks at once does not
// mount the tooltip inside the interaction (it added ~100 ms of input delay to the theme
// toggle's INP on a 4× slower CPU). Keyboard focus still opens it at once (WCAG 1.4.13).

const content = () => document.querySelector('[data-slot="tooltip-content"]');

describe('TC-NFR-807 icon button tooltip timing', () => {
	it('TC-NFR-807 a quick hover and click does not open the tooltip', async () => {
		const onclick = vi.fn();
		const screen = await render(Harness, { onclick });
		const button = screen.getByRole('button', { name: 'Ganti tema', exact: true });
		await button.hover();
		await new Promise((r) => setTimeout(r, 150));
		expect(content(), 'tooltip mounted within 150 ms of the hover').toBeNull();
		await button.click();
		expect(onclick).toHaveBeenCalledTimes(1);
	});

	it('TC-NFR-807 a resting pointer still gets the tooltip', async () => {
		const screen = await render(Harness);
		await screen.getByRole('button', { name: 'Ganti tema', exact: true }).hover();
		await expect
			.poll(() => content()?.textContent?.trim(), { timeout: 2000 })
			.toBe('Tema terang aktif');
	});

	it('TC-NFR-807 keyboard focus opens the tooltip without the hover delay', async () => {
		await render(Harness);
		await userEvent.keyboard('{Tab}');
		await expect
			.poll(() => content()?.textContent?.trim(), { timeout: 300 })
			.toBe('Tema terang aktif');
	});
});
