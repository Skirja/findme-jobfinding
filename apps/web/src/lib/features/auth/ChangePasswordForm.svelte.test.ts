import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';

// TC-AUTH-113 (U4, audit auth-comms-05 for the account page, design doc §B.15): changing the
// password uses the same password field as the auth pages (a show/hide toggle on every field)
// and the live FR-102 checklist under the new password instead of a static hint.

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: vi.fn(async () => {}),
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	refreshAll: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	snapshot: {}
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const { default: Host } = await import('#lib/features/notifications/WithTooltips.testing.svelte');
const { default: ChangePasswordForm } = await import('./ChangePasswordForm.svelte');
const { m } = await import('#lib/paraglide/messages.js');

describe('TC-AUTH-113 change password fields', () => {
	it('TC-AUTH-113 every password field has a show/hide toggle', async () => {
		render(Host, { props: { component: ChangePasswordForm, props: {} } });
		const toggles = page.getByRole('button', { name: m.auth_password_show() });
		await expect.poll(() => toggles.elements().length).toBe(3);
		const current = page.getByLabelText(m.auth_current_password(), { exact: true });
		await current.fill('Lama123!');
		await toggles.first().click();
		await expect.element(current).toHaveAttribute('type', 'text');
	});

	it('TC-AUTH-113 the new password shows the live FR-102 checklist', async () => {
		render(Host, { props: { component: ChangePasswordForm, props: {} } });
		const field = page.getByLabelText(m.auth_new_password(), { exact: true });
		await expect.element(page.getByText(m.auth_pw_rule_length())).toBeVisible();
		await field.fill('Abcdefgh1!');
		for (const id of ['length', 'upper', 'digit', 'symbol']) {
			await expect
				.poll(() => document.querySelector(`li[data-rule="${id}"]`)?.getAttribute('data-met'))
				.toBe('true');
		}
		await expect.element(page.getByText(m.auth_password_hint())).not.toBeInTheDocument();
	});
});
