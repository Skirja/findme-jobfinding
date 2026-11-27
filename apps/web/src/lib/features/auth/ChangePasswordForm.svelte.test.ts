import { beforeEach, describe, expect, it, vi } from 'vitest';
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
// Like SvelteKit's applyAction: a success or failure result becomes `page.form`, which is how
// Superforms learns the outcome of a submit.
vi.mock('$app/forms', async (importOriginal) => ({
	...(await importOriginal<object>()),
	applyAction: async (result: { type: string; status?: number; data?: unknown }) => {
		const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
		if (result.type !== 'success' && result.type !== 'failure') return;
		Object.assign(fakePage, {
			form: Object.freeze(result.data ?? null),
			status: result.status ?? 200
		});
	}
}));
const post = vi.hoisted(() => vi.fn());
vi.mock('#lib/api/index.js', async (importOriginal) => {
	const actual = await importOriginal<typeof import('#lib/api/index.js')>();
	return { ...actual, api: { ...actual.api, POST: post } };
});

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

// TC-AUTH-113 (U7, auth-comms-03): a field error of the server is shown translated under its
// field; the server's English text never reaches the page.
describe('TC-AUTH-113 change password server errors', () => {
	beforeEach(() => post.mockReset());

	it('TC-AUTH-113 new_password/too_weak shows the translated message, not the server text', async () => {
		const { ApiError } = await import('#lib/api/errors.js');
		post.mockRejectedValueOnce(
			new ApiError({
				status: 422,
				code: 'VALIDATION_FAILED',
				message: 'validation failed',
				errors: [
					{ field: 'new_password', code: 'too_weak', message: 'password does not meet the policy' }
				]
			})
		);
		render(Host, { props: { component: ChangePasswordForm, props: {} } });
		await page.getByLabelText(m.auth_current_password(), { exact: true }).fill('Lama123!x');
		await page.getByLabelText(m.auth_new_password(), { exact: true }).fill('Abcdefgh1!');
		await page.getByLabelText(m.auth_confirm_password(), { exact: true }).fill('Abcdefgh1!');
		await page.getByRole('button', { name: m.auth_change_password_submit() }).click();
		await expect.poll(() => post.mock.calls.length).toBe(1);
		await expect.element(page.getByText(m.auth_err_password_weak())).toBeVisible();
		expect(document.body.textContent).not.toContain('password does not meet the policy');
	});

	it('TC-AUTH-113 an unknown field code shows a translated message, not the server text', async () => {
		const { ApiError } = await import('#lib/api/errors.js');
		post.mockRejectedValueOnce(
			new ApiError({
				status: 422,
				code: 'VALIDATION_FAILED',
				message: 'validation failed',
				errors: [{ field: 'current_password', code: 'odd', message: 'current password is odd' }]
			})
		);
		render(Host, { props: { component: ChangePasswordForm, props: {} } });
		await page.getByLabelText(m.auth_current_password(), { exact: true }).fill('Lama123!x');
		await page.getByLabelText(m.auth_new_password(), { exact: true }).fill('Abcdefgh1!');
		await page.getByLabelText(m.auth_confirm_password(), { exact: true }).fill('Abcdefgh1!');
		await page.getByRole('button', { name: m.auth_change_password_submit() }).click();
		await expect.poll(() => post.mock.calls.length).toBe(1);
		await expect.poll(() => document.body.textContent?.includes(m.auth_err_generic())).toBe(true);
		expect(document.body.textContent).not.toContain('current password is odd');
	});
});
