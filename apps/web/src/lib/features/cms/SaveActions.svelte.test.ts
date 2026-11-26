import { afterEach, describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import Host from './Host.testing.svelte';
import SaveActions from './SaveActions.svelte';

// TC-UX-605 (U6, H-10, design doc §C U6): the save bar of the CMS editor is stuck to the bottom
// of the viewport, where the toaster also sits. While the bar is shown, the toaster gets its
// height as `--cta-bar-h` (the clearance the sonner offset already reads), so the "Konten
// dibuat." toast never covers "Simpan & terbitkan" right after the first save.

const root = () => document.documentElement;
const clearance = () => root().style.getPropertyValue('--cta-bar-h');

afterEach(() => {
	root().style.removeProperty('--cta-bar-h');
});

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
