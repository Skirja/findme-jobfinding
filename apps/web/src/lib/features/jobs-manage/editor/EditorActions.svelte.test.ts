import { afterEach, describe, expect, it } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { toast } from 'svelte-sonner';
import '../../../../routes/layout.css';
import Toaster from '#lib/components/ui/sonner/sonner.svelte';
import EditorActions from './EditorActions.svelte';

// U7 leftover from U5 (design doc §B.11, as TC-UX-605 for the CMS save bar): the action bar of
// the job editor is stuck to the bottom of the viewport, where the toaster also sits. A toast
// after "Simpan draf" must rise above the bar instead of covering its buttons.

const root = () => document.documentElement;
const noop = () => {};

afterEach(() => {
	toast.dismiss();
	root().style.removeProperty('--cta-bar-h');
	root().style.removeProperty('--bottom-bar-h');
});

function renderBar() {
	const screen = render(EditorActions, {
		props: {
			mode: 'draft',
			dirty: true,
			submitting: false,
			errorCount: 0,
			formError: null,
			onShowErrors: noop,
			onIntent: noop,
			onPublish: noop
		}
	});
	const bar = screen.getByTestId('job-editor-actions').element() as HTMLElement;
	// The editor form is taller than the viewport: the bar sticks to the viewport's bottom.
	const spacer = document.createElement('div');
	spacer.style.height = '3000px';
	bar.before(spacer);
	window.scrollTo(0, 0);
	return { screen, bar };
}

describe('TC-UX-605 job editor action bar and toasts', () => {
	for (const [width, height] of [
		[1280, 800],
		[375, 812]
	] as const) {
		it(`TC-UX-605 at ${width}px a toast never covers the editor's action bar`, async () => {
			await browser.viewport(width, height);
			// No bottom navigation in this harness: the bar sits on the viewport's edge.
			root().style.setProperty('--bottom-bar-h', '0px');
			const { bar } = renderBar();
			render(Toaster);
			toast.success('Draf disimpan.');
			const sonner = () => document.querySelector<HTMLElement>('[data-sonner-toast]');
			await expect.poll(sonner).not.toBeNull();
			// Wait for the entry animation to settle before measuring.
			await expect
				.poll(() => sonner()?.getAttribute('data-mounted'), { timeout: 2000 })
				.toBe('true');
			await new Promise((r) => setTimeout(r, 600));
			const toastBox = sonner()!.getBoundingClientRect();
			const barBox = bar.getBoundingClientRect();
			expect(barBox.bottom).toBeGreaterThan(height - 2);
			expect(toastBox.bottom).toBeLessThanOrEqual(barBox.top + 0.5);
		});
	}

	it('TC-UX-605 releases the toaster clearance when the editor goes away', async () => {
		await browser.viewport(1280, 800);
		const { screen, bar } = renderBar();
		const height = Math.ceil(bar.getBoundingClientRect().height);
		await expect.poll(() => root().style.getPropertyValue('--cta-bar-h')).toContain(`${height}px`);
		screen.unmount();
		expect(root().style.getPropertyValue('--cta-bar-h')).toBe('');
	});
});
