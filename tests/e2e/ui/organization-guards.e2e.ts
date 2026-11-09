import { expect, test } from '@playwright/test';

// TC-ORG-221 (static build, no backend): the organization areas are guarded; anonymous
// visitors go to login and come back afterwards.
for (const path of ['/employer/organization', '/campus/organization']) {
	test(`anonymous ${path} redirects to login`, async ({ page }) => {
		await page.goto(path);
		await expect(page).toHaveURL(new RegExp(`/login\\?next=${encodeURIComponent(path)}$`));
	});
}

// TC-ORG-226 (static build): an invitation link without a token explains itself.
test('invitation link without a token', async ({ page }) => {
	await page.goto('/invitations/accept');
	await expect(page.getByText('Tautan undangan ini tidak lengkap.')).toBeVisible();
});
