import { test, type Page, type Response } from '@playwright/test';

/**
 * Clicks `submit` and waits for the API answer of `path` (ADR-0033). Auth limits register,
 * login and forgot-password to 10 per minute per IP (API.md, `x-rate-limit`), and the whole
 * stack suite runs from one IP, so a `429` there is the documented limit, not a defect of the
 * journey under test: wait the `Retry-After` it names (plus a random spread, so parallel
 * workers do not race for the same slot) and submit the same form again, for up to three
 * minutes. The test gets the waited time on top of its timeout
 * (an unlimited timeout stays unlimited). Any other status is returned
 * for the caller to assert on.
 */
export async function submitThroughRateLimit(
	page: Page,
	path: string,
	submit: () => Promise<void>
): Promise<Response> {
	const deadline = Date.now() + 180_000;
	for (;;) {
		const answer = page.waitForResponse(
			(r) => new URL(r.url()).pathname === path && r.request().method() === 'POST'
		);
		await submit();
		const res = await answer;
		if (res.status() !== 429) return res;
		const retryAfter = Number(res.headers()['retry-after'] ?? '10');
		const wait = (Number.isFinite(retryAfter) ? retryAfter : 10) * 1000 + Math.random() * 5000;
		if (Date.now() + wait > deadline) throw new Error(`${path} stayed rate limited`);
		const info = test.info();
		// A timeout of 0 means none (`--debug`, `--timeout=0`): leave it unlimited.
		if (info.timeout > 0) info.setTimeout(info.timeout + wait);
		await page.waitForTimeout(wait);
	}
}

/** Submits the register form through the per-IP limit. */
export function submitRegister(page: Page, click: () => Promise<void>): Promise<Response> {
	return submitThroughRateLimit(page, '/api/v1/auth/register', click);
}

/** Submits the login form through the per-IP limit. */
export function submitLogin(page: Page, click: () => Promise<void>): Promise<Response> {
	return submitThroughRateLimit(page, '/api/v1/auth/login', click);
}

/** Submits the forgot-password form through the per-IP limit. */
export function submitForgotPassword(page: Page, click: () => Promise<void>): Promise<Response> {
	return submitThroughRateLimit(page, '/api/v1/auth/forgot-password', click);
}
