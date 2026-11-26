import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';

// TC-UX-510 (U5, design doc §Z "FAB menu"): in the compact window the employer FAB
// stays the "Buat lowongan" link (one click, NFR-308), and a smaller button beside it opens the
// other quick actions, "Undang kandidat" and "Undang rekan", as links. Other roles keep their
// single FAB. Every target is at least 44×44 CSS px and nothing overlaps the FAB.

const kit = vi.hoisted(() => ({ url: new URL('http://localhost/employer') }));

vi.mock('$app/state', () => ({
	page: {
		get url() {
			return kit.url;
		}
	}
}));
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));
vi.mock('$app/navigation', () => ({ afterNavigate: () => {} }));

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

const { default: Fab } = await import('./Fab.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function at(path: string) {
	kit.url = new URL(`http://localhost${path}`);
}

beforeEach(async () => {
	org.role = 'owner';
	at('/employer');
	await browser.viewport(375, 812);
});

afterEach(async () => {
	await userEvent.keyboard('{Escape}');
});

describe('TC-UX-510 employer FAB menu', () => {
	it('TC-UX-510 keeps "Buat lowongan" as the FAB and opens the other quick actions beside it', async () => {
		const screen = await render(Fab, { role: 'employer' });
		const fab = screen.getByRole('link', { name: m.shell_nav_create_job() });
		await expect.element(fab).toHaveAttribute('href', '/employer/jobs/new');
		const more = screen.getByRole('button', { name: m.shell_fab_more() });
		await expect.element(more).toBeVisible();

		const fabBox = fab.element().getBoundingClientRect();
		const moreBox = more.element().getBoundingClientRect();
		expect(moreBox.width).toBeGreaterThanOrEqual(44);
		expect(moreBox.height).toBeGreaterThanOrEqual(44);
		expect(moreBox.right, 'the menu button sits left of the FAB').toBeLessThanOrEqual(fabBox.left);

		await more.click();
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_candidate() }))
			.toHaveAttribute('href', '/employer/talent');
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_teammate() }))
			.toHaveAttribute('href', '/employer/organization#members');
	});

	it('TC-UX-510 a recruiter, who cannot invite members, is not offered "Undang rekan" (FR-226)', async () => {
		org.role = 'recruiter';
		const screen = await render(Fab, { role: 'employer' });
		await screen.getByRole('button', { name: m.shell_fab_more() }).click();
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_candidate() }))
			.toBeVisible();
		await expect
			.element(browser.getByRole('menuitem', { name: m.shell_fab_invite_teammate() }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-510 campus, seeker and admin get no quick-action menu', async () => {
		for (const [role, path] of [
			['campus', '/campus'],
			['seeker', '/seeker'],
			['admin', '/admin']
		] as const) {
			at(path);
			const screen = await render(Fab, { role });
			expect(document.querySelector('[data-testid="nav-fab-more"]'), role).toBeNull();
			screen.unmount();
		}
	});

	it('TC-UX-510 Tab reaches the menu button before the FAB, in reading order (WCAG 2.4.3)', async () => {
		const screen = await render(Fab, { role: 'employer' });
		const fab = screen.getByRole('link', { name: m.shell_nav_create_job() }).element();
		const more = screen.getByRole('button', { name: m.shell_fab_more() }).element();
		// The menu button sits left of the FAB, so it comes first in the DOM too.
		expect(more.getBoundingClientRect().right).toBeLessThanOrEqual(
			fab.getBoundingClientRect().left
		);
		expect(more.compareDocumentPosition(fab) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('TC-UX-510 the menu hides with the FAB on its own target page', async () => {
		at('/employer/jobs/new');
		await render(Fab, { role: 'employer' });
		expect(document.querySelector('[data-testid="nav-fab-more"]')).toBeNull();
	});
});
