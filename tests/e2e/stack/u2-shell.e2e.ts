import { expect, test, type Locator, type Page } from '@playwright/test';
import { register, uniqueEmail } from '../journeys/support.js';
import {
	recordProgressBar,
	slowRouteModules,
	watchViewTransitions
} from '../support/view-transitions.js';
import { DEMO, login, settle } from './a11y.js';
import {
	COMPACT,
	LARGE,
	MORE,
	SHELL,
	fab,
	pathname,
	roleNav,
	sheet,
	shellReady,
	type ShellRole
} from './u2-nav-spec.js';

// U2: the role frame of the adaptive app shell on the seeded stack (UI-04/05/06 navigation,
// UI-13, UI-19, UI-26, ADR-0037, TDD §7.7 to §7.9). Every expectation comes from the spec in
// stack/u2-nav-spec.ts. Signed in as the demo accounts, except the unsaved-changes guard,
// which edits and switches the language of a fresh seeker so no seeded profile changes.

const ROLES: ShellRole[] = ['seeker', 'employer', 'campus', 'admin'];
const ACCOUNT_MENU = 'Menu akun';
/** The rail toggle ("« ciutkan" in design doc §B.2) in either state. */
const RAIL_TOGGLE = /ciutkan|perluas|lebarkan|bentangkan/i;
/** A top app bar is one 64 px row (design doc §B.2). */
const TOP_BAR_ROW = 64;

async function expectCurrent(nav: Locator, label: RegExp) {
	await expect(nav.locator('a[aria-current="page"]')).toHaveCount(1);
	await expect(nav.getByRole('link', { name: label })).toHaveAttribute('aria-current', 'page');
}

async function expectPath(page: Page, path: RegExp) {
	await expect.poll(() => pathname(page)).toMatch(path);
}

async function hrefPath(link: Locator, page: Page): Promise<string> {
	const href = await link.getAttribute('href');
	expect(href, 'navigation item without href').not.toBeNull();
	return new URL(href as string, page.url()).pathname;
}

async function box(locator: Locator) {
	const b = await locator.boundingBox();
	expect(b, 'element has no layout box').not.toBeNull();
	return b as { x: number; y: number; width: number; height: number };
}

/** Total layout shift of the current document so far (CLS, without input-driven shifts). */
function layoutShift(page: Page): Promise<number> {
	return page.evaluate(
		() =>
			new Promise<number>((resolve) => {
				let total = 0;
				new PerformanceObserver((list) => {
					for (const e of list.getEntries()) {
						const shift = e as unknown as { value: number; hadRecentInput: boolean };
						if (!shift.hadRecentInput) total += shift.value;
					}
				}).observe({ type: 'layout-shift', buffered: true });
				setTimeout(() => resolve(total), 1000);
			})
	);
}

function cssPx(page: Page, name: string): Promise<number> {
	return page.evaluate(
		(n) => parseFloat(getComputedStyle(document.documentElement).getPropertyValue(n)),
		name
	);
}

test.describe('TC-UX-201 TC-UX-202 navigation per role', () => {
	for (const role of ROLES) {
		test(`TC-UX-201 TC-UX-202 ${role}: rail on large, bottom bar and "Lainnya" sheet on compact, aria-current`, async ({
			page
		}) => {
			const spec = SHELL[role];
			await page.setViewportSize(LARGE);
			await login(page, role);
			await page.goto(spec.home);
			await shellReady(page);

			// Large: the rail, on the left, outside the single main.
			const rail = roleNav(page);
			await expect(page.locator('main')).toHaveCount(1);
			expect(await rail.evaluate((n) => !n.closest('main'))).toBe(true);
			expect((await box(rail)).x).toBeLessThanOrEqual(1);
			for (const item of spec.items) {
				const link = rail.getByRole('link', { name: item.label });
				await expect(link, `${role} rail: ${item.label}`).toHaveCount(1);
				expect(await hrefPath(link, page)).toMatch(item.path);
			}
			await expect(rail.getByRole('link', { name: /^Masuk/ })).toHaveCount(0);
			for (const group of spec.groups) {
				await expect(rail.getByText(group, { exact: true }), `${role} group ${group}`).toBeVisible();
			}
			if (spec.fab) {
				await expect(fab(page, spec.fab.label)).toBeVisible();
				expect(await hrefPath(fab(page, spec.fab.label), page)).toMatch(spec.fab.path);
			}
			await expectCurrent(rail, spec.items[0].label);

			// aria-current follows every item; the longest prefix wins on a nested page.
			for (const item of spec.items) {
				if ((await roleNav(page).count()) === 0) {
					await page.goto(spec.home);
					await shellReady(page);
				}
				await roleNav(page).getByRole('link', { name: item.label }).click();
				await expectPath(page, item.path);
				if (item.shared && (await roleNav(page).count()) === 0) continue;
				await shellReady(page);
				await expectCurrent(roleNav(page), item.label);
			}
			await page.goto(spec.nested.path);
			await shellReady(page);
			await expectCurrent(roleNav(page), spec.nested.current);

			// H-01: the account menu holds the masked identity, Dasbor, Akun, Pengaturan, Keluar.
			await page.getByRole('button', { name: ACCOUNT_MENU }).click();
			const menu = page.getByRole('menu');
			await expect(menu).toBeVisible();
			for (const name of [/^Dasbor/, /^Akun/, /^Pengaturan/, /^Keluar/]) {
				await expect(menu.getByRole('menuitem', { name })).toHaveCount(1);
			}
			await expect(menu.getByRole('menuitem')).toHaveCount(4);
			await expect(menu).not.toContainText(DEMO[role].email);
			await page.keyboard.press('Escape');
			await expect(menu).toBeHidden();

			// Compact (Pixel 7): the bottom bar instead of the rail, never both.
			await page.setViewportSize(COMPACT);
			await page.goto(spec.home);
			await shellReady(page);
			const bar = roleNav(page);
			const barBox = await box(bar);
			expect(barBox.y, 'the bar sits at the bottom').toBeGreaterThan(COMPACT.height / 2);
			expect(barBox.y + barBox.height).toBeGreaterThanOrEqual(COMPACT.height - 1);
			const barItems = spec.items.filter((i) => i.bar);
			expect(barItems.length).toBeLessThanOrEqual(4);
			await expect(bar.getByRole('link')).toHaveCount(barItems.length);
			for (const [i, item] of barItems.entries()) {
				const link = bar.getByRole('link').nth(i);
				await expect(link).toHaveAccessibleName(item.label);
				await expect(link).toBeInViewport();
				expect(await hrefPath(link, page)).toMatch(item.path);
			}
			await expectCurrent(bar, barItems[0].label);
			if (spec.fab) await expect(fab(page, spec.fab.label)).toBeInViewport();

			const rest = spec.items.filter((i) => !i.bar);
			const more = page.getByRole('button', { name: MORE });
			if (rest.length > 0) {
				await expect(more).toHaveCount(1);
				await expect(more).toBeInViewport();
				await more.click();
				const dialog = sheet(page);
				await expect(dialog).toBeVisible();
				for (const item of rest) {
					const link = dialog.getByRole('link', { name: item.label });
					await expect(link, `${role} "Lainnya": ${item.label}`).toHaveCount(1);
					expect(await hrefPath(link, page)).toMatch(item.path);
				}
				// The sheet traps focus both ways and closes on Escape, back to "Lainnya".
				for (const key of ['Tab', 'Shift+Tab']) {
					for (let i = 0; i < rest.length + 4; i++) {
						await page.keyboard.press(key);
						expect(
							await dialog.evaluate((d) => d.contains(document.activeElement)),
							`${key} left the "Lainnya" sheet`
						).toBe(true);
					}
				}
				await page.keyboard.press('Escape');
				await expect(dialog).toBeHidden();
				await expect(more).toBeFocused();

				// An item of the sheet navigates, closes it, and is current the next time.
				const target = rest[0];
				await more.click();
				await sheet(page).getByRole('link', { name: target.label }).click();
				await expectPath(page, target.path);
				await expect(sheet(page)).toBeHidden();
				await more.click();
				await expect(sheet(page).getByRole('link', { name: target.label })).toHaveAttribute(
					'aria-current',
					'page'
				);
				await page.keyboard.press('Escape');
			}

			const last = barItems[barItems.length - 1];
			await roleNav(page).getByRole('link', { name: last.label }).click();
			await expectPath(page, last.path);
			if (!last.shared) await expectCurrent(roleNav(page), last.label);
		});
	}
});

test('TC-UX-203 the rail collapse is remembered across reloads without layout shift', async ({
	page
}) => {
	await page.setViewportSize(LARGE);
	await login(page, 'seeker');
	await page.goto('/seeker');
	await shellReady(page);
	const width = async () => (await box(roleNav(page))).width;
	const toggle = page.locator('button:not(main button)').and(
		page.getByRole('button', { name: RAIL_TOGGLE })
	);

	// No stored choice: expanded (264 px) from 1280 px.
	expect(await width()).toBeGreaterThanOrEqual(200);
	await toggle.click();
	await expect.poll(width).toBeLessThanOrEqual(96);
	// Collapsed, every destination keeps its accessible name.
	for (const item of SHELL.seeker.items) {
		await expect(roleNav(page).getByRole('link', { name: item.label })).toHaveCount(1);
	}

	await page.reload();
	await shellReady(page);
	await settle(page);
	expect(await width(), 'the collapsed rail was not remembered').toBeLessThanOrEqual(96);
	expect(await layoutShift(page), 'CLS after a reload with a collapsed rail').toBeLessThan(0.1);

	await toggle.click();
	await expect.poll(width).toBeGreaterThanOrEqual(200);
	await page.reload();
	await shellReady(page);
	await settle(page);
	expect(await width(), 'the expanded rail was not remembered').toBeGreaterThanOrEqual(200);
	expect(await layoutShift(page), 'CLS after a reload with an expanded rail').toBeLessThan(0.1);

	// Without a stored choice the expanded class (1024–1279 px) starts collapsed.
	await page.evaluate(() => {
		for (const key of Object.keys(localStorage)) {
			if (!['mode-watcher-mode', 'findme-locale'].includes(key)) localStorage.removeItem(key);
		}
	});
	await page.setViewportSize({ width: 1100, height: 720 });
	await page.reload();
	await shellReady(page);
	expect(await width()).toBeLessThanOrEqual(96);
});

test('TC-UX-204 at 320px the top bar is one row and neither bar, FAB nor header covers focus', async ({
	page
}) => {
	await page.setViewportSize({ width: 320, height: 640 });
	await login(page, 'employer');
	for (const path of ['/employer', '/employer/jobs/new']) {
		await page.goto(path);
		await shellReady(page);
		await settle(page);
		const banner = page.getByRole('banner');
		const row = [
			banner.getByRole('link', { name: 'FINDME, ke beranda' }),
			banner.getByRole('button', { name: 'Ganti tema' }),
			banner.getByRole('button', { name: ACCOUNT_MENU })
		];
		const boxes = [];
		for (const control of row) {
			await expect(control).toBeVisible();
			boxes.push(await box(control));
		}
		const top = Math.min(...boxes.map((b) => b.y));
		const bottom = Math.max(...boxes.map((b) => b.y + b.height));
		expect(bottom - top, `${path}: the top app bar is one row`).toBeLessThanOrEqual(TOP_BAR_ROW);
		for (const b of boxes) expect(b.x + b.width).toBeLessThanOrEqual(320);
		expect(
			await page.evaluate(
				() => document.documentElement.scrollWidth - document.documentElement.clientWidth
			),
			`${path}: the page scrolls sideways`
		).toBeLessThanOrEqual(0);

		// The layout tokens follow the real header and bottom bar.
		const headerGap = (await cssPx(page, '--header-h')) - (await box(banner)).height;
		expect(Math.abs(headerGap), `${path}: --header-h`).toBeLessThanOrEqual(1);
		const barGap = (await cssPx(page, '--bottom-bar-h')) - (await box(roleNav(page))).height;
		expect(Math.abs(barGap), `${path}: --bottom-bar-h`).toBeLessThanOrEqual(1);

		// Sticky elements of the page sit below the header and above the bottom bar.
		const stickies = await page.evaluate(() =>
			[...document.querySelectorAll('main *')]
				.map((el) => ({ el, s: getComputedStyle(el) }))
				.filter(({ s }) => s.position === 'sticky')
				.map(({ el, s }) => ({
					name: el.tagName.toLowerCase() + (el.id ? `#${el.id}` : ''),
					top: s.top,
					bottom: s.bottom
				}))
		);
		const headerH = await cssPx(page, '--header-h');
		const barH = await cssPx(page, '--bottom-bar-h');
		for (const s of stickies) {
			if (s.top !== 'auto') {
				expect(parseFloat(s.top), `${path} ${s.name} top`).toBeGreaterThanOrEqual(headerH - 1);
			}
			if (s.bottom !== 'auto') {
				expect(parseFloat(s.bottom), `${path} ${s.name} bottom`).toBeGreaterThanOrEqual(barH - 1);
			}
		}

		// WCAG 2.4.11: walking the page with Tab, no focus stop is covered.
		await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
		const covered: string[] = [];
		for (let i = 0; i < 150; i++) {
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
			if (state.covered) covered.push(state.name);
		}
		expect(covered, `${path}: focus stops covered at 320px`).toEqual([]);
	}
});

test('TC-UX-206 unsaved profile input is guarded on navigation, on the language switch and on unload', async ({
	page
}) => {
	await page.setViewportSize(LARGE);
	await register(page, 'seeker', 'E2E U2 Guard', uniqueEmail('u2-guard'));
	await page.goto('/seeker/profile');
	await shellReady(page);
	const headline = page.getByLabel('Headline');
	await expect(headline).toBeEditable();
	const ask = page.getByRole('dialog').or(page.getByRole('alertdialog'));
	const stay = ask.getByRole('button', { name: 'Batal', exact: true });
	const leave = ask.getByRole('button').filter({ hasNotText: /^\s*Batal\s*$/ }).last();
	const native: string[] = [];
	page.on('dialog', (d) => {
		native.push(d.type());
		void d.dismiss();
	});

	// Clean: leaving does not ask.
	await roleNav(page).getByRole('link', { name: /^Dasbor/ }).click();
	await expectPath(page, /^\/seeker$/);
	await expect(ask).toHaveCount(0);
	await roleNav(page).getByRole('link', { name: /^Profil/ }).click();
	await expectPath(page, /^\/seeker\/profile$/);
	await expect(headline).toBeEditable();

	// Dirty, in-app navigation: asks, "Batal" is focused first and keeps the input.
	const text = `Guard ${Date.now()}`;
	await headline.fill(text);
	await roleNav(page).getByRole('link', { name: /^Dasbor/ }).click();
	await expect(ask).toBeVisible();
	await expect(stay).toBeFocused();
	await stay.click();
	await expect(ask).toBeHidden();
	expect(pathname(page)).toBe('/seeker/profile');
	await expect(headline).toHaveValue(text);

	// Dirty, language switch: asks before the reload; "Batal" keeps the page and the language.
	await page.getByRole('banner').locator('a[hreflang="en"]').click();
	await expect(ask).toBeVisible();
	await stay.click();
	await expect(ask).toBeHidden();
	expect(pathname(page)).toBe('/seeker/profile');
	await expect(page.locator('html')).toHaveAttribute('lang', 'id');
	await expect(headline).toHaveValue(text);

	// Confirming repeats the navigation.
	await roleNav(page).getByRole('link', { name: /^Dasbor/ }).click();
	await expect(ask).toBeVisible();
	await leave.click();
	await expectPath(page, /^\/seeker$/);
	await roleNav(page).getByRole('link', { name: /^Profil/ }).click();
	await expectPath(page, /^\/seeker\/profile$/);
	await expect(ask).toHaveCount(0);

	// Confirming the language switch reloads in English without a second, native prompt.
	await expect(headline).toBeEditable();
	await headline.fill(`${text} 2`);
	await page.getByRole('banner').locator('a[hreflang="en"]').click();
	await expect(ask).toBeVisible();
	await leave.click();
	await expectPath(page, /^\/en\/seeker\/profile$/);
	await expect(page.locator('html')).toHaveAttribute('lang', 'en');
	expect(native, 'a native prompt followed the confirmed language switch').toEqual([]);

	// Unload with dirty input: only the browser's own prompt.
	const headlineEn = page.getByLabel('Headline');
	await expect(headlineEn).toBeEditable();
	await headlineEn.fill(`${text} 3`);
	const prompt = page.waitForEvent('dialog');
	await page.close({ runBeforeUnload: true });
	expect((await prompt).type()).toBe('beforeunload');
});

test('TC-UX-207 role navigation: fade-through on click, none on load or with reduced motion, progress when slow', async ({
	page
}) => {
	await page.setViewportSize(LARGE);
	const vt = await watchViewTransitions(page);
	await login(page, 'seeker');
	await page.goto('/seeker');
	await shellReady(page);
	expect((await vt.read()).calls, 'a view transition ran on the first load').toBe(0);

	await roleNav(page).getByRole('link', { name: /^Lamaran/ }).click();
	await expectPath(page, /^\/seeker\/applications$/);
	await expect.poll(async () => (await vt.read()).calls).toBe(1);
	await expect.poll(async () => (await vt.read()).ends.length).toBeGreaterThan(0);
	const { ends, names } = await vt.read();
	expect(Math.max(...ends), 'page transition length (ms)').toBeLessThanOrEqual(250);
	expect(names.filter((n) => n !== 'root').length).toBeLessThanOrEqual(3);

	await page.emulateMedia({ reducedMotion: 'reduce' });
	await vt.reset();
	await roleNav(page).getByRole('link', { name: /^Profil/ }).click();
	await expectPath(page, /^\/seeker\/profile$/);
	await page.waitForTimeout(300);
	expect((await vt.read()).calls, 'a view transition ran under reduced motion').toBe(0);
	await page.emulateMedia({ reducedMotion: 'no-preference' });

	// Fast: back to a page whose module is loaded; the progress bar must not flash.
	const flashed = await recordProgressBar(page, 'Memuat halaman');
	await roleNav(page).getByRole('link', { name: /^Lamaran/ }).click();
	await expectPath(page, /^\/seeker\/applications$/);
	await page.waitForTimeout(400);
	expect(await flashed(), 'the progress bar showed on a fast navigation').toBe(false);

	// Slow: hold the next page's module back.
	await slowRouteModules(page, 1500);
	await roleNav(page).getByRole('link', { name: /^Rekomendasi/ }).click();
	const bar = page.getByRole('progressbar');
	await expect(bar).toBeVisible({ timeout: 1400 });
	await expect(bar).toHaveAccessibleName(/.+/);
	await expectPath(page, /^\/seeker\/recommendations$/);
	await expect(bar).toBeHidden();
});
