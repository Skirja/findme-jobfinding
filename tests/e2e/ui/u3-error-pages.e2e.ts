import { expect, test } from '@playwright/test';

// TC-UX-307 (U3, T15, design-system-10; static build, no backend): an unknown address shows
// the 404 page as a whole page: one h1, a decorative illustration, and exits to the home
// page, the job search and the previous page.

test('TC-UX-307 an unknown address shows the 404 page with an h1 and its exits', async ({
	page
}) => {
	await page.goto('/about');
	await page.goto('/halaman-yang-tidak-ada');
	const main = page.locator('main');
	await expect(
		main.getByRole('heading', { level: 1, name: 'Halaman tidak ditemukan' })
	).toBeVisible();
	await expect(page.locator('h1')).toHaveCount(1);
	await expect(main.locator('svg[data-illustration]')).toHaveAttribute('aria-hidden', 'true');
	await expect(main.getByRole('link', { name: 'Beranda' })).toHaveAttribute('href', '/');
	await expect(main.getByRole('link', { name: 'Cari lowongan' })).toHaveAttribute('href', '/jobs');
	await expect(page.locator('meta[name="robots"]')).toHaveAttribute('content', 'noindex');

	await main.getByRole('button', { name: 'Kembali' }).click();
	await expect(page).toHaveURL(/\/about$/);
});

test('TC-UX-307 the English 404 page keeps the locale in its exits', async ({ page }) => {
	await page.goto('/en/no-such-page');
	const main = page.locator('main');
	await expect(main.getByRole('heading', { level: 1, name: 'Page not found' })).toBeVisible();
	await expect(main.getByRole('link', { name: 'Home' })).toHaveAttribute('href', '/en');
	await expect(main.getByRole('link', { name: 'Search jobs' })).toHaveAttribute('href', '/en/jobs');
});

test('TC-UX-307 the reviews page of an unknown organization has an h1 and a way on', async ({
	page
}) => {
	await page.route('**/api/v1/**', (route) =>
		route.fulfill({
			status: 404,
			json: { success: false, message: 'not found', error: { code: 'NOT_FOUND' } }
		})
	);
	await page.goto('/organizations/tidak-ada/reviews');
	const notFound = page.getByTestId('reviews-not-found');
	await expect(
		notFound.getByRole('heading', { level: 1, name: 'Perusahaan tidak ditemukan' })
	).toBeVisible();
	await expect(page.locator('h1')).toHaveCount(1);
	await expect(notFound.getByRole('link', { name: 'Cari lowongan' })).toHaveAttribute(
		'href',
		'/jobs'
	);
});
