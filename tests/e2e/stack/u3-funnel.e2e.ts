import { devices, expect, test, type Locator, type Page } from '@playwright/test';
import { PASSWORD, expectSearchSettled, uniqueEmail, verifyEmail } from '../journeys/support.js';
import { submitLogin, submitRegister } from '../support/ratelimit.js';
import { login } from './a11y.js';

// U3: the public pages and the guest-to-applicant funnel on the seeded stack (UI-01, UI-02,
// UI-03, UI-12, NFR-312, design doc §B.3 to §B.5 and §B.15 with the §Z corrections, audit
// findings H-03, H-04, H-05, public-07, public-08). The data is the dev seed: FINDME Demo Tech
// (job seed S3) and its featured job "Data Analyst Intern" (job seed S7); accounts made here
// are new and uniquely named. Static-build checks of the same pages are in ui/u3-public.e2e.ts.

const ORG = {
	id: '01990000-0000-7000-8000-000000000301',
	name: 'FINDME Demo Tech',
	slug: 'findme-demo-tech'
};
/** Featured in job seed S7; the demo seeker already applied to it (job seed S8). */
const FEATURED = { title: 'Data Analyst Intern', slug: 'data-analyst-intern-findme-demo-tech' };
/** An S7 job of the same company that no seeded account applied to. */
const OPEN_JOB = {
	title: 'Backend Engineer Intern (Go)',
	slug: 'backend-engineer-intern-go-findme-demo-tech'
};
const SIGN_UP_TO_APPLY = 'Daftar untuk melamar';
const APPLY = 'Lamar sekarang';
/** Large window class (UI-13): the list-detail preview pane appears from 1280 px. */
const LARGE = 1280;
const pixel = devices['Pixel 7'];
const PIXEL_7 = {
	viewport: pixel.viewport,
	userAgent: pixel.userAgent,
	deviceScaleFactor: pixel.deviceScaleFactor,
	isMobile: pixel.isMobile,
	hasTouch: pixel.hasTouch
};

async function href(link: Locator, page: Page): Promise<URL> {
	const value = await link.getAttribute('href');
	expect(value, 'link without href').not.toBeNull();
	return new URL(value as string, page.url());
}

async function expectLink(
	link: Locator,
	page: Page,
	path: string,
	params: Record<string, string | null>
) {
	const url = await href(link, page);
	expect(url.pathname).toBe(path);
	for (const [key, value] of Object.entries(params)) {
		expect(url.searchParams.get(key), `${path} ?${key}`).toBe(value);
	}
}

/**
 * Whether one of the matching elements lies fully inside the first viewport. The sticky bar may
 * repeat an action that also sits further down the page, so any one of them counts.
 */
async function anyInViewport(locator: Locator): Promise<boolean> {
	return locator.evaluateAll((els) =>
		els.some((el) => {
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.top >= 0 && r.bottom <= window.innerHeight;
		})
	);
}

/** The tallest of the matching elements that are in the viewport (a touch target). */
async function targetHeight(locator: Locator): Promise<number> {
	return locator.evaluateAll((els) =>
		Math.max(
			0,
			...els
				.map((el) => el.getBoundingClientRect())
				.filter((r) => r.width > 0 && r.top >= 0 && r.bottom <= window.innerHeight)
				.map((r) => r.height)
		)
	);
}

function results(page: Page): Locator {
	return page.getByRole('region', { name: 'Hasil pencarian' });
}

/**
 * The seed has two jobs titled "Data Analyst Intern" (FINDME Demo Tech and Nusantara Talenta), so
 * the featured one is found by its title and its slug: the title link by its href, the preview
 * button by the slug it previews.
 */
function featuredLink(page: Page): Locator {
	return results(page)
		.getByRole('link', { name: FEATURED.title, exact: true })
		.and(page.locator(`[href="/jobs/${FEATURED.slug}"]`));
}

function featuredPreview(page: Page): Locator {
	return results(page)
		.getByRole('button', { name: `Pratinjau ${FEATURED.title}`, exact: true })
		.and(page.locator(`[data-preview-slug="${FEATURED.slug}"]`));
}

function chips(page: Page): Locator {
	return page.getByLabel('Filter aktif', { exact: true }).getByRole('listitem');
}

/** Fills the register form without touching the preselected role and returns the response. */
async function submitRegisterForm(page: Page, name: string, email: string) {
	await page.getByLabel('Nama lengkap').fill(name);
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	const res = await submitRegister(page, () =>
		page.getByRole('button', { name: 'Buat akun' }).click()
	);
	expect(res.status()).toBe(201);
	return (await res.json()) as { data: { user: { role: string } } };
}

test('TC-UX-301 the landing shows the featured jobs from real data in a reserved box', async ({
	page
}) => {
	await page.setViewportSize({ width: LARGE, height: 900 });
	// Hold the job list back to see the box before and after its data arrives.
	let release: () => void = () => undefined;
	const held = new Promise<void>((resolve) => (release = resolve));
	await page.route(
		(url) => url.pathname === '/api/v1/jobs',
		async (route) => {
			await held;
			await route.continue();
		}
	);
	await page.goto('/');
	const featured = page.getByRole('region', { name: 'Lowongan unggulan' });
	await featured.scrollIntoViewIfNeeded();
	await expect(featured).toBeVisible();
	const before = (await featured.boundingBox())?.height ?? 0;
	expect(before, 'the featured box reserves its height before the data').toBeGreaterThan(100);

	release();
	const card = featured.getByRole('link', { name: FEATURED.title, exact: true });
	await expect(card).toBeVisible();
	const after = (await featured.boundingBox())?.height ?? 0;
	expect(Math.abs(after - before), 'the featured box keeps its height (CLS 0)').toBeLessThanOrEqual(
		1
	);

	for (const link of await featured.getByRole('link').all()) {
		expect((await href(link, page)).pathname).toMatch(/^\/jobs\/[a-z0-9-]+$/);
	}
	await card.click();
	await expect(page).toHaveURL(new RegExp(`/jobs/${FEATURED.slug}$`));
	await expect(page.getByRole('heading', { level: 1, name: FEATURED.title })).toBeVisible();
});

test('TC-UX-302 TC-UX-309 a guest signs up from a job, verifies, logs in and is back on the job', async ({
	page
}) => {
	await page.setViewportSize({ width: LARGE, height: 900 });
	const jobPath = `/jobs/${OPEN_JOB.slug}`;
	await page.goto(jobPath);
	await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();
	const main = page.getByRole('main');

	// H-03: two actions for a guest, both keeping the job as `next`.
	const signUp = main.getByRole('link', { name: SIGN_UP_TO_APPLY }).first();
	await expect(signUp).toBeVisible();
	await expectLink(signUp, page, '/register', { role: 'seeker', next: jobPath });
	await expectLink(
		main.getByRole('link', { name: /^(Sudah punya akun\? )?Masuk$/ }).first(),
		page,
		'/login',
		{ next: jobPath }
	);
	// Saving a job as a guest keeps the job too.
	expect(
		(await href(main.getByRole('link', { name: /Simpan/ }).first(), page)).searchParams.get('next')
	).toBe(jobPath);

	await signUp.click();
	await expect(page).toHaveURL(/\/register\?/);
	await expect(page.getByRole('radio', { name: 'Pencari kerja' })).toBeChecked();
	const email = uniqueEmail('u3-funnel');
	await submitRegisterForm(page, 'E2E U3 Funnel', email);

	// TC-UX-309 (UI-12, auth-comms-04): "check your email" with the address masked, a resend
	// action and the way on: the new account is already signed in, so "Lanjutkan" goes straight
	// back to the job.
	await expect(page.getByRole('heading', { name: 'Cek email kamu' })).toBeVisible();
	await expect(main).not.toContainText(email);
	await expect(main.getByRole('button', { name: 'Kirim ulang email' })).toBeVisible();
	const onward = main.getByRole('link', { name: 'Lanjutkan', exact: true });
	await expect(onward).toHaveCount(1);
	const onwardUrl = await href(onward, page);
	expect(onwardUrl.pathname + onwardUrl.search).toBe(jobPath);
	await onward.click();
	await expect(page).toHaveURL(new RegExp(`${jobPath}$`));
	await expect(main.getByRole('button', { name: APPLY }).first()).toBeEnabled();

	await verifyEmail(page, email);
	// A fresh browser session, as when the email link was opened on another device: the guest
	// logs in from the job and comes back to it.
	await page.context().clearCookies();
	await page.goto(jobPath);
	await main
		.getByRole('link', { name: /^(Sudah punya akun\? )?Masuk$/ })
		.first()
		.click();
	await expect(page).toHaveURL(/\/login\?/);
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	const res = await submitLogin(page, () =>
		page.getByRole('button', { name: 'Masuk' }).last().click()
	);
	expect(res.status()).toBe(200);
	await expect(page).toHaveURL(new RegExp(`${jobPath}$`));
	await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();
	await expect(main.getByRole('button', { name: APPLY }).first()).toBeEnabled();
});

test('TC-UX-303 the employer audience card registers an employer account', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('main').locator('a[href$="/register?role=employer"]').click();
	await expect(page).toHaveURL(/\/register\?role=employer$/);
	await expect(page.getByRole('radio', { name: 'Pemberi kerja' })).toBeChecked();
	const body = await submitRegisterForm(page, 'E2E U3 Employer', uniqueEmail('u3-employer'));
	expect(body.data.user.role).toBe('employer');
});

test.describe('TC-UX-304 sticky apply bar on a phone (H-04)', () => {
	test.use(PIXEL_7);

	test('TC-UX-304 a guest sees "Daftar untuk melamar" and Simpan in the first viewport', async ({
		page
	}) => {
		await page.goto(`/jobs/${OPEN_JOB.slug}`);
		await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();
		const cta = page.getByRole('link', { name: SIGN_UP_TO_APPLY });
		await expect.poll(() => anyInViewport(cta)).toBe(true);
		await expect.poll(() => anyInViewport(page.getByRole('link', { name: /Simpan/ }))).toBe(true);
		expect(await targetHeight(cta)).toBeGreaterThanOrEqual(44);

		// It stays on screen while the description scrolls.
		await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight / 2));
		await expect.poll(() => anyInViewport(cta)).toBe(true);
	});

	test('TC-UX-304 a seeker sees "Lamar sekarang" in the first viewport', async ({ page }) => {
		await login(page, 'seeker');
		await page.goto(`/jobs/${OPEN_JOB.slug}`);
		await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();
		const apply = page.getByRole('button', { name: APPLY });
		await expect(apply.first()).toBeEnabled();
		await expect.poll(() => anyInViewport(apply)).toBe(true);
		expect(await targetHeight(apply)).toBeGreaterThanOrEqual(44);
	});
});

test('TC-UX-305 the salary filter takes "5.000.000" and every active filter is a chip', async ({
	page
}) => {
	await page.setViewportSize({ width: LARGE, height: 900 });
	await page.goto('/jobs');
	await expectSearchSettled(page);
	const form = page.getByRole('form', { name: 'Filter lowongan' });
	await form.getByRole('textbox', { name: /minimal/i }).fill('5.000.000');
	await form.getByRole('button', { name: 'Terapkan' }).click();
	await expect(page).toHaveURL(/[?&]salary_min=5000000(&|$)/);
	await expectSearchSettled(page);
	await expect(chips(page).filter({ hasText: '5.000.000' })).toHaveCount(1);
	await expect(
		results(page).getByRole('link', { name: OPEN_JOB.title, exact: true })
	).toBeVisible();

	// public-08: the organization filter is a chip with the organization's name.
	await page.goto(`/jobs?organization_id=${ORG.id}`);
	await expectSearchSettled(page);
	const org = chips(page).filter({ hasText: ORG.name });
	await expect(org).toHaveCount(1);
	await expect(chips(page).filter({ hasText: ORG.id })).toHaveCount(0);
	await org.getByRole('button', { name: /^Hapus filter/ }).click();
	await expect(page).toHaveURL(/\/jobs$/);
	await expect(chips(page)).toHaveCount(0);
});

test('TC-UX-306 the jobs of an organization profile open their job and "Lihat semua"', async ({
	page
}) => {
	await page.goto(`/organizations/${ORG.slug}`);
	const jobs = page.getByRole('region', { name: 'Lowongan terbuka' });
	const job = jobs.getByRole('link', { name: OPEN_JOB.title, exact: true });
	await expect(job).toBeVisible();
	await expectLink(job, page, `/jobs/${OPEN_JOB.slug}`, {});

	const all = jobs.getByRole('link', { name: /Lihat semua/ });
	await expectLink(all, page, '/jobs', { organization_id: ORG.id });

	await job.click();
	await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();
	await page.goBack();
	await all.click();
	await expectSearchSettled(page);
	await expect(chips(page).filter({ hasText: ORG.name })).toHaveCount(1);
	await expect(
		results(page).getByRole('link', { name: OPEN_JOB.title, exact: true })
	).toBeVisible();
});

test('TC-UX-307 a missing job and an unknown address both offer a way out', async ({ page }) => {
	await page.goto('/jobs/lowongan-yang-tidak-pernah-ada');
	await expect(
		page.getByRole('heading', { level: 1, name: 'Lowongan tidak ditemukan' })
	).toBeVisible();
	await expect(page.getByRole('main').getByRole('link', { name: /Cari lowongan/ })).toHaveAttribute(
		'href',
		'/jobs'
	);

	await page.goto('/alamat-yang-tidak-pernah-ada');
	await expect(
		page.getByRole('heading', { level: 1, name: 'Halaman tidak ditemukan' })
	).toBeVisible();
	const main = page.getByRole('main');
	await expect(main.getByRole('link', { name: /beranda/i })).toHaveAttribute('href', '/');
	await expect(main.getByRole('link', { name: /Cari lowongan/ })).toHaveAttribute('href', '/jobs');
	await expect(main.getByRole('button', { name: /^Kembali/ })).toBeVisible();
});

test.describe('TC-UX-310 /jobs list-detail with ?selected and Back', () => {
	const list = '/jobs?q=analyst';

	test('TC-UX-310 from 1280 px a card opens the preview pane through ?selected', async ({
		page
	}) => {
		await page.setViewportSize({ width: LARGE, height: 900 });
		await page.goto(list);
		await expectSearchSettled(page);
		// The title stays the link to the detail page at every width (the journeys rely on it); the
		// card's "Pratinjau" button opens the preview pane (design doc §B.4).
		await featuredPreview(page).click();
		// The list URL already matches /jobs?; wait for the selection to land before reading it.
		await expect(page).toHaveURL(new RegExp(`/jobs\\?(.*&)?selected=${FEATURED.slug}(&|$)`));
		const url = new URL(page.url());
		expect(url.searchParams.get('q')).toBe('analyst');
		expect(url.searchParams.get('selected')).toBe(FEATURED.slug);

		const pane = page.getByRole('region', { name: /^Pratinjau/ });
		await expect(pane.getByRole('heading', { name: FEATURED.title })).toBeVisible();
		await expectLink(
			pane.getByRole('link', { name: /Buka detail/ }),
			page,
			`/jobs/${FEATURED.slug}`,
			{}
		);

		// The selection is URL state: a reload or a shared link opens the same pane.
		await page.reload();
		await expect(pane.getByRole('heading', { name: FEATURED.title })).toBeVisible();
	});

	test('TC-UX-310 below 1280 px a card opens the detail and Back returns to the same list', async ({
		page
	}) => {
		await page.setViewportSize({ width: 1024, height: 900 });
		// The pane exists only from 1280 px, even when the link names a selection.
		await page.goto(`${list}&selected=${FEATURED.slug}`);
		await expectSearchSettled(page);
		await expect(page.getByRole('region', { name: /^Pratinjau/ })).toHaveCount(0);

		await page.goto(list);
		await expectSearchSettled(page);
		await featuredLink(page).click();
		await expect(page).toHaveURL(new RegExp(`/jobs/${FEATURED.slug}$`));
		await expect(page.getByRole('heading', { level: 1, name: FEATURED.title })).toBeVisible();

		const back = page.getByRole('link', { name: 'Kembali ke pencarian' });
		await expectLink(back, page, '/jobs', { q: 'analyst' });
		await page.goBack();
		await expect(page).toHaveURL(new RegExp(`${list.replace('?', '\\?')}$`));
		await expectSearchSettled(page);

		await featuredLink(page).click();
		await page.getByRole('link', { name: 'Kembali ke pencarian' }).click();
		await expect(page).toHaveURL(new RegExp(`${list.replace('?', '\\?')}$`));
		await expect(featuredLink(page)).toBeVisible();
	});
});
