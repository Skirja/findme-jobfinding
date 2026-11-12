import { QueryClient } from '@tanstack/svelte-query';
import { browser } from '$app/env';
import { isApiError } from './errors';

const MAX_RETRIES = 2;

/**
 * Client errors are final, and so is an error that carries `Retry-After` (the server said when
 * to come back, so retrying at once only delays the error state); other network and server
 * errors are retried a couple of times.
 */
export function shouldRetry(failureCount: number, error: unknown): boolean {
	if (isApiError(error) && error.status >= 400 && error.status < 500) return false;
	if (isApiError(error) && error.retryAfter !== null) return false;
	return failureCount < MAX_RETRIES;
}

export function createQueryClient(): QueryClient {
	return new QueryClient({
		defaultOptions: {
			queries: {
				// Prerendered pages never fetch at build time (TDD §7.1).
				enabled: browser,
				staleTime: 30_000,
				refetchOnWindowFocus: false,
				retry: shouldRetry
			},
			mutations: { retry: false }
		}
	});
}
