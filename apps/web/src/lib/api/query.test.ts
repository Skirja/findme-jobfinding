import { describe, expect, it } from 'vitest';
import { ApiError } from './errors';
import { shouldRetry } from './query';

const err = (status: number) => new ApiError({ status, code: 'X', message: 'x' });

describe('query retry policy', () => {
	it('never retries client errors', () => {
		for (const status of [400, 401, 403, 404, 409, 422, 429]) {
			expect(shouldRetry(0, err(status))).toBe(false);
		}
	});

	it('retries network and server errors up to twice', () => {
		expect(shouldRetry(0, err(0))).toBe(true);
		expect(shouldRetry(1, err(503))).toBe(true);
		expect(shouldRetry(2, err(503))).toBe(false);
		expect(shouldRetry(0, new Error('boom'))).toBe(true);
	});

	it('does not retry when the server says when to come back (Retry-After)', () => {
		const busy = new ApiError({
			status: 503,
			code: 'SERVICE_UNAVAILABLE',
			message: 'x',
			retryAfter: 30
		});
		expect(shouldRetry(0, busy)).toBe(false);
	});
});
