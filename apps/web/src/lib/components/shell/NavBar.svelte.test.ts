import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';

// TC-UX-202 (U2, UI-04/05, NFR-302, design §B.2): below md the role navigation is a bottom bar
// with at most four items and a "Lainnya" button whose bottom sheet lists the remaining groups.
// Every target is at least 44×44 CSS px at 320 and 375 px. The FAB (employer, campus) floats
// above the bar in the compact window only.

const kit = vi.hoisted(() => ({ url: new URL('http://localhost/seeker') }));

vi.mock('$app/state', () => ({
	page: {
		get url() {
			return kit.url;
		}
	}
}));
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));
vi.mock('$app/navigation', () => ({ afterNavigate: () => {} }));
vi.mock('#lib/features/notifications/queries.js', () => ({
	createUnreadCountQuery: () => ({ data: 0 })
}));
vi.mock('#lib/features/chat/queries.js', () => ({
	createConversationsQuery: () => ({ data: { pages: [{ items: [{ unread_count: 120 }] }] } })
}));

// The employer FAB menu reads the organization role (FR-226).
vi.mock('#lib/features/organization/queries.js', () => ({
	createMyOrganizationQuery: () => ({
		data: { id: 'o1', type: 'company', my_role: 'owner' },
		isPending: false,
		isError: false
	})
}));
const { default: NavBar } = await import('./NavBar.svelte');
const { default: Fab } = await import('./Fab.svelte');
const { barItemsFor, moreGroupsFor } = await import('#lib/nav.js');
const { m } = await import('#lib/paraglide/messages.js');

const TARGET = 44;

function at(path: string) {
	kit.url = new URL(`http://localhost${path}`);
}

function bar(): HTMLElement {
	const el = document.querySelector<HTMLElement>('[data-testid="nav-bar"]');
	if (!el) throw new Error('no bottom bar rendered');
	return el;
}

function expectTarget(el: Element, what: string) {
	const box = el.getBoundingClientRect();
	expect(box.width, `${what} width`).toBeGreaterThanOrEqual(TARGET);
	expect(box.height, `${what} height`).toBeGreaterThanOrEqual(TARGET);
}

beforeEach(async () => {
	at('/seeker');
	await browser.viewport(375, 812);
});

afterEach(async () => {
	await userEvent.keyboard('{Escape}');
});

describe('TC-UX-202 NavBar: four items and "Lainnya"', () => {
	for (const width of [320, 375]) {
		it(`TC-UX-202 seeker bar at ${width}px: 4 links + Lainnya, every target ≥44px`, async () => {
			await browser.viewport(width, 812);
			const screen = await render(NavBar, { role: 'seeker' });
			const nav = screen.getByRole('navigation', { name: m.shell_nav_bottom() });
			await expect.element(nav).toBeVisible();
			const links = [...bar().querySelectorAll('a')];
			expect(links).toHaveLength(4);
			expect(links.map((a) => a.getAttribute('href'))).toEqual(
				barItemsFor('seeker').map((i) => i.href)
			);
			const more = nav.getByRole('button', { name: m.shell_nav_more() });
			await expect.element(more).toBeVisible();
			for (const a of links) expectTarget(a, a.textContent ?? '');
			expectTarget(more.element(), 'Lainnya');
			// The bar sits at the bottom of the viewport.
			expect(Math.round(bar().getBoundingClientRect().bottom)).toBe(812);
		});
	}

	it('TC-UX-202 marks the current item and the messages badge caps at 99+', async () => {
		at('/seeker/applications/0190a1b2-0000-7000-8000-000000000001');
		const screen = await render(NavBar, { role: 'seeker' });
		const nav = screen.getByRole('navigation', { name: m.shell_nav_bottom() });
		await expect
			.element(nav.getByRole('link', { name: m.shell_nav_applications() }))
			.toHaveAttribute('aria-current', 'page');
		expect(bar().querySelectorAll('[aria-current]')).toHaveLength(1);
		await expect
			.element(nav.getByRole('link', { name: m.shell_nav_messages() }).getByTestId('nav-badge'))
			.toHaveTextContent('99+');
	});

	it('TC-UX-202 "Lainnya" opens a bottom sheet with the remaining groups', async () => {
		const screen = await render(NavBar, { role: 'seeker' });
		await screen.getByRole('button', { name: m.shell_nav_more() }).click();
		const sheet = screen.getByRole('dialog', { name: m.shell_nav_more_title() });
		await expect.element(sheet).toBeVisible();

		const rest = moreGroupsFor('seeker');
		for (const group of rest) {
			if (group.label) {
				await expect
					.element(sheet.getByRole('list', { name: group.label(), exact: true }))
					.toBeVisible();
			}
			for (const item of group.items) {
				const link = sheet.getByRole('link', { name: item.label(), exact: true });
				await expect.element(link).toHaveAttribute('href', item.href);
				expectTarget(link.element(), item.label());
			}
		}
		const sheetLinks = sheet.element().querySelectorAll('a');
		expect(sheetLinks).toHaveLength(rest.flatMap((g) => g.items).length);
		for (const item of barItemsFor('seeker')) {
			await expect
				.element(sheet.getByRole('link', { name: item.label(), exact: true }))
				.not.toBeInTheDocument();
		}
		await userEvent.keyboard('{Escape}');
		await expect.element(sheet).not.toBeInTheDocument();
	});

	it('TC-UX-202 "Lainnya" shows the current page when it lives in the sheet', async () => {
		at('/seeker/settings');
		const screen = await render(NavBar, { role: 'seeker' });
		const more = screen.getByRole('button', { name: m.shell_nav_more() });
		await expect.element(more).toHaveAttribute('data-active', 'true');
		expect(bar().querySelectorAll('[aria-current]')).toHaveLength(0);
		await more.click();
		await expect
			.element(screen.getByRole('link', { name: m.shell_nav_settings() }))
			.toHaveAttribute('aria-current', 'page');
	});

	it('TC-UX-202 campus fits in four items, so there is no "Lainnya"', async () => {
		at('/campus');
		const screen = await render(NavBar, { role: 'campus' });
		expect(bar().querySelectorAll('a')).toHaveLength(4);
		await expect
			.element(screen.getByRole('button', { name: m.shell_nav_more() }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-202 is not rendered from md (the rail takes over)', async () => {
		await browser.viewport(768, 900);
		await render(NavBar, { role: 'seeker' });
		expect(document.querySelector('[data-testid="nav-bar"]')).toBeNull();
	});
});

describe('TC-UX-202 Fab in the compact window', () => {
	it('TC-UX-202 employer gets a 56px "Buat lowongan" FAB above the bottom bar', async () => {
		at('/employer/jobs');
		const screen = await render(Fab, { role: 'employer' });
		const fab = screen.getByRole('link', { name: m.shell_nav_create_job() });
		await expect.element(fab).toHaveAttribute('href', '/employer/jobs/new');
		const box = fab.element().getBoundingClientRect();
		expect(box.width).toBe(56);
		expect(box.height).toBe(56);
		// Above the 64px bottom bar with a 16px gap.
		expect(Math.round(box.bottom)).toBeLessThanOrEqual(812 - 64 - 16);
	});

	it('TC-UX-202 campus gets "Posting magang"; seeker and admin get none', async () => {
		at('/campus');
		const campus = await render(Fab, { role: 'campus' });
		await expect
			.element(campus.getByRole('link', { name: m.shell_nav_post_internship() }))
			.toHaveAttribute('href', '/campus/jobs/new');
		campus.unmount();
		for (const role of ['seeker', 'admin'] as const) {
			const screen = await render(Fab, { role });
			expect(document.querySelector('[data-testid="nav-fab"]')).toBeNull();
			screen.unmount();
		}
	});

	it('TC-UX-202 is hidden on its own target page and from md', async () => {
		at('/employer/jobs/new');
		const here = await render(Fab, { role: 'employer' });
		expect(document.querySelector('[data-testid="nav-fab"]')).toBeNull();
		here.unmount();
		at('/employer');
		await browser.viewport(800, 900);
		await render(Fab, { role: 'employer' });
		expect(document.querySelector('[data-testid="nav-fab"]')).toBeNull();
	});
});

describe('TC-UX-202 "Lainnya" and its sheet', () => {
	it('TC-UX-202 "Lainnya" tells assistive tech that it holds the current page', async () => {
		at('/seeker/profile');
		const screen = await render(NavBar, { role: 'seeker' });
		const more = screen.getByRole('button', { name: new RegExp(`^${m.shell_nav_more()}`) });
		await expect
			.element(more)
			.toHaveAccessibleName(expect.stringContaining(m.shell_nav_more_current()));
		screen.unmount();

		at('/seeker');
		const home = await render(NavBar, { role: 'seeker' });
		await expect
			.element(home.getByRole('button', { name: m.shell_nav_more(), exact: true }))
			.toBeVisible();
	});

	it('TC-UX-202 the icon-only close button of the sheet carries a tooltip', async () => {
		const screen = await render(NavBar, { role: 'seeker' });
		await screen.getByRole('button', { name: m.shell_nav_more() }).click();
		const sheet = screen.getByRole('dialog');
		await expect.element(sheet).toBeVisible();
		const close = sheet.getByRole('button', { name: m.common_close(), exact: true });
		await expect.element(close).toHaveAttribute('data-icon-button');
	});

	it('TC-UX-202 Tab and Shift+Tab stay in the sheet, also while the close tooltip is open', async () => {
		const screen = await render(NavBar, { role: 'seeker' });
		await screen.getByRole('button', { name: m.shell_nav_more() }).click();
		const sheet = screen.getByRole('dialog');
		await expect.element(sheet).toBeVisible();
		const dialog = sheet.element();
		await expect.poll(() => dialog.contains(document.activeElement)).toBe(true);
		const stops = dialog.querySelectorAll('a[href], button').length;
		for (const key of ['{Tab}', '{Shift>}{Tab}{/Shift}']) {
			for (let i = 0; i < stops + 2; i++) {
				await userEvent.keyboard(key);
				expect(dialog.contains(document.activeElement), `${key} #${i + 1} left the sheet`).toBe(
					true
				);
			}
		}
	});

	for (const role of ['seeker', 'employer', 'campus', 'admin'] as const) {
		it(`TC-UX-202 ${role} at 320px: every bottom bar label fits without an ellipsis`, async () => {
			await browser.viewport(320, 640);
			at('/');
			await render(NavBar, { role });
			for (const a of bar().querySelectorAll('a, button')) {
				const label = [...a.querySelectorAll('span')].at(-1) as HTMLElement;
				expect(label.scrollWidth, label.textContent ?? '').toBeLessThanOrEqual(label.clientWidth);
			}
		});
	}
});
