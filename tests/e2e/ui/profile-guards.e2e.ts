import { expect, test } from '@playwright/test';

// TC-USER-201, TC-UI-1202 (static build, no backend): the profile and settings pages are
// guarded; anonymous visitors go to login and come back afterwards.
for (const path of ['/seeker/profile', '/seeker/profile/preview', '/seeker/settings']) {
	test(`anonymous ${path} redirects to login`, async ({ page }) => {
		await page.goto(path);
		await expect(page).toHaveURL(new RegExp(`/login\\?next=${encodeURIComponent(path)}$`));
	});
}
