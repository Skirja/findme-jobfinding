import { expect, test } from '@playwright/test';
import { horizontalOverflow, VIEWPORT_320 } from '../support/overflow.js';

// TC-UX-702 (U7, UI-13, design doc §C U7) on the static build, no backend: the public, marketing
// and auth pages do not scroll sideways at 320px. Pages that read the API show their error or
// empty state here; the seeded states and the signed-in areas are in
// stack/u7-overflow-320.e2e.ts.

test.use({ viewport: VIEWPORT_320, isMobile: true, hasTouch: true });

const THEME_ANY = /^(Ganti tema|Toggle theme)$/;

const PAGES = [
	'/',
	'/en',
	'/about',
	'/pricing',
	'/help',
	'/legal/privacy',
	'/legal/terms',
	'/jobs',
	'/blog',
	'/login',
	'/register',
	'/forgot-password',
	'/reset-password?token=u7-overflow',
	'/reset-password',
	'/verify-email?token=u7-overflow',
	'/invitations/accept?token=u7-overflow',
	'/halaman-yang-tidak-ada'
];

test('TC-UX-702 public and auth pages fit 320px without the stack', async ({ page }) => {
	test.setTimeout(180_000);
	const found: string[] = [];
	for (const path of PAGES) {
		await page.goto(path);
		// The theme toggle is enabled once the app has hydrated (TC-UI-1203).
		await expect(page.getByRole('button', { name: THEME_ANY }).first()).toBeEnabled();
		await page.waitForLoadState('networkidle');
		await expect(page.locator('[aria-busy="true"]')).toHaveCount(0, { timeout: 15_000 });
		const line = await horizontalOverflow(page, path);
		if (line) found.push(line);
	}
	expect(found).toEqual([]);
});
