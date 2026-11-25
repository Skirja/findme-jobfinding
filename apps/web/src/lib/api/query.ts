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

/**
 * Reads the cache again with the token after guest reads (TDD §7.4) turned out to belong to a
 * session. `invalidateQueries` alone is not enough: a query still on its first fetch has no
 * data, and query-core then reuses that running fetch instead of starting a new one, so a guest
 * read slower than the bootstrap would keep its anonymous answer (`is_saved: false`). Those
 * fetches are cancelled first (reverted to "pending"), then every query is invalidated and the
 * active ones are fetched again, now with the token.
 */
export async function refetchGuestReads(queryClient: QueryClient): Promise<void> {
	await queryClient.cancelQueries({
		predicate: (query) => query.state.data === undefined && query.state.fetchStatus !== 'idle'
	});
	await queryClient.invalidateQueries();
}
