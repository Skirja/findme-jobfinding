import { expect, test, type Locator, type Page } from '@playwright/test';

// U3: the landing and the public content pages on the static build (no backend): UI-01, UI-09,
// UI-10, FR-226 (invitation page), design doc §B.3 with the §Z corrections, audit findings
// public-01/02/12/14/19/27 and design-system-19. API reads are answered here where a test needs
// data; the seeded flows are in stack/u3-funnel.e2e.ts. One spec per TC-UX ID: the auth forms
// are in u3-auth, the search in u3-job-search, the job detail in u3-job-detail and the error
// pages in u3-error-pages. The copy is the Indonesian text of the spec and the glossary (`kamu`).

const THEME_ANY = /^(Ganti tema|Toggle theme)$/;
/** The password field label. Journeys find it with `getByLabel('Kata sandi')` (not exact). */
const PASSWORD = 'Kata sandi';
/** The password visibility toggle in either state (auth-comms-05). */
const PASSWORD_TOGGLE = /^(Tampilkan|Sembunyikan)/;
/** The live password checklist of the register form: length, uppercase, digit, symbol. */
const CHECKLIST_ITEMS = 4;
/** The self-service account types of the register form. */
const ROLES = [
	{ role: 'seeker', label: 'Pencari kerja' },
	{ role: 'employer', label: 'Pemberi kerja' },
	{ role: 'campus', label: 'Kampus' }
] as const;

async function open(page: Page, path: string, width = 1280) {
	await page.setViewportSize({ width, height: 900 });
	await page.goto(path);
	// The theme toggle is disabled until the app has hydrated (TC-UI-1203).
	await expect(page.getByRole('button', { name: THEME_ANY })).toBeEnabled();
}

/** The path and query of a link, resolved against the current page. */
async function target(link: Locator, page: Page): Promise<URL> {
	const href = await link.getAttribute('href');
	expect(href, 'link without href').not.toBeNull();
	return new URL(href as string, page.url());
}

async function expectAuthLink(
	link: Locator,
	page: Page,
	path: string,
	params: Record<string, string | null>
) {
	const url = await target(link, page);
	expect(url.origin, 'auth links stay on this site').toBe(new URL(page.url()).origin);
	expect(url.pathname).toBe(path);
	for (const [key, value] of Object.entries(params)) {
		expect(url.searchParams.get(key), `${path} ?${key}`).toBe(value);
	}
}

test.describe('TC-UX-301 landing: search, register CTA and audience cards', () => {
	test('TC-UX-301 the prerendered landing holds a GET search form to /jobs and the featured box', async ({
		request
	}) => {
		// Prerendered pages use relative URLs (`./jobs`), so the action is resolved like a browser.
		for (const { path, jobs, heading } of [
			{ path: '/', jobs: '/jobs', heading: 'Lowongan unggulan' },
			{ path: '/en', jobs: '/en/jobs', heading: 'Featured jobs' }
		]) {
			const res = await request.get(path);
			const html = await res.text();
			const forms = [...html.matchAll(/<form[^>]*>/g)].map((f) => f[0]);
			const search = forms.find((f) => {
				const action = /action="([^"]*)"/.exec(f)?.[1];
				return action !== undefined && new URL(action, res.url()).pathname === jobs;
			});
			expect(search, `${path}: a search form posting to ${jobs} without JavaScript`).toBeDefined();
			expect(search).toMatch(/method="get"/i);
			expect(html).toMatch(/<input[^>]*name="q"/);
			// UI-01: the featured jobs load after hydration into a box that is already there.
			expect(html, `${path}: featured jobs heading`).toContain(heading);
		}
	});

	test('TC-UX-301 the hero search opens /jobs?q= with and without JavaScript', async ({
		page,
		browser
	}) => {
		await open(page, '/');
		const search = page.getByRole('main').getByRole('search');
		await search.getByRole('searchbox').fill('magang desain');
		await search.getByRole('button', { name: 'Cari', exact: true }).click();
		await expect(page).toHaveURL(/\/jobs\?q=magang(\+|%20)desain$/);

		const noJs = await browser.newContext({ javaScriptEnabled: false });
		const plain = await noJs.newPage();
		await plain.goto('/');
		await plain.locator('main input[name="q"]').fill('magang');
		await plain.locator('main input[name="q"]').press('Enter');
		await expect(plain).toHaveURL(/\/jobs\?q=magang$/);
		await noJs.close();
	});

	test('TC-UX-301 the main call to action registers instead of logging in (public-01, design-system-19)', async ({
		page
	}) => {
		await open(page, '/');
		const main = page.getByRole('main');
		// Hrefs may be relative (`./register`) in the prerendered markup.
		await expect(main.locator('a[href$="/register"]').first()).toBeVisible();
		await expect(main.locator('a[href*="login"]')).toHaveCount(0);
	});

	test('TC-UX-301 audience cards open register with their role preselected (public-02, public-12)', async ({
		page
	}) => {
		for (const { role, label } of ROLES) {
			await open(page, '/');
			const card = page.getByRole('main').locator(`a[href$="/register?role=${role}"]`);
			await expect(card).toHaveCount(1);
			await card.click();
			await expect(page).toHaveURL(new RegExp(`/register\\?role=${role}$`));
			await expect(page.getByRole('radio', { name: label })).toBeChecked();
		}
		await open(page, '/en');
		await expect(
			page.getByRole('main').locator('a[href$="/en/register?role=employer"]')
		).toHaveCount(1);
	});

	test('TC-UX-301 the landing does not scroll sideways at 320px', async ({ page }) => {
		await open(page, '/', 320);
		const overflow = await page.evaluate(
			() => document.documentElement.scrollWidth - document.documentElement.clientWidth
		);
		expect(overflow).toBeLessThanOrEqual(0);
	});
});

test.describe('TC-UX-301 the landing carousel hands its job to the detail page', () => {
	test('TC-UX-301 a featured card opens the detail with its title painted before the detail loads (NFR-107)', async ({
		page
	}) => {
		const org = {
			id: '01990000-0000-7000-8000-000000000311',
			type: 'company',
			name: 'PT Contoh Unggul',
			slug: 'pt-contoh-unggul',
			logo_url: null,
			verification_status: 'verified'
		};
		const featured = {
			id: '01990000-0000-7000-8000-000000000312',
			slug: 'analis-unggulan-0312',
			title: 'Analis Unggulan',
			organization: org,
			employment_type: 'internship',
			experience_level: 'internship',
			location_city: 'Bandung',
			location_province: 'Jawa Barat',
			is_remote: false,
			salary_min: null,
			salary_max: null,
			currency: 'IDR',
			duration_months: 3,
			application_deadline: null,
			is_featured: true,
			is_sponsored: false,
			view_count: 1,
			application_count: 0,
			posted_at: '2026-11-20T03:00:00Z',
			is_saved: false
		};
		await page.route(/\/api\/v1\/jobs(\?.*)?$/, (route) =>
			route.fulfill({
				json: {
					success: true,
					data: [featured],
					meta: { page: 1, per_page: 20, total: 1, total_pages: 1 }
				}
			})
		);
		// The detail never answers in this test: what shows comes from the landing's cache.
		await page.route(`**/api/v1/public/jobs/${featured.slug}`, () => undefined);
		await open(page, '/');
		const card = page.getByRole('main').getByRole('link', { name: featured.title });
		await expect(card).toBeVisible();
		await card.click();
		await expect(page).toHaveURL(new RegExp(`/jobs/${featured.slug}$`));
		await expect(page.getByRole('heading', { level: 1, name: featured.title })).toBeVisible();
		await expect(page.getByRole('main')).toContainText(org.name);
	});
});

test.describe('TC-UX-311 public content pages (UI-09, UI-10, FR-226)', () => {
	test('TC-UX-311 the pricing comparison has a column per plan and scrolls inside its region at 320px', async ({
		page
	}) => {
		// UI-09, UI-13: four plans make the comparison wider than a phone.
		const plans = ['Free trial', 'Starter', 'Pro', 'Enterprise'].map((name, i) => ({
			id: `01990000-0000-7000-8000-00000000090${i}`,
			name,
			slug: name.toLowerCase().replace(' ', '-'),
			price_idr: i * 499_000,
			duration_days: 30,
			post_limit: 3 + i * 10,
			is_featured_allowed: i > 1,
			is_sponsored_allowed: i > 2,
			has_analytics: i > 0,
			has_talent_pool: i > 1,
			features: []
		}));
		await page.route('**/api/v1/payment/plans', (route) =>
			route.fulfill({ json: { success: true, message: 'OK', data: plans } })
		);
		await open(page, '/pricing', 320);
		const table = page.getByTestId('plan-comparison').getByRole('table');
		await expect(table).toBeVisible();
		const columns = table.getByRole('columnheader');
		await expect(columns).toHaveCount(plans.length + 1);
		for (const plan of plans) {
			await expect(table.getByRole('columnheader', { name: plan.name, exact: true })).toHaveCount(1);
		}
		// Sponsored jobs: only Enterprise (i > 2) includes them.
		const sponsored = table.getByRole('row', { name: /^Lowongan bersponsor/ });
		await expect(sponsored.getByText('Termasuk', { exact: true })).toHaveCount(1);
		await expect(sponsored.getByText('Tidak termasuk', { exact: true })).toHaveCount(3);
		const overflow = await page.evaluate(
			() => document.documentElement.scrollWidth - document.documentElement.clientWidth
		);
		expect(overflow).toBeLessThanOrEqual(0);
	});

	test('TC-UX-311 a blog article ends with a call to action and at most three related articles of its category', async ({
		page
	}) => {
		const summary = (n: number) => ({
			slug: `artikel-${n}`,
			title: `Artikel ${n}`,
			excerpt: 'Ringkasan artikel.',
			category: 'interview',
			og_image: null,
			published_at: '2026-11-20T03:00:00Z',
			updated_at: '2026-11-20T03:00:00Z'
		});
		const lists: URLSearchParams[] = [];
		await page.route(/\/api\/v1\/content\/blog\?.*$/, (route) => {
			lists.push(new URL(route.request().url()).searchParams);
			return route.fulfill({
				json: {
					success: true,
					data: [1, 2, 3, 4, 5].map(summary),
					meta: { page: 1, per_page: 12, total: 5, total_pages: 1 }
				}
			});
		});
		await page.route('**/api/v1/content/blog/artikel-2', (route) =>
			route.fulfill({
				json: {
					success: true,
					data: {
						...summary(2),
						body: '## Persiapan\n\nLatih jawaban kamu.',
						seo_title: null,
						seo_description: null
					}
				}
			})
		);
		await open(page, '/blog/artikel-2');
		const cta = page.getByTestId('blog-cta');
		await expect(cta.getByRole('link', { name: 'Cari lowongan' })).toHaveAttribute('href', '/jobs');
		await expect(cta.getByRole('link', { name: 'Daftar gratis' })).toHaveAttribute(
			'href',
			'/register'
		);
		const related = page.getByTestId('blog-related').getByRole('listitem');
		await expect(related).toHaveCount(3);
		await expect(page.getByTestId('blog-related')).not.toContainText('Artikel 2');
		expect(lists.at(-1)?.get('category')).toBe('interview');
	});

	test('TC-UX-311 an article without a category shows the call to action without asking for related ones', async ({
		page
	}) => {
		let lists = 0;
		await page.route(/\/api\/v1\/content\/blog\?.*$/, (route) => {
			lists++;
			return route.fulfill({ status: 404, json: { success: false, message: 'x', error: { code: 'NOT_FOUND' } } });
		});
		await page.route('**/api/v1/content/blog/tanpa-kategori', (route) =>
			route.fulfill({
				json: {
					success: true,
					data: {
						slug: 'tanpa-kategori',
						title: 'Tanpa kategori',
						body: 'Isi.',
						excerpt: 'Isi.',
						category: null,
						seo_title: null,
						seo_description: null,
						og_image: null,
						published_at: '2026-11-20T03:00:00Z',
						updated_at: '2026-11-20T03:00:00Z'
					}
				}
			})
		);
		await open(page, '/blog/tanpa-kategori');
		await expect(page.getByTestId('blog-cta')).toBeVisible();
		await expect(page.getByTestId('blog-related')).toHaveCount(0);
		expect(lists).toBe(0);
	});

	test('TC-UX-311 every help question has an anchor, listed at the top, and a copy-link button', async ({
		page
	}) => {
		await page.addInitScript(() => {
			const copied: string[] = [];
			Object.defineProperty(window, '__copied', { value: copied });
			Object.defineProperty(navigator, 'clipboard', {
				value: { writeText: (t: string) => (copied.push(t), Promise.resolve()) },
				configurable: true
			});
		});
		await open(page, '/help');
		const faqs = page.getByTestId('help-faq');
		const count = await faqs.count();
		expect(count).toBeGreaterThan(3);
		const contents = page.getByRole('navigation', { name: 'Daftar pertanyaan' });
		for (const faq of await faqs.all()) {
			const id = await faq.getAttribute('id');
			expect(id).toMatch(/^[a-z-]+$/);
			await expect(contents.locator(`a[href="#${id}"]`)).toHaveCount(1);
		}
		const first = faqs.first();
		const id = await first.getAttribute('id');
		await first.getByRole('button', { name: /^Salin tautan pertanyaan/ }).click();
		await expect(page.getByText('Tautan disalin.')).toBeVisible();
		const copied = await page.evaluate(() => (window as unknown as { __copied: string[] }).__copied);
		expect(copied).toEqual([expect.stringMatching(new RegExp(`/help#${id}$`))]);
	});

	test('TC-UX-311 an invitation tells a visitor who can accept and offers login and sign-up with next', async ({
		page
	}) => {
		await open(page, '/invitations/accept?token=abc123');
		await expect(page.getByTestId('invite-requirements')).toBeVisible();
		const main = page.getByRole('main');
		const next = '/invitations/accept?token=abc123';
		const query = (href: string | null) => new URL(href ?? '', page.url()).searchParams;
		const login = main.getByRole('link', { name: 'Masuk', exact: true });
		expect(query(await login.getAttribute('href')).get('next')).toBe(next);
		for (const [name, role] of [
			['Daftar sebagai pemberi kerja', 'employer'],
			['Daftar sebagai kampus', 'campus']
		]) {
			const params = query(await main.getByRole('link', { name }).getAttribute('href'));
			expect(params.get('role')).toBe(role);
			expect(params.get('next')).toBe(next);
		}
	});

	for (const { role, canJoin } of [
		{ role: 'seeker', canJoin: false },
		{ role: 'employer', canJoin: true },
		{ role: 'campus', canJoin: true }
	]) {
		test(`TC-UX-311 an invitation opened as ${role} ${canJoin ? 'can be accepted' : 'says the role cannot join and offers to log out'}`, async ({
			page
		}) => {
			await page.route('**/api/v1/auth/refresh', (route) =>
				route.fulfill({ json: { success: true, data: { access_token: 'e2e-access' } } })
			);
			await page.route('**/api/v1/auth/me', (route) =>
				route.fulfill({
					json: {
						success: true,
						data: {
							id: '01990000-0000-7000-8000-000000000321',
							email: `${role}@example.test`,
							role,
							email_verified: true
						}
					}
				})
			);
			await open(page, '/invitations/accept?token=abc123');
			await expect(page.getByTestId('invite-role')).toHaveAttribute('data-role', role);
			const main = page.getByRole('main');
			await expect(main.getByRole('button', { name: 'Terima undangan' })).toHaveCount(
				canJoin ? 1 : 0
			);
			await expect(main.getByRole('button', { name: 'Keluar', exact: true })).toHaveCount(
				canJoin ? 0 : 1
			);
		});
	}
});

// TC-UX-203 (U3, UI-26, ADR-0037 decision 1 and Amendment U3): on a browser with the session
// hint, a page whose frame depends on the session holds its frame until the bootstrap ends.
// The splash covers that held frame from the first paint: the 1 s wait of the splash is for
// guests only, so a returning user never sees the top app bar appear, vanish behind the splash
// and come back, and never clicks a header control that a transparent splash swallows.
test.describe('TC-UX-203 the held frame stays behind the splash', () => {
	test('TC-UX-203 with the session hint and a slow refresh, the splash covers the held frame at once', async ({
		page
	}) => {
		await page.addInitScript(() => {
			try {
				window.localStorage.setItem('findme.session.hint', '1');
			} catch {
				// A blocked storage simply has no hint.
			}
		});
		let release: () => void = () => undefined;
		const refreshHeld = new Promise<void>((resolve) => (release = resolve));
		await page.route('**/api/v1/auth/refresh', async (route) => {
			await refreshHeld;
			await route.fulfill({
				status: 401,
				json: { success: false, message: 'No session', error: { code: 'UNAUTHENTICATED' } }
			});
		});
		await page.setViewportSize({ width: 375, height: 812 });
		await page.goto('/jobs');

		const banner = page.getByRole('banner');
		const splash = page.locator('#splash');
		// The app has mounted and holds the frame while the refresh is pending.
		await expect(banner).toBeAttached();
		await expect(splash).toHaveAttribute('data-state', 'on');
		expect(await splash.evaluate((el) => getComputedStyle(el).opacity)).toBe('1');
		expect(
			await banner.evaluate((el) => {
				const r = el.getBoundingClientRect();
				return document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)?.id;
			}),
			'the held top app bar is behind the splash'
		).toBe('splash');

		release();
		await expect(splash).toHaveCount(0);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	});
});
