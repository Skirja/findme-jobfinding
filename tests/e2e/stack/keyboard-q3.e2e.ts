import { expect, test, type Page } from '@playwright/test';
import { DEMO, DEMO_PASSWORD, settle, submitSignIn } from './a11y.js';

// Q3 — keyboard-only walkthrough (NFR-302, WCAG 2.1.1 Keyboard, 2.1.2 No Keyboard Trap,
// 2.4.1 Bypass Blocks, 2.4.3 Focus Order, 2.4.7 Focus Visible, 2.4.11 Focus Not Obscured).
// The mouse is never used: every step is Tab, Shift+Tab, Enter, Space or typing.

const ACCOUNT_MENU = 'Menu akun';

type Focused = {
	tag: string;
	name: string;
	inMain: boolean;
	visible: boolean;
	indicator: boolean;
	obscured: boolean;
};

/** Describes document.activeElement: where it is and whether its focus is visible. */
async function focused(page: Page): Promise<Focused> {
	return page.evaluate(() => {
		const el = document.activeElement as HTMLElement | null;
		if (!el || el === document.body) {
			return {
				tag: 'body',
				name: '',
				inMain: false,
				visible: true,
				indicator: true,
				obscured: false
			};
		}
		const s = getComputedStyle(el);
		const r = el.getBoundingClientRect();
		const outline = s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0;
		const ring = s.boxShadow !== 'none' && s.boxShadow !== '';
		// 2.4.11: nothing (such as the sticky header) covers the focused element: the topmost
		// element at its center is the element itself or inside it.
		const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		const obscured = r.width > 0 && !!top && top !== el && !el.contains(top);
		return {
			tag: el.tagName.toLowerCase(),
			name: (el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 60),
			inMain: !!el.closest('main'),
			visible: r.width > 0 && r.height > 0,
			indicator: outline || ring,
			obscured
		};
	});
}

async function tabUntil(page: Page, match: (f: Focused) => boolean, max = 60): Promise<Focused> {
	for (let i = 0; i < max; i++) {
		await page.keyboard.press('Tab');
		const f = await focused(page);
		if (match(f)) return f;
	}
	throw new Error('focus never reached the expected element');
}

test.describe('TC-NFR-302 keyboard-only walkthrough', () => {
	test('TC-NFR-302 skip link bypasses the header and moves into main', async ({ page }) => {
		await page.goto('/');
		await settle(page);
		await page.keyboard.press('Tab');
		const skip = await focused(page);
		expect(skip.name).toBe('Langsung ke konten utama');
		expect(skip.visible).toBe(true);
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/#main$/);
		await page.keyboard.press('Tab');
		expect((await focused(page)).inMain).toBe(true);
	});

	test('TC-NFR-302 every focus stop on the public pages is visible and nothing traps focus', async ({
		page
	}) => {
		for (const path of ['/', '/jobs', '/pricing', '/login', '/register', '/blog']) {
			await page.goto(path);
			await settle(page);
			const seen: Focused[] = [];
			// Walk the whole tab order until focus leaves the document (back to body) or wraps.
			for (let i = 0; i < 150; i++) {
				await page.keyboard.press('Tab');
				const f = await focused(page);
				if (f.tag === 'body') break;
				seen.push(f);
			}
			expect(seen.length, `${path}: no focusable element`).toBeGreaterThan(3);
			expect(seen.length, `${path}: focus never left the page (trap?)`).toBeLessThan(150);
			const bad = seen.filter((f) => !f.visible || !f.indicator || f.obscured);
			expect(
				bad.map((f) => `${f.tag} "${f.name}"`),
				`${path}: focus stops without a visible indicator, or obscured`
			).toEqual([]);
			// Shift+Tab walks back the same way.
			await page.keyboard.press('Shift+Tab');
			expect((await focused(page)).tag).not.toBe('body');
		}
	});

	test('TC-NFR-302 theme and language switch by keyboard', async ({ page }) => {
		await page.emulateMedia({ colorScheme: 'light' });
		await page.goto('/about');
		await settle(page);
		await tabUntil(page, (f) => f.name === 'Ganti tema');
		await page.keyboard.press('Enter');
		await expect(page.locator('html')).toHaveClass(/\bdark\b/);
		await page.keyboard.press('Space');
		await expect(page.locator('html')).not.toHaveClass(/\bdark\b/);
		await page.keyboard.press('Shift+Tab');
		expect((await focused(page)).name).toContain('English');
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/\/en\/about$/);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	});

	test('TC-NFR-302 search, open a job and sign in with the keyboard only', async ({ page }) => {
		await page.goto('/jobs');
		await settle(page);
		await tabUntil(page, (f) => f.tag === 'input' && f.inMain);
		await page.keyboard.type('intern');
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/[?&]q=intern/);
		await settle(page);
		// Into the results: the first job title link.
		const job = await tabUntil(page, (f) => f.tag === 'a' && f.inMain && /intern/i.test(f.name));
		expect(job.indicator).toBe(true);
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/\/jobs\/[a-z0-9-]+$/);
		await settle(page);
		await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

		await page.goto('/login');
		await settle(page);
		await tabUntil(page, (f) => f.tag === 'input' && f.inMain);
		await page.keyboard.type(DEMO.seeker.email);
		await page.keyboard.press('Tab');
		await page.keyboard.type(DEMO_PASSWORD);
		await submitSignIn(page, DEMO.seeker.home, () => page.keyboard.press('Enter'));
		// The account menu opens with the keyboard and closes with Escape.
		await page.goto('/seeker');
		await settle(page);
		await tabUntil(page, (f) => f.name === ACCOUNT_MENU);
		await page.keyboard.press('Enter');
		await expect(page.getByRole('menu')).toBeVisible();
		await page.keyboard.press('Escape');
		await expect(page.getByRole('menu')).toBeHidden();
		expect((await focused(page)).name).toBe(ACCOUNT_MENU);
	});
});
