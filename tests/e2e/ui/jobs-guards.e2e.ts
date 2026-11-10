import { expect, test } from '@playwright/test';

// TC-JOB-301, TC-JOB-306 (static build, no backend): the job management pages are guarded;
// anonymous visitors go to login and come back afterwards.
for (const path of ['/employer/jobs', '/employer/jobs/new']) {
	test(`anonymous ${path} redirects to login`, async ({ page }) => {
		await page.goto(path);
		await expect(page).toHaveURL(new RegExp(`/login\\?next=${encodeURIComponent(path)}$`));
	});
}
