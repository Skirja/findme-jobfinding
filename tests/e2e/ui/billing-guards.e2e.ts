import { expect, test } from '@playwright/test';

// TC-PAY-508 (static build, no backend): the billing pages are guarded; anonymous visitors
// go to login and come back afterwards.
for (const path of ['/employer/billing', '/employer/billing/result']) {
	test(`anonymous ${path} redirects to login`, async ({ page }) => {
		await page.goto(path);
		await expect(page).toHaveURL(new RegExp(`/login\\?next=${encodeURIComponent(path)}$`));
	});
}

// TC-PAY-501 (static build): the pricing page is prerendered with its copy; plan cards load
// in the browser.
test('pricing page shows the plan section', async ({ page }) => {
	await page.goto('/pricing');
	await expect(page.getByRole('heading', { name: 'Paket untuk pemberi kerja' })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Paket langganan' })).toBeVisible();
});
