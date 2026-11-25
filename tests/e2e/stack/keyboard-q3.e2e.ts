import { expect, test, type Page } from '@playwright/test';
import { DEMO, DEMO_PASSWORD, settle, submitSignIn } from './a11y.js';

// Q3 — keyboard-only walkthrough (NFR-302, WCAG 2.1.1 Keyboard, 2.1.2 No Keyboard Trap,
// 2.4.1 Bypass Blocks, 2.4.3 Focus Order, 2.4.7 Focus Visible, 2.4.11 Focus Not Obscured).
// The mouse is never used: every step is Tab, Shift+Tab, Enter, Space or typing.

const ACCOUNT_MENU = 'Menu akun';

type Focused = {
	/** Index of this stop in the page's stop list (see indicators()). */
	stop: number;
	tag: string;
	name: string;
	inMain: boolean;
	visible: boolean;
	obscured: boolean;
};

/**
 * Describes document.activeElement: where it is and whether it is visible, and records
 * its computed outline, box-shadow, border and background while focused, so indicators()
 * can compare them with the same element once focus has moved on.
 */
async function focused(page: Page): Promise<Focused> {
	return page.evaluate(() => {
		type Stop = { el: Element; style: string[] };
		const w = window as unknown as { __q3stops?: Stop[] };
		w.__q3stops ??= [];
		const el = document.activeElement as HTMLElement | null;
		if (!el || el === document.body) {
			return { stop: -1, tag: 'body', name: '', inMain: false, visible: true, obscured: false };
		}
		// A focus style that is transitioned (shadcn Button: `transition-all` with a ring and
		// border on :focus-visible) reads as its start value right after Tab. Finishing the
		// running transitions makes getComputedStyle return the style the user ends up seeing.
		for (const a of el.getAnimations()) if (a instanceof CSSTransition) a.finish();
		const s = getComputedStyle(el);
		w.__q3stops.push({
			el,
			style: [
				s.outlineStyle,
				s.outlineWidth,
				s.outlineColor,
				s.boxShadow,
				s.borderColor,
				s.backgroundColor
			]
		});
		const r = el.getBoundingClientRect();
		// 2.4.11: nothing (such as the sticky header) covers the focused element: the topmost
		// element at its center is the element itself or inside it.
		const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		const obscured = r.width > 0 && !!top && top !== el && !el.contains(top);
		return {
			stop: w.__q3stops.length - 1,
			tag: el.tagName.toLowerCase(),
			name: (el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 60),
			inMain: !!el.closest('main'),
			visible: r.width > 0 && r.height > 0,
			obscured
		};
	});
}

/**
 * WCAG 2.4.7: for each recorded stop that no longer has focus, whether focusing it made a
 * visible change: a non-transparent outline or shadow that the blurred element does not
 * have, or a different border or background color. A transparent outline (Tailwind
 * `outline-hidden`) or a shadow the element also has without focus is not an indicator.
 */
async function indicators(page: Page): Promise<(boolean | null)[]> {
	return page.evaluate(() => {
		type Stop = { el: Element; style: string[] };
		const stops = (window as unknown as { __q3stops?: Stop[] }).__q3stops ?? [];
		const transparent = (c: string) =>
			c === 'transparent' ||
			/rgba\([^)]*,\s*0(\.0+)?\)$/.test(c) ||
			/\/\s*0(\.0+)?\)$/.test(c) ||
			/\/\s*0%\)$/.test(c);
		const outline = (style: string, width: string, color: string) =>
			style === 'none' || parseFloat(width) === 0 || transparent(color)
				? 'none'
				: `${style} ${width} ${color}`;
		// The visible layers of a box-shadow: a layer with a transparent color or with every
		// length zero draws nothing (Tailwind keeps such placeholder layers in its ring stack).
		const shadow = (value: string) => {
			if (value === 'none' || !value) return '';
			const layers: string[] = [];
			let depth = 0;
			let cur = '';
			for (const ch of value) {
				if (ch === '(') depth++;
				if (ch === ')') depth--;
				if (ch === ',' && depth === 0) {
					layers.push(cur.trim());
					cur = '';
				} else cur += ch;
			}
			layers.push(cur.trim());
			return layers
				.filter((l) => {
					const color = /^(\w+\([^)]*\)|transparent)/.exec(l)?.[1] ?? '';
					const lengths = l.replace(color, '').match(/-?[\d.]+px/g) ?? [];
					return !transparent(color) && lengths.some((n) => parseFloat(n) !== 0);
				})
				.join(', ');
		};
		return stops.map(({ el, style }) => {
			if (el === document.activeElement || !el.isConnected) return null;
			// The element that just lost focus may still be transitioning back to its blurred
			// style; compare with where that transition ends, not with a midpoint.
			for (const a of el.getAnimations()) if (a instanceof CSSTransition) a.finish();
			const now = getComputedStyle(el);
			const [os, ow, oc, bs, bc, bg] = style;
			const focusedOutline = outline(os, ow, oc);
			const focusedShadow = shadow(bs);
			const newOutline =
				focusedOutline !== 'none' &&
				focusedOutline !== outline(now.outlineStyle, now.outlineWidth, now.outlineColor);
			const newShadow = focusedShadow !== '' && focusedShadow !== shadow(now.boxShadow);
			return newOutline || newShadow || bc !== now.borderColor || bg !== now.backgroundColor;
		});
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
			// Focus is on the body now, so every stop can be compared with its blurred self.
			const shown = await indicators(page);
			const bad = seen.filter((f) => !f.visible || shown[f.stop] !== true || f.obscured);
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
		// In the full run every worker signs in from the same IP against the login limit of 10
		// per minute (NFR-210): submitSignIn waits out the Retry-After as often as it takes, so
		// this test has the same budget as the a11y-q3 sign-ins.
		test.setTimeout(600_000);
		await page.goto('/jobs');
		await settle(page);
		await tabUntil(page, (f) => f.tag === 'input' && f.inMain);
		await page.keyboard.type('intern');
		await page.keyboard.press('Enter');
		await expect(page).toHaveURL(/[?&]q=intern/);
		await settle(page);
		// Into the results: the first job title link.
		const job = await tabUntil(page, (f) => f.tag === 'a' && f.inMain && /intern/i.test(f.name));
		// Step past the link and back, so its focused style can be compared with its blurred one.
		await page.keyboard.press('Tab');
		expect((await indicators(page))[job.stop], `"${job.name}" focus indicator`).toBe(true);
		await page.keyboard.press('Shift+Tab');
		expect((await focused(page)).name).toBe(job.name);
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
