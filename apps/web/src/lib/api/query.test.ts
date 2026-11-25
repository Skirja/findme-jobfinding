import { QueryClient, QueryObserver } from '@tanstack/svelte-query';
import { describe, expect, it, vi } from 'vitest';
import { Session } from '#lib/session.svelte.js';
import { createApiClient } from './client';
import { ApiError } from './errors';
import { refetchGuestReads, shouldRetry } from './query';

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

// TC-NFR-807 (U3, NFR-107, ADR-0037 Amendment U3 decision 3): a public read that went out as a
// guest during the bootstrap and is still unanswered when the bootstrap finds a session must
// not keep its anonymous result (`is_saved: false`): the cached data comes from a request that
// carried the token.
describe('TC-NFR-807 a guest read still in flight when the bootstrap finds a session', () => {
	function memoryStorage(): Storage {
		const map = new Map<string, string>();
		return {
			get length() {
				return map.size;
			},
			clear: () => map.clear(),
			getItem: (key) => map.get(key) ?? null,
			key: (index) => [...map.keys()][index] ?? null,
			removeItem: (key) => void map.delete(key),
			setItem: (key, value) => void map.set(key, value)
		};
	}

	it('TC-NFR-807 is fetched again with the token, and its guest answer is dropped', async () => {
		let answerMe: () => void = () => undefined;
		const meAnswered = new Promise<void>((resolve) => (answerMe = resolve));
		const storage = memoryStorage();
		const session = new Session(
			{
				refresh: async () => ({ accessToken: 'at-1' }),
				me: async () => {
					await meAnswered;
					return {
						id: '0192f0a0-0000-7000-8000-000000000001',
						email: 'seeker@example.test',
						role: 'seeker',
						email_verified: true
					};
				},
				logout: async () => undefined
			},
			() => storage
		);

		const sent: (string | null)[] = [];
		const guestAnswers: (() => void)[] = [];
		const fetchMock = async (request: Request) => {
			const authorization = request.headers.get('Authorization');
			sent.push(authorization);
			// The guest read is slower than the two bootstrap round trips.
			if (authorization === null) await new Promise<void>((r) => guestAnswers.push(r));
			return new Response(
				JSON.stringify({ success: true, data: { is_saved: authorization !== null } }),
				{ status: 200, headers: { 'Content-Type': 'application/json' } }
			);
		};
		const api = createApiClient({
			baseUrl: 'http://test.local/api/v1',
			fetch: fetchMock as unknown as typeof fetch,
			auth: {
				getAccessToken: () => session.accessToken,
				refresh: () => session.refresh(),
				ready: () => session.ready(),
				readsAsGuest: () => session.readsAsGuest()
			}
		});
		const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
		// The root layout's wiring (routes/+layout.svelte).
		session.onGuestReadsStale(() => void refetchGuestReads(queryClient));

		const observer = new QueryObserver(queryClient, {
			queryKey: ['jobs', 'detail', 'x'],
			queryFn: async ({ signal }) => (await api.GET('/jobs' as never, { signal } as never)).data
		});
		const unsubscribe = observer.subscribe(() => undefined);

		const bootstrapped = session.bootstrap();
		await vi.waitFor(() => expect(sent).toEqual([null]));
		answerMe();
		await bootstrapped;
		expect(session.status).toBe('authenticated');
		for (const answer of guestAnswers) answer();

		await vi.waitFor(() => {
			const result = observer.getCurrentResult();
			expect(result.status).toBe('success');
			expect(result.fetchStatus).toBe('idle');
		});
		expect(sent).toContain('Bearer at-1');
		expect(queryClient.getQueryData(['jobs', 'detail', 'x'])).toEqual({
			success: true,
			data: { is_saved: true }
		});
		unsubscribe();
	});
});
