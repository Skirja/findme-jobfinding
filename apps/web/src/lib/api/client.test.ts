import { describe, expect, it, vi } from 'vitest';
import { createApiClient, type AuthHooks } from './client';
import { ApiError } from './errors';

type Handler = (req: Request) => Response | Promise<Response>;

function json(status: number, body: unknown, headers: Record<string, string> = {}): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': 'application/json', ...headers }
	});
}

function setup(handler: Handler, auth: Partial<AuthHooks> = {}) {
	const calls: Request[] = [];
	const fetchMock = vi.fn(async (input: Request) => {
		calls.push(input.clone());
		return handler(input);
	});
	let token: string | null = auth.getAccessToken ? null : 'token-1';
	const hooks: AuthHooks = {
		getAccessToken: auth.getAccessToken ?? (() => token),
		refresh:
			auth.refresh ??
			(async () => {
				token = 'token-2';
				return true;
			}),
		ready: auth.ready,
		readsAsGuest: auth.readsAsGuest
	};
	const client = createApiClient({
		baseUrl: 'http://test.local/api/v1',
		fetch: fetchMock as unknown as typeof fetch,
		auth: hooks
	});
	// The F3 contract has no paths yet; probe an arbitrary path through the untyped surface.
	const get = (path: string) => client.GET(path as never);
	const post = (path: string, body: unknown) => client.POST(path as never, { body } as never);
	return { calls, fetchMock, hooks, get, post };
}

const envelope = (code: string, message = 'msg', errors?: unknown[]) => ({
	success: false,
	message,
	error: { code },
	...(errors ? { errors } : {})
});

describe('api client auth middleware', () => {
	it('attaches the in-memory access token as a Bearer header', async () => {
		const { calls, get } = setup(() => json(200, { success: true, data: { ok: true } }));
		const res = await get('/probe');
		expect(res.data).toEqual({ success: true, data: { ok: true } });
		expect(calls[0].headers.get('Authorization')).toBe('Bearer token-1');
	});

	it('sends no Authorization header when there is no token', async () => {
		const { calls, get } = setup(() => json(200, { success: true, data: null }), {
			getAccessToken: () => null
		});
		await get('/probe');
		expect(calls[0].headers.has('Authorization')).toBe(false);
	});

	it('refreshes once on 401 and retries the request with the new token', async () => {
		const { calls, get } = setup((req) =>
			req.headers.get('Authorization') === 'Bearer token-2'
				? json(200, { success: true, data: 'ok' })
				: json(401, envelope('TOKEN_EXPIRED'))
		);
		const res = await get('/probe');
		expect(res.data).toEqual({ success: true, data: 'ok' });
		expect(calls).toHaveLength(2);
		expect(calls[1].headers.get('Authorization')).toBe('Bearer token-2');
	});

	it('replays the request body on retry', async () => {
		const { calls, post } = setup((req) =>
			req.headers.get('Authorization') === 'Bearer token-2'
				? json(200, { success: true, data: null })
				: json(401, envelope('TOKEN_EXPIRED'))
		);
		await post('/probe', { a: 1 });
		expect(await calls[1].json()).toEqual({ a: 1 });
	});

	it('runs a single refresh for concurrent 401 responses (single flight)', async () => {
		let token = 'old';
		const refresh = vi.fn(async () => {
			await new Promise((r) => setTimeout(r, 10));
			token = 'new';
			return true;
		});
		const { get } = setup(
			(req) =>
				req.headers.get('Authorization') === 'Bearer new'
					? json(200, { success: true, data: null })
					: json(401, envelope('TOKEN_EXPIRED')),
			{ getAccessToken: () => token, refresh }
		);
		const results = await Promise.all([get('/a'), get('/b'), get('/c')]);
		expect(refresh).toHaveBeenCalledTimes(1);
		expect(results.every((r) => r.response.status === 200)).toBe(true);
	});

	it('retries at most once and then surfaces the 401 as ApiError', async () => {
		const { calls, get } = setup(() => json(401, envelope('TOKEN_EXPIRED', 'expired')));
		const err = await get('/probe').catch((e: unknown) => e);
		expect(err).toBeInstanceOf(ApiError);
		expect((err as ApiError).status).toBe(401);
		expect((err as ApiError).code).toBe('TOKEN_EXPIRED');
		expect(calls).toHaveLength(2);
	});

	it('does not retry when the refresh fails', async () => {
		const refresh = vi.fn(async () => false);
		const { calls, get } = setup(() => json(401, envelope('TOKEN_EXPIRED')), { refresh });
		const err = await get('/probe').catch((e: unknown) => e);
		expect(err).toBeInstanceOf(ApiError);
		expect(refresh).toHaveBeenCalledTimes(1);
		expect(calls).toHaveLength(1);
	});

	it('does not refresh or replay a 401 that is not TOKEN_EXPIRED (wrong credentials)', async () => {
		const refresh = vi.fn(async () => true);
		const { calls, post } = setup(() => json(401, envelope('UNAUTHORIZED', 'Wrong password')), {
			refresh
		});
		const err = (await post('/auth/login', { password: 'x' }).catch((e: unknown) => e)) as ApiError;
		expect(err.code).toBe('UNAUTHORIZED');
		expect(refresh).not.toHaveBeenCalled();
		expect(calls).toHaveLength(1);
	});

	it('does not refresh when the request carried no token (anonymous)', async () => {
		const refresh = vi.fn(async () => true);
		const { calls, get } = setup(() => json(401, envelope('TOKEN_EXPIRED')), {
			getAccessToken: () => null,
			refresh
		});
		await get('/probe').catch(() => undefined);
		expect(refresh).not.toHaveBeenCalled();
		expect(calls).toHaveLength(1);
	});

	it('waits for the session to be ready before sending, except bootstrap calls', async () => {
		let release!: () => void;
		const gate = new Promise<void>((r) => (release = r));
		let token: string | null = null;
		const { calls, get, post } = setup(() => json(200, { success: true, data: null }), {
			getAccessToken: () => token,
			ready: () => gate
		});
		const pendingCall = get('/jobs');
		await post('/auth/refresh', undefined);
		await get('/auth/me');
		await new Promise((r) => setTimeout(r, 5));
		expect(calls.map((c) => new URL(c.url).pathname)).toEqual([
			'/api/v1/auth/refresh',
			'/api/v1/auth/me'
		]);
		token = 'restored';
		release();
		await pendingCall;
		expect(calls[2].headers.get('Authorization')).toBe('Bearer restored');
	});

	it('never tries to refresh a 401 from /auth/refresh itself', async () => {
		const refresh = vi.fn(async () => true);
		const { calls, post } = setup(() => json(401, envelope('TOKEN_EXPIRED')), { refresh });
		await post('/auth/refresh', undefined).catch(() => undefined);
		expect(refresh).not.toHaveBeenCalled();
		expect(calls).toHaveLength(1);
	});
});

describe('api client error mapping', () => {
	it('maps a 422 envelope with field errors', async () => {
		const errors = [{ field: 'email', code: 'invalid_format', message: 'Invalid email' }];
		const { get } = setup(() =>
			json(422, envelope('VALIDATION_FAILED', 'Validation failed', errors))
		);
		const err = (await get('/probe').catch((e: unknown) => e)) as ApiError;
		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(422);
		expect(err.code).toBe('VALIDATION_FAILED');
		expect(err.message).toBe('Validation failed');
		expect(err.errors).toEqual(errors);
	});

	it('maps 429 with Retry-After seconds', async () => {
		const { get } = setup(() => json(429, envelope('RATE_LIMITED'), { 'Retry-After': '17' }));
		const err = (await get('/probe').catch((e: unknown) => e)) as ApiError;
		expect(err.status).toBe(429);
		expect(err.code).toBe('RATE_LIMITED');
		expect(err.retryAfter).toBe(17);
	});

	it('maps a gateway 429 without an envelope or Retry-After', async () => {
		const { get } = setup(() => new Response('Too Many Requests', { status: 429 }));
		const err = (await get('/probe').catch((e: unknown) => e)) as ApiError;
		expect(err.status).toBe(429);
		expect(err.code).toBe('RATE_LIMITED');
		expect(err.retryAfter).toBeNull();
		expect(err.errors).toEqual([]);
	});

	it('maps a non-envelope 5xx to an UNKNOWN error', async () => {
		const { get } = setup(() => new Response('<html>bad gateway</html>', { status: 502 }));
		const err = (await get('/probe').catch((e: unknown) => e)) as ApiError;
		expect(err.status).toBe(502);
		expect(err.code).toBe('UNKNOWN');
	});

	it('maps a network failure to a NETWORK_ERROR with status 0', async () => {
		const { get } = setup(() => {
			throw new TypeError('Failed to fetch');
		});
		const err = (await get('/probe').catch((e: unknown) => e)) as ApiError;
		expect(err).toBeInstanceOf(ApiError);
		expect(err.status).toBe(0);
		expect(err.code).toBe('NETWORK_ERROR');
	});
});

// TC-NFR-807 (U3, NFR-107): on a device with no session hint the anonymous-safe reads of the
// public funnel go out at once, without a token, instead of waiting for `/auth/refresh` and
// `/auth/me`; everything else, and every read on a hinted device, still waits.
describe('TC-NFR-807 guest reads skip the bootstrap', () => {
	function gated(readsAsGuest: () => boolean) {
		const gate = new Promise<void>(() => undefined);
		const ready = vi.fn(() => gate);
		const ctx = setup(() => json(200, { success: true, data: null }), {
			getAccessToken: () => null,
			ready,
			readsAsGuest
		});
		const sent = async () => {
			await new Promise((r) => setTimeout(r, 5));
			return ctx.calls.map((c) => `${c.method} ${decodeURIComponent(new URL(c.url).pathname)}`);
		};
		return { ...ctx, ready, sent };
	}

	it('TC-NFR-807 public reads go out at once, without a token, when no session is expected', async () => {
		const { get, calls, sent } = gated(() => true);
		await Promise.all([
			get('/jobs'),
			get('/public/jobs/{slug}'),
			get('/categories'),
			get('/organizations/by-slug/{slug}')
		]);
		expect(await sent()).toEqual([
			'GET /api/v1/jobs',
			'GET /api/v1/public/jobs/{slug}',
			'GET /api/v1/categories',
			'GET /api/v1/organizations/by-slug/{slug}'
		]);
		expect(calls.every((c) => !c.headers.has('Authorization'))).toBe(true);
	});

	it('TC-NFR-807 protected reads and every write keep waiting for the bootstrap', async () => {
		const { get, post, sent } = gated(() => true);
		void get('/organizations/me');
		void get('/saved/jobs');
		void post('/jobs', {});
		expect(await sent()).toEqual([]);
	});

	it('TC-NFR-807 on a device that expects a session, public reads wait too', async () => {
		const { get, sent } = gated(() => false);
		void get('/jobs');
		void get('/public/jobs/{slug}');
		expect(await sent()).toEqual([]);
	});
});
