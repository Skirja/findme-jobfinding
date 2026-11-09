import { expect, test } from '@playwright/test';

// Static build, no backend: the auth pages render and keep their state for anonymous visitors.

test('the language switch keeps the reset token', async ({ page }) => {
	await page.goto('/reset-password?token=abc123');
	await expect(page.getByRole('link', { name: 'English' })).toHaveAttribute(
		'href',
		'/en/reset-password?token=abc123'
	);
});

test('register role options have accessible names', async ({ page }) => {
	await page.goto('/register');
	for (const name of ['Pencari kerja', 'Pemberi kerja', 'Kampus']) {
		await expect(page.getByRole('radio', { name })).toBeVisible();
	}
});

test('a missing reset token shows the error state', async ({ page }) => {
	await page.goto('/reset-password');
	await expect(page.getByText('Halaman ini memerlukan tautan dari email reset.')).toBeVisible();
});
