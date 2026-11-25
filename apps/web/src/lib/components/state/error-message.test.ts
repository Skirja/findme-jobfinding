import { afterEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { errorKind, errorMessage } from './error-message';

// TC-UX-106 (U1, T9, audit design-system-13): a failed load is explained in humane words picked
// from the error code and HTTP status. The server's `message` is developer text in English and is
// never shown.

function apiError(status: number, code: string, retryAfter: number | null = null): ApiError {
	return new ApiError({
		status,
		code,
		message: `server says ${code}: pq relation does not exist`,
		retryAfter
	});
}

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('TC-UX-106 humane error mapping', () => {
	const cases: [string, ApiError, ReturnType<typeof errorKind>, () => string][] = [
		['401', apiError(401, 'UNAUTHORIZED'), 'unauthorized', m.state_error_unauthorized],
		['401 expired', apiError(401, 'TOKEN_EXPIRED'), 'unauthorized', m.state_error_unauthorized],
		['403', apiError(403, 'FORBIDDEN'), 'forbidden', m.state_error_forbidden],
		['403 role', apiError(403, 'ROLE_NOT_ALLOWED'), 'forbidden', m.state_error_forbidden],
		['404', apiError(404, 'NOT_FOUND'), 'not_found', m.state_error_not_found],
		['409', apiError(409, 'INVALID_STATE'), 'conflict', m.state_error_conflict],
		['400', apiError(400, 'INVALID_REQUEST'), 'invalid', m.state_error_invalid],
		['422', apiError(422, 'VALIDATION_FAILED'), 'invalid', m.state_error_invalid],
		['500', apiError(500, 'INTERNAL_ERROR'), 'server', m.state_error_server],
		['502', apiError(502, 'AI_SERVICE_ERROR'), 'server', m.state_error_server],
		['503', apiError(503, 'SERVICE_UNAVAILABLE'), 'server', m.state_error_server],
		['network', ApiError.network(new TypeError('fetch failed')), 'offline', m.state_error_offline]
	];

	for (const [name, err, kind, message] of cases) {
		it(`TC-UX-106 maps ${name} to the ${kind} message`, () => {
			expect(errorKind(err)).toBe(kind);
			expect(errorMessage(err)).toBe(message());
			expect(errorMessage(err)).not.toContain(err.message);
		});
	}

	it('TC-UX-106 a 429 says when to retry when Retry-After is known', () => {
		expect(errorKind(apiError(429, 'RATE_LIMITED', 12))).toBe('rate_limited');
		expect(errorMessage(apiError(429, 'RATE_LIMITED', 12))).toBe(
			m.state_error_rate_limited({ seconds: 12 })
		);
		expect(errorMessage(apiError(429, 'RATE_LIMITED'))).toBe(m.state_error_rate_limited_short());
	});

	it('TC-UX-106 an offline browser reads as offline whatever the error', () => {
		vi.stubGlobal('navigator', { onLine: false });
		expect(errorKind(apiError(500, 'INTERNAL_ERROR'))).toBe('offline');
		expect(errorMessage(new Error('boom'))).toBe(m.state_error_offline());
	});

	it('TC-UX-106 raw exceptions and unknown values get the generic message', () => {
		for (const err of [new Error('TypeError: x is undefined'), 'boom', undefined, null, 42]) {
			expect(errorKind(err)).toBe('unknown');
			expect(errorMessage(err)).toBe(m.state_error_body());
		}
		expect(errorKind(apiError(418, 'TEAPOT'))).toBe('unknown');
	});

	it('TC-UX-106 a failed action can name its own fallback instead of "could not load this page"', () => {
		const fallback = m.state_error_action();
		for (const err of [new Error('pq: deadlock detected'), apiError(418, 'TEAPOT')]) {
			expect(errorMessage(err, { fallback })).toBe(fallback);
		}
		// A classified failure keeps its specific message.
		expect(errorMessage(apiError(409, 'INVALID_STATE'), { fallback })).toBe(
			m.state_error_conflict()
		);
	});
});
