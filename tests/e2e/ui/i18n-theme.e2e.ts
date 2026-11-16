import { expect, test } from '@playwright/test';

const HERO_ID = 'Mulai kariermu dari magang pertama';
const HERO_EN = 'Start your career with your first internship';

test.describe('language toggle', () => {
	test('TC-UI-1201 switches between Indonesian and English and keeps the choice', async ({
		page
	}) => {
		await page.goto('/');
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_ID);
		await expect(page.locator('html')).toHaveAttribute('lang', 'id');

		await page.getByRole('link', { name: 'English' }).click();
		await expect(page).toHaveURL(/\/en\/?$/);
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_EN);
		await expect(page.locator('html')).toHaveAttribute('lang', 'en');

		await page.reload();
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_EN);

		await page
			.getByRole('navigation', { name: 'Main' })
			.getByRole('link', { name: 'About' })
			.click();
		await expect(page).toHaveURL(/\/en\/about$/);
		await expect(page.locator('html')).toHaveAttribute('lang', 'en');

		await page.getByRole('link', { name: 'Bahasa Indonesia' }).click();
		await expect(page).toHaveURL(/\/about$/);
		await expect(page).not.toHaveURL(/\/en\//);
		await expect(page.locator('html')).toHaveAttribute('lang', 'id');
	});
});

test.describe('language memory', () => {
	test('TC-UI-1201 remembers the chosen language on the next visit to an unprefixed URL', async ({
		page
	}) => {
		await page.goto('/');
		await page.getByRole('link', { name: 'English' }).click();
		await expect(page).toHaveURL(/\/en$/);
		expect(await page.evaluate(() => localStorage.getItem('findme-locale'))).toBe('en');

		await page.goto('/help');
		await expect(page).toHaveURL(/\/en\/help$/);
		await expect(page.getByRole('heading', { level: 1 })).toHaveText('Frequently asked questions');

		await page.getByRole('link', { name: 'Bahasa Indonesia' }).click();
		await expect(page).toHaveURL(/\/help$/);
		await page.goto('/');
		await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_ID);
		await expect(page).not.toHaveURL(/\/en/);
	});
});

test('TC-UI-1201 remembers a choice clicked before the page is interactive', async ({ page }) => {
	// Hold the app bundle back so the click lands on the prerendered page before hydration,
	// as on a slow connection.
	await page.route('**/_app/**', (route) => route.abort());
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_ID);
	await page.getByRole('link', { name: 'English' }).click();
	await expect(page).toHaveURL(/\/en$/);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_EN);
	expect(await page.evaluate(() => localStorage.getItem('findme-locale'))).toBe('en');

	await page.unroute('**/_app/**');
	await page.goto('/help');
	await expect(page).toHaveURL(/\/en\/help$/);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Frequently asked questions');
});

test('TC-UI-1201 opening an /en link does not change the remembered language', async ({ page }) => {
	await page.goto('/en/about');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('About FINDME');
	await page.goto('/');
	await expect(page).not.toHaveURL(/\/en/);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText(HERO_ID);
});

test('the help page exposes every FAQ question as a heading', async ({ page }) => {
	await page.goto('/help');
	await expect(page.getByRole('main').getByRole('heading', { level: 2 })).toHaveCount(8);
});

test.describe('theme toggle', () => {
	test.use({ colorScheme: 'light' });

	test('TC-UI-1203 toggles dark mode', async ({ page }) => {
		await page.goto('/');
		const html = page.locator('html');
		await expect(html).not.toHaveClass(/\bdark\b/);
		await page.getByRole('button', { name: 'Ganti tema' }).click();
		await expect(html).toHaveClass(/\bdark\b/);
		await page.getByRole('button', { name: 'Ganti tema' }).click();
		await expect(html).not.toHaveClass(/\bdark\b/);
	});

	test('TC-UI-1203 the toggle is not clickable before the page is interactive', async ({
		page
	}) => {
		// Hold the app bundle back so the prerendered page stays without its click handler,
		// as on a slow connection: the toggle must not accept a click it would drop.
		await page.route('**/_app/**', (route) => route.abort());
		await page.goto('/');
		await expect(page.getByRole('button', { name: 'Ganti tema' })).toBeDisabled();

		await page.unroute('**/_app/**');
		await page.reload();
		await expect(page.getByRole('button', { name: 'Ganti tema' })).toBeEnabled();
		await page.getByRole('button', { name: 'Ganti tema' }).click();
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);
	});

	test('TC-UI-1204 persists the theme in localStorage across reloads and pages', async ({
		page
	}) => {
		await page.goto('/');
		await page.getByRole('button', { name: 'Ganti tema' }).click();
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);
		expect(await page.evaluate(() => localStorage.getItem('mode-watcher-mode'))).toBe('dark');

		await page.reload();
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);

		await page.goto('/en/pricing');
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);
	});
});
