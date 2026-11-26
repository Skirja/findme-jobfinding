import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';

// TC-UX-201 (rendered part) and TC-UX-203 (U2, UI-04/05/06, design §B.1/§B.2): the navigation
// rail. It is a labelled <nav> outside <main>, marks the current item with aria-current="page"
// on a secondary-container pill, shows the counts of the existing unread queries, is 88px wide
// (collapsed) at md and 264px (expanded) from lg, and remembers the collapse toggle in
// localStorage, surviving a storage that throws.

const kit = vi.hoisted(() => ({ url: new URL('http://localhost/employer/jobs') }));

vi.mock('$app/state', () => ({
	page: {
		get url() {
			return kit.url;
		}
	}
}));
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));
vi.mock('#lib/features/notifications/queries.js', () => ({
	createUnreadCountQuery: () => ({ data: 3 })
}));
vi.mock('#lib/features/chat/queries.js', () => ({
	createConversationsQuery: () => ({
		data: {
			pages: [
				{ items: [{ unread_count: 2 }, { unread_count: 0 }] },
				{ items: [{ unread_count: 5 }] }
			]
		}
	})
}));

// "Undang rekan" is for the members who manage invitations (FR-226): the organization's role.
const org = vi.hoisted(() => ({ role: 'owner' as string }));
vi.mock('#lib/features/organization/queries.js', () => ({
	createMyOrganizationQuery: () => ({
		get data() {
			return { id: 'o1', type: 'company', my_role: org.role };
		},
		isPending: false,
		isError: false
	})
}));

const { default: NavRail } = await import('./NavRail.svelte');
const { RAIL_STORAGE_KEY } = await import('#lib/nav.js');
const { m } = await import('#lib/paraglide/messages.js');

function at(path: string) {
	kit.url = new URL(`http://localhost${path}`);
}

function rail(): HTMLElement {
	const el = document.querySelector<HTMLElement>('[data-testid="nav-rail"]');
	if (!el) throw new Error('no rail rendered');
	return el;
}

beforeEach(async () => {
	localStorage.removeItem(RAIL_STORAGE_KEY);
	await browser.viewport(1280, 800);
});

afterEach(() => {
	vi.restoreAllMocks();
	localStorage.removeItem(RAIL_STORAGE_KEY);
});

describe('TC-UX-201 NavRail renders the role model', () => {
	it('TC-UX-201 is a labelled nav with aria-current on the longest matching item only', async () => {
		at('/employer/jobs/0190a1b2-0000-7000-8000-000000000001');
		const screen = await render(NavRail, { role: 'employer' });
		const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
		await expect.element(nav).toBeVisible();

		const jobs = nav.getByRole('link', { name: m.shell_nav_my_jobs(), exact: true });
		await expect.element(jobs).toHaveAttribute('aria-current', 'page');
		await expect.element(jobs).toHaveAttribute('href', '/employer/jobs');
		const home = nav.getByRole('link', { name: m.shell_nav_dashboard(), exact: true });
		await expect.element(home).not.toHaveAttribute('aria-current');
		expect(rail().querySelectorAll('[aria-current]')).toHaveLength(1);

		// The active item sits on a filled pill; the others do not.
		const fill = (el: Element) =>
			getComputedStyle(el.querySelector('[data-nav-indicator]') ?? el).backgroundColor;
		expect(fill(jobs.element())).not.toBe('rgba(0, 0, 0, 0)');
		expect(fill(home.element())).toBe('rgba(0, 0, 0, 0)');
	});

	it('TC-UX-201 shows the §B.2 groups and the employer FAB first', async () => {
		at('/employer');
		const screen = await render(NavRail, { role: 'employer' });
		const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
		for (const label of [
			m.shell_nav_group_main(),
			m.shell_nav_group_business(),
			m.shell_nav_group_organization()
		]) {
			await expect.element(nav.getByRole('list', { name: label, exact: true })).toBeInTheDocument();
		}
		const fab = nav.getByRole('link', { name: m.shell_nav_create_job() });
		await expect.element(fab).toHaveAttribute('href', '/employer/jobs/new');
		const links = [...rail().querySelectorAll('a')];
		expect(links[0]).toBe(fab.element());
		await expect
			.element(nav.getByRole('link', { name: m.shell_nav_dashboard(), exact: true }))
			.toHaveAttribute('aria-current', 'page');
	});

	it('TC-UX-201 seeker and admin have no FAB; admin keeps "Ulasan perusahaan"', async () => {
		at('/seeker');
		const seeker = await render(NavRail, { role: 'seeker' });
		expect(rail().querySelector('[data-testid="nav-fab"]')).toBeNull();
		seeker.unmount();
		at('/admin/reviews');
		const admin = await render(NavRail, { role: 'admin' });
		await expect
			.element(admin.getByRole('link', { name: 'Ulasan perusahaan' }))
			.toHaveAttribute('aria-current', 'page');
		expect(rail().querySelector('[data-testid="nav-fab"]')).toBeNull();
	});

	it('TC-UX-201 badges show the unread counts of the existing queries', async () => {
		at('/seeker');
		const screen = await render(NavRail, { role: 'seeker' });
		const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
		const messages = nav.getByRole('link', { name: m.shell_nav_messages() });
		await expect
			.element(messages)
			.toHaveAccessibleName(expect.stringContaining(m.shell_nav_badge({ count: 7 })));
		await expect.element(messages.getByTestId('nav-badge')).toHaveTextContent('7');
		const notifications = nav.getByRole('link', { name: m.shell_nav_notifications() });
		await expect.element(notifications.getByTestId('nav-badge')).toHaveTextContent('3');
		await expect
			.element(
				nav
					.getByRole('link', { name: m.shell_nav_dashboard(), exact: true })
					.getByTestId('nav-badge')
			)
			.not.toBeInTheDocument();
	});

	it('TC-UX-201 the current label never animates its font weight', async () => {
		at('/seeker');
		const screen = await render(NavRail, { role: 'seeker' });
		const home = screen.getByRole('link', { name: m.shell_nav_dashboard(), exact: true });
		// `all` with a 0s duration is the initial value: only running transitions count.
		const animated: string[] = [];
		for (const el of [home.element(), ...home.element().querySelectorAll('*')]) {
			const style = getComputedStyle(el);
			const props = style.transitionProperty.split(',').map((p) => p.trim());
			const durations = style.transitionDuration.split(',').map((d) => parseFloat(d));
			props.forEach((prop, i) => {
				if (durations[i % durations.length] > 0) animated.push(prop);
			});
		}
		expect(animated.filter((p) => /^(all|font-weight|font-variation-settings)$/.test(p))).toEqual(
			[]
		);
	});
});

describe('TC-UX-203 NavRail width and collapse preference', () => {
	it('TC-UX-203 defaults to expanded (264px) at 1280 and collapsed (88px) at 1024–1279', async () => {
		at('/seeker');
		const wide = await render(NavRail, { role: 'seeker' });
		expect(rail().dataset.expanded).toBe('true');
		expect(rail().getBoundingClientRect().width).toBe(264);
		wide.unmount();

		await browser.viewport(1100, 800);
		await render(NavRail, { role: 'seeker' });
		expect(rail().dataset.expanded).toBe('false');
		expect(rail().getBoundingClientRect().width).toBe(88);
	});

	it('TC-UX-203 is a collapsed 88px rail without a toggle at md and absent below md', async () => {
		at('/seeker');
		await browser.viewport(800, 800);
		const md = await render(NavRail, { role: 'seeker' });
		expect(rail().dataset.expanded).toBe('false');
		expect(rail().getBoundingClientRect().width).toBe(88);
		expect(rail().querySelector('[data-testid="nav-rail-toggle"]')).toBeNull();
		// Labels stay visible in the collapsed rail (M3 rail with labels).
		await expect
			.element(md.getByRole('link', { name: m.shell_nav_dashboard(), exact: true }))
			.toHaveTextContent(m.shell_nav_dashboard());
		md.unmount();

		await browser.viewport(600, 800);
		await render(NavRail, { role: 'seeker' });
		expect(document.querySelector('[data-testid="nav-rail"]')).toBeNull();
	});

	it('TC-UX-203 the toggle persists across a remount', async () => {
		at('/seeker');
		const first = await render(NavRail, { role: 'seeker' });
		const collapse = first.getByRole('button', { name: m.shell_nav_collapse() });
		await expect.element(collapse).toHaveAttribute('aria-expanded', 'true');
		await collapse.click();
		expect(rail().dataset.expanded).toBe('false');
		expect(localStorage.getItem(RAIL_STORAGE_KEY)).toBe('collapsed');
		first.unmount();

		const second = await render(NavRail, { role: 'seeker' });
		expect(rail().dataset.expanded).toBe('false');
		const expand = second.getByRole('button', { name: m.shell_nav_expand() });
		await expect.element(expand).toHaveAttribute('aria-expanded', 'false');
		await expand.click();
		expect(rail().dataset.expanded).toBe('true');
		expect(localStorage.getItem(RAIL_STORAGE_KEY)).toBe('expanded');
		second.unmount();

		// A stored choice wins over the window-size default.
		await browser.viewport(1100, 800);
		await render(NavRail, { role: 'seeker' });
		expect(rail().dataset.expanded).toBe('true');
	});

	it('TC-UX-203 survives a localStorage that throws', async () => {
		vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
			throw new DOMException('blocked', 'SecurityError');
		});
		vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
			throw new DOMException('blocked', 'SecurityError');
		});
		at('/seeker');
		const screen = await render(NavRail, { role: 'seeker' });
		expect(rail().dataset.expanded).toBe('true');
		await screen.getByRole('button', { name: m.shell_nav_collapse() }).click();
		expect(rail().dataset.expanded).toBe('false');
		await expect
			.element(screen.getByRole('button', { name: m.shell_nav_expand() }))
			.toBeInTheDocument();
	});
});

describe('TC-UX-201 the current item is told apart by more than a tonal pill', () => {
	for (const width of [1280, 1100]) {
		it(`TC-UX-201 at ${width}px the current label is bolder than the others`, async () => {
			await browser.viewport(width, 800);
			at('/employer/jobs');
			const screen = await render(NavRail, { role: 'employer' });
			const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
			const weight = (name: string) => {
				const link = nav.getByRole('link', { name, exact: true }).element();
				const label = [...link.querySelectorAll('span')].find(
					(s) => s.textContent?.trim() && !s.querySelector('*')
				);
				return Number(getComputedStyle(label ?? link).fontWeight);
			};
			const current = weight(m.shell_nav_my_jobs());
			expect(current).toBeGreaterThanOrEqual(600);
			expect(current).toBeGreaterThan(weight(m.shell_nav_dashboard()));
		});
	}
});

describe('TC-UX-203 collapsed rail labels', () => {
	it('TC-UX-203 a collapsed item shows its full label in a tooltip', async () => {
		await browser.viewport(1100, 800);
		at('/seeker');
		const screen = await render(NavRail, { role: 'seeker' });
		const link = screen.getByRole('link', { name: m.shell_nav_recommendations(), exact: true });
		await expect.element(link).toBeVisible();
		await link.hover();
		await expect
			.poll(() =>
				[...document.querySelectorAll('[data-slot="tooltip-content"]')].some(
					(el) => el.textContent?.trim() === m.shell_nav_recommendations()
				)
			)
			.toBe(true);
	});
});

// TC-UX-510 (U5, design doc §Z "FAB menu"): from md the rail carries the employer FAB, so the
// other quick actions, "Undang kandidat" and "Undang rekan", open from a menu button that sits
// in the rail too: beside the extended FAB, under the 56px FAB of the collapsed rail. The FAB
// stays the "Buat lowongan" link, one click away (NFR-308); the menu button follows it in the
// reading and Tab order (WCAG 2.4.3) and is at least 44×44 CSS px.
describe('TC-UX-510 employer FAB menu on the rail', () => {
	afterEach(async () => {
		await userEvent.keyboard('{Escape}');
		org.role = 'owner';
	});

	async function expectQuickActions(more: ReturnType<typeof browser.getByRole>) {
		await more.click();
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_candidate() }))
			.toHaveAttribute('href', '/employer/talent');
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_teammate() }))
			.toHaveAttribute('href', '/employer/organization#members');
	}

	it('TC-UX-510 the expanded rail opens the other quick actions from a button beside the FAB', async () => {
		at('/employer');
		const screen = await render(NavRail, { role: 'employer' });
		expect(rail().dataset.expanded).toBe('true');
		const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
		const fab = nav.getByRole('link', { name: m.shell_nav_create_job() });
		await expect.element(fab).toHaveAttribute('href', '/employer/jobs/new');
		const more = nav.getByRole('button', { name: m.shell_fab_more() });
		await expect.element(more).toBeVisible();

		const fabBox = fab.element().getBoundingClientRect();
		const moreBox = more.element().getBoundingClientRect();
		const railBox = rail().getBoundingClientRect();
		expect(moreBox.width).toBeGreaterThanOrEqual(44);
		expect(moreBox.height).toBeGreaterThanOrEqual(44);
		expect(moreBox.left, 'the menu button sits right of the FAB').toBeGreaterThanOrEqual(
			fabBox.right
		);
		expect(moreBox.top, 'on the same row').toBeLessThan(fabBox.bottom);
		expect(moreBox.bottom, 'on the same row').toBeGreaterThan(fabBox.top);
		expect(moreBox.right, 'inside the rail').toBeLessThanOrEqual(railBox.right);
		expect(
			fab.element().compareDocumentPosition(more.element()) & Node.DOCUMENT_POSITION_FOLLOWING,
			'Tab reaches the FAB first, then the menu button'
		).toBeTruthy();

		await expectQuickActions(more);
	});

	it('TC-UX-510 the collapsed rail (768–1023 px) shows the menu button under the FAB', async () => {
		await browser.viewport(800, 800);
		at('/employer/applicants');
		const screen = await render(NavRail, { role: 'employer' });
		expect(rail().dataset.expanded).toBe('false');
		const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
		const fab = nav.getByRole('link', { name: m.shell_nav_create_job() });
		const more = nav.getByRole('button', { name: m.shell_fab_more() });
		await expect.element(more).toBeVisible();

		const fabBox = fab.element().getBoundingClientRect();
		const moreBox = more.element().getBoundingClientRect();
		const railBox = rail().getBoundingClientRect();
		expect(moreBox.width).toBeGreaterThanOrEqual(44);
		expect(moreBox.height).toBeGreaterThanOrEqual(44);
		expect(moreBox.top, 'the menu button sits under the FAB').toBeGreaterThanOrEqual(fabBox.bottom);
		expect(moreBox.left, 'inside the rail').toBeGreaterThanOrEqual(railBox.left);
		expect(moreBox.right, 'inside the rail').toBeLessThanOrEqual(railBox.right);
		expect(
			fab.element().compareDocumentPosition(more.element()) & Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();

		await expectQuickActions(more);
	});

	it('TC-UX-510 the rail offers "Undang rekan" to members who manage invitations only (FR-226)', async () => {
		org.role = 'recruiter';
		at('/employer');
		const screen = await render(NavRail, { role: 'employer' });
		const nav = screen.getByRole('navigation', { name: m.shell_nav_role() });
		await nav.getByRole('button', { name: m.shell_fab_more() }).click();
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_candidate() }))
			.toBeVisible();
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_teammate() }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-510 campus, seeker and admin rails get no quick-action menu', async () => {
		for (const [role, path] of [
			['campus', '/campus'],
			['seeker', '/seeker'],
			['admin', '/admin']
		] as const) {
			at(path);
			const screen = await render(NavRail, { role });
			expect(rail().querySelector('[data-testid="nav-fab-more"]'), role).toBeNull();
			screen.unmount();
		}
	});
});
