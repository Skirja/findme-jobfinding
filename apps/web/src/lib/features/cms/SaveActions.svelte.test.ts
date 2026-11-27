import { afterEach, describe, expect, it } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import Host from './Host.testing.svelte';
import SaveActions from './SaveActions.svelte';
import { m } from '#lib/paraglide/messages.js';

// TC-UX-605 (U6, H-10, design doc §C U6): the save bar of the CMS editor is stuck to the bottom
// of the viewport, where the toaster also sits. While the bar is shown, the toaster gets its
// height as `--cta-bar-h` (the clearance the sonner offset already reads), so the "Konten
// dibuat." toast never covers "Simpan & terbitkan" right after the first save.

const root = () => document.documentElement;
const clearance = () => root().style.getPropertyValue('--cta-bar-h');

afterEach(() => {
	root().style.removeProperty('--cta-bar-h');
	document.body.style.removeProperty('padding');
});

const noop = () => {};

describe('TC-UX-605 CMS save bar and toasts', () => {
	it('lifts the toaster above the bar while it is shown and releases it afterwards', async () => {
		const screen = render(Host, {
			props: {
				component: SaveActions,
				props: { current: 'draft', submitting: false, onIntent: () => {}, onMenu: () => {} }
			}
		});
		const bar = screen.getByTestId('cms-save-bar').element() as HTMLElement;
		const height = Math.ceil(bar.getBoundingClientRect().height);
		expect(height).toBeGreaterThan(0);

		await expect.poll(clearance).toContain(`${height}px`);
		expect(clearance()).toContain('--fab-clearance');

		screen.unmount();
		expect(clearance()).toBe('');
	});
});

describe('TC-UX-605 CMS save bar on a phone', () => {
	// The app's 16px side gutter, as the shell's main gives it.
	const GUTTER = 16;

	for (const current of [null, 'draft'] as const) {
		it(`TC-UX-605 at 320px every save button of a ${current ?? 'new'} item stays inside the gutter`, async () => {
			await browser.viewport(320, 640);
			document.body.style.padding = `0 ${GUTTER}px`;
			const screen = render(Host, {
				props: {
					component: SaveActions,
					props: { current, submitting: false, onIntent: noop, onMenu: noop }
				}
			});
			const bar = screen.getByTestId('cms-save-bar').element() as HTMLElement;
			const buttons = [...bar.querySelectorAll('button')];
			expect(buttons.length).toBeGreaterThan(1);
			for (const b of buttons) {
				const r = b.getBoundingClientRect();
				expect(r.left, b.textContent ?? '').toBeGreaterThanOrEqual(GUTTER - 0.5);
				expect(r.right, b.textContent ?? '').toBeLessThanOrEqual(320 - GUTTER + 0.5);
			}
		});
	}
});

describe('TC-UX-605 CMS save bar announcement', () => {
	it('TC-UX-605 announces "Menyimpan…" in a live region that exists before the save starts', async () => {
		const props = $state({
			current: 'draft' as const,
			submitting: false,
			onIntent: noop,
			onMenu: noop
		});
		const screen = render(Host, { props: { component: SaveActions, props } });
		const bar = screen.getByTestId('cms-save-bar').element() as HTMLElement;
		const region = bar.querySelector('[role="status"]');
		expect(region, 'the live region is rendered while idle').not.toBeNull();
		expect(region?.textContent?.trim()).toBe('');

		props.submitting = true;
		await expect.poll(() => region?.textContent?.trim()).toBe(m.admin_saving());
		expect(bar.querySelector('[role="status"]')).toBe(region);
	});
});
