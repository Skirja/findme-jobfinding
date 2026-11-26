import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { AuthSession } from './queries';

// TC-AUTH-119 (U4, audit auth-comms-17, T4, T15): every other device has its own "Keluarkan"
// button whose accessible name says which device it signs out, so the buttons are no longer
// identical; signing one device out asks first and names the device (ConfirmAction), and only
// the confirmed device is revoked. TC-AUTH-120: revoke-all still asks and names the devices.

vi.mock('svelte-sonner', () => ({
	toast: Object.assign(
		vi.fn(() => 'toast'),
		{ success: vi.fn(), error: vi.fn(), dismiss: vi.fn() }
	)
}));

const CHROME =
	'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0 Safari/537.36';
const FIREFOX = 'Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0';

function session(id: string, ua: string, current = false): AuthSession {
	return {
		id,
		user_agent: ua,
		ip_address: null,
		current,
		created_at: '2026-11-20T08:00:00Z',
		last_used_at: '2026-11-25T08:00:00Z'
	} as AuthSession;
}

const revoke = vi.hoisted(() => ({
	mutateAsync: vi.fn<(id: string) => Promise<void>>(async () => {}),
	isPending: false
}));
const revokeAll = vi.hoisted(() => ({ mutateAsync: vi.fn(async () => 2), isPending: false }));
const ALL = [
	session('s-this', CHROME, true),
	session('s-chrome', CHROME),
	session('s-firefox', FIREFOX)
];
const store = $state({ sessions: ALL });
vi.mock('./queries', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createSessionsQuery: () => ({
		get data() {
			return store.sessions;
		},
		isPending: false,
		isError: false,
		refetch: vi.fn()
	}),
	createRevokeSession: () => revoke,
	createRevokeAllSessions: () => revokeAll
}));

const { default: SessionList } = await import('./SessionList.svelte');
const { deviceLabel } = await import('./queries');
const { m } = await import('#lib/paraglide/messages.js');

beforeEach(async () => {
	await page.viewport(1024, 768);
	revoke.mutateAsync.mockClear();
	revokeAll.mutateAsync.mockClear();
	store.sessions = ALL;
});

describe('TC-AUTH-119 per-device sign-out', () => {
	it('TC-AUTH-119 each other device has a revoke button named after it', async () => {
		render(SessionList);
		const buttons = page.getByRole('button', { name: new RegExp(`^${m.auth_session_revoke()} `) });
		await expect.poll(() => buttons.elements().length).toBe(3);
		const names = buttons.elements().map((b) => b.getAttribute('aria-label') ?? b.textContent);
		const perDevice = names.filter((n) => n !== m.auth_sessions_revoke_all());
		expect(perDevice).toHaveLength(2);
		expect(new Set(perDevice).size).toBe(2);
		expect(perDevice.some((n) => n?.includes(deviceLabel(FIREFOX)!))).toBe(true);
		expect(perDevice.some((n) => n?.includes(deviceLabel(CHROME)!))).toBe(true);
		// The visible text stays the short verb (label in name, WCAG 2.5.3).
		for (const b of buttons.elements()) {
			if (b.textContent?.trim() === m.auth_sessions_revoke_all()) continue;
			expect(b.textContent?.trim()).toBe(m.auth_session_revoke());
		}
	});

	it('TC-AUTH-119 revoking a device asks first, naming it, and revokes only that one', async () => {
		render(SessionList);
		const firefox = deviceLabel(FIREFOX)!;
		await page
			.getByRole('button', { name: new RegExp(`^${m.auth_session_revoke()} ${firefox}`) })
			.click();
		const dialog = page.getByRole('dialog');
		await expect.element(dialog).toBeVisible();
		await expect.element(dialog.getByText(firefox, { exact: true })).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: m.common_cancel() })).toHaveFocus();
		expect(revoke.mutateAsync).not.toHaveBeenCalled();

		await dialog.getByRole('button', { name: m.auth_session_revoke(), exact: true }).click();
		await expect.poll(() => revoke.mutateAsync.mock.calls.length).toBe(1);
		expect(revoke.mutateAsync.mock.calls[0]).toEqual(['s-firefox']);
	});

	it('TC-AUTH-120 revoke-all asks first and lists the other devices', async () => {
		render(SessionList);
		await page.getByRole('button', { name: m.auth_sessions_revoke_all() }).click();
		const dialog = page.getByRole('dialog');
		await expect.element(dialog.getByText(m.auth_sessions_confirm_title())).toBeVisible();
		await expect
			.element(dialog.getByText(`${deviceLabel(CHROME)}, ${deviceLabel(FIREFOX)}`))
			.toBeVisible();
		await dialog.getByRole('button', { name: m.auth_sessions_revoke_all() }).click();
		await expect.poll(() => revokeAll.mutateAsync.mock.calls.length).toBe(1);
	});
});

// U4 (a11y review): the "Keluarkan" button goes away with its device, so focus moves on to
// the next device's button, and to the "no other devices" note once none is left.
describe('TC-AUTH-119 focus after signing a device out', () => {
	function drop(id: string) {
		store.sessions = store.sessions.filter((s) => s.id !== id);
	}

	it('TC-AUTH-119 focus moves to the remaining device, then to the empty note', async () => {
		revoke.mutateAsync.mockImplementation(async (id: string) => drop(id));
		render(SessionList);
		const firefox = deviceLabel(FIREFOX)!;
		const chrome = deviceLabel(CHROME)!;
		await page
			.getByRole('button', { name: new RegExp(`^${m.auth_session_revoke()} ${firefox}`) })
			.click();
		await page
			.getByRole('dialog')
			.getByRole('button', { name: m.auth_session_revoke(), exact: true })
			.click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		await expect
			.element(
				page.getByRole('button', { name: new RegExp(`^${m.auth_session_revoke()} ${chrome}`) })
			)
			.toHaveFocus();

		await page
			.getByRole('button', { name: new RegExp(`^${m.auth_session_revoke()} ${chrome}`) })
			.click();
		await page
			.getByRole('dialog')
			.getByRole('button', { name: m.auth_session_revoke(), exact: true })
			.click();
		await expect.element(page.getByText(m.auth_sessions_empty())).toHaveFocus();
		revoke.mutateAsync.mockReset();
		revoke.mutateAsync.mockImplementation(async () => {});
	});

	it('TC-AUTH-120 after revoke-all focus moves to the empty note', async () => {
		revokeAll.mutateAsync.mockImplementationOnce(async () => {
			store.sessions = store.sessions.filter((s) => s.current);
			return 2;
		});
		render(SessionList);
		await page.getByRole('button', { name: m.auth_sessions_revoke_all() }).click();
		await page
			.getByRole('dialog')
			.getByRole('button', { name: m.auth_sessions_revoke_all() })
			.click();
		await expect.element(page.getByText(m.auth_sessions_empty())).toHaveFocus();
	});
});
