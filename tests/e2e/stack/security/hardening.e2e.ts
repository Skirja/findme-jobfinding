import { execFileSync, spawnSync } from 'node:child_process';
import { request as httpRequest } from 'node:http';
import { test as base, expect, type APIResponse } from '@playwright/test';
import { bearer, errorCode, patient, registerSeeker, retry429, stamp } from './api';

// Q2 security gate (ADR-0034): rate limits (NFR-210), response headers and same-origin only
// (NFR-208, NFR-212), the body limit, and no secret in any log (NFR-214, LOG-03).

// Only the gateway's per-IP 429 is waited out here: the service limits are what these tests
// observe, so their `429 RATE_LIMITED` must reach the assertions.
const test = base.extend({
	request: async ({ request }, use) => {
		await use(patient(request, true));
	}
});

test('TC-SEC-210 a per-user operation limit answers 429 with Retry-After and spares others', async ({
	request
}) => {
	test.setTimeout(120_000);
	const a = await registerSeeker(request, 'limit-a');
	const b = await registerSeeker(request, 'limit-b');
	const ticket = (token: string) =>
		request.post('/api/v1/users/student-affiliations/evidence/uploads', {
			headers: bearer(token),
			data: { content_type: 'application/pdf', content_length: 1000, file_name: 'ktm.pdf' }
		});
	// x-rate-limit {per: user, limit: 20, window: 60}
	for (let i = 0; i < 20; i++) {
		const res = await ticket(a.token);
		expect(res.status(), `request ${i + 1}`).toBe(201);
	}
	const limited = await ticket(a.token);
	expect(limited.status()).toBe(429);
	expect(Number(limited.headers()['retry-after'])).toBeGreaterThan(0);
	expect(await errorCode(limited)).toBe('RATE_LIMITED');
	expect((await ticket(b.token)).status(), 'another user keeps its own bucket').toBe(201);
});

test('TC-SEC-210 every authenticated user has a default limit of 100 requests per minute', async ({
	request
}) => {
	test.setTimeout(180_000);
	const s = await registerSeeker(request, 'limit-default');
	// The profile reads registerSeeker sent already count against this user's default bucket
	// at the User service (sliding minute, ratelimit.Default).
	const used = s.profileReads ?? 0;
	expect(used).toBeGreaterThan(0);
	const limit = 100;
	let first429 = 0;
	for (let i = 1; i <= limit + 1 && first429 === 0; i++) {
		const get = () => request.get('/api/v1/users/profile/educations', { headers: bearer(s) });
		let res = await get();
		// The gateway's coarse per-IP limit (burst 100) answers without the envelope and never
		// reaches the service: wait it out and repeat the same request, a bounded number of times.
		for (let wait = 0; wait < 30 && res.status() === 429 && (await errorCode(res)) === ''; wait++) {
			await new Promise((r) => setTimeout(r, 1000));
			res = await get();
		}
		if (res.status() === 429) {
			expect(await errorCode(res), `request ${i}: 429 still from the gateway`).toBe('RATE_LIMITED');
			expect(Number(res.headers()['retry-after'])).toBeGreaterThan(0);
			first429 = i;
			break;
		}
		expect(res.status(), `request ${i}`).toBe(200);
	}
	// The remainder of the 100 requests passes and a later one within the minute is refused.
	// (Only the lower bound is exact: a gateway wait may let early requests leave the window.)
	expect(first429, `a 429 within ${limit + 1} requests`).toBeGreaterThan(0);
	expect(first429, `first 429 after ${used} profile reads`).toBeGreaterThanOrEqual(
		limit + 1 - used
	);
});

test('TC-SEC-208 API and page responses carry the security headers', async ({ request }) => {
	const api = await request.get('/api/v1/payment/plans');
	expect(api.status()).toBe(200);
	const h = api.headers();
	expect(h['content-security-policy']).toContain("default-src 'none'");
	expect(h['content-security-policy']).toContain("frame-ancestors 'none'");
	expect(h['x-content-type-options']).toBe('nosniff');
	expect(h['x-frame-options']).toBe('DENY');
	expect(h['referrer-policy']).toBe('strict-origin-when-cross-origin');
	expect(h['permissions-policy']).toContain('geolocation=()');
	expect(h['server'] ?? '').toBe('');
	expect(h['x-powered-by'] ?? '').toBe('');

	const page = await request.get('/about');
	expect(page.status()).toBe(200);
	const p = page.headers();
	expect(p['content-security-policy']).toContain("frame-ancestors 'none'");
	expect(p['x-frame-options']).toBe('DENY');
	expect(p['x-content-type-options']).toBe('nosniff');
	expect(p['permissions-policy']).toContain('camera=(self)');
	const html = await page.text();
	expect(html).toMatch(
		/<meta http-equiv="content-security-policy" content="[^"]*script-src 'self'/
	);

	// An SPA route is served the adapter-static fallback, which must carry the same page policy.
	const spa = await request.get('/login');
	expect(spa.status()).toBe(200);
	expect(spa.headers()['content-security-policy']).toContain("frame-ancestors 'none'");
	expect(await spa.text()).toMatch(
		/<meta http-equiv="content-security-policy" content="[^"]*script-src 'self'/
	);
});

test('TC-SEC-212 no cross-origin access is granted to the API', async ({ request }) => {
	const evil = 'https://evil.example';
	const preflight = await request.fetch('/api/v1/auth/me', {
		method: 'OPTIONS',
		headers: {
			Origin: evil,
			'Access-Control-Request-Method': 'GET',
			'Access-Control-Request-Headers': 'authorization'
		}
	});
	expect(preflight.headers()['access-control-allow-origin']).toBeUndefined();
	const refresh = await request.post('/api/v1/auth/refresh', { headers: { Origin: evil } });
	expect(refresh.headers()['access-control-allow-origin']).toBeUndefined();
	expect(refresh.headers()['access-control-allow-credentials']).toBeUndefined();
});

/**
 * Sends `body` with node:http and settles on the response status as soon as it arrives. The
 * gateway answers 413 before the upload ends and closes the connection; Playwright's request
 * client (Node 26) can then wait forever for a body it may no longer send (U7 leftover). Here an
 * early answer wins, and the write error that follows it (EPIPE, ECONNRESET) is ignored once a
 * status is in. A 429 of the gateway's per-IP limit is waited out like `patient` does.
 *
 * The body waits for `100 Continue` (`Expect: 100-continue`, as curl sends for a large body):
 * written in one go, the whole megabyte sat in the socket while the gateway answered 413 and
 * closed, and through the Docker Desktop port forward about one request in four then saw no
 * response at all (11 of 40 in a loop, against 40 of 40 with the expectation). The gateway
 * answers the expectation with 413 at once; a server that ignores it gets the body after 1 s
 * (RFC 9110 §10.1.1). The status asserted is unchanged.
 */
async function sendRaw(
	url: string,
	method: string,
	headers: Record<string, string>,
	body: Buffer
): Promise<number> {
	for (let attempt = 0; ; attempt++) {
		const { status, retryAfter } = await new Promise<{ status: number; retryAfter: number }>(
			(resolve, reject) => {
				let answered = false;
				const req = httpRequest(
					url,
					{
						method,
						headers: { ...headers, 'Content-Length': String(body.length), Expect: '100-continue' }
					},
					(res) => {
						answered = true;
						req.removeAllListeners('continue');
						res.resume();
						resolve({
							status: res.statusCode ?? 0,
							retryAfter: Number(res.headers['retry-after'] ?? '5')
						});
						req.destroy();
					}
				);
				req.setTimeout(30_000, () => req.destroy(new Error('no response within 30 s')));
				req.on('error', (err) => {
					if (!answered) reject(err);
				});
				let sent = false;
				const send = () => {
					if (sent || answered) return;
					sent = true;
					req.end(body);
				};
				req.on('continue', send);
				setTimeout(send, 1_000);
			}
		);
		if (status !== 429 || attempt >= 8) return status;
		const wait = (Number.isFinite(retryAfter) ? retryAfter : 5) * 1000 + 250;
		await new Promise((r) => setTimeout(r, wait));
	}
}

test('TC-SEC-206 a JSON body over 1 MiB is refused before it is parsed', async ({
	request,
	baseURL
}) => {
	const s = await registerSeeker(request, 'body');
	const status = await sendRaw(
		new URL('/api/v1/users/profile', baseURL).href,
		'PATCH',
		{ ...bearer(s), 'Content-Type': 'application/json' },
		Buffer.from(JSON.stringify({ headline: 'x'.repeat(1024 * 1024 + 10) }))
	);
	expect(status).toBe(413);
});

/** Names of the running FINDME containers (compose project `findme`). */
function containers(): string[] {
	const out = execFileSync('docker', ['ps', '--format', '{{.Names}}'], { encoding: 'utf8' });
	return out
		.split(/\r?\n/)
		.filter((n) => n.startsWith(process.env.E2E_CONTAINER_PREFIX ?? 'findme-'));
}

test('TC-SEC-214 secrets sent to the stack never reach a log', async ({ request }) => {
	test.setTimeout(180_000);
	// `docker logs --since` filters on the Docker VM clock, which can lag the host clock (Docker
	// Desktop on WSL2 after sleep). The canary is unique to this run, so a wide window costs only
	// log volume and never hides the canary's lines.
	const since = new Date(Date.now() - 15 * 60_000).toISOString();
	const canary = `Q2canary${stamp()}`;
	// Every canary request must reach its handler: a service 429 (Auth's per-IP login limit, for
	// one) is waited out, and a request a limiter still refuses fails the test instead of passing
	// it with nothing logged.
	const sent: { what: string; status: number }[] = [];
	const send = async (what: string, call: () => Promise<APIResponse>) => {
		sent.push({ what, status: (await retry429(call)).status() });
	};
	// A password, a bearer token, a refresh cookie, one-time tokens in query strings, an OAuth
	// code and state, a webhook token and a WebSocket ticket.
	await send('login', () =>
		request.post('/api/v1/auth/login', {
			data: { email: `${canary}@example.test`, password: `Pw-${canary}-9!` }
		})
	);
	await send('bearer', () =>
		request.get('/api/v1/auth/me', { headers: { Authorization: `Bearer ${canary}` } })
	);
	await send('refresh cookie', () =>
		request.post('/api/v1/auth/refresh', { headers: { Cookie: `__Host-findme_rt=${canary}` } })
	);
	await send('verify-email token', () => request.get(`/verify-email?token=${canary}`));
	await send('reset-password token', () => request.get(`/reset-password?token=${canary}`));
	await send('oauth code and state', () =>
		request.get(`/api/v1/auth/oauth/google/callback?code=${canary}&state=${canary}`, {
			maxRedirects: 0
		})
	);
	await send('webhook token', () =>
		request.post('/webhooks/xendit', {
			headers: { 'x-callback-token': canary, 'webhook-id': canary },
			data: {}
		})
	);
	await send('websocket ticket', () => request.get(`/ws?ticket=${canary}`));
	for (const { what, status } of sent) {
		expect(status, `${what}: the canary request must reach its handler`).not.toBe(429);
		expect(status, `${what}: the canary request must reach its handler`).toBeLessThan(500);
	}
	await new Promise((r) => setTimeout(r, 2000));

	const names = containers();
	expect(names.length, 'running FINDME containers').toBeGreaterThan(0);
	const leaks: string[] = [];
	for (const name of names) {
		// docker logs replays the container's stdout and stderr on its own two streams.
		const out = spawnSync('docker', ['logs', '--since', since, name], {
			encoding: 'utf8',
			maxBuffer: 256 * 1024 * 1024
		});
		expect(out.status, `docker logs ${name}`).toBe(0);
		const all = `${out.stdout}${out.stderr}`;
		if (all.includes(canary)) leaks.push(name);
	}
	expect(leaks).toEqual([]);
});
