import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import { m } from '#lib/paraglide/messages.js';
import { session, type Role } from '#lib/session.svelte.js';
import { visit } from './app-shell.testing.svelte';

// TC-UX-204 (U2, T8, UI-13, UI-26, ADR-0037 decisions 3–4): the top app bar fits one 64 px row at
// 320 px, the sticky header and the bottom bar never cover a focused element (checked with
// elementFromPoint), and the shell frame keeps the locked DOM order: skip link → header →
// navigation (outside main) → exactly one <main id="main"> → footer (public frame only).

vi.mock('$app/state', async () => {
	const fixture = await import('./app-shell.testing.svelte');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});

vi.mock('$app/navigation', () => ({
	goto: vi.fn(async () => {}),
	beforeNavigate: vi.fn(),
	afterNavigate: vi.fn(),
	onNavigate: vi.fn(),
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	disableScrollHandling: vi.fn()
}));

const { default: Harness } = await import('./AppShellHarness.testing.svelte');

const COMPACT = { width: 320, height: 640 };
const DESKTOP = { width: 1280, height: 800 };
const BAR = 64;

function signedOut() {
	session.user = null;
	session.status = 'anonymous';
	flushSync();
}

function signedIn(role: Role = 'seeker') {
	session.user = { id: 'u-1', email: 'rani@example.com', role, email_verified: true };
	session.status = 'authenticated';
	flushSync();
}

function loading() {
	session.user = null;
	session.status = 'loading';
	flushSync();
}

/** The WCAG contrast ratio of two computed CSS colours (any syntax the canvas accepts). */
function contrast(a: string, b: string): number {
	const ctx = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!;
	const luminance = (color: string) => {
		ctx.clearRect(0, 0, 1, 1);
		ctx.fillStyle = color;
		ctx.fillRect(0, 0, 1, 1);
		const [r, g, b] = [...ctx.getImageData(0, 0, 1, 1).data].map((v) => {
			const c = v / 255;
			return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
		});
		return 0.2126 * r + 0.7152 * g + 0.0722 * b;
	};
	const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
	return (hi + 0.05) / (lo + 0.05);
}

function header(): HTMLElement {
	const el = document.querySelector<HTMLElement>('header');
	if (!el) throw new Error('no <header> rendered');
	return el;
}

function visible(el: Element): boolean {
	return el.getClientRects().length > 0 && getComputedStyle(el).visibility !== 'hidden';
}

/** The logo and every visible control of the bar itself (the public "Main" row excluded). */
function barControls(): HTMLElement[] {
	return [...header().querySelectorAll<HTMLElement>('a[href], button')].filter(
		(el) => visible(el) && el.closest('nav')?.getAttribute('aria-label') !== m.shell_nav_main()
	);
}

/** Asserts that every bar control sits in one row inside the top 64 px of the header. */
function expectOneRow() {
	const top = header().getBoundingClientRect().top;
	const controls = barControls();
	expect(controls.length).toBeGreaterThanOrEqual(3);
	const centers = controls.map((el) => {
		const r = el.getBoundingClientRect();
		expect(r.top, `${el.outerHTML.slice(0, 80)} starts above the bar`).toBeGreaterThanOrEqual(
			top - 0.5
		);
		expect(r.bottom, `${el.outerHTML.slice(0, 80)} wraps below the bar`).toBeLessThanOrEqual(
			top + BAR + 0.5
		);
		return r.top + r.height / 2;
	});
	expect(Math.max(...centers) - Math.min(...centers)).toBeLessThanOrEqual(2);
	expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(window.innerWidth);
}

function cssPx(name: string): number {
	return parseFloat(getComputedStyle(document.documentElement).getPropertyValue(name));
}

/** True when the topmost element at the centre of `el` is `el` or inside it. */
function uncovered(el: Element): boolean {
	const r = el.getBoundingClientRect();
	const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
	return !!hit && (hit === el || el.contains(hit));
}

/** What covers the centre of `el`, for the failure message. */
function hitAt(el: Element): string {
	const r = el.getBoundingClientRect();
	const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
	return `${el.textContent} at ${Math.round(r.top)}..${Math.round(r.bottom)} is under ${hit?.outerHTML.slice(0, 80)}`;
}

function landmarks(): HTMLElement[] {
	return [...document.querySelectorAll<HTMLElement>('header, nav, main, footer')].filter(visible);
}

function before(a: Node, b: Node): boolean {
	return !!(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
}

const FOCUSABLE = 'a[href], button:not([disabled]), input, select, textarea, [tabindex="0"]';

beforeEach(() => {
	window.scrollTo(0, 0);
	document.documentElement.style.removeProperty('--header-h');
	document.documentElement.style.removeProperty('--bottom-bar-h');
});

afterEach(() => {
	signedOut();
	window.scrollTo(0, 0);
});

describe('TC-UX-204 top app bar at 320 px', () => {
	it('TC-UX-204 signed out on a public page: logo and actions share one 64 px row, "Main" scrolls below', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/', '/(marketing)');
		signedOut();
		const screen = await render(Harness);
		await expect
			.element(screen.getByRole('link', { name: m.shell_nav_login(), exact: true }))
			.toBeVisible();
		expectOneRow();

		const main = screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true });
		await expect.element(main).toBeVisible();
		const row = main.element() as HTMLElement;
		const logo = screen.getByRole('link', { name: m.shell_home_label() }).element();
		expect(row.getBoundingClientRect().top).toBeGreaterThanOrEqual(
			logo.getBoundingClientRect().bottom
		);
		// One horizontally scrolling row, never a wrapped block or a sheet.
		const list = row.querySelector('ul') ?? row;
		expect(['auto', 'scroll']).toContain(getComputedStyle(list).overflowX);
		const links = [...row.querySelectorAll('a')].map((a) => a.getBoundingClientRect().top);
		expect(Math.max(...links) - Math.min(...links)).toBeLessThanOrEqual(1);
	});

	it('TC-UX-204 signed in on a role page: the whole header is one row of at most 64 px', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/seeker', '/seeker');
		signedIn();
		const screen = await render(Harness);
		await expect
			.element(screen.getByRole('button', { name: m.shell_account_menu() }))
			.toBeVisible();
		expect(header().getBoundingClientRect().height).toBeLessThanOrEqual(BAR);
		expectOneRow();
	});

	it('TC-UX-204 while the session loads, the account box holds a skeleton, never "Daftar"/"Masuk"', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/', '/(marketing)');
		loading();
		const screen = await render(Harness);
		const skeleton = header().querySelector<HTMLElement>('[data-account-skeleton]');
		expect(skeleton).not.toBeNull();
		expect(skeleton!.getBoundingClientRect().width).toBeGreaterThan(0);
		expect(skeleton!.getAttribute('aria-hidden')).toBe('true');
		expect(screen.getByRole('link', { name: m.shell_nav_login(), exact: true }).query()).toBeNull();
		expect(screen.getByRole('link', { name: m.shell_nav_register() }).query()).toBeNull();
		expectOneRow();

		signedOut();
		await expect
			.element(screen.getByRole('link', { name: m.shell_nav_login(), exact: true }))
			.toBeVisible();
		expect(header().querySelector('[data-account-skeleton]')).toBeNull();
	});

	it('TC-UX-204 the shell measures --header-h and --bottom-bar-h, and nothing sticky covers focus', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/seeker', '/seeker');
		signedIn();
		const screen = await render(Harness);
		const bottom = screen.getByRole('navigation', { name: m.shell_nav_bottom() });
		await expect.element(bottom).toBeVisible();

		await expect.poll(() => cssPx('--header-h')).toBe(header().getBoundingClientRect().height);
		const bar = bottom.element().getBoundingClientRect();
		await expect.poll(() => cssPx('--bottom-bar-h')).toBeGreaterThanOrEqual(bar.height);
		const html = getComputedStyle(document.documentElement);
		expect(parseFloat(html.scrollPaddingTop)).toBeGreaterThanOrEqual(cssPx('--header-h'));
		expect(parseFloat(html.scrollPaddingBottom)).toBeGreaterThanOrEqual(cssPx('--bottom-bar-h'));
		const main = document.querySelector('main')!;
		expect(parseFloat(getComputedStyle(main).paddingBottom)).toBeGreaterThanOrEqual(bar.height);

		// Focus moves the page under the sticky header and above the bottom bar, never behind them.
		const last = screen.getByTestId('last-target').element() as HTMLElement;
		last.focus();
		expect(uncovered(last), hitAt(last)).toBe(true);
		const first = screen.getByTestId('first-target').element() as HTMLElement;
		first.focus();
		expect(uncovered(first), hitAt(first)).toBe(true);
		// From further down the page, focusing it again scrolls it back below the header.
		first.blur();
		window.scrollTo(0, 600);
		first.focus();
		expect(uncovered(first), hitAt(first)).toBe(true);
	});

	it('TC-UX-204 the bar is solid at the top and elevated once the page scrolls', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/', '/(marketing)');
		signedOut();
		await render(Harness);
		await expect.poll(() => header().dataset.scrolled).toBe('false');
		const solid = getComputedStyle(header()).backgroundColor;
		expect(solid).not.toMatch(/rgba\(.*,\s*0(\.\d+)?\)$|transparent/);
		window.scrollTo(0, 400);
		await expect.poll(() => header().dataset.scrolled).toBe('true');
		expect(getComputedStyle(header()).boxShadow).not.toBe('none');
		window.scrollTo(0, 0);
		await expect.poll(() => header().dataset.scrolled).toBe('false');
	});

	it('TC-UX-204 the theme toggle stays one "Ganti tema" button with a tooltip naming the theme', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		visit('/', '/(marketing)');
		signedOut();
		const screen = await render(Harness);
		const toggle = screen.getByRole('button', { name: m.shell_theme_toggle(), exact: true });
		await expect.element(toggle).toBeEnabled();
		expect(screen.getByRole('button', { name: m.shell_theme_toggle() }).all()).toHaveLength(1);
		await toggle.hover();
		const dark = document.documentElement.classList.contains('dark');
		const text = dark ? m.shell_theme_now_dark() : m.shell_theme_now_light();
		await expect.element(browser.getByText(text).first()).toBeVisible();
		await expect.element(toggle).toHaveAttribute('aria-label', m.shell_theme_toggle());
	});
});

describe('TC-UX-204 shell frame DOM order', () => {
	it('TC-UX-204 public frame: skip link → header with "Main" → one main → footer', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		visit('/jobs', '/(public)/jobs');
		signedOut();
		const screen = await render(Harness);
		await expect
			.element(screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }))
			.toBeVisible();

		const focusables = [...document.querySelectorAll<HTMLElement>(FOCUSABLE)].filter(visible);
		expect(focusables[0].getAttribute('href')).toBe('#main');
		expect(focusables[0].textContent?.trim()).toBe(m.shell_skip_to_content());

		const mains = document.querySelectorAll('main');
		expect(mains).toHaveLength(1);
		expect(mains[0].id).toBe('main');
		const order = landmarks();
		expect(order[0].tagName).toBe('HEADER');
		const nav = screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }).element();
		expect(nav.closest('main')).toBeNull();
		expect(before(header(), mains[0])).toBe(true);
		expect(before(nav, mains[0])).toBe(true);
		const footer = document.querySelector('footer');
		expect(footer).not.toBeNull();
		expect(before(mains[0], footer!)).toBe(true);
		expect(order.at(-1)?.closest('footer')).toBe(footer);
	});

	it('TC-UX-204 role frame on desktop: skip → header → rail nav (outside main) → one main, no footer', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		visit('/seeker', '/seeker');
		signedIn();
		const screen = await render(Harness);
		const rail = screen.getByRole('navigation', { name: m.shell_nav_role() });
		await expect.element(rail).toBeVisible();
		expect(screen.getByRole('navigation', { name: m.shell_nav_bottom() }).query()).toBeNull();
		expect(
			screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }).query()
		).toBeNull();

		const mains = document.querySelectorAll('main');
		expect(mains).toHaveLength(1);
		const railEl = rail.element();
		expect(railEl.closest('main')).toBeNull();
		expect(before(header(), railEl)).toBe(true);
		expect(before(railEl, mains[0])).toBe(true);
		expect(document.querySelector('footer')).toBeNull();
		// The rail sits beside main (CSS grid), not above it.
		expect(railEl.getBoundingClientRect().right).toBeLessThanOrEqual(
			mains[0].getBoundingClientRect().left + 0.5
		);

		const focusables = [...document.querySelectorAll<HTMLElement>(FOCUSABLE)].filter(visible);
		expect(focusables[0].getAttribute('href')).toBe('#main');
		const account = focusables.findIndex(
			(el) => el.getAttribute('aria-label') === m.shell_account_menu()
		);
		expect(account).toBeGreaterThan(0);
		expect(account).toBeLessThan(60);
	});

	it('TC-UX-204 role frame on compact: the bottom bar nav sits before main and outside it', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/seeker', '/seeker');
		signedIn();
		const screen = await render(Harness);
		const bottom = screen.getByRole('navigation', { name: m.shell_nav_bottom() });
		await expect.element(bottom).toBeVisible();
		expect(screen.getByRole('navigation', { name: m.shell_nav_role() }).query()).toBeNull();
		const mains = document.querySelectorAll('main');
		expect(mains).toHaveLength(1);
		const bar = bottom.element();
		expect(bar.closest('main')).toBeNull();
		expect(before(header(), bar)).toBe(true);
		expect(before(bar, mains[0])).toBe(true);
		expect(document.querySelector('footer')).toBeNull();
	});
});

describe('TC-UX-204 skip link', () => {
	for (const theme of ['light', 'dark'] as const) {
		it(`TC-UX-204 the focused skip link reads at 4.5:1 or more (${theme})`, async () => {
			await browser.viewport(DESKTOP.width, DESKTOP.height);
			document.documentElement.classList.toggle('dark', theme === 'dark');
			try {
				visit('/', '/(marketing)');
				signedOut();
				const screen = await render(Harness);
				const skip = screen.getByRole('link', { name: m.shell_skip_to_content() });
				(skip.element() as HTMLElement).focus();
				const style = getComputedStyle(skip.element());
				const ratio = contrast(style.color, style.backgroundColor);
				expect(ratio, `${style.color} on ${style.backgroundColor}`).toBeGreaterThanOrEqual(4.5);
			} finally {
				document.documentElement.classList.remove('dark');
			}
		});
	}
});

describe('TC-UX-204 the compact FAB never covers focus', () => {
	it('TC-UX-204 the scroll padding clears the FAB and a focused right-aligned control stays visible', async () => {
		await browser.viewport(390, 700);
		visit('/employer', '/employer');
		signedIn('employer');
		const screen = await render(Harness);
		const fab = screen.getByTestId('nav-fab');
		await expect.element(fab).toBeVisible();
		await expect.poll(() => cssPx('--bottom-bar-h')).toBeGreaterThan(0);
		const fabTop = fab.element().getBoundingClientRect().top;
		const padding = parseFloat(getComputedStyle(document.documentElement).scrollPaddingBottom);
		expect(padding, 'scroll-padding-bottom').toBeGreaterThanOrEqual(window.innerHeight - fabTop);

		const target = screen.getByTestId('right-target').element() as HTMLElement;
		target.focus();
		expect(uncovered(target), hitAt(target)).toBe(true);
	});

	it('TC-UX-204 the FAB sits in a landmark, so landmark navigation reaches it', async () => {
		await browser.viewport(390, 700);
		visit('/employer', '/employer');
		signedIn('employer');
		const screen = await render(Harness);
		const fab = screen.getByTestId('nav-fab');
		await expect.element(fab).toBeVisible();
		const landmark = fab.element().closest('header, nav, main, footer, aside');
		expect(landmark, 'FAB outside every landmark').not.toBeNull();
		expect(landmark?.closest('main')).toBeNull();
		expect(landmark?.tagName).not.toBe('NAV');
	});
});

describe('TC-UX-203 no frame flash while the session loads', () => {
	function splash(): HTMLElement {
		const el = document.createElement('div');
		el.id = 'splash';
		el.dataset.state = 'on';
		document.body.append(el);
		return el;
	}

	/** This device had a signed-in session before (the non-secret hint, ADR-0037 decision 1). */
	function returningDevice() {
		session.hinted = true;
		flushSync();
	}

	afterEach(() => {
		document.getElementById('splash')?.remove();
		session.hinted = false;
	});

	it('TC-UX-203 on a public page a role also navigates to, the frame waits for the session', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		splash();
		returningDevice();
		visit('/jobs', '/(public)/jobs');
		loading();
		const screen = await render(Harness);
		await expect.element(screen.getByRole('banner')).toBeVisible();
		expect(
			screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }).query()
		).toBeNull();
		expect(document.querySelector('footer')).toBeNull();
		expect(document.getElementById('page-title')).toBeNull();
		expect(
			document.getElementById('splash'),
			'the splash covers the undecided frame'
		).not.toBeNull();

		signedIn('seeker');
		await expect
			.element(screen.getByRole('navigation', { name: m.shell_nav_role() }))
			.toBeVisible();
		expect(document.getElementById('page-title')).not.toBeNull();
		expect(document.querySelector('footer')).toBeNull();
		await expect.poll(() => document.getElementById('splash')).toBeNull();
	});

	it('TC-UX-203 a visitor on that page gets the public frame once the session is known', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		returningDevice();
		visit('/jobs', '/(public)/jobs');
		loading();
		const screen = await render(Harness);
		expect(document.getElementById('page-title')).toBeNull();
		signedOut();
		await expect
			.element(screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }))
			.toBeVisible();
		expect(document.getElementById('page-title')).not.toBeNull();
		expect(document.querySelector('footer')).not.toBeNull();
	});

	it('TC-UX-203 on a device that never signed in, that page renders the public frame at once', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		splash();
		visit('/jobs', '/(public)/jobs');
		loading();
		const screen = await render(Harness);
		await expect
			.element(screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }))
			.toBeVisible();
		expect(document.getElementById('page-title')).not.toBeNull();
		expect(document.querySelector('footer')).not.toBeNull();
		await expect.poll(() => document.getElementById('splash')).toBeNull();
	});

	it('TC-UX-203 a page no role navigates to renders at once and drops the splash', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		splash();
		visit('/about', '/(public)/about');
		loading();
		const screen = await render(Harness);
		await expect
			.element(screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }))
			.toBeVisible();
		expect(document.getElementById('page-title')).not.toBeNull();
		await expect.poll(() => document.getElementById('splash')).toBeNull();
	});
});

describe('TC-UX-204 the account box keeps its width', () => {
	for (const width of [390, 1280]) {
		for (const end of ['signed in', 'signed out'] as const) {
			it(`TC-UX-204 at ${width}px the switcher does not move when the session ends ${end}`, async () => {
				await browser.viewport(width, 800);
				visit('/', '/(marketing)');
				loading();
				await render(Harness);
				const switcher = () => header().querySelector<HTMLElement>('a[hreflang]')!;
				const x = switcher().getBoundingClientRect().left;
				if (end === 'signed in') signedIn('seeker');
				else signedOut();
				await expect.poll(() => header().querySelector('[data-account-skeleton]')).toBeNull();
				expect(switcher().getBoundingClientRect().left).toBeCloseTo(x, 0);
			});
		}
	}
});

describe('TC-UX-207 the chrome stays still during a page transition', () => {
	it('TC-UX-207 the top app bar and the rail carry fixed view-transition names', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		visit('/seeker', '/seeker');
		signedIn();
		const screen = await render(Harness);
		const rail = screen.getByRole('navigation', { name: m.shell_nav_role() });
		await expect.element(rail).toBeVisible();
		expect(getComputedStyle(header()).viewTransitionName).toBe('app-header');
		expect(getComputedStyle(rail.element()).viewTransitionName).toBe('app-nav');
	});

	it('TC-UX-207 the bottom bar carries the same name on compact', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/seeker', '/seeker');
		signedIn();
		const screen = await render(Harness);
		const bar = screen.getByRole('navigation', { name: m.shell_nav_bottom() });
		await expect.element(bar).toBeVisible();
		expect(getComputedStyle(bar.element()).viewTransitionName).toBe('app-nav');
	});
});

describe('TC-UX-201 public "Main" row keeps its gutter', () => {
	it('TC-UX-201 at 320px the first "Utama" link starts at the 16px gutter', async () => {
		await browser.viewport(COMPACT.width, COMPACT.height);
		visit('/', '/(marketing)');
		signedOut();
		const screen = await render(Harness);
		const nav = screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true });
		await expect.element(nav).toBeVisible();
		const first = nav.element().querySelector('a')!;
		await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
		expect(first.getBoundingClientRect().left).toBeGreaterThanOrEqual(15.5);
	});
});

describe('TC-UX-201 account menu per role', () => {
	const settings: Record<Role, string> = {
		seeker: '/seeker/settings',
		employer: '/notifications/preferences',
		campus: '/notifications/preferences',
		admin: '/notifications/preferences'
	};
	for (const role of ['seeker', 'employer', 'campus', 'admin'] as const) {
		it(`TC-UX-201 ${role}: Dasbor, Akun, Pengaturan and Keluar`, async () => {
			await browser.viewport(DESKTOP.width, DESKTOP.height);
			visit('/account', '/(auth)/account');
			signedIn(role);
			const screen = await render(Harness);
			await screen.getByRole('button', { name: m.shell_account_menu() }).click();
			const menu = browser.getByRole('menu');
			await expect.element(menu).toBeVisible();
			const items = menu.getByRole('menuitem').all();
			expect(items.map((i) => i.element().textContent?.trim())).toEqual([
				m.shell_nav_dashboard(),
				m.shell_nav_account(),
				m.shell_account_settings(),
				m.shell_nav_logout()
			]);
			const link = menu.getByRole('menuitem', { name: m.shell_account_settings() });
			expect(link.element().getAttribute('href')).toBe(settings[role]);
		});
	}
});

// public-11 (U7): the public "Main" navigation marks the section of the current page, like the
// navigation rail does (aria-current="page" plus the active-indicator colours).
describe('public-11 public navigation marks the current section', () => {
	it('public-11 on /jobs and a job detail, "Lowongan" is the current link and no other is', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		for (const path of ['/jobs', '/jobs/0192a3b4-0000-7000-8000-000000000001']) {
			visit(path, '/(public)/jobs');
			signedOut();
			const screen = await render(Harness);
			const main = screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true });
			await expect.element(main).toBeVisible();
			const current = [...main.element().querySelectorAll('a[aria-current="page"]')];
			expect(current.map((a) => a.textContent?.trim())).toEqual([m.shell_nav_jobs()]);
			screen.unmount();
		}
	});

	it('public-11 on the landing page no public link is current', async () => {
		await browser.viewport(DESKTOP.width, DESKTOP.height);
		visit('/', '/(marketing)');
		signedOut();
		const screen = await render(Harness);
		const main = screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true });
		await expect.element(main).toBeVisible();
		expect(main.element().querySelectorAll('a[aria-current="page"]').length).toBe(0);
	});
});

// TC-UX-204 (U7 follow-up, UI-26): in the role frame the top bar spans the window like the rail
// does. Its content used to be capped at max-w-6xl and centred, so on a wide window the logo
// floated over the rail (at ~168 px of 1440) and the actions stopped well short of the edge.
describe('TC-UX-204 role-frame top bar lines up with the navigation rail', () => {
	it('TC-UX-204 at 1440 px the logo starts over the rail and the actions end at the window edge', async () => {
		await browser.viewport(1440, 900);
		visit('/employer', '/employer');
		signedIn('employer');
		const screen = await render(Harness);
		const rail = screen.getByTestId('nav-rail');
		await expect.element(rail).toBeVisible();
		const railBox = rail.element().getBoundingClientRect();
		const logo = screen.getByRole('link', { name: m.shell_home_label() }).element();
		const logoBox = logo.getBoundingClientRect();
		expect(logoBox.left, 'logo is not over the rail').toBeLessThan(railBox.left + 40);
		const account = header().querySelector<HTMLElement>('[data-account-box]')!;
		expect(window.innerWidth - account.getBoundingClientRect().right).toBeLessThanOrEqual(32);
	});

	it('TC-UX-204 the public frame keeps its centred content column', async () => {
		await browser.viewport(1440, 900);
		visit('/jobs', '/(public)/jobs');
		signedOut();
		const screen = await render(Harness);
		const logo = screen.getByRole('link', { name: m.shell_home_label() }).element();
		await expect
			.element(screen.getByRole('navigation', { name: m.shell_nav_main(), exact: true }))
			.toBeVisible();
		expect(logo.getBoundingClientRect().left).toBeGreaterThan(100);
	});
});
