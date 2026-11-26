import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import TrapHarness from './FocusWrapHarness.testing.svelte';

// TC-UX-202 (U2 follow-up, fixed in U4): a modal dialog or sheet keeps Tab and Shift+Tab inside
// even when its first or last tab stop is an icon button with a tooltip. An open tooltip
// registers its own bits-ui focus scope, which paused the modal's trap, so focus escaped to the
// page behind it. The fix lives once in ui/dialog and ui/sheet content (helper in patterns).

for (const kind of ['dialog', 'sheet'] as const) {
	describe(`TC-UX-202 ${kind} focus trap with tooltip icon buttons`, () => {
		for (const key of ['{Tab}', '{Shift>}{Tab}{/Shift}']) {
			it(`TC-UX-202 ${key} never leaves the ${kind}`, async () => {
				await render(TrapHarness, { kind });
				const modal = page.getByRole('dialog');
				await expect.element(modal).toBeVisible();
				const root = modal.element();
				await expect.poll(() => root.contains(document.activeElement)).toBe(true);
				const stops = root.querySelectorAll('button, input').length;
				for (let i = 0; i < stops * 2 + 1; i++) {
					await userEvent.keyboard(key);
					expect(root.contains(document.activeElement), `${key} #${i + 1} left the ${kind}`).toBe(
						true
					);
				}
			});
		}

		it(`TC-UX-202 Tab from the last icon button wraps to the first stop (${kind})`, async () => {
			await render(TrapHarness, { kind });
			await expect.element(page.getByRole('dialog')).toBeVisible();
			page.getByLabelText('Nama').element().focus();
			await userEvent.keyboard('{Tab}');
			await expect.element(page.getByRole('button', { name: 'Tutup dialog' })).toHaveFocus();
			await userEvent.keyboard('{Tab}');
			await expect.element(page.getByRole('button', { name: 'Bantuan' })).toHaveFocus();
		});
	});
}
