import { expect, test } from '@playwright/test';

// TC-NOTIF-902, TC-NOTIF-907 (static build, no backend): the notification center and the
// preferences page need a signed-in account; anonymous visitors go to login and come back.
for (const path of ['/notifications', '/notifications/preferences']) {
	test(`anonymous ${path} redirects to login`, async ({ page }) => {
		await page.goto(path);
		await expect(page).toHaveURL(new RegExp(`/login\\?next=${encodeURIComponent(path)}$`));
	});
}
