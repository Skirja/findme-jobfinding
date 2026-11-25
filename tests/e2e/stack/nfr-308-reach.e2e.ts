import { expect, test, type Page } from '@playwright/test';
import { login } from './a11y.js';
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

// TC-NFR-308: navigation is intuitive, every main feature within 3 clicks (SRS NFR-308). From
// each role's dashboard, every destination of the role's navigation in the spec (design doc
// §B.2, ADR-0037 decision 5 and 6, stack/u2-nav-spec.ts) is opened by clicking only, on a
// large screen (rail: one click) and on compact (bottom bar, or "Lainnya" then the item: at
// most two). Deeper pages of an item, the FAB and the account page count their extra clicks.

const ROLES: ShellRole[] = ['seeker', 'employer', 'campus', 'admin'];
const LIMIT = 3;

/** Opens a navigation item from the current page; returns the clicks it took. */
async function openItem(page: Page, label: RegExp): Promise<number> {
	const direct = roleNav(page).getByRole('link', { name: label });
	if ((await direct.count()) > 0 && (await direct.first().isVisible())) {
		await direct.first().click();
		return 1;
	}
	const more = page.getByRole('button', { name: MORE });
	await expect(more, `${label} is neither in the navigation nor behind "Lainnya"`).toBeVisible();
	await more.click();
	await sheet(page).getByRole('link', { name: label }).first().click();
	return 2;
}

async function arrive(page: Page, path: RegExp, label: string, clicks: number, max: number) {
	await expect.poll(() => pathname(page), `${label}: destination`).toMatch(path);
	expect(clicks, `${label}: clicks from the dashboard`).toBeLessThanOrEqual(max);
}

for (const role of ROLES) {
	test(`TC-NFR-308 ${role}: every destination is within 3 clicks of the dashboard`, async ({
		page
	}) => {
		const spec = SHELL[role];
		await page.setViewportSize(LARGE);
		await login(page, role);

		for (const [size, viewport, navMax] of [
			['large', LARGE, 1],
			['compact', COMPACT, 2]
		] as const) {
			await page.setViewportSize(viewport);
			const home = async () => {
				await page.goto(spec.home);
				await expect.poll(() => pathname(page)).toMatch(spec.homePath);
				await shellReady(page);
			};

			for (const item of spec.items) {
				await home();
				const clicks = await openItem(page, item.label);
				await arrive(page, item.path, `${size} ${item.label}`, clicks, navMax);
			}

			for (const deep of spec.deep) {
				await home();
				let clicks = await openItem(page, deep.via);
				await page.getByRole('main').getByRole('link', { name: deep.label }).first().click();
				clicks++;
				await arrive(page, deep.path, `${size} ${deep.label}`, clicks, LIMIT);
			}

			if (spec.fab) {
				await home();
				await fab(page, spec.fab.label).click();
				await arrive(page, spec.fab.path, `${size} ${spec.fab.label}`, 1, LIMIT);
			}

			// The account page through the account menu.
			await home();
			await page.getByRole('button', { name: 'Menu akun' }).click();
			await page.getByRole('menuitem', { name: /^Akun/ }).click();
			await arrive(page, /^\/account$/, `${size} Akun`, 2, LIMIT);
		}
	});
}
