import { describe, expect, it } from 'vitest';
import { createHttpGateway } from './gateway';

type Call = { url: string; method: string; auth: string | null };

function server(routes: Record<string, () => Response>) {
	const calls: Call[] = [];
	const fetch = async (input: RequestInfo | URL) => {
		const req = input as Request;
		calls.push({
			url: new URL(req.url).pathname,
			method: req.method,
			auth: req.headers.get('Authorization')
		});
		const route = routes[`${req.method} ${new URL(req.url).pathname}`];
		return route ? route() : new Response('{}', { status: 404 });
	};
	return { calls, fetch: fetch as typeof globalThis.fetch };
}

const json = (status: number, body: unknown) =>
	new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

const user = {
	id: 'u1',
	email: 'a@b.co',
	role: 'seeker',
	email_verified: false,
	last_login_at: null,
	created_at: '2026-11-09T00:00:00Z'
};

// TC-AUTH-116 (web): the session bootstraps through refresh, then /auth/me
// with that token; a 401 refresh means anonymous.
describe('http gateway', () => {
	it('refreshes, reads me with the new token and logs out', async () => {
		const s = server({
			'POST /api/v1/auth/refresh': () =>
				json(200, { success: true, data: { access_token: 'at-1' } }),
			'GET /api/v1/auth/me': () => json(200, { success: true, data: user }),
			'POST /api/v1/auth/logout': () => json(200, { success: true, message: 'ok' })
		});
		const g = createHttpGateway({ baseUrl: 'http://findme.test/api/v1', fetch: s.fetch });
		expect(await g.refresh()).toEqual({ accessToken: 'at-1' });
		expect(await g.me('at-1')).toEqual({
			id: 'u1',
			email: 'a@b.co',
			role: 'seeker',
			email_verified: false
		});
		await g.logout('at-1');
		expect(s.calls.map((c) => [c.method, c.url, c.auth])).toEqual([
			['POST', '/api/v1/auth/refresh', null],
			['GET', '/api/v1/auth/me', 'Bearer at-1'],
			['POST', '/api/v1/auth/logout', 'Bearer at-1']
		]);
	});

	it('treats a 401 refresh as no session', async () => {
		const s = server({
			'POST /api/v1/auth/refresh': () =>
				json(401, { success: false, message: 'no', error: { code: 'UNAUTHORIZED' } })
		});
		const g = createHttpGateway({ baseUrl: 'http://findme.test/api/v1', fetch: s.fetch });
		expect(await g.refresh()).toBeNull();
	});

	// TC-AUTH-107 (web): a refresh that raced another tab is retried, not treated as logout.
	it('retries a refresh answered with 409 REFRESH_IN_PROGRESS', async () => {
		let n = 0;
		const s = server({
			'POST /api/v1/auth/refresh': () =>
				++n === 1
					? json(409, { success: false, message: 'retry', error: { code: 'REFRESH_IN_PROGRESS' } })
					: json(200, { success: true, data: { access_token: 'at-2' } })
		});
		const g = createHttpGateway({
			baseUrl: 'http://findme.test/api/v1',
			fetch: s.fetch,
			retryDelayMs: 1
		});
		expect(await g.refresh()).toEqual({ accessToken: 'at-2' });
		expect(n).toBe(2);
	});

	it('fails on other refresh errors', async () => {
		const s = server({
			'POST /api/v1/auth/refresh': () =>
				json(500, { success: false, message: 'x', error: { code: 'INTERNAL_ERROR' } })
		});
		const g = createHttpGateway({ baseUrl: 'http://findme.test/api/v1', fetch: s.fetch });
		await expect(g.refresh()).rejects.toThrow();
	});
});
