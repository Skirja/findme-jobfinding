import { expect, type APIResponse, type PlaywrightWorkerArgs } from '@playwright/test';
import {
	ACCOUNTS,
	bearer,
	errorCode,
	login,
	PASSWORD,
	refreshCookieOf,
	registerSeeker,
	retry429,
	stamp,
	test
} from './api';

// Q2 security gate (ADR-0034): replays. A consumed refresh token, a used WebSocket ticket and
// a delivered webhook must never act twice (NFR-203, NFR-204, NFR-215, ASVS V7/V10).

const BASE = process.env.E2E_STACK_URL ?? 'http://localhost:8080';
const CALLBACK_TOKEN = process.env.E2E_XENDIT_CALLBACK_TOKEN ?? 'dev-xendit-callback-token';

/** POST /auth/refresh with exactly this cookie, from a context with no cookie jar of its own. */
async function refreshWith(
	playwright: PlaywrightWorkerArgs['playwright'],
	cookie: string
): Promise<{ status: number; code: string; cookie: string; token: string }> {
	const ctx = await playwright.request.newContext({ baseURL: BASE });
	try {
		const res = await ctx.post('/api/v1/auth/refresh', { headers: { Cookie: cookie } });
		const body = res.ok()
			? ((await res.json()) as { data: { access_token: string } })
			: { data: { access_token: '' } };
		return {
			status: res.status(),
			code: res.ok() ? '' : await errorCode(res),
			cookie: refreshCookieOf(res),
			token: body.data.access_token
		};
	} finally {
		await ctx.dispose();
	}
}

test('TC-SEC-203 a replayed refresh token revokes its whole session family', async ({
	request,
	playwright
}) => {
	test.setTimeout(120_000);
	const s = await registerSeeker(request, 'refresh');
	expect(s.refreshCookie).toMatch(/^__Host-findme_rt=.+/);

	const first = await refreshWith(playwright, s.refreshCookie);
	expect(first.status).toBe(200);
	// Rotation sets a new refresh cookie: without it the successor check below proves nothing.
	expect(first.cookie).toMatch(/^__Host-findme_rt=.+/);
	expect(first.cookie).not.toBe(s.refreshCookie);
	expect(first.token).toBeTruthy();

	// Within 10 s of its rotation the old token is a concurrent tab: refused, nothing revoked.
	const race = await refreshWith(playwright, s.refreshCookie);
	expect(race).toMatchObject({ status: 409, code: 'REFRESH_IN_PROGRESS' });

	// After the grace window the same token is a replay: refused and the family is revoked.
	await new Promise((r) => setTimeout(r, 11_000));
	const replay = await refreshWith(playwright, s.refreshCookie);
	expect(replay.status).toBe(401);
	const successor = await refreshWith(playwright, first.cookie);
	expect(successor.status, 'the successor token dies with its family').toBe(401);
	const me = await request.get('/api/v1/auth/me', { headers: bearer(first.token) });
	expect(me.status(), 'the access token of the revoked session').toBe(401);
	// Every service checks the revoked-session marker, not only Auth.
	const profile = await request.get('/api/v1/users/profile', { headers: bearer(first.token) });
	expect(profile.status(), 'the revoked session at another service').toBe(401);

	// A forged or unknown token is refused the same way.
	const forged = await refreshWith(playwright, '__Host-findme_rt=Q2forgedTokenValue');
	expect(forged.status).toBe(401);
});

test('TC-SEC-204 a WebSocket ticket opens one socket, once', async ({ page }) => {
	test.setTimeout(120_000);
	const s = await login(page.request, ACCOUNTS.seeker);
	await page.goto('/about');
	const outcome = await page.evaluate(async (token) => {
		const ticket = async () => {
			const r = await fetch('/api/v1/chat/ws-ticket', {
				method: 'POST',
				headers: { Authorization: `Bearer ${token}` }
			});
			return ((await r.json()) as { data: { ticket: string } }).data.ticket;
		};
		const open = (t: string) =>
			new Promise<string>((resolve) => {
				const url = `${location.origin.replace(/^http/, 'ws')}/ws?ticket=${encodeURIComponent(t)}`;
				const ws = new WebSocket(url);
				const timer = setTimeout(() => resolve('timeout'), 8000);
				ws.onopen = () => {
					clearTimeout(timer);
					resolve('open');
					ws.close();
				};
				ws.onerror = () => {
					clearTimeout(timer);
					resolve('refused');
				};
			});
		const t = await ticket();
		const first = await open(t);
		const replay = await open(t);
		const garbage = await open('Q2-not-a-ticket');
		return { first, replay, garbage };
	}, s.token);
	expect(outcome).toEqual({ first: 'open', replay: 'refused', garbage: 'refused' });
});

test('TC-SEC-204 a WebSocket ticket expires after 30 seconds', async ({ page }) => {
	test.setTimeout(120_000);
	const s = await login(page.request, ACCOUNTS.seekerB);
	await page.goto('/about');
	const outcome = await page.evaluate(async (token) => {
		const r = await fetch('/api/v1/chat/ws-ticket', {
			method: 'POST',
			headers: { Authorization: `Bearer ${token}` }
		});
		const t = ((await r.json()) as { data: { ticket: string } }).data.ticket;
		await new Promise((res) => setTimeout(res, 32_000));
		return new Promise<string>((resolve) => {
			const ws = new WebSocket(
				`${location.origin.replace(/^http/, 'ws')}/ws?ticket=${encodeURIComponent(t)}`
			);
			ws.onopen = () => {
				resolve('open');
				ws.close();
			};
			ws.onerror = () => resolve('refused');
		});
	}, s.token);
	expect(outcome).toBe('refused');
});

function capture(reference: string, amount: number, overrides: Record<string, unknown> = {}) {
	return {
		event: 'payment.capture',
		created: new Date().toISOString(),
		data: {
			payment_id: `py-${reference}`,
			payment_request_id: `pr-stub-${reference}`,
			reference_id: reference,
			request_amount: amount,
			currency: 'IDR',
			status: 'SUCCEEDED',
			channel_code: 'QRIS',
			...overrides
		}
	};
}

test('TC-SEC-215 webhook: token first, invariants before mutation, replays are no-ops', async ({
	request
}) => {
	test.setTimeout(180_000);
	// A fresh employer with a company buys one post credit: a pending invoice.
	const email = `e2e-sec-webhook-${stamp()}@example.test`;
	const reg = await retry429(() =>
		request.post('/api/v1/auth/register', {
			data: {
				email,
				password: PASSWORD,
				full_name: 'E2E Webhook',
				role: 'employer',
				age_confirmed: true,
				terms_accepted: true
			}
		})
	);
	expect(reg.status()).toBe(201);
	const token = ((await reg.json()) as { data: { access_token: string } }).data.access_token;
	const org = await request.post('/api/v1/organizations/me', {
		headers: bearer(token),
		data: { name: `E2E Webhook ${stamp()}`, type: 'company' }
	});
	expect(org.status(), await org.text()).toBe(201);
	const buy = await request.post('/api/v1/payment/post-purchases', {
		headers: { ...bearer(token), 'Idempotency-Key': crypto.randomUUID() },
		data: { quantity: 1 }
	});
	expect(buy.status(), await buy.text()).toBe(201);
	const checkout = (
		(await buy.json()) as {
			data: { invoice_id: string; invoice_number: string; amount_idr: number };
		}
	).data;
	const invoiceStatus = async () =>
		(
			(await (
				await request.get(`/api/v1/payment/invoices/${checkout.invoice_id}`, {
					headers: bearer(token)
				})
			).json()) as { data: { status: string } }
		).data.status;
	expect(await invoiceStatus()).toBe('pending');

	const post = (headers: Record<string, string>, data: unknown): Promise<APIResponse> =>
		request.post('/webhooks/xendit', { headers, data });
	const good = capture(checkout.invoice_number, checkout.amount_idr);
	const id = `e2e-sec-${stamp()}`;

	// The token is checked before anything else: missing, wrong, or a Bearer instead.
	expect((await post({ 'webhook-id': id }, good)).status()).toBe(401);
	expect((await post({ 'x-callback-token': 'wrong', 'webhook-id': id }, good)).status()).toBe(401);
	expect((await post({ ...bearer(token), 'webhook-id': id }, good)).status()).toBe(401);
	expect(await invoiceStatus()).toBe('pending');

	// Invariants: a wrong amount or currency changes nothing.
	const wrongAmount = await post(
		{ 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': `${id}-amount` },
		capture(checkout.invoice_number, checkout.amount_idr - 1)
	);
	expect(wrongAmount.status()).toBe(422);
	const wrongCurrency = await post(
		{ 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': `${id}-currency` },
		capture(checkout.invoice_number, checkout.amount_idr, { currency: 'USD' })
	);
	expect(wrongCurrency.status()).toBe(422);
	expect(await invoiceStatus()).toBe('pending');

	// The first valid delivery pays the invoice; the same delivery again is a no-op.
	const ok = await post({ 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': id }, good);
	expect(ok.status()).toBe(200);
	expect(await invoiceStatus()).toBe('paid');
	const credits = async () =>
		(
			(await (
				await request.get('/api/v1/payment/post-purchases', { headers: bearer(token) })
			).json()) as { data: unknown[] }
		).data;
	const afterFirst = await credits();
	const again = await post({ 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': id }, good);
	expect(again.status()).toBe(200);
	// The same delivery id with another payload is a conflict, not a second capture.
	const tampered = await post(
		{ 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': id },
		{ ...good, created: new Date(Date.now() + 1000).toISOString() }
	);
	expect(tampered.status()).toBe(409);
	expect(await errorCode(tampered)).toBe('WEBHOOK_REPLAY_CONFLICT');
	// A new delivery id of the same capture does not pay twice either.
	const redelivered = await post(
		{ 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': `${id}-again` },
		good
	);
	expect(redelivered.status()).toBe(200);
	expect(await credits()).toEqual(afterFirst);
	expect(await invoiceStatus()).toBe('paid');
});
