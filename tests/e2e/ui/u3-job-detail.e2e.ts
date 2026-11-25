import { expect, test, type Locator, type Page } from '@playwright/test';

// U3: the job detail and the public organization page (design doc §B.5 with §Z; audit H-03,
// H-04, H-05). The static build has no backend, so the Job and Organization reads are answered
// here with fixtures in the shape of the OpenAPI contract, and the visitor is signed out.

const ORG_ID = '01937a10-0000-7000-8000-000000000001';
const JOB_SLUG = 'analis-data-magang-01937a10';
const OTHER_SLUG = 'desainer-produk-junior-01937a11';
const ORG_SLUG = 'pt-contoh-data';
/** Pixel 7 width: the compact window where the CTA bar replaces the supporting pane. */
const PHONE = { width: 412, height: 839 };

const organization = {
	id: ORG_ID,
	type: 'company',
	name: 'PT Contoh Data',
	slug: ORG_SLUG,
	logo_url: null,
	verification_status: 'verified'
};

/** A long description, so the page scrolls well past the first viewport. */
const description = Array.from(
	{ length: 14 },
	(_, i) =>
		`Paragraf ${i + 1}. Kamu membantu tim data menyiapkan laporan mingguan, membersihkan data penjualan dan menyajikan temuan kepada pemangku kepentingan.`
).join('\n\n');

function jobDetail(slug: string, title: string) {
	return {
		id:
			slug === JOB_SLUG
				? '01937a10-0000-7000-8000-0000000000a1'
				: '01937a10-0000-7000-8000-0000000000a2',
		slug,
		title,
		organization,
		description,
		requirements: 'Mahasiswa tingkat akhir atau lulusan baru.\n\nTerbiasa dengan spreadsheet.',
		employment_type: 'internship',
		experience_level: 'entry_level',
		location_city: 'Jakarta',
		location_province: 'DKI Jakarta',
		is_remote: false,
		salary_min: 3000000,
		salary_max: 4500000,
		currency: 'IDR',
		duration_months: 6,
		start_date: null,
		application_deadline: null,
		experience_years_min: 0,
		visibility: 'public',
		audience_organization_id: null,
		category: null,
		required_skills: [],
		nice_to_have_skills: [],
		is_featured: false,
		is_sponsored: false,
		status: 'active',
		view_count: 12,
		application_count: 3,
		posted_at: '2026-11-20T03:00:00Z',
		closed_at: null,
		updated_at: '2026-11-20T03:00:00Z',
		is_saved: false,
		similar_jobs: [
			{
				id: '01937a10-0000-7000-8000-0000000000b1',
				slug: OTHER_SLUG,
				title: 'Desainer Produk Junior',
				organization_name: 'PT Contoh Data',
				employment_type: 'full_time',
				location_city: 'Bandung',
				is_remote: true,
				posted_at: '2026-11-19T03:00:00Z'
			}
		]
	};
}

const publicOrganization = {
	id: ORG_ID,
	type: 'company',
	name: 'PT Contoh Data',
	slug: ORG_SLUG,
	logo_url: null,
	description: 'Perusahaan analitik data untuk ritel.',
	industry: 'Teknologi',
	website: null,
	location_city: 'Jakarta',
	location_province: 'DKI Jakarta',
	employee_count: 40,
	photos: [],
	culture: null,
	benefits: [],
	academic_metadata: null,
	verified: true,
	active_jobs: [
		{
			id: '01937a10-0000-7000-8000-0000000000a1',
			slug: JOB_SLUG,
			title: 'Analis Data Magang'
		},
		{
			id: '01937a10-0000-7000-8000-0000000000a2',
			slug: OTHER_SLUG,
			title: 'Desainer Produk Junior'
		}
	]
};

const failure = (code: string, message: string) => ({
	success: false,
	message,
	error: { code }
});

/** Answers the API: no session, the two jobs and the organization; anything else is a 404. */
async function mockApi(page: Page) {
	await page.route('**/api/v1/**', (route) =>
		route.fulfill({ status: 404, json: failure('NOT_FOUND', 'not found') })
	);
	await page.route('**/api/v1/auth/refresh', (route) =>
		route.fulfill({ status: 401, json: failure('UNAUTHORIZED', 'no session') })
	);
	await page.route(`**/api/v1/public/jobs/${JOB_SLUG}`, (route) =>
		route.fulfill({
			json: { success: true, data: jobDetail(JOB_SLUG, 'Analis Data Magang') }
		})
	);
	await page.route(`**/api/v1/public/jobs/${OTHER_SLUG}`, (route) =>
		route.fulfill({
			json: {
				success: true,
				data: jobDetail(OTHER_SLUG, 'Desainer Produk Junior')
			}
		})
	);
	await page.route(`**/api/v1/organizations/by-slug/${ORG_SLUG}`, (route) =>
		route.fulfill({ json: { success: true, data: publicOrganization } })
	);
}

async function box(locator: Locator) {
	const b = await locator.boundingBox();
	expect(b, 'element has no layout box').not.toBeNull();
	return b as { x: number; y: number; width: number; height: number };
}

/** The href a link carries, as the browser resolves it (path and query only). */
async function hrefOf(link: Locator): Promise<string> {
	const href = await link.evaluate((a) => {
		const url = new URL((a as HTMLAnchorElement).href);
		return url.pathname + url.search;
	});
	return href;
}

test.describe('TC-UX-304 job detail CTA for a visitor', () => {
	test.beforeEach(async ({ page }) => {
		await mockApi(page);
		await page.setViewportSize(PHONE);
	});

	test('TC-UX-304 at 412px the sticky CTA bar shows in the first viewport and the guest links carry next', async ({
		page
	}) => {
		await page.goto(`/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();

		const bar = page.getByTestId('apply-panel');
		const register = bar.getByRole('link', { name: 'Daftar untuk melamar' });
		const login = bar.getByRole('link', { name: 'Masuk', exact: true });
		const save = bar.getByTestId('save-job-login');

		// H-04: the actions show without scrolling, and stay while the long description scrolls.
		for (const action of [register, login, save]) await expect(action).toBeInViewport();
		await page.mouse.wheel(0, 2400);
		await expect(page.getByRole('heading', { name: 'Lowongan serupa' })).toBeInViewport();
		for (const action of [register, login, save]) await expect(action).toBeInViewport();
		const barBox = await box(bar);
		expect(barBox.y + barBox.height, 'the bar ends at the bottom edge').toBeLessThanOrEqual(
			PHONE.height + 1
		);
		expect(barBox.y + barBox.height).toBeGreaterThan(PHONE.height - 40);

		// 44 px touch targets on a phone (WCAG 2.5.5, UI-13).
		for (const action of [register, login, save]) {
			expect((await box(action)).height).toBeGreaterThanOrEqual(44);
		}

		// H-03: sign-up as a job seeker or log in, both back to this job.
		const next = encodeURIComponent(`/jobs/${JOB_SLUG}`);
		expect(await hrefOf(register)).toBe(`/register?role=seeker&next=${next}`);
		expect(await hrefOf(login)).toBe(`/login?next=${next}`);
		expect(await hrefOf(save)).toBe(`/login?next=${next}`);
	});

	test('TC-UX-304 the English page keeps the locale in the guest links and in next', async ({
		page
	}) => {
		await page.goto(`/en/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();
		const bar = page.getByTestId('apply-panel');
		const next = encodeURIComponent(`/en/jobs/${JOB_SLUG}`);
		await expect(bar.getByRole('link', { name: 'Sign up to apply' })).toBeInViewport();
		expect(await hrefOf(bar.getByRole('link', { name: 'Sign up to apply' }))).toBe(
			`/en/register?role=seeker&next=${next}`
		);
		expect(await hrefOf(bar.getByRole('link', { name: 'Log in', exact: true }))).toBe(
			`/en/login?next=${next}`
		);
	});

	test('TC-UX-304 at 412px the CTA bar never covers the focused element', async ({ page }) => {
		await page.goto(`/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();
		const bar = page.getByTestId('apply-panel');
		await expect(bar).toBeInViewport();

		const covered: string[] = [];
		let stops = 0;
		for (let i = 0; i < 80; i++) {
			await page.keyboard.press('Tab');
			const state = await page.evaluate(() => {
				const el = document.activeElement as HTMLElement | null;
				if (!el || el === document.body) return null;
				for (const a of el.getAnimations()) a.finish();
				const panel = document.querySelector('[data-testid="apply-panel"]');
				if (!panel || panel.contains(el)) return { name: '', inBar: true, covered: false };
				const r = el.getBoundingClientRect();
				const p = panel.getBoundingClientRect();
				return {
					name: (el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 40),
					inBar: false,
					// Any overlap of the focused element with the bar counts (WCAG 2.4.11).
					covered: r.height > 0 && r.bottom > p.top && r.top < p.bottom
				};
			});
			if (!state) break;
			if (!state.inBar) stops++;
			if (state.covered) covered.push(state.name);
		}
		expect(stops, 'the page has focus stops below the fold').toBeGreaterThan(5);
		expect(covered, 'focus stops covered by the CTA bar').toEqual([]);
	});

	test('TC-UX-304 at 320px the CTA bar fits and the page does not scroll sideways', async ({
		page
	}) => {
		await page.setViewportSize({ width: 320, height: 640 });
		await page.goto(`/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();
		const bar = page.getByTestId('apply-panel');
		for (const action of [
			bar.getByRole('link', { name: 'Daftar untuk melamar' }),
			bar.getByRole('link', { name: 'Masuk', exact: true }),
			bar.getByTestId('save-job-login')
		]) {
			await expect(action).toBeInViewport({ ratio: 1 });
			expect((await box(action)).height).toBeGreaterThanOrEqual(44);
		}
		const overflow = await page.evaluate(
			() => document.documentElement.scrollWidth - document.documentElement.clientWidth
		);
		expect(overflow, 'the page scrolls sideways').toBeLessThanOrEqual(0);
	});

	test('TC-UX-304 at 1280px the apply panel sits in the supporting pane, not in a bar', async ({
		page
	}) => {
		await page.setViewportSize({ width: 1280, height: 800 });
		await page.goto(`/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();
		const panel = page.getByTestId('apply-panel');
		const register = panel.getByRole('link', { name: 'Daftar untuk melamar' });
		await expect(register).toBeInViewport();
		expect(await panel.evaluate((el) => getComputedStyle(el).position)).not.toBe('fixed');
		const heading = await box(page.getByRole('heading', { level: 1 }));
		expect((await box(panel)).x, 'the pane is right of the content').toBeGreaterThan(
			heading.x + 400
		);
		expect(await hrefOf(register)).toBe(
			`/register?role=seeker&next=${encodeURIComponent(`/jobs/${JOB_SLUG}`)}`
		);
	});
});

test.describe('TC-UX-306 organization jobs', () => {
	test.beforeEach(async ({ page }) => {
		await mockApi(page);
	});

	test('TC-UX-306 the open jobs of an organization are links to their job pages', async ({
		page
	}) => {
		await page.goto(`/organizations/${ORG_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'PT Contoh Data' })).toBeVisible();
		const jobs = page.getByRole('region', { name: 'Lowongan terbuka' });
		for (const job of publicOrganization.active_jobs) {
			const link = jobs.getByRole('link', { name: job.title, exact: true });
			await expect(link).toBeVisible();
			expect(await hrefOf(link)).toBe(`/jobs/${job.slug}`);
		}
		// "See all" opens the search filtered to this organization.
		const all = jobs.getByRole('link', { name: 'Lihat semua lowongan' });
		expect(await hrefOf(all)).toBe(`/jobs?organization_id=${ORG_ID}`);

		await jobs.getByRole('link', { name: 'Desainer Produk Junior', exact: true }).click();
		await expect(page).toHaveURL(new RegExp(`/jobs/${OTHER_SLUG}$`));
		await expect(
			page.getByRole('heading', { level: 1, name: 'Desainer Produk Junior' })
		).toBeVisible();
	});
});

test.describe('TC-UX-304 the CTA bar shares the screen without covering or being covered', () => {
	test('TC-UX-304 at 375px a toast sits above the CTA bar, not over its actions', async ({
		page
	}) => {
		await mockApi(page);
		// The copy fallback of "Bagikan" (no Web Share API), so the toast is deterministic.
		await page.addInitScript(() => {
			Object.defineProperty(navigator, 'share', { value: undefined, configurable: true });
			Object.defineProperty(navigator, 'clipboard', {
				value: { writeText: () => Promise.resolve() },
				configurable: true
			});
		});
		await page.setViewportSize({ width: 375, height: 800 });
		await page.goto(`/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();
		const bar = page.getByTestId('apply-panel');
		await expect(bar).toBeInViewport();

		await page.getByRole('button', { name: 'Bagikan' }).click();
		const toast = page.locator('[data-sonner-toast]').filter({ hasText: 'Tautan disalin' });
		await expect(toast).toBeVisible();
		await toast.evaluate((el) => Promise.all(el.getAnimations().map((a) => a.finished)));
		const t = await box(toast);
		const b = await box(bar);
		expect(t.y + t.height, 'the toast ends above the CTA bar').toBeLessThanOrEqual(b.y + 1);
	});

	test('TC-UX-304 at 800px the CTA bar of a seeker starts right of the navigation rail', async ({
		page
	}) => {
		await mockApi(page);
		await page.route('**/api/v1/auth/refresh', (route) =>
			route.fulfill({ json: { success: true, data: { access_token: 'e2e-seeker' } } })
		);
		await page.route('**/api/v1/auth/me', (route) =>
			route.fulfill({
				json: {
					success: true,
					data: {
						id: '01937a10-0000-7000-8000-0000000000c1',
						email: 'seeker@example.test',
						role: 'seeker',
						email_verified: true
					}
				}
			})
		);
		await page.route(/\/api\/v1\/applications(\?.*)?$/, (route) =>
			route.fulfill({
				json: {
					success: true,
					data: [],
					meta: { page: 1, per_page: 1, total: 0, total_pages: 0 }
				}
			})
		);
		await page.setViewportSize({ width: 800, height: 900 });
		await page.goto(`/jobs/${JOB_SLUG}`);
		await expect(page.getByRole('heading', { level: 1, name: 'Analis Data Magang' })).toBeVisible();
		const rail = page.getByTestId('nav-rail');
		await expect(rail).toBeVisible();
		const bar = page.getByTestId('apply-panel');
		await expect(bar.getByTestId('apply-button')).toBeVisible();
		expect(await bar.evaluate((el) => getComputedStyle(el).position)).toBe('fixed');
		const r = await box(rail);
		expect((await box(bar)).x, 'the bar leaves the rail uncovered').toBeGreaterThanOrEqual(
			r.x + r.width - 1
		);
	});
});
