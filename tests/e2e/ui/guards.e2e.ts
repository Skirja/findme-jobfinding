import { expect, test } from '@playwright/test';

for (const area of ['seeker', 'employer', 'campus', 'admin']) {
	test(`anonymous visitor to /${area} is redirected to login`, async ({ page }) => {
		await page.goto(`/${area}`);
		await expect(page).toHaveURL(`/login?next=${encodeURIComponent(`/${area}`)}`);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	});

	test(`anonymous visitor to /en/${area} keeps the locale on login`, async ({ page }) => {
		await page.goto(`/en/${area}`);
		await expect(page).toHaveURL(`/en/login?next=${encodeURIComponent(`/en/${area}`)}`);
	});
}
