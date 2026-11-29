import { describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import ReasonsPopover from './ReasonsPopover.svelte';

// TC-AI-603 / ADR-0025 §11: the reasons a job was recommended open in a popover from the card's
// "why" button, the popover is named by its title, and Escape closes it with focus back on the
// button. U7 (TC-UX-704) moved it to the browser's own popover; the behaviour stays the same.
describe('TC-AI-603 recommendation reasons popover', () => {
	it('TC-AI-603 opens the reasons, names the popover and closes on Escape', async () => {
		render(ReasonsPopover, { props: { reasons: ['Keahlian cocok', 'Lokasi cocok'] } });
		const button = page.getByTestId('rec-why');
		await expect.element(page.getByTestId('rec-reasons')).not.toBeVisible();

		await button.click();
		const dialog = page.getByRole('dialog', { name: 'Alasan kecocokan' });
		await expect.element(dialog).toBeVisible();
		await expect.element(page.getByText('Lokasi cocok')).toBeVisible();
		expect(button.element().getAttribute('popovertarget')).toBe(dialog.element().id);

		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByTestId('rec-reasons')).not.toBeVisible();
		expect(document.activeElement).toBe(button.element());
	});

	it('TC-AI-603 says so when there is no reason', async () => {
		render(ReasonsPopover, { props: { reasons: [] } });
		await page.getByTestId('rec-why').click();
		await expect.element(page.getByRole('dialog')).toBeVisible();
		await expect.element(page.getByTestId('rec-reasons')).not.toBeInTheDocument();
	});
});
