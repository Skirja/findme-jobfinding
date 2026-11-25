import { expect, test, type Locator, type Page } from '@playwright/test';
import {
	recordProgressBar,
	slowRouteModules,
	watchViewTransitions
} from '../support/view-transitions.js';

// U2: the public frame of the adaptive app shell (UI-13, UI-19, UI-26, ADR-0037, TDD §7.7 to
// §7.9, design doc §B.2 with the §Z corrections). It runs against the static build with no
// backend, so every visitor is signed out and sees the public frame. The copy is the
// Indonesian text of the spec; the role frame is covered in stack/u2-shell.e2e.ts.

const SKIP = 'Langsung ke konten utama';
const HOME = 'FINDME, ke beranda';
const THEME = 'Ganti tema';
/** The theme toggle in either language, to wait for hydration on /en pages too. */
const THEME_ANY = /^(Ganti tema|Toggle theme)$/;
/** The public navigation: "Main" in English, "Utama" in Indonesian. */
const MAIN_ID = 'Utama';
const MAIN_LINKS_ID = ['Lowongan', 'Blog', 'Tentang', 'Harga', 'Bantuan'];
/** UI-13 breakpoints: compact from 320, medium from 768, large from 1280. */
const WIDTHS = [320, 768, 1280] as const;
/** The top app bar is one 64 px row (design doc §B.2, M3 small top app bar). */
const TOP_BAR_ROW = 64;

async function open(page: Page, path: string, width: number) {
	await page.setViewportSize({ width, height: 800 });
	await page.goto(path);
	// The theme toggle is disabled until the app has hydrated (TC-UI-1203).
	await expect(page.getByRole('button', { name: THEME_ANY })).toBeEnabled();
}

/** The sign-in link of the account box; it replaces the skeleton once the bootstrap ends. */
function signIn(page: Page): Locator {
	return page.getByRole('banner').getByRole('link', { name: 'Masuk', exact: true });
}

async function box(locator: Locator) {
	const b = await locator.boundingBox();
	expect(b, 'element has no layout box').not.toBeNull();
	return b as { x: number; y: number; width: number; height: number };
}

/** No horizontal page scroll (UI-13). */
async function expectNoHorizontalScroll(page: Page) {
	const overflow = await page.evaluate(
		() => document.documentElement.scrollWidth - document.documentElement.clientWidth
	);
	expect(overflow, 'the page scrolls sideways').toBeLessThanOrEqual(0);
}

/** Whether the element's center is covered by another element (WCAG 2.4.11). */
function obscured(locator: Locator): Promise<boolean> {
	return locator.evaluate((el) => {
		const r = el.getBoundingClientRect();
		const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		return !!top && top !== el && !el.contains(top);
	});
}

test.describe('TC-UX-204 public top app bar', () => {
	for (const width of WIDTHS) {
		test(`TC-UX-204 at ${width}px the top app bar is one row and the page does not scroll sideways`, async ({
			page
		}) => {
			await open(page, '/', width);
			const banner = page.getByRole('banner');
			await expect(signIn(page)).toBeVisible();
			const row = [
				banner.getByRole('link', { name: HOME }),
				banner.locator('a[hreflang]').first(),
				banner.getByRole('button', { name: THEME }),
				signIn(page)
			];
			const boxes = [];
			for (const control of row) {
				await expect(control).toBeVisible();
				boxes.push(await box(control));
			}
			const top = Math.min(...boxes.map((b) => b.y));
			const bottom = Math.max(...boxes.map((b) => b.y + b.height));
			expect(bottom - top, 'logo, language, theme and sign-in share one row').toBeLessThanOrEqual(
				TOP_BAR_ROW
			);
			for (const b of boxes) expect(b.x + b.width).toBeLessThanOrEqual(width);
			await expectNoHorizontalScroll(page);
		});
	}

	test('TC-UX-204 --header-h follows the real height of the top app bar', async ({ page }) => {
		for (const width of WIDTHS) {
			await open(page, '/', width);
			const banner = page.getByRole('banner');
			await expect(signIn(page)).toBeVisible();
			await expect
				.poll(async () => {
					const h = (await box(banner)).height;
					const token = await page.evaluate(() =>
						parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--header-h'))
					);
					return Math.abs(token - h);
				}, `--header-h at ${width}px`)
				.toBeLessThanOrEqual(1);
		}
	});

	test('TC-UX-204 at 320px no focus stop of a public page is covered by the sticky header', async ({
		page
	}) => {
		for (const path of ['/help', '/about']) {
			await open(page, path, 320);
			await expectNoHorizontalScroll(page);
			const bad: string[] = [];
			for (let i = 0; i < 120; i++) {
				await page.keyboard.press('Tab');
				const state = await page.evaluate(() => {
					const el = document.activeElement as HTMLElement | null;
					if (!el || el === document.body) return null;
					for (const a of el.getAnimations()) a.finish();
					const r = el.getBoundingClientRect();
					const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
					return {
						name: (el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 40),
						covered: r.width > 0 && !!top && top !== el && !el.contains(top)
					};
				});
				if (!state) break;
				if (state.covered) bad.push(state.name);
			}
			expect(bad, `${path}: focus stops covered at 320px`).toEqual([]);
		}
	});
});

test.describe('TC-UX-201 public frame structure', () => {
	for (const width of WIDTHS) {
		test(`TC-UX-201 at ${width}px: skip link first, one main, navigation outside main, DOM order`, async ({
			page
		}) => {
			await open(page, '/', width);
			await expect(page.locator('main')).toHaveCount(1);
			await expect(page.locator('main')).toHaveAttribute('id', 'main');

			const order = await page.evaluate(() => {
				const skip = document.querySelector('a[href$="#main"]');
				const banner = document.querySelector('header');
				const main = document.querySelector('main');
				const footer = document.querySelector('footer');
				const navs = [...document.querySelectorAll('nav')];
				const before = (a: Node | null, b: Node | null) =>
					!!a && !!b && (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
				return {
					skipBeforeBanner: before(skip, banner),
					bannerBeforeMain: before(banner, main),
					mainBeforeFooter: before(main, footer),
					// Navigation landmarks of the shell sit outside main; in-page navigation (a
					// pager, tabs) may live inside it, but the "Main" navigation never does.
					mainNavOutside: navs
						.filter((n) => n.getAttribute('aria-label') === 'Utama')
						.every((n) => !n.closest('main') && before(n, main))
				};
			});
			expect(order).toEqual({
				skipBeforeBanner: true,
				bannerBeforeMain: true,
				mainBeforeFooter: true,
				mainNavOutside: true
			});

			// The first Tab stop is the skip link, and it moves focus into main.
			await page.keyboard.press('Tab');
			await expect(page.getByRole('link', { name: SKIP })).toBeFocused();
			await expect(page.getByRole('link', { name: SKIP })).toBeInViewport();
			await page.keyboard.press('Enter');
			await expect(page).toHaveURL(/#main$/);
			await page.keyboard.press('Tab');
			expect(await page.evaluate(() => !!document.activeElement?.closest('main'))).toBe(true);
		});
	}

	test('TC-UX-201 the language switcher comes right before the theme toggle, which is one button', async ({
		page
	}) => {
		for (const width of WIDTHS) {
			await open(page, '/about', width);
			await expect(page.getByRole('button', { name: THEME })).toHaveCount(1);
			await page.getByRole('button', { name: THEME }).focus();
			await page.keyboard.press('Shift+Tab');
			expect(
				await page.evaluate(() => document.activeElement?.getAttribute('hreflang') ?? null),
				`at ${width}px the stop before "Ganti tema" is a language link`
			).not.toBeNull();
		}
	});

	test('TC-UX-201 every language link names its visible text (WCAG 2.5.3)', async ({ page }) => {
		for (const width of WIDTHS) {
			for (const [path, target, name] of [
				['/', 'en', 'English'],
				['/en/about', 'id', 'Bahasa Indonesia']
			] as const) {
				await open(page, path, width);
				const link = page.getByRole('banner').locator(`a[hreflang="${target}"]`);
				await expect(link, `${path} at ${width}px`).toHaveCount(1);
				await expect(link).toBeVisible();
				await expect(link).toHaveAccessibleName(new RegExp(name));
				// The text a sighted user reads: text nodes outside visually hidden (sr-only) boxes.
				const { visible, accessible } = await link.evaluate((el) => {
					const norm = (s: string) => s.replace(/\s+/g, ' ').trim().toLowerCase();
					const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
					let text = '';
					for (let n = walker.nextNode(); n; n = walker.nextNode()) {
						const r = n.parentElement?.getBoundingClientRect();
						if (r && r.width > 1 && r.height > 1) text += ` ${n.textContent ?? ''}`;
					}
					return {
						visible: norm(text),
						accessible: norm(el.getAttribute('aria-label') ?? el.textContent ?? '')
					};
				});
				expect(visible.length).toBeGreaterThan(0);
				expect(
					accessible,
					`${path} at ${width}px: "${visible}" is part of the accessible name`
				).toContain(visible);
			}
		}
	});
});

test.describe('TC-UX-201 public "Main" navigation stays visible at every width', () => {
	for (const width of WIDTHS) {
		test(`TC-UX-201 at ${width}px every "Utama" link can be reached on screen`, async ({
			page
		}) => {
			await open(page, '/', width);
			const nav = page.getByRole('navigation', { name: MAIN_ID, exact: true });
			await expect(nav).toBeVisible();
			for (const label of MAIN_LINKS_ID) {
				const link = nav.getByRole('link', { name: label, exact: true });
				await link.scrollIntoViewIfNeeded();
				await expect(link, `${label} at ${width}px`).toBeVisible();
				await expect(link).toBeInViewport({ ratio: 0.95 });
				expect(await obscured(link), `${label} is covered`).toBe(false);
			}
			// It is one row of links (one scrolling row on compact), never a sheet behind a button.
			const links = nav.getByRole('link');
			const tops = new Set<number>();
			for (const link of await links.all()) tops.add(Math.round((await box(link)).y));
			expect(tops.size, 'the "Main" links are on one row').toBe(1);
			await expectNoHorizontalScroll(page);
		});
	}

	test('TC-UX-201 at 320px the English "Main" navigation leads to About', async ({ page }) => {
		await open(page, '/en', 320);
		await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'About' }).click();
		await expect(page).toHaveURL(/\/en\/about$/);
	});
});

test.describe('TC-UX-207 cold load splash', () => {
	test('TC-UX-207 a prerendered page is never covered by the splash, even before the app runs', async ({
		page
	}) => {
		await page.route('**/_app/**', (route) => route.abort());
		await page.goto('/');
		const hero = page.getByRole('heading', { level: 1 });
		await expect(hero).toBeVisible();
		expect(await obscured(hero)).toBe(false);
		await page.unroute('**/_app/**');
		await page.reload();
		await expect(page.getByRole('button', { name: THEME })).toBeEnabled();
		expect(await obscured(page.getByRole('heading', { level: 1 }))).toBe(false);
	});
});

test.describe('TC-UX-207 page transitions', () => {
	test('TC-UX-207 no transition on the first load; a fade-through of at most 250 ms on navigation', async ({
		page
	}) => {
		const vt = await watchViewTransitions(page);
		await open(page, '/', 1280);
		expect((await vt.read()).calls, 'a view transition ran on the first load').toBe(0);

		await page
			.getByRole('navigation', { name: MAIN_ID, exact: true })
			.getByRole('link', { name: 'Tentang', exact: true })
			.click();
		await expect(page).toHaveURL(/\/about$/);
		await expect(page.getByRole('heading', { level: 1 })).toHaveText('Tentang FINDME');
		await expect.poll(async () => (await vt.read()).calls).toBe(1);
		await expect.poll(async () => (await vt.read()).ends.length).toBeGreaterThan(0);
		const { ends, names } = await vt.read();
		expect(Math.max(...ends), 'page transition length (ms)').toBeLessThanOrEqual(250);
		// At most 3 named elements besides the root (ADR-0037 decision 9).
		expect(names.filter((n) => n !== 'root').length).toBeLessThanOrEqual(3);
	});

	test('TC-UX-207 a query-only change on the same route runs no transition', async ({ page }) => {
		const vt = await watchViewTransitions(page);
		await open(page, '/help', 1280);
		// A same-route link that only changes the query, as a urlState write or a filter does.
		await page.evaluate(() => {
			const a = document.createElement('a');
			a.href = '/help?tab=u2';
			a.id = 'u2-query-only';
			a.textContent = 'query';
			document.querySelector('main')?.append(a);
		});
		await page.locator('#u2-query-only').click();
		await expect(page).toHaveURL(/\/help\?tab=u2$/);
		await page.waitForTimeout(300);
		expect((await vt.read()).calls).toBe(0);
	});

	test.describe('with reduced motion', () => {
		test.use({ reducedMotion: 'reduce' });

		test('TC-UX-207 navigation runs no view transition under reduced motion', async ({ page }) => {
			const vt = await watchViewTransitions(page);
			await open(page, '/', 1280);
			await page
				.getByRole('navigation', { name: MAIN_ID, exact: true })
				.getByRole('link', { name: 'Tentang', exact: true })
				.click();
			await expect(page).toHaveURL(/\/about$/);
			await expect(page.getByRole('heading', { level: 1 })).toHaveText('Tentang FINDME');
			await page.waitForTimeout(300);
			expect((await vt.read()).calls).toBe(0);
		});
	});

	test('TC-UX-207 the progress bar shows on a slow navigation and never on a fast one', async ({
		page
	}) => {
		await open(page, '/', 1280);
		const nav = page.getByRole('navigation', { name: MAIN_ID, exact: true });

		// Fast: the page module is already loaded, so the bar must not flash.
		await nav.getByRole('link', { name: 'Tentang', exact: true }).click();
		await expect(page).toHaveURL(/\/about$/);
		const flashed = await recordProgressBar(page, 'Memuat halaman');
		await page.getByRole('banner').getByRole('link', { name: HOME }).click();
		await expect(page).toHaveURL(/\/$/);
		await page.waitForTimeout(400);
		expect(await flashed(), 'the progress bar showed on a fast navigation').toBe(false);

		// Slow: hold the next page's module back for 1.5 s.
		await slowRouteModules(page, 1500);
		await nav.getByRole('link', { name: 'Harga', exact: true }).click();
		const bar = page.getByRole('progressbar');
		await expect(bar).toBeVisible({ timeout: 1400 });
		await expect(bar).toHaveAccessibleName(/.+/);
		await expect(page).toHaveURL(/\/pricing$/);
		await expect(bar).toBeHidden();
	});
});
