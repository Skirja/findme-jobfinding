import { describe, expect, it, vi } from 'vitest';
import { Session, anonymousGateway, type AuthGateway, type SessionUser } from './session.svelte';

const seeker: SessionUser = {
	id: '0192f0a0-0000-7000-8000-000000000001',
	email: 'seeker@example.test',
	role: 'seeker',
	email_verified: true
};

function gateway(overrides: Partial<AuthGateway> = {}): AuthGateway {
	return {
		refresh: vi.fn(async () => ({ accessToken: 'at-1' })),
		me: vi.fn(async () => seeker),
		logout: vi.fn(async () => undefined),
		...overrides
	};
}

describe('session store', () => {
	it('starts in the loading state', () => {
		const s = new Session(gateway());
		expect(s.status).toBe('loading');
		expect(s.user).toBeNull();
	});

	it('bootstraps through refresh then me', async () => {
		const g = gateway();
		const s = new Session(g);
		await s.bootstrap();
		expect(g.refresh).toHaveBeenCalledTimes(1);
		expect(g.me).toHaveBeenCalledWith('at-1');
		expect(s.status).toBe('authenticated');
		expect(s.user).toEqual(seeker);
		expect(s.role).toBe('seeker');
		expect(s.accessToken).toBe('at-1');
	});

	it('runs the bootstrap only once for concurrent callers', async () => {
		const g = gateway();
		const s = new Session(g);
		await Promise.all([s.bootstrap(), s.bootstrap(), s.bootstrap()]);
		expect(g.refresh).toHaveBeenCalledTimes(1);
	});

	it('becomes anonymous when refresh has no session', async () => {
		const s = new Session(gateway({ refresh: vi.fn(async () => null) }));
		await s.bootstrap();
		expect(s.status).toBe('anonymous');
		expect(s.user).toBeNull();
		expect(s.accessToken).toBeNull();
	});

	it('becomes anonymous when the bootstrap request fails', async () => {
		const s = new Session(
			gateway({
				refresh: vi.fn(async () => {
					throw new Error('network');
				})
			})
		);
		await s.bootstrap();
		expect(s.status).toBe('anonymous');
	});

	it('the F3 anonymous gateway always yields an anonymous session', async () => {
		const s = new Session(anonymousGateway);
		await s.bootstrap();
		expect(s.status).toBe('anonymous');
		expect(await s.refresh()).toBe(false);
	});

	it('refresh() rotates the in-memory token and reports success', async () => {
		let n = 0;
		const s = new Session(gateway({ refresh: vi.fn(async () => ({ accessToken: `at-${++n}` })) }));
		await s.bootstrap();
		expect(await s.refresh()).toBe(true);
		expect(s.accessToken).toBe('at-2');
	});

	it('refresh() failure clears the session', async () => {
		const refresh = vi
			.fn<AuthGateway['refresh']>()
			.mockResolvedValueOnce({ accessToken: 'at-1' })
			.mockResolvedValueOnce(null);
		const s = new Session(gateway({ refresh }));
		await s.bootstrap();
		expect(await s.refresh()).toBe(false);
		expect(s.status).toBe('anonymous');
		expect(s.accessToken).toBeNull();
	});

	it('logout() revokes server-side and clears local state even if the call fails', async () => {
		const logout = vi.fn(async () => {
			throw new Error('offline');
		});
		const s = new Session(gateway({ logout }));
		await s.bootstrap();
		await s.logout();
		expect(logout).toHaveBeenCalledWith('at-1');
		expect(s.status).toBe('anonymous');
		expect(s.user).toBeNull();
		expect(s.accessToken).toBeNull();
	});

	it('shares one /auth/refresh between the bootstrap and a client refresh', async () => {
		let resolve!: (v: { accessToken: string }) => void;
		const refresh = vi.fn(() => new Promise<{ accessToken: string }>((r) => (resolve = r)));
		const s = new Session(gateway({ refresh }));
		const boot = s.bootstrap();
		const rotated = s.refresh();
		resolve({ accessToken: 'at-1' });
		await Promise.all([boot, rotated]);
		expect(refresh).toHaveBeenCalledTimes(1);
		expect(s.status).toBe('authenticated');
		expect(s.accessToken).toBe('at-1');
	});

	it('ready() resolves after the bootstrap', async () => {
		const s = new Session(gateway());
		await s.ready();
		expect(s.status).toBe('authenticated');
	});

	it('logout() during the bootstrap waits for it and still revokes the session', async () => {
		const logout = vi.fn(async () => undefined);
		const s = new Session(gateway({ logout }));
		void s.bootstrap();
		await s.logout();
		expect(logout).toHaveBeenCalledWith('at-1');
		expect(s.status).toBe('anonymous');
	});

	it('logout() without a token in memory refreshes once to revoke the cookie session', async () => {
		const logout = vi.fn(async () => undefined);
		const me = vi.fn<AuthGateway['me']>().mockRejectedValueOnce(new Error('network'));
		let n = 0;
		const refresh = vi.fn(async () => ({ accessToken: `at-${++n}` }));
		const s = new Session(gateway({ logout, me, refresh }));
		await s.bootstrap();
		expect(s.status).toBe('anonymous');
		await s.logout();
		expect(logout).toHaveBeenCalledWith('at-2');
		expect(s.accessToken).toBeNull();
	});

	it('a refresh that resolves after logout does not revive the session', async () => {
		let resolve!: (v: { accessToken: string }) => void;
		const refresh = vi
			.fn<AuthGateway['refresh']>()
			.mockResolvedValueOnce({ accessToken: 'at-1' })
			.mockImplementationOnce(() => new Promise((r) => (resolve = r)));
		const s = new Session(gateway({ refresh }));
		await s.bootstrap();
		const late = s.refresh();
		await s.logout();
		resolve({ accessToken: 'at-late' });
		expect(await late).toBe(false);
		expect(s.accessToken).toBeNull();
		expect(s.status).toBe('anonymous');
	});

	it('hasRole() checks the current role', async () => {
		const s = new Session(gateway());
		expect(s.hasRole('seeker')).toBe(false);
		await s.bootstrap();
		expect(s.hasRole('seeker')).toBe(true);
		expect(s.hasRole('employer', 'admin')).toBe(false);
		expect(s.hasRole('employer', 'seeker')).toBe(true);
	});
});
